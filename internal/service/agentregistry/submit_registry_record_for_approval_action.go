// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package agentregistry

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/agentregistrycontrol"
	awstypes "github.com/aws/aws-sdk-go-v2/service/agentregistrycontrol/types"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/action"
	"github.com/hashicorp/terraform-plugin-framework/action/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-provider-aws/internal/actionwait"
	"github.com/hashicorp/terraform-provider-aws/internal/backoff"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwactions "github.com/hashicorp/terraform-provider-aws/internal/framework/actions"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @Action(aws_agentregistry_submit_registry_record_for_approval, name="Submit Registry Record For Approval")
func newSubmitRegistryRecordForApprovalAction(_ context.Context) (action.ActionWithConfigure, error) {
	return &submitRegistryRecordForApprovalAction{}, nil
}

var (
	_ action.Action                   = (*submitRegistryRecordForApprovalAction)(nil)
	_ action.ActionWithValidateConfig = (*submitRegistryRecordForApprovalAction)(nil)
)

type submitRegistryRecordForApprovalAction struct {
	framework.ActionWithModel[submitRegistryRecordForApprovalActionModel]
}

type submitRegistryRecordForApprovalActionModel struct {
	framework.WithRegionModel
	RecordID   types.String `tfsdk:"record_id"`
	RegistryID types.String `tfsdk:"registry_id"`
	Timeout    types.Int64  `tfsdk:"timeout"`
}

func (a *submitRegistryRecordForApprovalAction) Schema(ctx context.Context, req action.SchemaRequest, resp *action.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Submits an Agent Registry record in DRAFT status for approval. Does nothing for a record in PENDING_APPROVAL, APPROVED, REJECTED or DEPRECATED status. Returns an error for a record whose create or update failed or that is waiting for authorization, and for a quarantined record in a registry that approves records automatically.",
		Attributes: map[string]schema.Attribute{
			"record_id": schema.StringAttribute{
				Description: "ID or ARN of the registry record to submit.",
				Required:    true,
				Validators:  registryRecordActionIDValidators(),
			},
			"registry_id": schema.StringAttribute{
				Description: "ID or ARN of the registry that contains the record. Use the ARN for a registry shared from another account.",
				Required:    true,
				Validators:  registryRecordActionIDValidators(),
			},
			names.AttrTimeout: schema.Int64Attribute{
				Description: "Timeout in seconds for the action, including any wait for an in-progress create or update of the record or its registry to finish. Must be between 30 and 3600 seconds. Defaults to 600 seconds.",
				Optional:    true,
				Validators: []validator.Int64{
					int64validator.Between(30, 3600),
				},
			},
		},
	}
}

func (a *submitRegistryRecordForApprovalAction) ValidateConfig(ctx context.Context, req action.ValidateConfigRequest, resp *action.ValidateConfigResponse) {
	validateRegistryRecordActionConfig(ctx, req, resp)
}

func (a *submitRegistryRecordForApprovalAction) Invoke(ctx context.Context, req action.InvokeRequest, resp *action.InvokeResponse) {
	var config submitRegistryRecordForApprovalActionModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	conn := a.Meta().AgentRegistryClient(ctx)

	timeout := fwactions.TimeoutOr(config.Timeout, 600*time.Second)
	registryID := fwflex.StringValueFromFramework(ctx, config.RegistryID)
	recordID := fwflex.StringValueFromFramework(ctx, config.RecordID)

	tflog.Info(ctx, "Starting Agent Registry submit registry record for approval action", map[string]any{
		"registry_id":     registryID,
		"record_id":       recordID,
		names.AttrTimeout: timeout.String(),
	})

	cb := fwactions.NewSendProgressFunc(resp)

	output, err := submitRegistryRecordForApproval(ctx, conn, registryID, recordID, timeout, cb)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Submitting Agent Registry Registry Record (%s) for Approval", recordID), err.Error())
		return
	}

	if output == nil {
		return
	}

	cb(ctx, "Registry record %s submitted for approval; status is now %s", recordID, output.Status)

	tflog.Info(ctx, "Agent Registry submit registry record for approval action completed", map[string]any{
		"record_arn":     aws.ToString(output.RecordArn),
		names.AttrStatus: output.Status,
	})
}

// submitRegistryRecordForApproval submits a DRAFT record for approval, after any create or update of the record or
// its registry finishes. It returns no output and no error for a record in another settled status, and retries a
// ConflictException from an operation in progress until timeout.
func submitRegistryRecordForApproval(ctx context.Context, conn *agentregistrycontrol.Client, registryID, recordID string, timeout time.Duration, cb fwactions.SendProgressFunc, opts ...backoff.Option) (*agentregistrycontrol.SubmitRegistryRecordForApprovalOutput, error) {
	// ValidateConfig skips values that aren't known until apply.
	if err := checkRecordARNInRegistry(recordID, registryID); err != nil {
		return nil, err
	}

	// One deadline for every wait and call in this action.
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var lastStatus actionwait.Status
	conflictCheck := newRegistryRecordConflictCheck(conn, registryID, recordID)

	for l := backoff.NewLoopWithOptions(ctx, timeout, opts...); l.Continue(ctx); {
		record, status, err := waitRegistryRecordSettledForAction(ctx, conn, registryID, recordID, cb)
		if err != nil && status != "" {
			// The status that kept the record from settling.
			lastStatus = status
		}

		switch {
		case retry.NotFound(err):
			return nil, registryRecordActionNotFoundError(registryID, recordID)
		case isRegistryRecordActionTimeout(err):
			return nil, registryRecordActionTimeoutError(ctx, recordID, timeout, lastStatus)
		case err != nil:
			return nil, err
		}

		if status := record.Status; status != awstypes.RegistryRecordStatusDraft {
			cb(ctx, "Registry record %s is in status %s, not DRAFT; nothing to submit", recordID, status)
			return nil, nil
		}

		input := agentregistrycontrol.SubmitRegistryRecordForApprovalInput{
			RecordId:   aws.String(recordID),
			RegistryId: aws.String(registryID),
		}
		output, err := conn.SubmitRegistryRecordForApproval(ctx, &input)

		if errs.IsA[*awstypes.ConflictException](err) {
			// Retry only for a conflict that clears by waiting: a create or update of the record,
			// a quarantine or unquarantine of the record, or a create or update of the registry, and once
			// for a registry that is READY again. Any other conflict, such as a registry whose update failed,
			// is returned.
			latest, inProgress, checkErr := conflictCheck(ctx)

			switch {
			case retry.NotFound(checkErr):
				return nil, registryRecordActionNotFoundError(registryID, recordID)
			case isRegistryRecordActionTimeout(checkErr):
				return nil, registryRecordActionTimeoutError(ctx, recordID, timeout, lastStatus)
			case checkErr == nil && inProgress == registryReadyStatus:
				cb(ctx, "The registry of record %s is READY again; submitting once more...", recordID)
				continue
			case checkErr == nil && inProgress != "":
				lastStatus = inProgress
				cb(ctx, "Registry record %s or its registry is being changed (%s); waiting before submitting again...", recordID, inProgress)
				continue
			}

			if checkErr == nil && latest.QuarantineStatus == awstypes.QuarantineStatusQuarantined {
				return nil, fmt.Errorf("registry record %s is quarantined, and a registry that approves records automatically rejects a quarantined record: %w", recordID, err)
			}
		}

		if err != nil {
			if isRegistryRecordActionTimeout(err) || ctx.Err() != nil {
				return nil, registryRecordActionTimeoutError(ctx, recordID, timeout, lastStatus)
			}

			return nil, err
		}

		return output, nil
	}

	return nil, registryRecordActionTimeoutError(ctx, recordID, timeout, lastStatus)
}

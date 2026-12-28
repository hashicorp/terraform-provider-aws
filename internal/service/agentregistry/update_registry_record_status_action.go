// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package agentregistry

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/agentregistrycontrol"
	awstypes "github.com/aws/aws-sdk-go-v2/service/agentregistrycontrol/types"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/action"
	"github.com/hashicorp/terraform-plugin-framework/action/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-provider-aws/internal/actionwait"
	"github.com/hashicorp/terraform-provider-aws/internal/backoff"
	"github.com/hashicorp/terraform-provider-aws/internal/enum"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwactions "github.com/hashicorp/terraform-provider-aws/internal/framework/actions"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @Action(aws_agentregistry_update_registry_record_status, name="Update Registry Record Status")
func newUpdateRegistryRecordStatusAction(_ context.Context) (action.ActionWithConfigure, error) {
	return &updateRegistryRecordStatusAction{}, nil
}

var (
	_ action.Action                   = (*updateRegistryRecordStatusAction)(nil)
	_ action.ActionWithValidateConfig = (*updateRegistryRecordStatusAction)(nil)
)

// registryRecordCuratorStatuses are the statuses that UpdateRegistryRecordStatus accepts.
var registryRecordCuratorStatuses = []awstypes.RegistryRecordStatus{
	awstypes.RegistryRecordStatusApproved,
	awstypes.RegistryRecordStatusRejected,
	awstypes.RegistryRecordStatusDeprecated,
}

type updateRegistryRecordStatusAction struct {
	framework.ActionWithModel[updateRegistryRecordStatusActionModel]
}

type updateRegistryRecordStatusActionModel struct {
	framework.WithRegionModel
	RecordID     types.String `tfsdk:"record_id"`
	RegistryID   types.String `tfsdk:"registry_id"`
	Status       types.String `tfsdk:"status"`
	StatusReason types.String `tfsdk:"status_reason"`
	Timeout      types.Int64  `tfsdk:"timeout"`
}

func (a *updateRegistryRecordStatusAction) Schema(ctx context.Context, req action.SchemaRequest, resp *action.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Approves, rejects or deprecates an Agent Registry record. Deprecation is irreversible.",
		Attributes: map[string]schema.Attribute{
			"record_id": schema.StringAttribute{
				Description: "ID or ARN of the registry record.",
				Required:    true,
				Validators:  registryRecordActionIDValidators(),
			},
			"registry_id": schema.StringAttribute{
				Description: "ID or ARN of the registry that contains the record. Use the ARN for a registry shared from another account.",
				Required:    true,
				Validators:  registryRecordActionIDValidators(),
			},
			names.AttrStatus: schema.StringAttribute{
				Description: "Status to set: `APPROVED`, `REJECTED` or `DEPRECATED`. `DEPRECATED` is irreversible.",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.OneOf(enum.Slice(registryRecordCuratorStatuses...)...),
				},
			},
			names.AttrStatusReason: schema.StringAttribute{
				Description: "Reason for the status change, at most 255 characters.",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtMost(255),
				},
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

func (a *updateRegistryRecordStatusAction) ValidateConfig(ctx context.Context, req action.ValidateConfigRequest, resp *action.ValidateConfigResponse) {
	validateRegistryRecordActionConfig(ctx, req, resp)
}

func (a *updateRegistryRecordStatusAction) Invoke(ctx context.Context, req action.InvokeRequest, resp *action.InvokeResponse) {
	var config updateRegistryRecordStatusActionModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	conn := a.Meta().AgentRegistryClient(ctx)

	timeout := fwactions.TimeoutOr(config.Timeout, 600*time.Second)
	registryID := fwflex.StringValueFromFramework(ctx, config.RegistryID)
	recordID := fwflex.StringValueFromFramework(ctx, config.RecordID)
	target := awstypes.RegistryRecordStatus(config.Status.ValueString())
	errorSummary := fmt.Sprintf("Updating Agent Registry Registry Record (%s) Status to %s", recordID, target)

	tflog.Info(ctx, "Starting Agent Registry update registry record status action", map[string]any{
		"registry_id":     registryID,
		"record_id":       recordID,
		names.AttrStatus:  target,
		names.AttrTimeout: timeout.String(),
	})

	cb := fwactions.NewSendProgressFunc(resp)

	// The status validator doesn't run on a value that isn't known until plan, such as a variable.
	if !slices.Contains(registryRecordCuratorStatuses, target) {
		resp.Diagnostics.AddError(errorSummary, fmt.Sprintf("status must be one of %s", strings.Join(enum.Slice(registryRecordCuratorStatuses...), ", ")))
		return
	}

	input := agentregistrycontrol.UpdateRegistryRecordStatusInput{
		RecordId:     aws.String(recordID),
		RegistryId:   aws.String(registryID),
		Status:       target,
		StatusReason: fwflex.StringFromFramework(ctx, config.StatusReason),
	}

	output, err := updateRegistryRecordStatus(ctx, conn, &input, timeout, cb)
	if err != nil {
		resp.Diagnostics.AddError(errorSummary, err.Error())
		return
	}

	if output == nil {
		return
	}

	cb(ctx, "Registry record %s is now %s", recordID, output.Status)

	tflog.Info(ctx, "Agent Registry update registry record status action completed", map[string]any{
		"record_arn":     aws.ToString(output.RecordArn),
		names.AttrStatus: output.Status,
	})
}

// updateRegistryRecordStatus changes the status of a record, after any create or update of the record or its
// registry finishes. It returns no output and no error for a record that already has the requested status, and
// retries a ConflictException from an operation in progress until timeout.
func updateRegistryRecordStatus(ctx context.Context, conn *agentregistrycontrol.Client, input *agentregistrycontrol.UpdateRegistryRecordStatusInput, timeout time.Duration, cb fwactions.SendProgressFunc, opts ...backoff.Option) (*agentregistrycontrol.UpdateRegistryRecordStatusOutput, error) {
	registryID, recordID, target := aws.ToString(input.RegistryId), aws.ToString(input.RecordId), input.Status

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
		record, status, err := waitRegistryRecordForStatusChange(ctx, conn, registryID, recordID, target, cb)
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

		if record.Status == target {
			cb(ctx, "Registry record %s is already %s; nothing to do", recordID, target)
			return nil, nil
		}

		if err := checkRegistryRecordStatusChangeAllowed(record, target); err != nil {
			return nil, err
		}

		cb(ctx, "Changing registry record %s from %s to %s...", recordID, record.Status, target)

		output, err := conn.UpdateRegistryRecordStatus(ctx, input)

		if errs.IsA[*awstypes.ConflictException](err) {
			// Retry only for a conflict that clears by waiting: a create or update of the record,
			// a quarantine or unquarantine of the record, or a create or update of the registry, and once
			// for a registry that is READY again. Any other conflict is returned.
			latest, inProgress, checkErr := conflictCheck(ctx)

			switch {
			case retry.NotFound(checkErr):
				return nil, registryRecordActionNotFoundError(registryID, recordID)
			case isRegistryRecordActionTimeout(checkErr):
				return nil, registryRecordActionTimeoutError(ctx, recordID, timeout, lastStatus)
			case checkErr != nil:
				// Return the conflict.
			case latest != nil && latest.Status == target:
				// Another caller made the change.
				cb(ctx, "Registry record %s is already %s; nothing to do", recordID, target)
				return nil, nil
			case inProgress == registryReadyStatus:
				cb(ctx, "The registry of record %s is READY again; changing the status once more...", recordID)
				continue
			case inProgress != "":
				lastStatus = inProgress
				cb(ctx, "Registry record %s or its registry is being changed (%s); waiting before changing the status again...", recordID, inProgress)
				continue
			}
		}

		if err != nil {
			if isRegistryRecordActionTimeout(err) || ctx.Err() != nil {
				return nil, registryRecordActionTimeoutError(ctx, recordID, timeout, lastStatus)
			}

			return nil, err
		}

		if output.Status != target {
			return nil, fmt.Errorf("expected status %s, got %s", target, output.Status)
		}

		return output, nil
	}

	return nil, registryRecordActionTimeoutError(ctx, recordID, timeout, lastStatus)
}

// checkRegistryRecordStatusChangeAllowed returns an error for a change that the service would reject with
// ConflictException until something outside this action changes the record.
func checkRegistryRecordStatusChangeAllowed(record *agentregistrycontrol.GetRegistryRecordOutput, target awstypes.RegistryRecordStatus) error {
	if target == awstypes.RegistryRecordStatusApproved && record.QuarantineStatus == awstypes.QuarantineStatusQuarantined {
		return errors.New("the record is quarantined and can't be approved")
	}

	return nil
}

// waitRegistryRecordForStatusChange waits like waitRegistryRecordSettledForAction. A record whose create or update
// failed, or that is waiting for authorization, can only be deprecated: for DEPRECATED it returns the record, and for
// any other status the failure.
func waitRegistryRecordForStatusChange(ctx context.Context, conn *agentregistrycontrol.Client, registryID, recordID string, target awstypes.RegistryRecordStatus, cb fwactions.SendProgressFunc) (*agentregistrycontrol.GetRegistryRecordOutput, actionwait.Status, error) {
	record, status, err := waitRegistryRecordSettledForAction(ctx, conn, registryID, recordID, cb)

	if actionwait.IsFailureState(err) && record != nil {
		if target == awstypes.RegistryRecordStatusDeprecated {
			return record, status, nil
		}

		return nil, status, fmt.Errorf("%w; a record in this status can only be deprecated", err)
	}

	return record, status, err
}

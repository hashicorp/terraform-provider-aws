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
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @Action(aws_agentregistry_update_registry_record_status, name="Update Registry Record Status")
func newUpdateRegistryRecordStatusAction(_ context.Context) (action.ActionWithConfigure, error) {
	return &updateRegistryRecordStatusAction{}, nil
}

var (
	_ action.Action = (*updateRegistryRecordStatusAction)(nil)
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
	RecordID     types.String                                      `tfsdk:"record_id"`
	RegistryID   types.String                                      `tfsdk:"registry_id"`
	Status       fwtypes.StringEnum[awstypes.RegistryRecordStatus] `tfsdk:"status"`
	StatusReason types.String                                      `tfsdk:"status_reason"`
	Timeout      types.Int64                                       `tfsdk:"timeout"`
}

func (a *updateRegistryRecordStatusAction) Schema(ctx context.Context, req action.SchemaRequest, resp *action.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Approves, rejects or deprecates an Agent Registry record. Deprecation is irreversible.",
		Attributes: map[string]schema.Attribute{
			"record_id": schema.StringAttribute{
				Description: "ID or ARN of the registry record.",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"registry_id": schema.StringAttribute{
				Description: "ID or ARN of the registry that contains the record. Use the ARN for a registry shared from another account.",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			names.AttrStatus: schema.StringAttribute{
				CustomType:  fwtypes.StringEnumType[awstypes.RegistryRecordStatus](),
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
				Description: "Timeout in seconds for the whole action, including any wait for an in-progress create or update of the record to finish (default: 600)",
				Optional:    true,
				Validators: []validator.Int64{
					int64validator.Between(30, 3600),
				},
			},
		},
	}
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
	target := config.Status.ValueEnum()

	tflog.Info(ctx, "Starting Agent Registry update registry record status action", map[string]any{
		"registry_id":    registryID,
		"record_id":      recordID,
		names.AttrStatus: target,
	})

	cb := fwactions.NewSendProgressFunc(resp)

	// The status validator doesn't run on a value that isn't known until plan, such as a variable.
	if !slices.Contains(registryRecordCuratorStatuses, target) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("updating Agent Registry Registry Record (%s) status to %s", recordID, target),
			fmt.Sprintf("status must be one of %s", strings.Join(enum.Slice(registryRecordCuratorStatuses...), ", ")),
		)
		return
	}

	// One deadline covers the wait for the record and the retries of the status change.
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	current, err := waitRegistryRecordForStatusChange(ctx, conn, registryID, recordID, target, cb)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("reading Agent Registry Registry Record (%s)", recordID), err.Error())
		return
	}

	if current.Status == target {
		cb(ctx, "Registry record %s is already %s, nothing to do", recordID, target)
		return
	}

	if err := checkRegistryRecordStatusChangeAllowed(current, target); err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("updating Agent Registry Registry Record (%s) status to %s", recordID, target), err.Error())
		return
	}

	cb(ctx, "Changing registry record %s from %s to %s...", recordID, current.Status, target)

	input := agentregistrycontrol.UpdateRegistryRecordStatusInput{
		RecordId:     aws.String(recordID),
		RegistryId:   aws.String(registryID),
		Status:       target,
		StatusReason: fwflex.StringFromFramework(ctx, config.StatusReason),
	}

	conflictCheck := newRegistryRecordConflictCheck(conn, registryID, recordID)

	var output *agentregistrycontrol.UpdateRegistryRecordStatusOutput
	for l := backoff.NewLoop(ctx, timeout); l.Continue(ctx); {
		output, err = conn.UpdateRegistryRecordStatus(ctx, &input)

		if !errs.IsA[*awstypes.ConflictException](err) {
			break
		}

		// ConflictException: retry only while the record is being created, updated, quarantined or unquarantined,
		// or its registry is being created or updated, and once for a registry that is READY again.
		latest, inProgress, getErr := conflictCheck(ctx)
		if getErr != nil {
			// Keep the conflict unless the record is gone or the time is up.
			switch {
			case retry.NotFound(getErr):
				err = fmt.Errorf("registry record %s not found in registry %s", recordID, registryID)
			case errors.Is(getErr, context.DeadlineExceeded):
				err = getErr
			}
			break
		}

		if latest != nil {
			if latest.Status == target {
				// Another caller already made the change.
				cb(ctx, "Registry record %s is already %s, nothing to do", recordID, target)
				return
			}

			if allowedErr := checkRegistryRecordStatusChangeAllowed(latest, target); allowedErr != nil {
				err = allowedErr
				break
			}
		}

		if inProgress == "" {
			break
		}

		cb(ctx, "Registry record %s is busy (status %s), retrying...", recordID, inProgress)
	}

	if err == nil && output == nil {
		// The loop never ran: the context was cancelled or the deadline passed.
		err = context.Cause(ctx)
		if err == nil {
			err = fmt.Errorf("timed out after %s", timeout)
		}
	}

	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("updating Agent Registry Registry Record (%s) status to %s", recordID, target), err.Error())
		return
	}

	if output.Status != target {
		resp.Diagnostics.AddError(
			fmt.Sprintf("updating Agent Registry Registry Record (%s) status", recordID),
			fmt.Sprintf("expected status %s, got %s", target, output.Status),
		)
		return
	}

	cb(ctx, "Registry record %s is now %s", aws.ToString(output.RecordArn), output.Status)

	tflog.Info(ctx, "Agent Registry update registry record status action completed", map[string]any{
		"record_arn":     aws.ToString(output.RecordArn),
		names.AttrStatus: output.Status,
	})
}

// checkRegistryRecordStatusChangeAllowed returns an error for a change that the service would reject with
// ConflictException until something outside this action changes the record.
func checkRegistryRecordStatusChangeAllowed(record *agentregistrycontrol.GetRegistryRecordOutput, target awstypes.RegistryRecordStatus) error {
	if target == awstypes.RegistryRecordStatusApproved && record.QuarantineStatus == awstypes.QuarantineStatusQuarantined {
		return errors.New("the record is quarantined and can't be approved")
	}

	return nil
}

// waitRegistryRecordForStatusChange waits until neither the record nor its registry is being created or updated,
// and returns the record. A record whose create or update failed, or that is waiting for authorization, can only be
// deprecated; for any other target status it returns the failure with its status reason.
func waitRegistryRecordForStatusChange(ctx context.Context, conn *agentregistrycontrol.Client, registryID, recordID string, target awstypes.RegistryRecordStatus, cb fwactions.SendProgressFunc) (*agentregistrycontrol.GetRegistryRecordOutput, error) {
	record, status, err := waitRegistryRecordSettledForAction(ctx, conn, registryID, recordID, cb)

	switch {
	case err == nil:
		return record, nil
	case errs.IsA[*actionwait.FailureStateError](err) && record != nil:
		if target == awstypes.RegistryRecordStatusDeprecated {
			return record, nil
		}
		return nil, fmt.Errorf("%w; a record in this status can only be deprecated", err)
	case retry.NotFound(err):
		return nil, fmt.Errorf("registry record %s not found in registry %s", recordID, registryID)
	case actionwait.IsTimeout(err), errors.Is(err, context.DeadlineExceeded):
		if status != "" {
			return nil, fmt.Errorf("registry record %s did not settle in time (last status %s)", recordID, status)
		}
		return nil, fmt.Errorf("registry record %s did not settle in time", recordID)
	default:
		return nil, err
	}
}

// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package agentregistry

import (
	"context"
	"errors"
	"fmt"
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
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwactions "github.com/hashicorp/terraform-provider-aws/internal/framework/actions"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @Action(aws_agentregistry_submit_registry_record_for_approval, name="Submit Registry Record For Approval")
func newSubmitRegistryRecordForApprovalAction(_ context.Context) (action.ActionWithConfigure, error) {
	return &submitRegistryRecordForApprovalAction{}, nil
}

var (
	_ action.Action = (*submitRegistryRecordForApprovalAction)(nil)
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
		Description: "Submits an Agent Registry record in DRAFT status for approval. Does nothing for a record in PENDING_APPROVAL, APPROVED, REJECTED or DEPRECATED status. Returns an error for a record whose create or update failed or that is waiting for authorization.",
		Attributes: map[string]schema.Attribute{
			"record_id": schema.StringAttribute{
				Description: "ID or ARN of the registry record to submit.",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"registry_id": schema.StringAttribute{
				Description: "ID or ARN of the registry that contains the record.",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			names.AttrTimeout: schema.Int64Attribute{
				Description: "Timeout in seconds for the action, including any wait for an in-progress create or update of the record to finish. Must be between 30 and 3600 seconds. Defaults to 600 seconds.",
				Optional:    true,
				Validators: []validator.Int64{
					int64validator.Between(30, 3600),
				},
			},
		},
	}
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
	errSummary := fmt.Sprintf("submitting Agent Registry Registry Record (%s) for approval", recordID)

	// One deadline for every wait and call in this action.
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var lastStatus string
	timedOut := func(err error) bool {
		if !actionwait.IsTimeout(err) && !errors.Is(err, context.DeadlineExceeded) {
			return false
		}
		detail := fmt.Sprintf("registry record %s did not settle within %s", recordID, timeout)
		if lastStatus != "" {
			detail += fmt.Sprintf(" (last status %s)", lastStatus)
		}
		resp.Diagnostics.AddError(errSummary, detail)
		return true
	}

	conflictCheck := newRegistryRecordConflictCheck(conn, registryID, recordID)

	for {
		record, status, err := waitRegistryRecordSettledForAction(ctx, conn, registryID, recordID, cb)
		if status != "" {
			lastStatus = string(status)
		}
		if retry.NotFound(err) {
			resp.Diagnostics.AddError(errSummary, fmt.Sprintf("registry record %s not found in registry %s", recordID, registryID))
			return
		}
		if timedOut(err) {
			return
		}
		if err != nil {
			resp.Diagnostics.AddError(errSummary, err.Error())
			return
		}

		if status := record.Status; status != awstypes.RegistryRecordStatusDraft {
			cb(ctx, "Registry record %s is in status %s, not DRAFT; nothing to submit", recordID, status)
			return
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
			_, inProgress, checkErr := conflictCheck(ctx)
			if timedOut(checkErr) {
				return
			}
			if checkErr == nil && inProgress != "" {
				lastStatus = string(inProgress)
				cb(ctx, "Registry record %s or its registry is being changed (%s); waiting before submitting again...", recordID, inProgress)
				if err := sleepWithContext(ctx, registryRecordActionPollInterval); timedOut(err) {
					return
				}
				continue
			}
		}

		if timedOut(err) {
			return
		}
		if err != nil {
			resp.Diagnostics.AddError(errSummary, err.Error())
			return
		}

		if output == nil {
			resp.Diagnostics.AddError(errSummary, "empty result")
			return
		}

		cb(ctx, "Registry record %s submitted for approval; status is now %s", recordID, output.Status)

		tflog.Info(ctx, "Agent Registry submit registry record for approval action completed", map[string]any{
			"record_arn":     aws.ToString(output.RecordArn),
			names.AttrStatus: output.Status,
		})

		return
	}
}

// While a registry is being created or updated, the service rejects reads and changes of its records with
// ConflictException. The record actions report such a record with the registry status in registryInProgressStatuses
// and wait, as for a record that is being created or updated.
var registryInProgressStatuses = []actionwait.Status{
	registryInProgressStatus(awstypes.RegistryStatusCreating),
	registryInProgressStatus(awstypes.RegistryStatusUpdating),
}

// registryReadyStatus is reported once for a conflict on a settled record whose registry is READY when it is read:
// the registry may have finished a create or update between the call that conflicted and the read.
var registryReadyStatus = registryInProgressStatus(awstypes.RegistryStatusReady)

func registryInProgressStatus(status awstypes.RegistryStatus) actionwait.Status {
	return actionwait.Status("registry " + string(status))
}

// findRegistryStatus returns the status of the registry, or "" if it can't be read.
func findRegistryStatus(ctx context.Context, conn *agentregistrycontrol.Client, registryID string) awstypes.RegistryStatus {
	registry, err := findRegistryByID(ctx, conn, registryID)
	if err != nil {
		return ""
	}

	return registry.Status
}

// findRegistryRecordForAction reads a record for an action. For a ConflictException from a registry that is being
// created or updated, it returns no record and the registry status from registryInProgressStatuses instead of the
// error. If the registry is READY by then, it reads the record once more.
func findRegistryRecordForAction(ctx context.Context, conn *agentregistrycontrol.Client, registryID, recordID string) (*agentregistrycontrol.GetRegistryRecordOutput, actionwait.Status, error) {
	input := agentregistrycontrol.GetRegistryRecordInput{
		RecordId:   aws.String(recordID),
		RegistryId: aws.String(registryID),
	}
	record, err := findRegistryRecord(ctx, conn, &input)

	if errs.IsA[*awstypes.ConflictException](err) {
		switch status := findRegistryStatus(ctx, conn, registryID); status {
		case awstypes.RegistryStatusCreating, awstypes.RegistryStatusUpdating:
			return nil, registryInProgressStatus(status), nil
		case awstypes.RegistryStatusReady:
			// The registry finished a create or update between the two reads.
			record, err = findRegistryRecord(ctx, conn, &input)
		}
	}

	if err != nil {
		return nil, "", err
	}

	return record, "", nil
}

// fetchRegistryRecordForAction returns an actionwait.FetchFunc for a record. Its status is the record status, or a
// status from registryInProgressStatuses, without a record, while the registry is being created or updated.
func fetchRegistryRecordForAction(conn *agentregistrycontrol.Client, registryID, recordID string) actionwait.FetchFunc[*agentregistrycontrol.GetRegistryRecordOutput] {
	return func(ctx context.Context) (actionwait.FetchResult[*agentregistrycontrol.GetRegistryRecordOutput], error) {
		record, inProgress, err := findRegistryRecordForAction(ctx, conn, registryID, recordID)
		if err != nil {
			return actionwait.FetchResult[*agentregistrycontrol.GetRegistryRecordOutput]{}, err
		}

		if inProgress != "" {
			return actionwait.FetchResult[*agentregistrycontrol.GetRegistryRecordOutput]{Status: inProgress}, nil
		}

		return actionwait.FetchResult[*agentregistrycontrol.GetRegistryRecordOutput]{Status: actionwait.Status(record.Status), Value: record}, nil
	}
}

// registryRecordConflictCheck reports whether a ConflictException from a change of a record comes from an operation
// that is still in progress, so that the change can succeed once it finishes: a create or update of the record, a
// quarantine or unquarantine of the record, or a create or update of the registry. It returns the status of that
// operation, or "" for any other conflict, and the record when it can be read.
type registryRecordConflictCheck func(context.Context) (*agentregistrycontrol.GetRegistryRecordOutput, actionwait.Status, error)

// newRegistryRecordConflictCheck returns a registryRecordConflictCheck for one action. For a conflict on a settled
// record whose registry is READY, it reports registryReadyStatus once, so that the change is tried again in case the
// registry finished a create or update after the change was rejected. A later conflict like that is returned, unless
// an operation in progress was seen in between.
func newRegistryRecordConflictCheck(conn *agentregistrycontrol.Client, registryID, recordID string) registryRecordConflictCheck {
	var readyRetried bool

	return func(ctx context.Context) (*agentregistrycontrol.GetRegistryRecordOutput, actionwait.Status, error) {
		record, inProgress, err := findRegistryRecordForAction(ctx, conn, registryID, recordID)
		if err != nil {
			return record, inProgress, err
		}
		if inProgress != "" {
			readyRetried = false
			return record, inProgress, nil
		}

		switch record.Status {
		case awstypes.RegistryRecordStatusCreating, awstypes.RegistryRecordStatusUpdating:
			readyRetried = false
			return record, actionwait.Status(record.Status), nil
		}

		switch record.QuarantineStatus {
		case awstypes.QuarantineStatusQuarantining, awstypes.QuarantineStatusUnquarantining:
			readyRetried = false
			return record, actionwait.Status(record.QuarantineStatus), nil
		}

		switch status := findRegistryStatus(ctx, conn, registryID); status {
		case awstypes.RegistryStatusCreating, awstypes.RegistryStatusUpdating:
			readyRetried = false
			return record, registryInProgressStatus(status), nil
		case awstypes.RegistryStatusReady:
			if !readyRetried {
				readyRetried = true
				return record, registryReadyStatus, nil
			}
		}

		return record, "", nil
	}
}

func sleepWithContext(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// registryRecordActionPollInterval is how often an action polls a record that is being changed.
const registryRecordActionPollInterval = 5 * time.Second

// waitRegistryRecordSettledForAction waits until no create or update of the record or its registry is in progress.
// It returns the last record read and the last status, also on error, when there are any.
func waitRegistryRecordSettledForAction(ctx context.Context, conn *agentregistrycontrol.Client, registryID, recordID string, cb fwactions.SendProgressFunc) (*agentregistrycontrol.GetRegistryRecordOutput, actionwait.Status, error) {
	deadline, ok := ctx.Deadline()
	if !ok {
		return nil, "", errors.New("context has no deadline")
	}
	if time.Until(deadline) <= 0 {
		return nil, "", context.DeadlineExceeded
	}

	result, err := actionwait.WaitForStatus(ctx, fetchRegistryRecordForAction(conn, registryID, recordID), actionwait.Options[*agentregistrycontrol.GetRegistryRecordOutput]{
		Timeout:          time.Until(deadline),
		Interval:         actionwait.FixedInterval(registryRecordActionPollInterval),
		ProgressInterval: 30 * time.Second,
		SuccessStates:    actionwaitStatuses(registryRecordSettledStatuses...),
		TransitionalStates: append(actionwaitStatuses(
			string(awstypes.RegistryRecordStatusCreating),
			string(awstypes.RegistryRecordStatusUpdating),
		), registryInProgressStatuses...),
		FailureStates: actionwaitStatuses(
			string(awstypes.RegistryRecordStatusCreateFailed),
			string(awstypes.RegistryRecordStatusUpdateFailed),
			string(awstypes.RegistryRecordStatusCreatePendingAuth),
			string(awstypes.RegistryRecordStatusUpdatePendingAuth),
		),
		ProgressSink: func(fr actionwait.FetchResult[any], meta actionwait.ProgressMeta) {
			cb(ctx, "Waiting for registry record %s to settle (%s)...", recordID, fr.Status)
		},
	})

	if errs.IsA[*actionwait.FailureStateError](err) && result.Value != nil {
		if reason := aws.ToString(result.Value.StatusReason); reason != "" {
			return result.Value, result.Status, fmt.Errorf("%w: %s", err, reason)
		}
	}

	if err != nil {
		return result.Value, result.Status, err
	}

	if result.Value == nil {
		return nil, result.Status, tfresource.NewEmptyResultError()
	}

	return result.Value, result.Status, nil
}

func actionwaitStatuses(v ...string) []actionwait.Status {
	s := make([]actionwait.Status, len(v))
	for i, e := range v {
		s[i] = actionwait.Status(e)
	}
	return s
}

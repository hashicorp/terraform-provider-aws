// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package agentregistry

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/aws/arn"
	"github.com/aws/aws-sdk-go-v2/service/agentregistrycontrol"
	awstypes "github.com/aws/aws-sdk-go-v2/service/agentregistrycontrol/types"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/action"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/actionwait"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	fwactions "github.com/hashicorp/terraform-provider-aws/internal/framework/actions"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
)

// Helpers shared by the actions that change a registry record.

// registryRecordActionPollInterval is how often an action polls a record that is being changed.
const registryRecordActionPollInterval = 5 * time.Second

// registryRecordActionIDValidators validates the record_id and registry_id arguments of the record actions.
func registryRecordActionIDValidators() []validator.String {
	return []validator.String{
		stringvalidator.LengthBetween(1, 2048),
	}
}

// validateRegistryRecordActionConfig reports a record ARN in record_id that belongs to another registry than registry_id.
func validateRegistryRecordActionConfig(ctx context.Context, req action.ValidateConfigRequest, resp *action.ValidateConfigResponse) {
	var recordID, registryID types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("record_id"), &recordID)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("registry_id"), &registryID)...)
	if resp.Diagnostics.HasError() || !isKnownAndNotNull(recordID) || !isKnownAndNotNull(registryID) {
		return
	}

	if err := checkRecordARNInRegistry(recordID.ValueString(), registryID.ValueString()); err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("record_id"), "Invalid Attribute Combination", err.Error())
	}
}

// checkRecordARNInRegistry returns an error for a record ARN that isn't a record ARN, or that belongs to another
// registry than registryID, a registry ID or ARN. A record ID is not checked.
func checkRecordARNInRegistry(recordID, registryID string) error {
	if !arn.IsARN(recordID) {
		return nil
	}

	registryARN, err := registryARNFromRecordARN(recordID)
	if err != nil {
		return err
	}

	if registryID == registryARN || (!arn.IsARN(registryID) && registryID == registryIDFromIdentifier(registryARN)) {
		return nil
	}

	return fmt.Errorf("record_id %s is a record in registry %s, not in registry_id %s", recordID, registryARN, registryID)
}

// isRegistryRecordActionTimeout reports whether err comes from the end of an action's deadline.
func isRegistryRecordActionTimeout(err error) bool {
	return actionwait.IsTimeout(err) || errors.Is(err, context.DeadlineExceeded)
}

// registryRecordActionTimeoutError returns the error for an action whose deadline passed, with the status that kept the
// record from settling. For an action that was cancelled before its deadline, it returns the cause instead.
func registryRecordActionTimeoutError(ctx context.Context, recordID string, timeout time.Duration, lastStatus actionwait.Status) error {
	if err := ctx.Err(); err != nil && !errors.Is(err, context.DeadlineExceeded) {
		return context.Cause(ctx)
	}

	if lastStatus != "" {
		return fmt.Errorf("registry record %s did not settle within %s (last status %s)", recordID, timeout, lastStatus)
	}

	return fmt.Errorf("registry record %s did not settle within %s", recordID, timeout)
}

func registryRecordActionNotFoundError(registryID, recordID string) error {
	return fmt.Errorf("registry record %s not found in registry %s", recordID, registryID)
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

// waitRegistryRecordSettledForAction waits until no create or update of the record or its registry is in progress,
// until the deadline of ctx, which the record actions set for the whole action. A record whose create or update failed
// or that is waiting for authorization returns a FailureStateError with its status reason. It returns the last record
// read and the last status, also on error, when there are any.
func waitRegistryRecordSettledForAction(ctx context.Context, conn *agentregistrycontrol.Client, registryID, recordID string, cb fwactions.SendProgressFunc) (*agentregistrycontrol.GetRegistryRecordOutput, actionwait.Status, error) {
	deadline, _ := ctx.Deadline()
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

	if actionwait.IsFailureState(err) && result.Value != nil {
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

// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package agentregistry

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/agentregistrycontrol"
	awstypes "github.com/aws/aws-sdk-go-v2/service/agentregistrycontrol/types"
	"github.com/hashicorp/terraform-provider-aws/internal/actionwait"
	"github.com/hashicorp/terraform-provider-aws/internal/backoff"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
)

// testOpUpdateStatus is the UpdateRegistryRecordStatus operation of testActionServer.
const testOpUpdateStatus = http.MethodPatch + " status"

func TestCheckRegistryRecordStatusChangeAllowed(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		quarantine awstypes.QuarantineStatus
		target     awstypes.RegistryRecordStatus
		wantErr    bool
	}{
		{"", awstypes.RegistryRecordStatusApproved, false},
		{"", awstypes.RegistryRecordStatusRejected, false},
		{"", awstypes.RegistryRecordStatusDeprecated, false},
		{awstypes.QuarantineStatusQuarantined, awstypes.RegistryRecordStatusApproved, true},
		{awstypes.QuarantineStatusQuarantined, awstypes.RegistryRecordStatusRejected, false},
		{awstypes.QuarantineStatusQuarantined, awstypes.RegistryRecordStatusDeprecated, false},
		{awstypes.QuarantineStatusQuarantining, awstypes.RegistryRecordStatusApproved, false},
		{awstypes.QuarantineStatusUnquarantining, awstypes.RegistryRecordStatusApproved, false},
	}

	for _, testCase := range testCases {
		t.Run(string(testCase.quarantine)+" to "+string(testCase.target), func(t *testing.T) {
			t.Parallel()

			record := agentregistrycontrol.GetRegistryRecordOutput{
				Status:           awstypes.RegistryRecordStatusPendingApproval,
				QuarantineStatus: testCase.quarantine,
			}
			if err := checkRegistryRecordStatusChangeAllowed(&record, testCase.target); (err != nil) != testCase.wantErr {
				t.Errorf("got %v, want error %t", err, testCase.wantErr)
			}
		})
	}
}

func TestWaitRegistryRecordForStatusChange(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		server     testActionServer
		target     awstypes.RegistryRecordStatus
		timeout    time.Duration
		wantStatus awstypes.RegistryRecordStatus
		wantErr    func(error) bool
		wantErrMsg string
	}{
		"settled": {
			server:     testActionServer{testOpGetRecord: {testRecordResponse(awstypes.RegistryRecordStatusPendingApproval)}},
			target:     awstypes.RegistryRecordStatusApproved,
			wantStatus: awstypes.RegistryRecordStatusPendingApproval,
		},
		"create failed, deprecate": {
			server:     testActionServer{testOpGetRecord: {testRecordResponseWithReason(awstypes.RegistryRecordStatusCreateFailed, "source unreachable")}},
			target:     awstypes.RegistryRecordStatusDeprecated,
			wantStatus: awstypes.RegistryRecordStatusCreateFailed,
		},
		"update pending auth, deprecate": {
			server:     testActionServer{testOpGetRecord: {testRecordResponse(awstypes.RegistryRecordStatusUpdatePendingAuth)}},
			target:     awstypes.RegistryRecordStatusDeprecated,
			wantStatus: awstypes.RegistryRecordStatusUpdatePendingAuth,
		},
		"create failed, approve": {
			server:     testActionServer{testOpGetRecord: {testRecordResponseWithReason(awstypes.RegistryRecordStatusCreateFailed, "source unreachable")}},
			target:     awstypes.RegistryRecordStatusApproved,
			wantErr:    actionwait.IsFailureState,
			wantErrMsg: "CREATE_FAILED: source unreachable; a record in this status can only be deprecated",
		},
		"update failed, reject": {
			server:     testActionServer{testOpGetRecord: {testRecordResponse(awstypes.RegistryRecordStatusUpdateFailed)}},
			target:     awstypes.RegistryRecordStatusRejected,
			wantErr:    actionwait.IsFailureState,
			wantErrMsg: "UPDATE_FAILED; a record in this status can only be deprecated",
		},
		"not found": {
			server:  testActionServer{testOpGetRecord: {testNotFoundResponse()}},
			target:  awstypes.RegistryRecordStatusDeprecated,
			wantErr: retry.NotFound,
		},
		"deadline": {
			server:  testActionServer{testOpGetRecord: {testRecordResponse(awstypes.RegistryRecordStatusUpdating)}},
			target:  awstypes.RegistryRecordStatusApproved,
			timeout: time.Second,
			wantErr: isRegistryRecordActionTimeout,
		},
		"other error": {
			server:     testActionServer{testOpGetRecord: {testAccessDeniedResponse()}},
			target:     awstypes.RegistryRecordStatusApproved,
			wantErr:    errs.IsA[*awstypes.AccessDeniedException],
			wantErrMsg: "AccessDeniedException",
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			timeout := testCase.timeout
			if timeout == 0 {
				timeout = time.Minute
			}
			ctx, cancel := context.WithTimeout(t.Context(), timeout)
			defer cancel()
			conn, _ := testCase.server.client(t)
			var progress testProgress

			record, _, err := waitRegistryRecordForStatusChange(ctx, conn, "registry", "record", testCase.target, progress.send)

			if testCase.wantErr != nil {
				if err == nil || !testCase.wantErr(err) {
					t.Fatalf("unexpected error: %v", err)
				}
				if !strings.Contains(err.Error(), testCase.wantErrMsg) {
					t.Errorf("error: got %q, want %q", err, testCase.wantErrMsg)
				}
				if actionwait.IsFailureState(err) && record != nil {
					t.Errorf("record: got %v, want none", record)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %s", err)
			}
			if record.Status != testCase.wantStatus {
				t.Errorf("status: got %s, want %s", record.Status, testCase.wantStatus)
			}
		})
	}
}

func TestUpdateRegistryRecordStatus(t *testing.T) {
	t.Parallel()

	pending := testRecordResponse(awstypes.RegistryRecordStatusPendingApproval)
	approved := testChangeResponse(http.StatusAccepted, awstypes.RegistryRecordStatusApproved)
	ready := testRegistryResponse(awstypes.RegistryStatusReady)

	testCases := map[string]struct {
		server       testActionServer
		recordID     string
		target       awstypes.RegistryRecordStatus
		cancelled    bool
		timeout      time.Duration
		wantUpdates  int
		wantOutput   bool
		wantConflict bool
		wantCanceled bool
		wantErr      string
		wantProgress string
	}{
		"pending approval to approved": {
			server:       testActionServer{testOpGetRecord: {pending}, testOpUpdateStatus: {approved}},
			wantUpdates:  1,
			wantOutput:   true,
			wantProgress: "Changing registry record record from PENDING_APPROVAL to APPROVED",
		},
		"already approved": {
			server:       testActionServer{testOpGetRecord: {testRecordResponse(awstypes.RegistryRecordStatusApproved)}},
			wantProgress: "is already APPROVED; nothing to do",
		},
		"record not found": {
			server:  testActionServer{testOpGetRecord: {testNotFoundResponse()}},
			wantErr: "registry record record not found in registry registry",
		},
		"create failed, approve": {
			server:  testActionServer{testOpGetRecord: {testRecordResponseWithReason(awstypes.RegistryRecordStatusCreateFailed, "source unreachable")}},
			wantErr: "CREATE_FAILED: source unreachable; a record in this status can only be deprecated",
		},
		"create failed, deprecate": {
			server: testActionServer{
				testOpGetRecord:    {testRecordResponseWithReason(awstypes.RegistryRecordStatusCreateFailed, "source unreachable")},
				testOpUpdateStatus: {testChangeResponse(http.StatusAccepted, awstypes.RegistryRecordStatusDeprecated)},
			},
			target:      awstypes.RegistryRecordStatusDeprecated,
			wantUpdates: 1,
			wantOutput:  true,
		},
		"quarantined, approve": {
			server:  testActionServer{testOpGetRecord: {testQuarantinedRecordResponse(awstypes.RegistryRecordStatusPendingApproval, awstypes.QuarantineStatusQuarantined)}},
			wantErr: "the record is quarantined and can't be approved",
		},
		"retry while the record is updating": {
			server: testActionServer{
				testOpGetRecord:    {pending, testRecordResponse(awstypes.RegistryRecordStatusUpdating), pending},
				testOpUpdateStatus: {testConflictResponse(), approved},
			},
			wantUpdates:  2,
			wantOutput:   true,
			wantProgress: "is being changed (UPDATING); waiting before changing the status again",
		},
		"retry while the registry is updating": {
			server: testActionServer{
				testOpGetRecord:    {pending},
				testOpGetRegistry:  {testRegistryResponse(awstypes.RegistryStatusUpdating), ready},
				testOpUpdateStatus: {testConflictResponse(), approved},
			},
			wantUpdates:  2,
			wantOutput:   true,
			wantProgress: "is being changed (registry UPDATING)",
		},
		"retry once for a registry that is ready again": {
			server:       testActionServer{testOpGetRecord: {pending}, testOpGetRegistry: {ready}, testOpUpdateStatus: {testConflictResponse(), approved}},
			wantUpdates:  2,
			wantOutput:   true,
			wantProgress: "is READY again; changing the status once more",
		},
		"second conflict for a registry that is ready": {
			server:       testActionServer{testOpGetRecord: {pending}, testOpGetRegistry: {ready}, testOpUpdateStatus: {testConflictResponse()}},
			wantUpdates:  2,
			wantConflict: true,
		},
		"conflict, already changed by another caller": {
			server:       testActionServer{testOpGetRecord: {pending, testRecordResponse(awstypes.RegistryRecordStatusApproved)}, testOpGetRegistry: {ready}, testOpUpdateStatus: {testConflictResponse()}},
			wantUpdates:  1,
			wantProgress: "is already APPROVED; nothing to do",
		},
		"conflict, record quarantined meanwhile": {
			server: testActionServer{
				testOpGetRecord:    {pending, testQuarantinedRecordResponse(awstypes.RegistryRecordStatusPendingApproval, awstypes.QuarantineStatusQuarantined)},
				testOpGetRegistry:  {ready},
				testOpUpdateStatus: {testConflictResponse()},
			},
			wantUpdates: 1,
			wantErr:     "the record is quarantined and can't be approved",
		},
		"conflict, registry update failed": {
			server:       testActionServer{testOpGetRecord: {pending}, testOpGetRegistry: {testRegistryResponse(awstypes.RegistryStatusUpdateFailed)}, testOpUpdateStatus: {testConflictResponse()}},
			wantUpdates:  1,
			wantConflict: true,
		},
		"conflict, record no longer readable": {
			server:       testActionServer{testOpGetRecord: {pending, testAccessDeniedResponse()}, testOpUpdateStatus: {testConflictResponse()}},
			wantUpdates:  1,
			wantConflict: true,
		},
		"conflict, record deleted": {
			server:      testActionServer{testOpGetRecord: {pending, testNotFoundResponse()}, testOpUpdateStatus: {testConflictResponse()}},
			wantUpdates: 1,
			wantErr:     "registry record record not found in registry registry",
		},
		"record still updating at the deadline": {
			server:  testActionServer{testOpGetRecord: {testRecordResponse(awstypes.RegistryRecordStatusUpdating)}},
			timeout: time.Second,
			wantErr: "registry record record did not settle within 1s (last status UPDATING)",
		},
		"registry still updating at the deadline": {
			server: testActionServer{
				testOpGetRecord:    {pending},
				testOpGetRegistry:  {testRegistryResponse(awstypes.RegistryStatusUpdating)},
				testOpUpdateStatus: {testConflictResponse()},
			},
			timeout: time.Second,
			wantErr: "registry record record did not settle within 1s (last status registry UPDATING)",
		},
		"record ARN in another registry": {
			server:   testActionServer{},
			recordID: "arn:aws:agent-registry:us-west-2:123456789012:registry/abcdefghijklmnop/record/abcdefghijkl",                                  //lintignore:AWSAT003,AWSAT005
			wantErr:  "is a record in registry arn:aws:agent-registry:us-west-2:123456789012:registry/abcdefghijklmnop, not in registry_id registry", //lintignore:AWSAT003,AWSAT005
		},
		"loop never ran": {
			server:       testActionServer{},
			cancelled:    true,
			wantCanceled: true,
		},
		"returned status mismatch": {
			server:      testActionServer{testOpGetRecord: {pending}, testOpUpdateStatus: {testChangeResponse(http.StatusAccepted, awstypes.RegistryRecordStatusRejected)}},
			wantUpdates: 1,
			wantErr:     "expected status APPROVED, got REJECTED",
		},
		"other error": {
			server:      testActionServer{testOpGetRecord: {pending}, testOpUpdateStatus: {testAccessDeniedResponse()}},
			wantUpdates: 1,
			wantErr:     "AccessDeniedException",
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			if testCase.cancelled {
				cancel()
			}
			timeout := testCase.timeout
			if timeout == 0 {
				timeout = time.Minute
			}
			target := testCase.target
			if target == "" {
				target = awstypes.RegistryRecordStatusApproved
			}
			recordID := testCase.recordID
			if recordID == "" {
				recordID = "record"
			}
			conn, calls := testCase.server.client(t)
			var progress testProgress

			input := agentregistrycontrol.UpdateRegistryRecordStatusInput{
				RecordId:     aws.String(recordID),
				RegistryId:   aws.String("registry"),
				Status:       target,
				StatusReason: aws.String("reason"),
			}
			output, err := updateRegistryRecordStatus(ctx, conn, &input, timeout, progress.send, backoff.WithDelay(backoff.ZeroDelay))

			switch {
			case testCase.wantCanceled:
				if !errors.Is(err, context.Canceled) {
					t.Fatalf("expected context.Canceled, got %v", err)
				}
			case testCase.wantConflict:
				if !errs.IsA[*awstypes.ConflictException](err) {
					t.Fatalf("expected ConflictException, got %v", err)
				}
			case testCase.wantErr != "":
				if err == nil || !strings.Contains(err.Error(), testCase.wantErr) {
					t.Fatalf("error: got %v, want %q", err, testCase.wantErr)
				}
			case err != nil:
				t.Fatalf("unexpected error: %s", err)
			}
			if (output != nil) != testCase.wantOutput {
				t.Errorf("output: got %v, want output %t", output, testCase.wantOutput)
			}
			if got := calls(testOpUpdateStatus); testCase.timeout == 0 && got != testCase.wantUpdates {
				t.Errorf("update calls: got %d, want %d", got, testCase.wantUpdates)
			}
			if testCase.wantProgress != "" && !progress.contains(testCase.wantProgress) {
				t.Errorf("progress: got %q, want a message containing %q", progress.messages, testCase.wantProgress)
			}
		})
	}
}

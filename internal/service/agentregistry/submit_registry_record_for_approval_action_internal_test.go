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

	awstypes "github.com/aws/aws-sdk-go-v2/service/agentregistrycontrol/types"
	"github.com/hashicorp/terraform-provider-aws/internal/backoff"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
)

func TestSubmitRegistryRecordForApproval(t *testing.T) {
	t.Parallel()

	draft := testRecordResponse(awstypes.RegistryRecordStatusDraft)
	submitted := testChangeResponse(http.StatusOK, awstypes.RegistryRecordStatusPendingApproval)
	ready := testRegistryResponse(awstypes.RegistryStatusReady)

	testCases := map[string]struct {
		server       testActionServer
		recordID     string
		cancelled    bool
		timeout      time.Duration
		wantSubmits  int
		wantOutput   bool
		wantConflict bool
		wantCanceled bool
		wantErr      string
		wantProgress string
	}{
		"draft": {
			server:      testActionServer{testOpGetRecord: {draft}, testOpSubmit: {submitted}},
			wantSubmits: 1,
			wantOutput:  true,
		},
		"not draft": {
			server:       testActionServer{testOpGetRecord: {testRecordResponse(awstypes.RegistryRecordStatusApproved)}},
			wantProgress: "is in status APPROVED, not DRAFT; nothing to submit",
		},
		"record not found": {
			server:  testActionServer{testOpGetRecord: {testNotFoundResponse()}},
			wantErr: "registry record record not found in registry registry",
		},
		"create failed": {
			server:  testActionServer{testOpGetRecord: {testRecordResponseWithReason(awstypes.RegistryRecordStatusCreateFailed, "source unreachable")}},
			wantErr: "operation entered failure state: CREATE_FAILED: source unreachable",
		},
		"update pending auth": {
			server:  testActionServer{testOpGetRecord: {testRecordResponseWithReason(awstypes.RegistryRecordStatusUpdatePendingAuth, "authorize access")}},
			wantErr: "operation entered failure state: UPDATE_PENDING_AUTH: authorize access",
		},
		"retry while the record is updating": {
			server: testActionServer{
				testOpGetRecord: {draft, testRecordResponse(awstypes.RegistryRecordStatusUpdating), draft},
				testOpSubmit:    {testConflictResponse(), submitted},
			},
			wantSubmits:  2,
			wantOutput:   true,
			wantProgress: "is being changed (UPDATING); waiting before submitting again",
		},
		"retry while the registry is updating": {
			server: testActionServer{
				testOpGetRecord:   {draft},
				testOpGetRegistry: {testRegistryResponse(awstypes.RegistryStatusUpdating), ready},
				testOpSubmit:      {testConflictResponse(), submitted},
			},
			wantSubmits:  2,
			wantOutput:   true,
			wantProgress: "is being changed (registry UPDATING)",
		},
		"retry once for a registry that is ready again": {
			server:       testActionServer{testOpGetRecord: {draft}, testOpGetRegistry: {ready}, testOpSubmit: {testConflictResponse(), submitted}},
			wantSubmits:  2,
			wantOutput:   true,
			wantProgress: "is READY again; submitting once more",
		},
		"second conflict for a registry that is ready": {
			server:       testActionServer{testOpGetRecord: {draft}, testOpGetRegistry: {ready}, testOpSubmit: {testConflictResponse()}},
			wantSubmits:  2,
			wantConflict: true,
		},
		"conflict, registry update failed": {
			server:       testActionServer{testOpGetRecord: {draft}, testOpGetRegistry: {testRegistryResponse(awstypes.RegistryStatusUpdateFailed)}, testOpSubmit: {testConflictResponse()}},
			wantSubmits:  1,
			wantConflict: true,
		},
		"conflict, record no longer readable": {
			server:       testActionServer{testOpGetRecord: {draft, testAccessDeniedResponse()}, testOpSubmit: {testConflictResponse()}},
			wantSubmits:  1,
			wantConflict: true,
		},
		"conflict, record deleted": {
			server:      testActionServer{testOpGetRecord: {draft, testNotFoundResponse()}, testOpSubmit: {testConflictResponse()}},
			wantSubmits: 1,
			wantErr:     "registry record record not found in registry registry",
		},
		"record still updating at the deadline": {
			server:  testActionServer{testOpGetRecord: {testRecordResponse(awstypes.RegistryRecordStatusUpdating)}},
			timeout: time.Second,
			wantErr: "registry record record did not settle within 1s (last status UPDATING)",
		},
		"registry still updating at the deadline": {
			server: testActionServer{
				testOpGetRecord:   {draft},
				testOpGetRegistry: {testRegistryResponse(awstypes.RegistryStatusUpdating)},
				testOpSubmit:      {testConflictResponse()},
			},
			timeout: time.Second,
			wantErr: "registry record record did not settle within 1s (last status registry UPDATING)",
		},
		"conflict, quarantined record in a ready registry": {
			server: testActionServer{
				testOpGetRecord:   {draft, testQuarantinedRecordResponse(awstypes.RegistryRecordStatusDraft, awstypes.QuarantineStatusQuarantined)},
				testOpGetRegistry: {ready},
				testOpSubmit:      {testConflictResponse()},
			},
			wantSubmits: 2,
			wantErr:     "registry record record is quarantined, and a registry that approves records automatically rejects a quarantined record: operation error",
		},
		"conflict, quarantined record submitted once more": {
			server: testActionServer{
				testOpGetRecord:   {draft, testQuarantinedRecordResponse(awstypes.RegistryRecordStatusDraft, awstypes.QuarantineStatusQuarantined)},
				testOpGetRegistry: {ready},
				testOpSubmit:      {testConflictResponse(), submitted},
			},
			wantSubmits:  2,
			wantOutput:   true,
			wantProgress: "is READY again; submitting once more",
		},
		"record ARN in another registry": {
			server:   testActionServer{},
			recordID: "arn:aws:agent-registry:us-west-2:123456789012:registry/abcdefghijklmnop/record/abcdefghijkl",                                  //lintignore:AWSAT003,AWSAT005
			wantErr:  "is a record in registry arn:aws:agent-registry:us-west-2:123456789012:registry/abcdefghijklmnop, not in registry_id registry", //lintignore:AWSAT003,AWSAT005
		},
		"cancelled": {
			server:       testActionServer{},
			cancelled:    true,
			wantCanceled: true,
		},
		"other error": {
			server:      testActionServer{testOpGetRecord: {draft}, testOpSubmit: {testAccessDeniedResponse()}},
			wantSubmits: 1,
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
			conn, calls := testCase.server.client(t)
			var progress testProgress

			recordID := testCase.recordID
			if recordID == "" {
				recordID = "record"
			}
			output, err := submitRegistryRecordForApproval(ctx, conn, "registry", recordID, timeout, progress.send, backoff.WithDelay(backoff.ZeroDelay))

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
			if got := calls(testOpSubmit); testCase.timeout == 0 && got != testCase.wantSubmits {
				t.Errorf("submit calls: got %d, want %d", got, testCase.wantSubmits)
			}
			if testCase.wantProgress != "" && !progress.contains(testCase.wantProgress) {
				t.Errorf("progress: got %q, want a message containing %q", progress.messages, testCase.wantProgress)
			}
		})
	}
}

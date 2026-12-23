// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package agentregistry

import (
	"context"
	"strings"
	"testing"
	"time"

	awstypes "github.com/aws/aws-sdk-go-v2/service/agentregistrycontrol/types"
)

func TestWaitRegistryRecordForStatusChange(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		recordStatus awstypes.RegistryRecordStatus
		target       awstypes.RegistryRecordStatus
		wantErr      string
	}{
		"draft to deprecated": {
			recordStatus: awstypes.RegistryRecordStatusDraft,
			target:       awstypes.RegistryRecordStatusDeprecated,
		},
		"pending approval to approved": {
			recordStatus: awstypes.RegistryRecordStatusPendingApproval,
			target:       awstypes.RegistryRecordStatusApproved,
		},
		"create failed to deprecated": {
			recordStatus: awstypes.RegistryRecordStatusCreateFailed,
			target:       awstypes.RegistryRecordStatusDeprecated,
		},
		"update pending auth to deprecated": {
			recordStatus: awstypes.RegistryRecordStatusUpdatePendingAuth,
			target:       awstypes.RegistryRecordStatusDeprecated,
		},
		"create failed to approved": {
			recordStatus: awstypes.RegistryRecordStatusCreateFailed,
			target:       awstypes.RegistryRecordStatusApproved,
			wantErr:      "operation entered failure state: CREATE_FAILED: source unreachable; a record in this status can only be deprecated",
		},
		"update failed to rejected": {
			recordStatus: awstypes.RegistryRecordStatusUpdateFailed,
			target:       awstypes.RegistryRecordStatusRejected,
			wantErr:      "UPDATE_FAILED: source unreachable; a record in this status can only be deprecated",
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			conn := testActionServer{
				recordStatus:   string(testCase.recordStatus),
				statusReason:   "source unreachable",
				registryStatus: string(awstypes.RegistryStatusReady),
			}.client(t)

			ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
			defer cancel()

			record, err := waitRegistryRecordForStatusChange(ctx, conn, "registry", "record", testCase.target, func(context.Context, string, ...any) {})

			if testCase.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), testCase.wantErr) {
					t.Fatalf("error: got %v, want %q", err, testCase.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %s", err)
			}
			if record == nil || record.Status != testCase.recordStatus {
				t.Fatalf("record: got %v, want %s", record, testCase.recordStatus)
			}
		})
	}
}

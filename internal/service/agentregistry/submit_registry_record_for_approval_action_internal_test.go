// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package agentregistry

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/agentregistrycontrol"
	awstypes "github.com/aws/aws-sdk-go-v2/service/agentregistrycontrol/types"
	"github.com/hashicorp/terraform-provider-aws/internal/actionwait"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// testActionServer answers GetRegistryRecord and GetRegistry. A record status of "" returns
// ConflictException for GetRegistryRecord, and a registry status of "" returns AccessDeniedException for GetRegistry.
// The first conflicts reads of the record return ConflictException.
type testActionServer struct {
	recordStatus     string
	statusReason     string
	quarantineStatus string
	registryStatus   string
	conflicts        *atomic.Int32
}

func conflictsOnce() *atomic.Int32 {
	var v atomic.Int32
	v.Store(1)
	return &v
}

func (s testActionServer) client(t *testing.T) *agentregistrycontrol.Client {
	t.Helper()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeError := func(code int, errorType, message string) {
			w.Header().Set("X-Amzn-Errortype", errorType)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(code)
			json.NewEncoder(w).Encode(map[string]string{names.AttrMessage: message}) //nolint:errcheck // just testing
		}
		writeJSON := func(body map[string]any) {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(body) //nolint:errcheck // just testing
		}

		switch {
		case strings.Contains(r.URL.Path, "/records/"):
			if s.recordStatus == "" || (s.conflicts != nil && s.conflicts.Add(-1) >= 0) {
				writeError(http.StatusConflict, "ConflictException", "Registry is not in READY state: "+s.registryStatus)
				return
			}
			body := map[string]any{names.AttrStatus: s.recordStatus}
			if s.quarantineStatus != "" {
				body["quarantineStatus"] = s.quarantineStatus
			}
			if s.statusReason != "" {
				body["statusReason"] = s.statusReason
			}
			writeJSON(body)
		default:
			if s.registryStatus == "" {
				writeError(http.StatusForbidden, "AccessDeniedException", "denied")
				return
			}
			writeJSON(map[string]any{names.AttrStatus: s.registryStatus})
		}
	}))
	t.Cleanup(ts.Close)

	return agentregistrycontrol.New(agentregistrycontrol.Options{
		Region:           "us-east-1", //lintignore:AWSAT003
		BaseEndpoint:     aws.String(ts.URL),
		Credentials:      credentials.NewStaticCredentialsProvider("AKID", "SECRET", "SESSION"),
		RetryMaxAttempts: 1,
	})
}

func TestFetchRegistryRecordForAction(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		server       testActionServer
		wantStatus   actionwait.Status
		wantRecord   bool
		wantConflict bool
	}{
		"record readable": {
			server:     testActionServer{recordStatus: string(awstypes.RegistryRecordStatusDraft), registryStatus: string(awstypes.RegistryStatusUpdating)},
			wantStatus: actionwait.Status(awstypes.RegistryRecordStatusDraft),
			wantRecord: true,
		},
		"registry updating": {
			server:     testActionServer{registryStatus: string(awstypes.RegistryStatusUpdating)},
			wantStatus: "registry UPDATING",
		},
		"registry creating": {
			server:     testActionServer{registryStatus: string(awstypes.RegistryStatusCreating)},
			wantStatus: "registry CREATING",
		},
		"registry ready after conflict": {
			server:     testActionServer{recordStatus: string(awstypes.RegistryRecordStatusDraft), registryStatus: string(awstypes.RegistryStatusReady), conflicts: conflictsOnce()},
			wantStatus: actionwait.Status(awstypes.RegistryRecordStatusDraft),
			wantRecord: true,
		},
		"registry ready, second conflict": {
			server:       testActionServer{registryStatus: string(awstypes.RegistryStatusReady)},
			wantConflict: true,
		},
		"registry update failed": {
			server:       testActionServer{registryStatus: string(awstypes.RegistryStatusUpdateFailed)},
			wantConflict: true,
		},
		"registry not readable": {
			server:       testActionServer{},
			wantConflict: true,
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()

			got, err := fetchRegistryRecordForAction(testCase.server.client(t), "registry", "record")(ctx)

			if testCase.wantConflict {
				if !errs.IsA[*awstypes.ConflictException](err) {
					t.Fatalf("expected ConflictException, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %s", err)
			}
			if got.Status != testCase.wantStatus {
				t.Errorf("status: got %q, want %q", got.Status, testCase.wantStatus)
			}
			if (got.Value != nil) != testCase.wantRecord {
				t.Errorf("record: got %v, want record %t", got.Value, testCase.wantRecord)
			}
			if !testCase.wantRecord && !strings.HasPrefix(string(got.Status), "registry ") {
				t.Errorf("status %q without a record is not a registry status", got.Status)
			}
		})
	}
}

func TestRegistryRecordConflictCheck(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		server     testActionServer
		wantStatus actionwait.Status
		wantRecord bool
	}{
		"record updating": {
			server:     testActionServer{recordStatus: string(awstypes.RegistryRecordStatusUpdating), registryStatus: string(awstypes.RegistryStatusReady)},
			wantStatus: actionwait.Status(awstypes.RegistryRecordStatusUpdating),
			wantRecord: true,
		},
		"record quarantining": {
			server:     testActionServer{recordStatus: string(awstypes.RegistryRecordStatusApproved), quarantineStatus: string(awstypes.QuarantineStatusQuarantining), registryStatus: string(awstypes.RegistryStatusReady)},
			wantStatus: actionwait.Status(awstypes.QuarantineStatusQuarantining),
			wantRecord: true,
		},
		"record settled, registry updating": {
			server:     testActionServer{recordStatus: string(awstypes.RegistryRecordStatusDraft), registryStatus: string(awstypes.RegistryStatusUpdating)},
			wantStatus: "registry UPDATING",
			wantRecord: true,
		},
		"record not readable, registry updating": {
			server:     testActionServer{registryStatus: string(awstypes.RegistryStatusUpdating)},
			wantStatus: "registry UPDATING",
		},
		"record settled, registry ready": {
			server:     testActionServer{recordStatus: string(awstypes.RegistryRecordStatusDraft), registryStatus: string(awstypes.RegistryStatusReady)},
			wantStatus: "registry READY",
			wantRecord: true,
		},
		"record readable after conflict, registry ready": {
			server:     testActionServer{recordStatus: string(awstypes.RegistryRecordStatusDraft), registryStatus: string(awstypes.RegistryStatusReady), conflicts: conflictsOnce()},
			wantStatus: "registry READY",
			wantRecord: true,
		},
		"record settled, registry update failed": {
			server:     testActionServer{recordStatus: string(awstypes.RegistryRecordStatusDraft), registryStatus: string(awstypes.RegistryStatusUpdateFailed)},
			wantRecord: true,
		},
		"record settled, registry not readable": {
			server:     testActionServer{recordStatus: string(awstypes.RegistryRecordStatusDraft)},
			wantRecord: true,
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()

			record, status, err := newRegistryRecordConflictCheck(testCase.server.client(t), "registry", "record")(ctx)

			if err != nil {
				t.Fatalf("unexpected error: %s", err)
			}
			if status != testCase.wantStatus {
				t.Errorf("status: got %q, want %q", status, testCase.wantStatus)
			}
			if (record != nil) != testCase.wantRecord {
				t.Errorf("record: got %v, want record %t", record, testCase.wantRecord)
			}
		})
	}
}

func TestWaitRegistryRecordSettledForActionRegistryUpdating(t *testing.T) {
	t.Parallel()

	var conflicts atomic.Int32
	conflicts.Store(1)
	conn := testActionServer{
		recordStatus:   string(awstypes.RegistryRecordStatusDraft),
		registryStatus: string(awstypes.RegistryStatusUpdating),
		conflicts:      &conflicts,
	}.client(t)

	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()

	var progress []string
	cb := func(_ context.Context, format string, args ...any) {
		progress = append(progress, fmt.Sprintf(format, args...))
	}

	record, status, err := waitRegistryRecordSettledForAction(ctx, conn, "registry", "record", cb)

	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if record == nil || record.Status != awstypes.RegistryRecordStatusDraft {
		t.Fatalf("record: got %v, want DRAFT", record)
	}
	if want := actionwait.Status(awstypes.RegistryRecordStatusDraft); status != want {
		t.Errorf("status: got %q, want %q", status, want)
	}
	if len(progress) != 1 || !strings.Contains(progress[0], "registry UPDATING") {
		t.Errorf("progress: got %q, want one message for registry UPDATING", progress)
	}
}

// A registry that is READY explains one conflict, and the next one only after an operation in progress was seen.
func TestRegistryRecordConflictCheckReadyOnce(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	server := testActionServer{recordStatus: string(awstypes.RegistryRecordStatusDraft), registryStatus: string(awstypes.RegistryStatusReady)}
	check := newRegistryRecordConflictCheck(server.client(t), "registry", "record")

	for i, want := range []actionwait.Status{"registry READY", ""} {
		_, status, err := check(ctx)
		if err != nil {
			t.Fatalf("call %d: unexpected error: %s", i+1, err)
		}
		if status != want {
			t.Errorf("call %d: status: got %q, want %q", i+1, status, want)
		}
	}
}

// The registry is READY again when it is read after the conflict, so the waiter reads the record again.
func TestWaitRegistryRecordSettledForActionRegistryReadyAfterConflict(t *testing.T) {
	t.Parallel()

	conn := testActionServer{
		recordStatus:   string(awstypes.RegistryRecordStatusDraft),
		registryStatus: string(awstypes.RegistryStatusReady),
		conflicts:      conflictsOnce(),
	}.client(t)

	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()

	record, _, err := waitRegistryRecordSettledForAction(ctx, conn, "registry", "record", func(context.Context, string, ...any) {})

	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if record == nil || record.Status != awstypes.RegistryRecordStatusDraft {
		t.Fatalf("record: got %v, want DRAFT", record)
	}
}

// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package agentregistry

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path"
	"strings"
	"sync"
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

// Operations answered by testActionServer. A change of a record is named by its method and the last segment of its path.
const (
	testOpGetRecord   = "GetRegistryRecord"
	testOpGetRegistry = "GetRegistry"
	testOpSubmit      = http.MethodPost + " submit-for-approval"
)

// testActionOp returns the operation of a request to testActionServer.
func testActionOp(r *http.Request) string {
	switch {
	case r.Method == http.MethodGet && strings.Contains(r.URL.Path, "/records/"):
		return testOpGetRecord
	case r.Method == http.MethodGet:
		return testOpGetRegistry
	default:
		return r.Method + " " + path.Base(r.URL.Path)
	}
}

type testActionResponse struct {
	code      int
	errorType string
	body      map[string]any
}

func testRecordResponse(status awstypes.RegistryRecordStatus) testActionResponse {
	return testActionResponse{code: http.StatusOK, body: map[string]any{names.AttrStatus: string(status)}}
}

func testRecordResponseWithReason(status awstypes.RegistryRecordStatus, reason string) testActionResponse {
	return testActionResponse{code: http.StatusOK, body: map[string]any{names.AttrStatus: string(status), "statusReason": reason}}
}

func testQuarantinedRecordResponse(status awstypes.RegistryRecordStatus, quarantine awstypes.QuarantineStatus) testActionResponse {
	return testActionResponse{code: http.StatusOK, body: map[string]any{names.AttrStatus: string(status), "quarantineStatus": string(quarantine)}}
}

func testRegistryResponse(status awstypes.RegistryStatus) testActionResponse {
	return testActionResponse{code: http.StatusOK, body: map[string]any{names.AttrStatus: string(status)}}
}

// testChangeResponse answers a change of a record, such as SubmitRegistryRecordForApproval.
func testChangeResponse(code int, status awstypes.RegistryRecordStatus) testActionResponse {
	return testActionResponse{code: code, body: map[string]any{names.AttrStatus: string(status), "recordArn": "arn:aws:agent-registry:us-east-1:123456789012:registry/registry/record/record"}} //lintignore:AWSAT003,AWSAT005
}

func testConflictResponse() testActionResponse {
	return testActionResponse{code: http.StatusConflict, errorType: "ConflictException", body: map[string]any{names.AttrMessage: "Registry is not in READY state: UPDATING"}}
}

func testNotFoundResponse() testActionResponse {
	return testActionResponse{code: http.StatusNotFound, errorType: "ResourceNotFoundException", body: map[string]any{names.AttrMessage: "not found"}}
}

func testAccessDeniedResponse() testActionResponse {
	return testActionResponse{code: http.StatusForbidden, errorType: "AccessDeniedException", body: map[string]any{names.AttrMessage: "denied"}}
}

// testActionServer answers each operation with its responses in order, and repeats the last one.
type testActionServer map[string][]testActionResponse

// client returns a client for the server, and a function that returns how often an operation was called.
func (s testActionServer) client(t *testing.T) (*agentregistrycontrol.Client, func(string) int) {
	t.Helper()

	var mu sync.Mutex
	calls := make(map[string]int)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		op := testActionOp(r)

		mu.Lock()
		n := calls[op]
		calls[op]++
		mu.Unlock()

		responses := s[op]
		if len(responses) == 0 {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		response := responses[min(n, len(responses)-1)]

		if response.errorType != "" {
			w.Header().Set("X-Amzn-Errortype", response.errorType)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(response.code)
		json.NewEncoder(w).Encode(response.body) //nolint:errcheck // just testing
	}))
	t.Cleanup(ts.Close)

	conn := agentregistrycontrol.New(agentregistrycontrol.Options{
		Region:           "us-east-1", //lintignore:AWSAT003
		BaseEndpoint:     aws.String(ts.URL),
		Credentials:      credentials.NewStaticCredentialsProvider("AKID", "SECRET", "SESSION"),
		RetryMaxAttempts: 1,
	})

	return conn, func(op string) int {
		mu.Lock()
		defer mu.Unlock()
		return calls[op]
	}
}

// testProgress collects progress messages.
type testProgress struct {
	mu       sync.Mutex
	messages []string
}

func (p *testProgress) send(_ context.Context, format string, args ...any) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.messages = append(p.messages, fmt.Sprintf(format, args...))
}

func (p *testProgress) contains(s string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, m := range p.messages {
		if strings.Contains(m, s) {
			return true
		}
	}
	return false
}

func TestCheckRecordARNInRegistry(t *testing.T) {
	t.Parallel()

	const (
		recordARN   = "arn:aws:agent-registry:us-west-2:123456789012:registry/abcdefghijklmnop/record/abcdefghijkl" //lintignore:AWSAT003,AWSAT005
		registryARN = "arn:aws:agent-registry:us-west-2:123456789012:registry/abcdefghijklmnop"                     //lintignore:AWSAT003,AWSAT005
	)

	testCases := map[string]struct {
		recordID, registryID string
		wantErr              string
	}{
		"record ID":                     {recordID: "abcdefghijkl", registryID: "qrstuvwxyzabcdef"},
		"record ARN, same registry ID":  {recordID: recordARN, registryID: "abcdefghijklmnop"},
		"record ARN, same registry ARN": {recordID: recordARN, registryID: registryARN},
		"record ARN, other registry ID": {recordID: recordARN, registryID: "qrstuvwxyzabcdef", wantErr: "not in registry_id qrstuvwxyzabcdef"},
		"record ARN, other registry ARN": {
			recordID:   recordARN,
			registryID: "arn:aws:agent-registry:us-west-2:210987654321:registry/abcdefghijklmnop", //lintignore:AWSAT003,AWSAT005
			wantErr:    "is a record in registry " + registryARN,
		},
		"registry ARN as record ID": {recordID: registryARN, registryID: "abcdefghijklmnop", wantErr: "unexpected format for registry record ARN"},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			err := checkRecordARNInRegistry(testCase.recordID, testCase.registryID)

			if testCase.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %s", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), testCase.wantErr) {
				t.Fatalf("error: got %v, want %q", err, testCase.wantErr)
			}
		})
	}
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
			server:     testActionServer{testOpGetRecord: {testRecordResponse(awstypes.RegistryRecordStatusDraft)}},
			wantStatus: actionwait.Status(awstypes.RegistryRecordStatusDraft),
			wantRecord: true,
		},
		"registry updating": {
			server:     testActionServer{testOpGetRecord: {testConflictResponse()}, testOpGetRegistry: {testRegistryResponse(awstypes.RegistryStatusUpdating)}},
			wantStatus: "registry UPDATING",
		},
		"registry creating": {
			server:     testActionServer{testOpGetRecord: {testConflictResponse()}, testOpGetRegistry: {testRegistryResponse(awstypes.RegistryStatusCreating)}},
			wantStatus: "registry CREATING",
		},
		"registry ready after conflict": {
			server: testActionServer{
				testOpGetRecord:   {testConflictResponse(), testRecordResponse(awstypes.RegistryRecordStatusDraft)},
				testOpGetRegistry: {testRegistryResponse(awstypes.RegistryStatusReady)},
			},
			wantStatus: actionwait.Status(awstypes.RegistryRecordStatusDraft),
			wantRecord: true,
		},
		"registry ready, second conflict": {
			server:       testActionServer{testOpGetRecord: {testConflictResponse()}, testOpGetRegistry: {testRegistryResponse(awstypes.RegistryStatusReady)}},
			wantConflict: true,
		},
		"registry update failed": {
			server:       testActionServer{testOpGetRecord: {testConflictResponse()}, testOpGetRegistry: {testRegistryResponse(awstypes.RegistryStatusUpdateFailed)}},
			wantConflict: true,
		},
		"registry not readable": {
			server:       testActionServer{testOpGetRecord: {testConflictResponse()}, testOpGetRegistry: {testAccessDeniedResponse()}},
			wantConflict: true,
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()

			conn, _ := testCase.server.client(t)
			got, err := fetchRegistryRecordForAction(conn, "registry", "record")(ctx)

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
		})
	}
}

func TestRegistryRecordConflictCheck(t *testing.T) {
	t.Parallel()

	draft := testRecordResponse(awstypes.RegistryRecordStatusDraft)

	testCases := map[string]struct {
		server     testActionServer
		wantStatus actionwait.Status
		wantRecord bool
	}{
		"record updating": {
			server:     testActionServer{testOpGetRecord: {testRecordResponse(awstypes.RegistryRecordStatusUpdating)}},
			wantStatus: actionwait.Status(awstypes.RegistryRecordStatusUpdating),
			wantRecord: true,
		},
		"record quarantining": {
			server:     testActionServer{testOpGetRecord: {testQuarantinedRecordResponse(awstypes.RegistryRecordStatusApproved, awstypes.QuarantineStatusQuarantining)}},
			wantStatus: actionwait.Status(awstypes.QuarantineStatusQuarantining),
			wantRecord: true,
		},
		"record settled, registry updating": {
			server:     testActionServer{testOpGetRecord: {draft}, testOpGetRegistry: {testRegistryResponse(awstypes.RegistryStatusUpdating)}},
			wantStatus: "registry UPDATING",
			wantRecord: true,
		},
		"record not readable, registry updating": {
			server:     testActionServer{testOpGetRecord: {testConflictResponse()}, testOpGetRegistry: {testRegistryResponse(awstypes.RegistryStatusUpdating)}},
			wantStatus: "registry UPDATING",
		},
		"record settled, registry ready": {
			server:     testActionServer{testOpGetRecord: {draft}, testOpGetRegistry: {testRegistryResponse(awstypes.RegistryStatusReady)}},
			wantStatus: registryReadyStatus,
			wantRecord: true,
		},
		"record readable after conflict, registry ready": {
			server:     testActionServer{testOpGetRecord: {testConflictResponse(), draft}, testOpGetRegistry: {testRegistryResponse(awstypes.RegistryStatusReady)}},
			wantStatus: registryReadyStatus,
			wantRecord: true,
		},
		"record settled, registry update failed": {
			server:     testActionServer{testOpGetRecord: {draft}, testOpGetRegistry: {testRegistryResponse(awstypes.RegistryStatusUpdateFailed)}},
			wantRecord: true,
		},
		"record settled, registry not readable": {
			server:     testActionServer{testOpGetRecord: {draft}, testOpGetRegistry: {testAccessDeniedResponse()}},
			wantRecord: true,
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()

			conn, _ := testCase.server.client(t)
			record, status, err := newRegistryRecordConflictCheck(conn, "registry", "record")(ctx)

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

// A registry that is READY explains one conflict, and the next one only after an operation in progress was seen.
func TestRegistryRecordConflictCheckReadyOnce(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	conn, _ := testActionServer{
		testOpGetRecord:   {testRecordResponse(awstypes.RegistryRecordStatusDraft), testRecordResponse(awstypes.RegistryRecordStatusDraft), testRecordResponse(awstypes.RegistryRecordStatusUpdating), testRecordResponse(awstypes.RegistryRecordStatusDraft)},
		testOpGetRegistry: {testRegistryResponse(awstypes.RegistryStatusReady)},
	}.client(t)
	check := newRegistryRecordConflictCheck(conn, "registry", "record")

	for i, want := range []actionwait.Status{registryReadyStatus, "", actionwait.Status(awstypes.RegistryRecordStatusUpdating), registryReadyStatus} {
		_, status, err := check(ctx)
		if err != nil {
			t.Fatalf("call %d: unexpected error: %s", i+1, err)
		}
		if status != want {
			t.Errorf("call %d: status: got %q, want %q", i+1, status, want)
		}
	}
}

func TestWaitRegistryRecordSettledForAction(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		server     testActionServer
		timeout    time.Duration
		wantStatus actionwait.Status
		wantErr    string
	}{
		"registry updating, then draft": {
			server: testActionServer{
				testOpGetRecord:   {testConflictResponse(), testRecordResponse(awstypes.RegistryRecordStatusDraft)},
				testOpGetRegistry: {testRegistryResponse(awstypes.RegistryStatusUpdating)},
			},
			wantStatus: actionwait.Status(awstypes.RegistryRecordStatusDraft),
		},
		"registry ready after conflict": {
			server: testActionServer{
				testOpGetRecord:   {testConflictResponse(), testRecordResponse(awstypes.RegistryRecordStatusDraft)},
				testOpGetRegistry: {testRegistryResponse(awstypes.RegistryStatusReady)},
			},
			wantStatus: actionwait.Status(awstypes.RegistryRecordStatusDraft),
		},
		"create failed": {
			server:  testActionServer{testOpGetRecord: {testRecordResponseWithReason(awstypes.RegistryRecordStatusCreateFailed, "source unreachable")}},
			wantErr: "operation entered failure state: CREATE_FAILED: source unreachable",
		},
		"update failed": {
			server:  testActionServer{testOpGetRecord: {testRecordResponseWithReason(awstypes.RegistryRecordStatusUpdateFailed, "source unreachable")}},
			wantErr: "operation entered failure state: UPDATE_FAILED: source unreachable",
		},
		"create pending auth": {
			server:  testActionServer{testOpGetRecord: {testRecordResponseWithReason(awstypes.RegistryRecordStatusCreatePendingAuth, "authorize access")}},
			wantErr: "operation entered failure state: CREATE_PENDING_AUTH: authorize access",
		},
		"update pending auth": {
			server:  testActionServer{testOpGetRecord: {testRecordResponseWithReason(awstypes.RegistryRecordStatusUpdatePendingAuth, "authorize access")}},
			wantErr: "operation entered failure state: UPDATE_PENDING_AUTH: authorize access",
		},
		"still updating at the deadline": {
			server:     testActionServer{testOpGetRecord: {testRecordResponse(awstypes.RegistryRecordStatusUpdating)}},
			timeout:    time.Second,
			wantStatus: actionwait.Status(awstypes.RegistryRecordStatusUpdating),
			wantErr:    "context deadline exceeded",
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
			_, status, err := waitRegistryRecordSettledForAction(ctx, conn, "registry", "record", progress.send)

			if testCase.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), testCase.wantErr) {
					t.Fatalf("error: got %v, want %q", err, testCase.wantErr)
				}
			} else if err != nil {
				t.Fatalf("unexpected error: %s", err)
			}
			if testCase.wantStatus != "" && status != testCase.wantStatus {
				t.Errorf("status: got %q, want %q", status, testCase.wantStatus)
			}
		})
	}
}

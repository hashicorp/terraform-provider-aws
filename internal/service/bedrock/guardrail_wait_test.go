// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package bedrock

import (
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/bedrock"
	"github.com/aws/aws-sdk-go-v2/service/bedrock/types"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
)

func TestWaitGuardrailDeletedRetriesAccessDenied(t *testing.T) {
	t.Parallel()

	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if requests.Add(1) == 1 {
			w.Header().Set("X-Amzn-ErrorType", "AccessDeniedException")
			w.WriteHeader(http.StatusForbidden)
		} else {
			w.Header().Set("X-Amzn-ErrorType", "ResourceNotFoundException")
			w.WriteHeader(http.StatusNotFound)
		}
		if _, err := io.WriteString(w, `{"message":"test response"}`); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(server.Close)

	conn := bedrock.New(bedrock.Options{
		Region:       "us-east-1", //lintignore:AWSAT003
		BaseEndpoint: aws.String(server.URL),
		Credentials:  credentials.NewStaticCredentialsProvider("AKID", "SECRET", ""),
	})

	if _, err := waitGuardrailDeleted(t.Context(), conn, "test-id", "DRAFT", 10*time.Second); err != nil {
		t.Fatalf("waiting for guardrail deletion: %v", err)
	}
	if got := requests.Load(); got != 2 {
		t.Fatalf("GetGuardrail requests = %d, want 2", got)
	}

	requests.Store(0)
	_, _, err := statusGuardrail(conn, "test-id", "DRAFT")(t.Context())
	if !errs.IsA[*types.AccessDeniedException](err) {
		t.Fatalf("ordinary guardrail refresh returned %v, want AccessDeniedException", err)
	}
}

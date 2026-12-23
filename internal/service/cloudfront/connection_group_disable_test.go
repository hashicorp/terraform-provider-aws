// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cloudfront

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudfront"
)

// TestDisableConnectionGroup_preconditionFailed verifies that a 412 PreconditionFailed
// from UpdateConnectionGroup (e.g. a retried request whose first attempt was already
// applied) does not fail the disable operation.
func TestDisableConnectionGroup_preconditionFailed(t *testing.T) {
	t.Parallel()

	testcases := map[string]struct {
		// whether the first (failing) update was applied server-side
		appliedBeforeFailure bool
		wantUpdates          int
	}{
		"already disabled": {
			appliedBeforeFailure: true,
			wantUpdates:          1,
		},
		"still enabled": {
			appliedBeforeFailure: false,
			wantUpdates:          2,
		},
	}

	for name, testcase := range testcases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			const id = "cg-test"
			var (
				mu      sync.Mutex
				enabled = true
				etag    = 1
				updates int
			)

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				defer mu.Unlock()

				switch r.Method {
				case http.MethodGet:
				case http.MethodPut:
					updates++
					if updates == 1 {
						if testcase.appliedBeforeFailure {
							enabled = false
							etag++
						}
						w.Header().Set("Content-Type", "text/xml")
						w.WriteHeader(http.StatusPreconditionFailed)
						if _, err := fmt.Fprint(w, `<ErrorResponse><Error><Type>Sender</Type><Code>PreconditionFailed</Code><Message>The request failed because it didn't meet the preconditions in one or more request-header fields.</Message></Error></ErrorResponse>`); err != nil {
							t.Errorf("writing error response: %s", err)
						}
						return
					}
					if r.Header.Get("If-Match") != fmt.Sprintf("E%d", etag) {
						t.Errorf("If-Match = %q, want %q", r.Header.Get("If-Match"), fmt.Sprintf("E%d", etag))
					}
					enabled = false
					etag++
				default:
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
					w.WriteHeader(http.StatusBadRequest)
					return
				}

				w.Header().Set("Content-Type", "text/xml")
				w.Header().Set("ETag", fmt.Sprintf("E%d", etag))
				if _, err := fmt.Fprintf(w, `<ConnectionGroup><Id>%[1]s</Id><Name>%[1]s</Name><Enabled>%[2]t</Enabled><Status>%[3]s</Status></ConnectionGroup>`, id, enabled, connectionGroupStatusDeployed); err != nil {
					t.Errorf("writing response: %s", err)
				}
			}))
			defer server.Close()

			conn := cloudfront.New(cloudfront.Options{
				Region:       "us-east-1", //lintignore:AWSAT003
				BaseEndpoint: aws.String(server.URL),
				Credentials:  aws.AnonymousCredentials{},
			})

			if err := disableConnectionGroup(t.Context(), conn, id, 2*time.Minute); err != nil {
				t.Fatalf("unexpected error: %s", err)
			}

			mu.Lock()
			defer mu.Unlock()
			if enabled {
				t.Error("connection group still enabled")
			}
			if updates != testcase.wantUpdates {
				t.Errorf("UpdateConnectionGroup calls = %d, want %d", updates, testcase.wantUpdates)
			}
		})
	}
}

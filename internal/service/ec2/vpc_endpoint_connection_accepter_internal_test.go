// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ec2

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	smithyhttp "github.com/aws/smithy-go/transport/http"
	"github.com/hashicorp/aws-sdk-go-base/v2/tfawserr"
)

func TestAcceptVPCEndpointConnection(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name      string
		code      string
		message   string
		wantCalls int
		wantError bool
	}{
		{name: "successful", wantCalls: 1},
		{name: "still provisioning", code: "Unavailable", message: "VPC endpoint vpce-test is still provisioning", wantCalls: 2},
		{name: "other Unavailable error", code: "Unavailable", message: "endpoint unavailable", wantCalls: 1, wantError: true},
		{name: "other error code", code: "UnauthorizedOperation", message: "VPC endpoint vpce-test is still provisioning", wantCalls: 1, wantError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			calls := 0
			conn := ec2.New(ec2.Options{
				Region:      "us-west-2",
				Credentials: aws.AnonymousCredentials{},
				HTTPClient: smithyhttp.ClientDoFunc(func(_ *http.Request) (*http.Response, error) {
					calls++
					body := "<AcceptVpcEndpointConnectionsResponse/>"
					if calls == 1 && tc.code != "" {
						body = fmt.Sprintf(`<AcceptVpcEndpointConnectionsResponse>
							<unsuccessful><item><resourceId>vpce-test</resourceId>
							<error><code>%s</code><message>%s</message></error>
							</item></unsuccessful>
						</AcceptVpcEndpointConnectionsResponse>`, tc.code, tc.message)
					}
					return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
				}),
			})

			err := acceptVPCEndpointConnection(t.Context(), conn, "vpce-svc-test", "vpce-test", 5*time.Second)
			if tc.wantError {
				if !tfawserr.ErrMessageContains(err, tc.code, tc.message) || !strings.Contains(err.Error(), "vpce-test:") {
					t.Errorf("got error %v, want endpoint ID and %s: %s", err, tc.code, tc.message)
				}
			} else if err != nil {
				t.Errorf("unexpected error: %s", err)
			}
			if calls != tc.wantCalls {
				t.Errorf("got %d accept calls, want %d", calls, tc.wantCalls)
			}
		})
	}
}

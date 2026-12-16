// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package elbv2

import (
	"fmt"
	"testing"
	"time"

	awstypes "github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2/types"
	"github.com/aws/smithy-go"
)

func TestRetryableRegisterTargetsError(t *testing.T) {
	t.Parallel()

	const message = "elasticloadbalancing principal does not have permission to invoke arn:aws:lambda:us-east-1:123456789012:function:example:live from target group arn:aws:elasticloadbalancing:us-east-1:123456789012:targetgroup/example/1234567890123456"
	denied := fmt.Errorf("RegisterTargets: %w", &smithy.GenericAPIError{Code: "AccessDenied", Message: message})

	for _, tc := range []struct {
		name    string
		err     error
		elapsed time.Duration
		want    bool
	}{
		{"success", nil, 0, false},
		{"invoke permission propagating", denied, time.Second, true},
		{"persistent invoke denial", denied, iamPropagationTimeout, false},
		{"caller denied", &smithy.GenericAPIError{Code: "AccessDenied", Message: "not authorized to perform: elasticloadbalancing:RegisterTargets"}, 0, false},
		{"different error code", &smithy.GenericAPIError{Code: "ValidationError", Message: message}, 0, false},
		{"invalid target retains longer timeout", &awstypes.InvalidTargetException{}, iamPropagationTimeout, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := retryableRegisterTargetsError(tc.err, tc.elapsed); got != tc.want {
				t.Errorf("retryableRegisterTargetsError(%v, %s) = %t, want %t", tc.err, tc.elapsed, got, tc.want)
			}
		})
	}
}

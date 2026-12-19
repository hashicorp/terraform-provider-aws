// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package pipes_test

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	tfpipes "github.com/hashicorp/terraform-provider-aws/internal/service/pipes"
)

func TestExpandUpdateSourceStreamParametersMaximumRetryAttempts(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		tfMap    map[string]any
		expected *int32
	}{
		"unset": {
			tfMap:    map[string]any{"maximum_retry_attempts": 0},
			expected: nil,
		},
		"set": {
			tfMap:    map[string]any{"maximum_retry_attempts": 5},
			expected: aws.Int32(5),
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			check := func(t *testing.T, got *int32) {
				t.Helper()
				switch {
				case testCase.expected == nil && got != nil:
					t.Errorf("expected MaximumRetryAttempts to be unset, got %d", *got)
				case testCase.expected != nil && (got == nil || *got != *testCase.expected):
					t.Errorf("expected MaximumRetryAttempts %d, got %v", *testCase.expected, got)
				}
			}

			check(t, tfpipes.ExpandUpdateSourceDynamoDBStreamParameters(testCase.tfMap).MaximumRetryAttempts)
			check(t, tfpipes.ExpandUpdateSourceKinesisStreamParameters(testCase.tfMap).MaximumRetryAttempts)
		})
	}
}

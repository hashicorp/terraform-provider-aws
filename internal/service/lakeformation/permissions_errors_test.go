// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package lakeformation

import (
	"errors"
	"fmt"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	awstypes "github.com/aws/aws-sdk-go-v2/service/lakeformation/types"
)

func TestIsGranteeHasNoPermissionsError(t *testing.T) {
	t.Parallel()

	invalidInput := func(msg string) error {
		return &awstypes.InvalidInputException{Message: aws.String(msg)}
	}

	testCases := map[string]struct {
		err      error
		expected bool
	}{
		"nil": {
			err:      nil,
			expected: false,
		},
		"grantee has no permissions": {
			err:      invalidInput("No permissions revoked. Grantee has no permissions."),
			expected: true,
		},
		"grantee has no permissions, wrapped": {
			err:      fmt.Errorf("unable to revoke Lake Formation Permissions: %w", invalidInput("No permissions revoked. Grantee has no permissions.")),
			expected: true,
		},
		"grantee does not have some permissions": {
			err:      invalidInput("No permissions revoked. Grantee does not have:[DESCRIBE]"),
			expected: false,
		},
		"other invalid input": {
			err:      invalidInput("Cell Filter not found"),
			expected: false,
		},
		"other error type": {
			err:      errors.New("No permissions revoked. Grantee has no permissions."),
			expected: false,
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if got := isGranteeHasNoPermissionsError(testCase.err); got != testCase.expected {
				t.Errorf("isGranteeHasNoPermissionsError(%v) = %t, want %t", testCase.err, got, testCase.expected)
			}
		})
	}
}

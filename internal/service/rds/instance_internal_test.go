// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package rds

import (
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/rds/types"
)

func TestIsRetryableDBInstanceModifyError(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		err  error
		want bool
	}{
		"InvalidDBInstanceStateFault": {
			err:  &types.InvalidDBInstanceStateFault{Message: aws.String("Instance is in modifying state")},
			want: true,
		},
		"InvalidDBClusterStateFault": {
			err:  &types.InvalidDBClusterStateFault{Message: aws.String("Cluster is modifying")},
			want: true,
		},
		"non-retryable error": {
			err:  errors.New("permanent failure"),
			want: false,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got, gotErr := isRetryableDBInstanceModifyError(tc.err)
			if got != tc.want {
				t.Fatalf("isRetryableDBInstanceModifyError(%v) = %v, want %v", tc.err, got, tc.want)
			}
			if !errors.Is(gotErr, tc.err) {
				t.Fatalf("expected original error returned, got %v", gotErr)
			}
		})
	}
}

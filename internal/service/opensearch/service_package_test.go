// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package opensearch

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/aws/retry"
	"github.com/aws/aws-sdk-go-v2/service/opensearch"
	awstypes "github.com/aws/aws-sdk-go-v2/service/opensearch/types"
)

func TestWithExtraOptionsRetryer(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	cfg := aws.Config{
		Retryer: func() aws.Retryer { return retry.NewStandard() },
	}
	var o opensearch.Options
	for _, optFn := range (&servicePackage{}).withExtraOptions(ctx, map[string]any{"aws_sdkv2_config": &cfg}) {
		optFn(&o)
	}

	testCases := map[string]struct {
		err  error
		want bool
	}{
		"LimitExceededException": {
			err:  &awstypes.LimitExceededException{Message: aws.String("Throughput must be between 250 and 1250")},
			want: false,
		},
		"ThrottlingException": {
			err:  &awstypes.ThrottlingException{Message: aws.String("Rate exceeded")},
			want: true,
		},
		"ValidationException": {
			err:  &awstypes.ValidationException{Message: aws.String("Invalid volume size")},
			want: false,
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if got := o.Retryer.IsErrorRetryable(testCase.err); got != testCase.want {
				t.Errorf("IsErrorRetryable(%T) = %t, want %t", testCase.err, got, testCase.want)
			}
		})
	}
}

// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cloudfront

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	awstypes "github.com/aws/aws-sdk-go-v2/service/cloudfront/types"
	"github.com/hashicorp/terraform-plugin-framework/types"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
)

func TestContinuousDeploymentPolicyConfigFlex(t *testing.T) {
	t.Parallel()

	ctx := t.Context()

	model := continuousDeploymentPolicyResourceModel{
		Enabled: types.BoolValue(true),
		StagingDistributionDNSNames: fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &stagingDistributionDNSNamesModel{
			Items:    testStringSet(ctx, "d111111abcdef8.cloudfront.net"),
			Quantity: types.Int64Value(1),
		}),
		TrafficConfig: fwtypes.NewListNestedObjectValueOfNull[trafficConfigModel](ctx),
	}
	api := awstypes.ContinuousDeploymentPolicyConfig{
		Enabled: aws.Bool(true),
		StagingDistributionDnsNames: &awstypes.StagingDistributionDnsNames{
			Items:    []string{"d111111abcdef8.cloudfront.net"},
			Quantity: aws.Int32(1),
		},
	}

	t.Run("expand", func(t *testing.T) {
		t.Parallel()

		testExpand(ctx, t, model, &awstypes.ContinuousDeploymentPolicyConfig{}, &api)
	})

	t.Run("flatten", func(t *testing.T) {
		t.Parallel()

		testFlatten(ctx, t, api, &continuousDeploymentPolicyResourceModel{}, &model)
	})
}

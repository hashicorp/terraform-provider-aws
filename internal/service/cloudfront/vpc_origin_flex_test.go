// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cloudfront

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	awstypes "github.com/aws/aws-sdk-go-v2/service/cloudfront/types"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
)

func TestVPCOriginEndpointConfigFlex(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	const arn = "arn:aws:elasticloadbalancing:us-west-2:123456789012:loadbalancer/app/test/1" // lintignore:AWSAT003,AWSAT005

	model := vpcOriginEndpointConfigModel{
		ARN:                  types.StringValue(arn),
		HTTPPort:             types.Int64Value(80),
		HTTPSPort:            types.Int64Value(443),
		Name:                 types.StringValue("test"),
		OriginProtocolPolicy: fwtypes.StringEnumValue(awstypes.OriginProtocolPolicyHttpsOnly),
		OriginSSLProtocols: fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &originSSLProtocolsModel{
			Items: fwtypes.NewSetValueOfMust[fwtypes.StringEnum[awstypes.SslProtocol]](ctx, []attr.Value{
				fwtypes.StringEnumValue(awstypes.SslProtocolTLSv12),
			}),
			Quantity: types.Int64Value(1),
		}),
	}
	api := awstypes.VpcOriginEndpointConfig{
		Arn:                  aws.String(arn),
		HTTPPort:             aws.Int32(80),
		HTTPSPort:            aws.Int32(443),
		Name:                 aws.String("test"),
		OriginProtocolPolicy: awstypes.OriginProtocolPolicyHttpsOnly,
		OriginSslProtocols: &awstypes.OriginSslProtocols{
			Items:    []awstypes.SslProtocol{awstypes.SslProtocolTLSv12},
			Quantity: aws.Int32(1),
		},
	}

	t.Run("expand", func(t *testing.T) {
		t.Parallel()

		testExpand(ctx, t, model, &awstypes.VpcOriginEndpointConfig{}, &api)
	})

	t.Run("flatten", func(t *testing.T) {
		t.Parallel()

		testFlatten(ctx, t, api, &vpcOriginEndpointConfigModel{}, &model)
	})
}

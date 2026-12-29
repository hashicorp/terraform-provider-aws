// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cloudfront

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	awstypes "github.com/aws/aws-sdk-go-v2/service/cloudfront/types"
	"github.com/hashicorp/terraform-plugin-framework/types"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestConnectionFunctionConfigFlex(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	const kvsARN = "arn:aws:cloudfront::123456789012:key-value-store/test" // lintignore:AWSAT005

	model := func(associations fwtypes.ListNestedObjectValueOf[keyValueStoreAssociationModel]) functionConfigModel {
		return functionConfigModel{
			Comment:                   types.StringValue(names.AttrComment),
			KeyValueStoreAssociations: associations,
			Runtime:                   fwtypes.StringEnumValue(awstypes.FunctionRuntimeCloudfrontJs20),
		}
	}
	api := func(associations *awstypes.KeyValueStoreAssociations) awstypes.FunctionConfig {
		return awstypes.FunctionConfig{
			Comment:                   aws.String(names.AttrComment),
			KeyValueStoreAssociations: associations,
			Runtime:                   awstypes.FunctionRuntimeCloudfrontJs20,
		}
	}

	populatedModel := model(fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []keyValueStoreAssociationModel{
		{KeyValueStoreARN: fwtypes.ARNValue(kvsARN)},
	}))
	populatedAPI := api(&awstypes.KeyValueStoreAssociations{
		Items:    []awstypes.KeyValueStoreAssociation{{KeyValueStoreARN: aws.String(kvsARN)}},
		Quantity: aws.Int32(1),
	})
	nullModel := model(fwtypes.NewListNestedObjectValueOfNull[keyValueStoreAssociationModel](ctx))

	t.Run("expand populated", func(t *testing.T) {
		t.Parallel()

		testExpand(ctx, t, populatedModel, &awstypes.FunctionConfig{}, &populatedAPI)
	})

	t.Run("expand no associations", func(t *testing.T) {
		t.Parallel()

		want := api(&awstypes.KeyValueStoreAssociations{
			Items:    []awstypes.KeyValueStoreAssociation{},
			Quantity: aws.Int32(0),
		})
		testExpand(ctx, t, nullModel, &awstypes.FunctionConfig{}, &want)
	})

	t.Run("flatten populated", func(t *testing.T) {
		t.Parallel()

		testFlatten(ctx, t, populatedAPI, &functionConfigModel{}, &populatedModel)
	})

	t.Run("flatten empty wrapper", func(t *testing.T) {
		t.Parallel()

		source := api(&awstypes.KeyValueStoreAssociations{Quantity: aws.Int32(0)})
		target := populatedModel
		testFlatten(ctx, t, source, &target, &nullModel)
	})

	t.Run("flatten nil wrapper", func(t *testing.T) {
		t.Parallel()

		target := populatedModel
		testFlatten(ctx, t, api(nil), &target, &nullModel)
	})
}

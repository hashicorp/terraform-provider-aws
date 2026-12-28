// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cloudfront

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	awstypes "github.com/aws/aws-sdk-go-v2/service/cloudfront/types"
	smithydocument "github.com/aws/smithy-go/document"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// These tests pin down how AutoFlex converts between the multi-tenant
// distribution models and the CloudFront API's {Items, Quantity} wrappers.

var ignoreSmithyDocumentSerde = cmpopts.IgnoreTypes(smithydocument.NoSerde{})

func testExpand[T any](ctx context.Context, t *testing.T, source any, target *T, want *T) {
	t.Helper()

	if diags := fwflex.Expand(ctx, source, target); diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	if diff := cmp.Diff(want, target, ignoreSmithyDocumentSerde); diff != "" {
		t.Errorf("unexpected diff (-want +got):\n%s", diff)
	}
}

func testFlatten[T any](ctx context.Context, t *testing.T, source any, target, want *T) {
	t.Helper()

	if diags := fwflex.Flatten(ctx, source, target); diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	// Zero-value tags and timeouts can't be compared and are never set by AutoFlex.
	if diff := cmp.Diff(want, target, cmpopts.IgnoreTypes(tftags.Map{}, timeouts.Value{})); diff != "" {
		t.Errorf("unexpected diff (-want +got):\n%s", diff)
	}
}

func testStringSet(ctx context.Context, values ...string) fwtypes.SetValueOf[types.String] {
	return fwtypes.NewSetValueOfMust[types.String](ctx, testStringElements(values...))
}

func testStringList(ctx context.Context, values ...string) fwtypes.ListValueOf[types.String] {
	return fwtypes.NewListValueOfMust[types.String](ctx, testStringElements(values...))
}

func testStringElements(values ...string) []attr.Value {
	elements := make([]attr.Value, len(values))
	for i, v := range values {
		elements[i] = types.StringValue(v)
	}
	return elements
}

func testMethodSet(ctx context.Context, values ...awstypes.Method) fwtypes.SetValueOf[fwtypes.StringEnum[awstypes.Method]] {
	elements := make([]attr.Value, len(values))
	for i, v := range values {
		elements[i] = fwtypes.StringEnumValue(v)
	}
	return fwtypes.NewSetValueOfMust[fwtypes.StringEnum[awstypes.Method]](ctx, elements)
}

// testDefaultCacheBehaviorNullModel has every optional block unset.
func testDefaultCacheBehaviorNullModel(ctx context.Context) defaultCacheBehaviorModel {
	return defaultCacheBehaviorModel{
		AllowedMethods:            fwtypes.NewListNestedObjectValueOfNull[allowedMethodsModel](ctx),
		CachePolicyID:             types.StringNull(),
		Compress:                  types.BoolNull(),
		FieldLevelEncryptionID:    types.StringNull(),
		FunctionAssociation:       fwtypes.NewSetNestedObjectValueOfNull[functionAssociationModel](ctx),
		LambdaFunctionAssociation: fwtypes.NewSetNestedObjectValueOfNull[lambdaFunctionAssociationModel](ctx),
		OriginRequestPolicyID:     types.StringNull(),
		RealtimeLogConfigARN:      types.StringNull(),
		ResponseHeadersPolicyID:   types.StringNull(),
		TargetOriginID:            types.StringValue("origin1"),
		TrustedKeyGroups:          fwtypes.NewListNestedObjectValueOfNull[trustedKeyGroupsModel](ctx),
		ViewerProtocolPolicy:      fwtypes.StringEnumValue(awstypes.ViewerProtocolPolicyAllowAll),
	}
}

// testRequiredDefaultCacheBehavior has only the blocks the schema requires.
func testRequiredDefaultCacheBehavior(ctx context.Context) (defaultCacheBehaviorModel, awstypes.DefaultCacheBehavior) {
	model := testDefaultCacheBehaviorNullModel(ctx)
	model.AllowedMethods = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &allowedMethodsModel{
		Items:         testMethodSet(ctx, awstypes.MethodGet, awstypes.MethodHead),
		CachedMethods: testMethodSet(ctx, awstypes.MethodGet),
	})

	api := awstypes.DefaultCacheBehavior{
		AllowedMethods: &awstypes.AllowedMethods{
			Items:    []awstypes.Method{awstypes.MethodGet, awstypes.MethodHead},
			Quantity: aws.Int32(2),
			CachedMethods: &awstypes.CachedMethods{
				Items:    []awstypes.Method{awstypes.MethodGet},
				Quantity: aws.Int32(1),
			},
		},
		LambdaFunctionAssociations: &awstypes.LambdaFunctionAssociations{
			Items:    []awstypes.LambdaFunctionAssociation{},
			Quantity: aws.Int32(0),
		},
		TargetOriginId:       aws.String("origin1"),
		ViewerProtocolPolicy: awstypes.ViewerProtocolPolicyAllowAll,
	}

	return model, api
}

func testDefaultCacheBehavior(ctx context.Context) (defaultCacheBehaviorModel, awstypes.DefaultCacheBehavior) {
	model := testDefaultCacheBehaviorNullModel(ctx)
	model.AllowedMethods = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &allowedMethodsModel{
		Items:         testMethodSet(ctx, awstypes.MethodGet, awstypes.MethodHead),
		CachedMethods: testMethodSet(ctx, awstypes.MethodGet),
	})
	model.FunctionAssociation = fwtypes.NewSetNestedObjectValueOfValueSliceMust(ctx, []functionAssociationModel{{
		EventType:   fwtypes.StringEnumValue(awstypes.EventTypeViewerRequest),
		FunctionARN: fwtypes.ARNValue("arn:aws:cloudfront::123456789012:function/test"), //lintignore:AWSAT005
	}})
	model.LambdaFunctionAssociation = fwtypes.NewSetNestedObjectValueOfValueSliceMust(ctx, []lambdaFunctionAssociationModel{{
		EventType:         fwtypes.StringEnumValue(awstypes.EventTypeOriginRequest),
		IncludeBody:       types.BoolValue(true),
		LambdaFunctionARN: fwtypes.ARNValue("arn:aws:lambda:us-east-1:123456789012:function:test:1"), //lintignore:AWSAT003,AWSAT005
	}})
	model.TrustedKeyGroups = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &trustedKeyGroupsModel{
		Items:   testStringList(ctx, "key-group-1"),
		Enabled: types.BoolValue(true),
	})

	api := awstypes.DefaultCacheBehavior{
		AllowedMethods: &awstypes.AllowedMethods{
			Items:    []awstypes.Method{awstypes.MethodGet, awstypes.MethodHead},
			Quantity: aws.Int32(2),
			CachedMethods: &awstypes.CachedMethods{
				Items:    []awstypes.Method{awstypes.MethodGet},
				Quantity: aws.Int32(1),
			},
		},
		FunctionAssociations: &awstypes.FunctionAssociations{
			Items: []awstypes.FunctionAssociation{{
				EventType:   awstypes.EventTypeViewerRequest,
				FunctionARN: aws.String("arn:aws:cloudfront::123456789012:function/test"), //lintignore:AWSAT005
			}},
			Quantity: aws.Int32(1),
		},
		LambdaFunctionAssociations: &awstypes.LambdaFunctionAssociations{
			Items: []awstypes.LambdaFunctionAssociation{{
				EventType:         awstypes.EventTypeOriginRequest,
				IncludeBody:       aws.Bool(true),
				LambdaFunctionARN: aws.String("arn:aws:lambda:us-east-1:123456789012:function:test:1"), //lintignore:AWSAT003,AWSAT005
			}},
			Quantity: aws.Int32(1),
		},
		TargetOriginId: aws.String("origin1"),
		TrustedKeyGroups: &awstypes.TrustedKeyGroups{
			Enabled:  aws.Bool(true),
			Items:    []string{"key-group-1"},
			Quantity: aws.Int32(1),
		},
		ViewerProtocolPolicy: awstypes.ViewerProtocolPolicyAllowAll,
	}

	return model, api
}

func testOrigin(ctx context.Context) (originModel, awstypes.Origin) {
	model := originModel{
		CustomHeader: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []customHeaderModel{{
			HeaderName:  types.StringValue("x-test"),
			HeaderValue: types.StringValue(names.AttrValue),
		}}),
		CustomOriginConfig: fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &customOriginConfigModel{
			HTTPPort:             types.Int32Value(80),
			HTTPSPort:            types.Int32Value(443),
			OriginMtlsConfig:     fwtypes.NewListNestedObjectValueOfNull[originMtlsConfigModel](ctx),
			OriginProtocolPolicy: fwtypes.StringEnumValue(awstypes.OriginProtocolPolicyHttpsOnly),
			OriginSSLProtocols: fwtypes.NewSetValueOfMust[fwtypes.StringEnum[awstypes.SslProtocol]](ctx, []attr.Value{
				fwtypes.StringEnumValue(awstypes.SslProtocolTLSv12),
			}),
		}),
		DomainName:      types.StringValue("example.com"),
		ID:              types.StringValue("origin1"),
		OriginShield:    fwtypes.NewListNestedObjectValueOfNull[originShieldModel](ctx),
		VpcOriginConfig: fwtypes.NewListNestedObjectValueOfNull[vpcOriginConfigModel](ctx),
	}

	api := awstypes.Origin{
		CustomHeaders: &awstypes.CustomHeaders{
			Items: []awstypes.OriginCustomHeader{{
				HeaderName:  aws.String("x-test"),
				HeaderValue: aws.String(names.AttrValue),
			}},
			Quantity: aws.Int32(1),
		},
		CustomOriginConfig: &awstypes.CustomOriginConfig{
			HTTPPort:             aws.Int32(80),
			HTTPSPort:            aws.Int32(443),
			OriginProtocolPolicy: awstypes.OriginProtocolPolicyHttpsOnly,
			OriginSslProtocols: &awstypes.OriginSslProtocols{
				Items:    []awstypes.SslProtocol{awstypes.SslProtocolTLSv12},
				Quantity: aws.Int32(1),
			},
		},
		DomainName: aws.String("example.com"),
		Id:         aws.String("origin1"),
	}

	return model, api
}

func testOriginGroup(ctx context.Context) (originGroupModel, awstypes.OriginGroup) {
	model := originGroupModel{
		FailoverCriteria: fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &failoverCriteriaModel{
			StatusCodes: fwtypes.NewSetValueOfMust[types.Int64](ctx, []attr.Value{types.Int64Value(500), types.Int64Value(502)}),
		}),
		Member: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []memberModel{
			{OriginID: types.StringValue("origin1")},
			{OriginID: types.StringValue("origin2")},
		}),
		ID: types.StringValue("group1"),
	}

	api := awstypes.OriginGroup{
		FailoverCriteria: &awstypes.OriginGroupFailoverCriteria{
			StatusCodes: &awstypes.StatusCodes{
				Items:    []int32{500, 502},
				Quantity: aws.Int32(2),
			},
		},
		Members: &awstypes.OriginGroupMembers{
			Items: []awstypes.OriginGroupMember{
				{OriginId: aws.String("origin1")},
				{OriginId: aws.String("origin2")},
			},
			Quantity: aws.Int32(2),
		},
		Id: aws.String("group1"),
	}

	return model, api
}

func testRestrictions(ctx context.Context, restrictionType awstypes.GeoRestrictionType, items fwtypes.SetValueOf[types.String]) fwtypes.ListNestedObjectValueOf[restrictionsModel] {
	return fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &restrictionsModel{
		GeoRestriction: fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &geoRestrictionModel{
			Items:           items,
			RestrictionType: fwtypes.StringEnumValue(restrictionType),
		}),
	})
}

// testDistributionConfigNullModel has every optional block unset.
func testDistributionConfigNullModel(ctx context.Context) multiTenantDistributionResourceModel {
	return multiTenantDistributionResourceModel{
		ActiveTrustedKeyGroups: fwtypes.NewListNestedObjectValueOfNull[activeTrustedKeyGroupsModel](ctx),
		CacheBehavior:          fwtypes.NewListNestedObjectValueOfNull[cacheBehaviorModel](ctx),
		CustomErrorResponse:    fwtypes.NewListNestedObjectValueOfNull[customErrorResponseModel](ctx),
		DefaultCacheBehavior:   fwtypes.NewListNestedObjectValueOfNull[defaultCacheBehaviorModel](ctx),
		Origin:                 fwtypes.NewSetNestedObjectValueOfNull[originModel](ctx),
		OriginGroup:            fwtypes.NewListNestedObjectValueOfNull[originGroupModel](ctx),
		Restrictions:           fwtypes.NewListNestedObjectValueOfNull[restrictionsModel](ctx),
		TenantConfig:           fwtypes.NewListNestedObjectValueOfNull[tenantConfigModel](ctx),
		ViewerCertificate:      fwtypes.NewListNestedObjectValueOfNull[viewerCertificateModel](ctx),
	}
}

func testCacheBehavior(ctx context.Context) (cacheBehaviorModel, awstypes.CacheBehavior) {
	d, api := testDefaultCacheBehavior(ctx)

	model := cacheBehaviorModel{
		AllowedMethods:            d.AllowedMethods,
		FunctionAssociation:       d.FunctionAssociation,
		LambdaFunctionAssociation: d.LambdaFunctionAssociation,
		PathPattern:               types.StringValue("/images/*"),
		TargetOriginID:            d.TargetOriginID,
		TrustedKeyGroups:          d.TrustedKeyGroups,
		ViewerProtocolPolicy:      d.ViewerProtocolPolicy,
	}

	return model, awstypes.CacheBehavior{
		AllowedMethods:             api.AllowedMethods,
		FunctionAssociations:       api.FunctionAssociations,
		LambdaFunctionAssociations: api.LambdaFunctionAssociations,
		PathPattern:                aws.String("/images/*"),
		TargetOriginId:             api.TargetOriginId,
		TrustedKeyGroups:           api.TrustedKeyGroups,
		ViewerProtocolPolicy:       api.ViewerProtocolPolicy,
	}
}

func testDistributionConfig(ctx context.Context) (multiTenantDistributionResourceModel, awstypes.DistributionConfig) {
	cacheBehavior, apiCacheBehavior := testCacheBehavior(ctx)
	origin, apiOrigin := testOrigin(ctx)
	originGroup, apiOriginGroup := testOriginGroup(ctx)

	model := testDistributionConfigNullModel(ctx)
	model.CacheBehavior = fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []cacheBehaviorModel{cacheBehavior})
	model.CustomErrorResponse = fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []customErrorResponseModel{{
		ErrorCachingMinTtl: types.Int64Value(10),
		ErrorCode:          types.Int64Value(404),
		ResponseCode:       types.StringValue("200"),
		ResponsePagePath:   types.StringValue("/404.html"),
	}})
	model.Origin = fwtypes.NewSetNestedObjectValueOfValueSliceMust(ctx, []originModel{origin})
	model.OriginGroup = fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []originGroupModel{originGroup})
	model.Restrictions = testRestrictions(ctx, awstypes.GeoRestrictionTypeWhitelist, testStringSet(ctx, "CA", "US"))

	api := awstypes.DistributionConfig{
		CacheBehaviors: &awstypes.CacheBehaviors{
			Items:    []awstypes.CacheBehavior{apiCacheBehavior},
			Quantity: aws.Int32(1),
		},
		CustomErrorResponses: &awstypes.CustomErrorResponses{
			Items: []awstypes.CustomErrorResponse{{
				ErrorCachingMinTTL: aws.Int64(10),
				ErrorCode:          aws.Int32(404),
				ResponseCode:       aws.String("200"),
				ResponsePagePath:   aws.String("/404.html"),
			}},
			Quantity: aws.Int32(1),
		},
		Origins: &awstypes.Origins{
			Items:    []awstypes.Origin{apiOrigin},
			Quantity: aws.Int32(1),
		},
		OriginGroups: &awstypes.OriginGroups{
			Items:    []awstypes.OriginGroup{apiOriginGroup},
			Quantity: aws.Int32(1),
		},
		Restrictions: &awstypes.Restrictions{
			GeoRestriction: &awstypes.GeoRestriction{
				Items:           []string{"CA", "US"},
				Quantity:        aws.Int32(2),
				RestrictionType: awstypes.GeoRestrictionTypeWhitelist,
			},
		},
	}

	return model, api
}

// testRequiredDistributionConfig has only the blocks the schema requires.
func testRequiredDistributionConfig(ctx context.Context) (multiTenantDistributionResourceModel, awstypes.DistributionConfig) {
	defaultCacheBehavior, apiDefaultCacheBehavior := testRequiredDefaultCacheBehavior(ctx)

	model := testDistributionConfigNullModel(ctx)
	model.DefaultCacheBehavior = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &defaultCacheBehavior)
	model.Origin = fwtypes.NewSetNestedObjectValueOfValueSliceMust(ctx, []originModel{{
		CustomHeader:       fwtypes.NewListNestedObjectValueOfNull[customHeaderModel](ctx),
		CustomOriginConfig: fwtypes.NewListNestedObjectValueOfNull[customOriginConfigModel](ctx),
		DomainName:         types.StringValue("example.com"),
		ID:                 types.StringValue("origin1"),
		OriginShield:       fwtypes.NewListNestedObjectValueOfNull[originShieldModel](ctx),
		VpcOriginConfig:    fwtypes.NewListNestedObjectValueOfNull[vpcOriginConfigModel](ctx),
	}})

	api := awstypes.DistributionConfig{
		DefaultCacheBehavior: &apiDefaultCacheBehavior,
		Origins: &awstypes.Origins{
			Items: []awstypes.Origin{{
				CustomHeaders: &awstypes.CustomHeaders{
					Items:    []awstypes.OriginCustomHeader{},
					Quantity: aws.Int32(0),
				},
				DomainName: aws.String("example.com"),
				Id:         aws.String("origin1"),
			}},
			Quantity: aws.Int32(1),
		},
	}

	return model, api
}

func TestMultiTenantDistributionExpand(t *testing.T) {
	t.Parallel()

	ctx := t.Context()

	t.Run("default cache behavior populated", func(t *testing.T) {
		t.Parallel()

		model, want := testDefaultCacheBehavior(ctx)
		testExpand(ctx, t, model, &awstypes.DefaultCacheBehavior{}, &want)
	})

	t.Run("default cache behavior required blocks only", func(t *testing.T) {
		t.Parallel()

		model, want := testRequiredDefaultCacheBehavior(ctx)
		testExpand(ctx, t, model, &awstypes.DefaultCacheBehavior{}, &want)
	})

	t.Run("distribution config populated", func(t *testing.T) {
		t.Parallel()

		model, want := testDistributionConfig(ctx)
		testExpand(ctx, t, model, &awstypes.DistributionConfig{}, &want)
	})

	t.Run("distribution config required blocks only", func(t *testing.T) {
		t.Parallel()

		model, want := testRequiredDistributionConfig(ctx)
		testExpand(ctx, t, model, &awstypes.DistributionConfig{}, &want)
	})

	t.Run("geo restriction without items", func(t *testing.T) {
		t.Parallel()

		model := restrictionsModel{
			GeoRestriction: fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &geoRestrictionModel{
				Items:           fwtypes.NewSetValueOfNull[types.String](ctx),
				RestrictionType: fwtypes.StringEnumValue(awstypes.GeoRestrictionTypeNone),
			}),
		}
		testExpand(ctx, t, model, &awstypes.Restrictions{}, &awstypes.Restrictions{
			GeoRestriction: &awstypes.GeoRestriction{
				Items:           []string{},
				Quantity:        aws.Int32(0),
				RestrictionType: awstypes.GeoRestrictionTypeNone,
			},
		})
	})

	t.Run("trusted key groups", func(t *testing.T) {
		t.Parallel()

		testCases := map[string]struct {
			model trustedKeyGroupsModel
			want  *awstypes.TrustedKeyGroups
		}{
			"enabled without items": {
				model: trustedKeyGroupsModel{Items: fwtypes.NewListValueOfNull[types.String](ctx), Enabled: types.BoolValue(true)},
				want:  &awstypes.TrustedKeyGroups{Items: []string{}, Enabled: aws.Bool(true), Quantity: aws.Int32(0)},
			},
			"empty items": {
				model: trustedKeyGroupsModel{Items: testStringList(ctx), Enabled: types.BoolValue(false)},
				want:  &awstypes.TrustedKeyGroups{Items: []string{}, Enabled: aws.Bool(false), Quantity: aws.Int32(0)},
			},
			"unknown enabled": {
				model: trustedKeyGroupsModel{Items: testStringList(ctx, "key-group-1"), Enabled: types.BoolUnknown()},
				want:  &awstypes.TrustedKeyGroups{Items: []string{"key-group-1"}, Quantity: aws.Int32(1)},
			},
		}

		for name, testCase := range testCases {
			t.Run(name, func(t *testing.T) {
				t.Parallel()

				model := testDefaultCacheBehaviorNullModel(ctx)
				model.TrustedKeyGroups = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &testCase.model)
				var got awstypes.DefaultCacheBehavior
				if diags := fwflex.Expand(ctx, model, &got); diags.HasError() {
					t.Fatalf("unexpected diagnostics: %v", diags)
				}
				if diff := cmp.Diff(testCase.want, got.TrustedKeyGroups, ignoreSmithyDocumentSerde); diff != "" {
					t.Errorf("unexpected diff (-want +got):\n%s", diff)
				}
			})
		}
	})

	t.Run("allowed methods empty sets", func(t *testing.T) {
		t.Parallel()

		model := testDefaultCacheBehaviorNullModel(ctx)
		model.AllowedMethods = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &allowedMethodsModel{
			Items:         testMethodSet(ctx),
			CachedMethods: testMethodSet(ctx),
		})
		var got awstypes.DefaultCacheBehavior
		if diags := fwflex.Expand(ctx, model, &got); diags.HasError() {
			t.Fatalf("unexpected diagnostics: %v", diags)
		}
		want := &awstypes.AllowedMethods{
			Items:    []awstypes.Method{},
			Quantity: aws.Int32(0),
			CachedMethods: &awstypes.CachedMethods{
				Items:    []awstypes.Method{},
				Quantity: aws.Int32(0),
			},
		}
		if diff := cmp.Diff(want, got.AllowedMethods, ignoreSmithyDocumentSerde); diff != "" {
			t.Errorf("unexpected diff (-want +got):\n%s", diff)
		}
	})

	// Update expands the plan over the configuration returned by AWS.
	t.Run("removed blocks over existing config", func(t *testing.T) {
		t.Parallel()

		_, existing := testDistributionConfig(ctx)
		model, required := testRequiredDistributionConfig(ctx)
		// Current behavior: removed optional blocks keep their previous values.
		_, want := testDistributionConfig(ctx)
		want.DefaultCacheBehavior = required.DefaultCacheBehavior
		want.Origins = required.Origins
		testExpand(ctx, t, model, &existing, &want)
	})
}

func TestMultiTenantDistributionFlatten(t *testing.T) {
	t.Parallel()

	ctx := t.Context()

	t.Run("default cache behavior populated", func(t *testing.T) {
		t.Parallel()

		want, api := testDefaultCacheBehavior(ctx)
		testFlatten(ctx, t, api, &defaultCacheBehaviorModel{}, &want)
	})

	t.Run("default cache behavior empty wrappers", func(t *testing.T) {
		t.Parallel()

		api := awstypes.DefaultCacheBehavior{
			FunctionAssociations:       &awstypes.FunctionAssociations{Quantity: aws.Int32(0)},
			LambdaFunctionAssociations: &awstypes.LambdaFunctionAssociations{Quantity: aws.Int32(0)},
			TargetOriginId:             aws.String("origin1"),
			TrustedKeyGroups:           &awstypes.TrustedKeyGroups{Enabled: aws.Bool(false), Items: []string{}, Quantity: aws.Int32(0)},
			ViewerProtocolPolicy:       awstypes.ViewerProtocolPolicyAllowAll,
		}
		want := testDefaultCacheBehaviorNullModel(ctx)
		testFlatten(ctx, t, api, &defaultCacheBehaviorModel{}, &want)
	})

	t.Run("default cache behavior nil wrappers", func(t *testing.T) {
		t.Parallel()

		api := awstypes.DefaultCacheBehavior{
			TargetOriginId:       aws.String("origin1"),
			ViewerProtocolPolicy: awstypes.ViewerProtocolPolicyAllowAll,
		}
		want := testDefaultCacheBehaviorNullModel(ctx)
		testFlatten(ctx, t, api, &defaultCacheBehaviorModel{}, &want)
	})

	t.Run("wrappers with empty items", func(t *testing.T) {
		t.Parallel()

		api := awstypes.DefaultCacheBehavior{
			AllowedMethods: &awstypes.AllowedMethods{
				Items:    []awstypes.Method{},
				Quantity: aws.Int32(0),
				CachedMethods: &awstypes.CachedMethods{
					Items:    []awstypes.Method{},
					Quantity: aws.Int32(0),
				},
			},
			TargetOriginId:       aws.String("origin1"),
			TrustedKeyGroups:     &awstypes.TrustedKeyGroups{Enabled: aws.Bool(true), Items: []string{}, Quantity: aws.Int32(0)},
			ViewerProtocolPolicy: awstypes.ViewerProtocolPolicyAllowAll,
		}
		want := testDefaultCacheBehaviorNullModel(ctx)
		want.AllowedMethods = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &allowedMethodsModel{
			Items:         testMethodSet(ctx),
			CachedMethods: testMethodSet(ctx),
		})
		want.TrustedKeyGroups = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &trustedKeyGroupsModel{
			Items:   testStringList(ctx),
			Enabled: types.BoolValue(true),
		})
		testFlatten(ctx, t, api, &defaultCacheBehaviorModel{}, &want)
	})

	t.Run("allowed methods without cached methods", func(t *testing.T) {
		t.Parallel()

		api := awstypes.DefaultCacheBehavior{
			AllowedMethods:       &awstypes.AllowedMethods{},
			TargetOriginId:       aws.String("origin1"),
			ViewerProtocolPolicy: awstypes.ViewerProtocolPolicyAllowAll,
		}
		want := testDefaultCacheBehaviorNullModel(ctx)
		want.AllowedMethods = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &allowedMethodsModel{
			Items:         fwtypes.NewSetValueOfNull[fwtypes.StringEnum[awstypes.Method]](ctx),
			CachedMethods: fwtypes.NewSetValueOfNull[fwtypes.StringEnum[awstypes.Method]](ctx),
		})
		testFlatten(ctx, t, api, &defaultCacheBehaviorModel{}, &want)
	})

	t.Run("geo restriction with empty items", func(t *testing.T) {
		t.Parallel()

		api := awstypes.Restrictions{
			GeoRestriction: &awstypes.GeoRestriction{
				Items:           []string{},
				Quantity:        aws.Int32(0),
				RestrictionType: awstypes.GeoRestrictionTypeNone,
			},
		}
		want := restrictionsModel{
			GeoRestriction: fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &geoRestrictionModel{
				Items:           fwtypes.NewSetValueOfNull[types.String](ctx),
				RestrictionType: fwtypes.StringEnumValue(awstypes.GeoRestrictionTypeNone),
			}),
		}
		testFlatten(ctx, t, api, &restrictionsModel{}, &want)
	})

	t.Run("distribution config populated", func(t *testing.T) {
		t.Parallel()

		want, api := testDistributionConfig(ctx)
		// DistributionConfig has no counterpart for these.
		target := testDistributionConfigNullModel(ctx)
		want.ActiveTrustedKeyGroups = target.ActiveTrustedKeyGroups
		want.DefaultCacheBehavior = target.DefaultCacheBehavior
		want.TenantConfig = target.TenantConfig
		want.ViewerCertificate = target.ViewerCertificate
		testFlatten(ctx, t, api, &target, &want)
	})

	t.Run("distribution config empty wrappers", func(t *testing.T) {
		t.Parallel()

		api := awstypes.DistributionConfig{
			CacheBehaviors:       &awstypes.CacheBehaviors{Quantity: aws.Int32(0)},
			CustomErrorResponses: &awstypes.CustomErrorResponses{Quantity: aws.Int32(0)},
			Origins:              &awstypes.Origins{Quantity: aws.Int32(0)},
			OriginGroups:         &awstypes.OriginGroups{Quantity: aws.Int32(0)},
			Restrictions: &awstypes.Restrictions{
				GeoRestriction: &awstypes.GeoRestriction{
					Quantity:        aws.Int32(0),
					RestrictionType: awstypes.GeoRestrictionTypeNone,
				},
			},
		}
		prior, _ := testDistributionConfig(ctx)
		want := testDistributionConfigNullModel(ctx)
		want.Restrictions = testRestrictions(ctx, awstypes.GeoRestrictionTypeNone, fwtypes.NewSetValueOfNull[types.String](ctx))
		testFlatten(ctx, t, api, &prior, &want)
	})

	t.Run("active trusted key groups populated", func(t *testing.T) {
		t.Parallel()

		api := awstypes.Distribution{
			ActiveTrustedKeyGroups: &awstypes.ActiveTrustedKeyGroups{
				Enabled: aws.Bool(true),
				Items: []awstypes.KGKeyPairIds{{
					KeyGroupId: aws.String("key-group-1"),
					KeyPairIds: &awstypes.KeyPairIds{
						Items:    []string{"key-pair-1"},
						Quantity: aws.Int32(1),
					},
				}},
				Quantity: aws.Int32(1),
			},
		}
		target := testDistributionConfigNullModel(ctx)
		want := testDistributionConfigNullModel(ctx)
		want.ActiveTrustedKeyGroups = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &activeTrustedKeyGroupsModel{
			Enabled: types.BoolValue(true),
			Items: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []kgKeyPairIDsModel{{
				KeyGroupID: types.StringValue("key-group-1"),
				KeyPairIDs: testStringList(ctx, "key-pair-1"),
			}}),
		})
		testFlatten(ctx, t, api, &target, &want)
	})

	t.Run("active trusted key groups disabled", func(t *testing.T) {
		t.Parallel()

		api := awstypes.Distribution{
			ActiveTrustedKeyGroups: &awstypes.ActiveTrustedKeyGroups{
				Enabled:  aws.Bool(false),
				Items:    []awstypes.KGKeyPairIds{},
				Quantity: aws.Int32(0),
			},
		}
		target := testDistributionConfigNullModel(ctx)
		target.ActiveTrustedKeyGroups = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &activeTrustedKeyGroupsModel{
			Enabled: types.BoolValue(true),
			Items:   fwtypes.NewListNestedObjectValueOfNull[kgKeyPairIDsModel](ctx),
		})
		want := testDistributionConfigNullModel(ctx)
		testFlatten(ctx, t, api, &target, &want)
	})
}

// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package flex

// Tests AutoFlex's Expand/Flatten of AWS API XML wrappers (Items/Quantity).

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/hashicorp/terraform-plugin-framework/types"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
)

// AWS SDK types that mirror CloudFront function association patterns
type FunctionAssociation struct {
	EventType   string  `json:"EventType"`
	FunctionARN *string `json:"FunctionARN"`
}

type FunctionAssociations struct {
	Items    []FunctionAssociation `json:"Items"`
	Quantity *int32                `json:"Quantity"`
}

// Terraform model types
type FunctionAssociationTF struct {
	EventType   types.String `tfsdk:"event_type"`
	FunctionARN types.String `tfsdk:"function_arn"`
}

type DistributionConfigTF struct {
	FunctionAssociations fwtypes.SetNestedObjectValueOf[FunctionAssociationTF] `tfsdk:"function_associations" autoflex:",xmlwrapper=Items"`
}

type DistributionConfigAWS struct {
	FunctionAssociations *FunctionAssociations
}

func TestExpandXMLWrapper(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	testCases := autoFlexTestCases{
		"valid function associations": {
			Source: DistributionConfigTF{
				FunctionAssociations: fwtypes.NewSetNestedObjectValueOfSliceMust(
					ctx,
					[]*FunctionAssociationTF{
						{
							EventType:   types.StringValue("viewer-request"),
							FunctionARN: types.StringValue("arn:aws:cloudfront::123456789012:function/test-function-1"),
						},
						{
							EventType:   types.StringValue("viewer-response"),
							FunctionARN: types.StringValue("arn:aws:cloudfront::123456789012:function/test-function-2"),
						},
					},
				),
			},
			Target: &DistributionConfigAWS{},
			WantTarget: &DistributionConfigAWS{
				FunctionAssociations: &FunctionAssociations{
					Quantity: aws.Int32(2),
					Items: []FunctionAssociation{
						{
							EventType:   "viewer-request",
							FunctionARN: aws.String("arn:aws:cloudfront::123456789012:function/test-function-1"),
						},
						{
							EventType:   "viewer-response",
							FunctionARN: aws.String("arn:aws:cloudfront::123456789012:function/test-function-2"),
						},
					},
				},
			},
		},
		"empty function associations": {
			Source: DistributionConfigTF{
				FunctionAssociations: fwtypes.NewSetNestedObjectValueOfSliceMust(
					ctx,
					[]*FunctionAssociationTF{},
				),
			},
			Target: &DistributionConfigAWS{},
			WantTarget: &DistributionConfigAWS{
				FunctionAssociations: &FunctionAssociations{
					Quantity: aws.Int32(0),
					Items:    []FunctionAssociation{},
				},
			},
		},
		"single function association": {
			Source: DistributionConfigTF{
				FunctionAssociations: fwtypes.NewSetNestedObjectValueOfSliceMust(
					ctx,
					[]*FunctionAssociationTF{
						{
							EventType:   types.StringValue("origin-request"),
							FunctionARN: types.StringValue("arn:aws:cloudfront::123456789012:function/origin-function"),
						},
					},
				),
			},
			Target: &DistributionConfigAWS{},
			WantTarget: &DistributionConfigAWS{
				FunctionAssociations: &FunctionAssociations{
					Quantity: aws.Int32(1),
					Items: []FunctionAssociation{
						{
							EventType:   "origin-request",
							FunctionARN: aws.String("arn:aws:cloudfront::123456789012:function/origin-function"),
						},
					},
				},
			},
		},
	}

	runAutoExpandTestCases(t, testCases, runChecks{})
}

// Test XML wrapper expansion for direct struct (not pointer to struct)
type DirectXMLWrapper struct {
	Items    []string
	Quantity *int32
}

type DirectWrapperTF struct {
	Items fwtypes.SetValueOf[types.String] `tfsdk:"items" autoflex:",xmlwrapper=items"`
}

type DirectWrapperAWS struct {
	Items DirectXMLWrapper
}

type FunctionAssociationsTF struct {
	Items    fwtypes.ListNestedObjectValueOf[FunctionAssociationTF] `tfsdk:"items"`
	Quantity types.Int64                                            `tfsdk:"quantity"`
}

type DistributionConfigTFNoXMLWrapper struct {
	FunctionAssociations fwtypes.ListNestedObjectValueOf[FunctionAssociationsTF] `tfsdk:"function_associations"`
}

func TestExpandNoXMLWrapper(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	testCases := autoFlexTestCases{
		"valid function associations": {
			Source: DistributionConfigTFNoXMLWrapper{
				FunctionAssociations: fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &FunctionAssociationsTF{
					Items: fwtypes.NewListNestedObjectValueOfSliceMust(
						ctx,
						[]*FunctionAssociationTF{
							{
								EventType:   types.StringValue("viewer-request"),
								FunctionARN: types.StringValue("arn:aws:cloudfront::123456789012:function/test-function-1"),
							},
							{
								EventType:   types.StringValue("viewer-response"),
								FunctionARN: types.StringValue("arn:aws:cloudfront::123456789012:function/test-function-2"),
							},
						},
					),
					Quantity: types.Int64Value(2),
				}),
			},
			Target: &DistributionConfigAWS{},
			WantTarget: &DistributionConfigAWS{
				FunctionAssociations: &FunctionAssociations{
					Quantity: aws.Int32(2),
					Items: []FunctionAssociation{
						{
							EventType:   "viewer-request",
							FunctionARN: aws.String("arn:aws:cloudfront::123456789012:function/test-function-1"),
						},
						{
							EventType:   "viewer-response",
							FunctionARN: aws.String("arn:aws:cloudfront::123456789012:function/test-function-2"),
						},
					},
				},
			},
		},
	}

	runAutoExpandTestCases(t, testCases, runChecks{})
}

func TestFlattenNoXMLWrapper(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	testCases := autoFlexTestCases{
		"complex type - function associations": {
			Source: DistributionConfigAWS{
				FunctionAssociations: &FunctionAssociations{
					Quantity: aws.Int32(2),
					Items: []FunctionAssociation{
						{
							EventType:   "viewer-request",
							FunctionARN: aws.String("arn:aws:cloudfront::123456789012:function/test-function-1"),
						},
						{
							EventType:   "viewer-response",
							FunctionARN: aws.String("arn:aws:cloudfront::123456789012:function/test-function-2"),
						},
					},
				},
			},
			// 	Items: []FunctionAssociation{
			// 		{
			// 			EventType:   "viewer-request",
			// 			FunctionARN: aws.String("arn:aws:cloudfront::123456789012:function/example-function"),
			// 		},
			// 		{
			// 			EventType:   "viewer-response",
			// 			FunctionARN: aws.String("arn:aws:cloudfront::123456789012:function/another-function"),
			// 		},
			// 	},
			// 	Quantity: aws.Int32(2),
			// },
			Target: &DistributionConfigTFNoXMLWrapper{},
			WantTarget: &DistributionConfigTFNoXMLWrapper{
				FunctionAssociations: fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &FunctionAssociationsTF{
					Items: fwtypes.NewListNestedObjectValueOfSliceMust(ctx, []*FunctionAssociationTF{
						{
							EventType:   types.StringValue("viewer-request"),
							FunctionARN: types.StringValue("arn:aws:cloudfront::123456789012:function/test-function-1"),
						},
						{
							EventType:   types.StringValue("viewer-response"),
							FunctionARN: types.StringValue("arn:aws:cloudfront::123456789012:function/test-function-2"),
						},
					}),
					Quantity: types.Int64Value(2),
				}),
			},
		},
	}

	runAutoFlattenTestCases(t, testCases, runChecks{})
}

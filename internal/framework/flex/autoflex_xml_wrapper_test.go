// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// XML Wrapper Compatibility Tests
//
// These tests validate AutoFlex handling of AWS XML wrapper patterns commonly found in CloudFront APIs.
// XML wrappers are 3-field structs that encapsulate collections for XML serialization.
//
// ## Rule 1: Wrapper contains only Items/Quantity
//   AWS: {Items: []T, Quantity: *int32}
//
//   Scalar elements ([]string, []enum):
//     Terraform: SetAttribute or ListAttribute
//     Example: origin_ssl_protocols = ["TLSv1.2", "TLSv1.3"]
//
//   Struct elements ([]CustomStruct):
//     Terraform: Repeatable singular blocks (one block per item)
//     Example: lambda_function_association { ... }
//             lambda_function_association { ... }
//
// ## Rule 2: Wrapper contains Items/Quantity + additional fields (e.g., Enabled)
//   AWS: {Items: []T, Quantity: *int32, Enabled: *bool}
//
//   Terraform: Single plural block containing collection + extra fields
//   Example: trusted_signers {
//              items   = ["signer1", "signer2"]
//              enabled = true  # computed from len(items) > 0
//            }
//
// ## Key Behaviors:
// - null/unknown Terraform input → nil AWS pointer (no empty struct creation)
// - empty collection → {Items: [], Quantity: 0, ...}
// - Quantity is always derived from len(Items), never user-specified
// - Expand and flatten must be symmetrical for stable apply/refresh cycles

package flex

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
)

// Test data types for Rule 1 XML wrappers
type testXMLWrapperScalar struct {
	Items    []string
	Quantity *int32
}

// Test int32 slice items (like StatusCodes)
type testXMLWrapperInt32 struct {
	Items    []int32
	Quantity *int32
}

// Test int64 slice items
type testXMLWrapperInt64 struct {
	Items    []int64
	Quantity *int32
}

type testXMLWrapperStruct struct {
	Items    []testStructItem
	Quantity *int32
}

type testStructItem struct {
	Name  *string
	Value *int32
}

type testStructItemModel struct {
	Name  types.String `tfsdk:"name"`
	Value types.Int32  `tfsdk:"value"`
}

// Test Rule 1: XML wrappers with Items/Quantity only (scalar elements)
func TestExpandXMLWrapperRule1ScalarElements(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	testCases := map[string]autoFlexTestCases{
		"TestXMLWrapperScalar": func() autoFlexTestCases {
			type tfModel struct {
				Field fwtypes.SetValueOf[types.String] `tfsdk:"field" autoflex:",xmlwrapper=Items,omitempty"`
			}
			type awsModel struct {
				Field *testXMLWrapperScalar
			}
			return autoFlexTestCases{
				"null set": {
					Source:     &tfModel{Field: fwtypes.NewSetValueOfNull[types.String](ctx)},
					Target:     &awsModel{},
					WantTarget: &awsModel{Field: nil},
				},
				"empty set": {
					Source:     &tfModel{Field: fwtypes.NewSetValueOfMust[types.String](ctx, []attr.Value{})},
					Target:     &awsModel{},
					WantTarget: &awsModel{Field: &testXMLWrapperScalar{Items: []string{}, Quantity: aws.Int32(0)}},
				},
				"single item": {
					Source: &tfModel{Field: fwtypes.NewSetValueOfMust[types.String](ctx, []attr.Value{
						types.StringValue("item1"),
					})},
					Target:     &awsModel{},
					WantTarget: &awsModel{Field: &testXMLWrapperScalar{Items: []string{"item1"}, Quantity: aws.Int32(1)}},
				},
				"multiple items": {
					Source: &tfModel{Field: fwtypes.NewSetValueOfMust[types.String](ctx, []attr.Value{
						types.StringValue("item1"),
						types.StringValue("item2"),
					})},
					Target:     &awsModel{},
					WantTarget: &awsModel{Field: &testXMLWrapperScalar{Items: []string{"item1", "item2"}, Quantity: aws.Int32(2)}},
				},
			}
		}(),
		"TestXMLWrapperInt32": func() autoFlexTestCases {
			type tfModel struct {
				Field fwtypes.SetValueOf[types.Int32] `tfsdk:"field" autoflex:",xmlwrapper=Items"`
			}
			type awsModel struct {
				Field *testXMLWrapperInt32
			}
			return autoFlexTestCases{
				"empty set": {
					Source:     &tfModel{Field: fwtypes.NewSetValueOfMust[types.Int32](ctx, []attr.Value{})},
					Target:     &awsModel{},
					WantTarget: &awsModel{Field: &testXMLWrapperInt32{Items: []int32{}, Quantity: aws.Int32(0)}},
				},
				"single item": {
					Source:     &tfModel{Field: fwtypes.NewSetValueOfMust[types.Int32](ctx, []attr.Value{types.Int32Value(404)})},
					Target:     &awsModel{},
					WantTarget: &awsModel{Field: &testXMLWrapperInt32{Items: []int32{404}, Quantity: aws.Int32(1)}},
				},
			}
		}(),
		"TestXMLWrapperInt64": func() autoFlexTestCases {
			type tfModel struct {
				Field fwtypes.SetValueOf[types.Int64] `tfsdk:"field" autoflex:",xmlwrapper=Items"`
			}
			type awsModel struct {
				Field *testXMLWrapperInt64
			}
			return autoFlexTestCases{
				"empty set": {
					Source:     &tfModel{Field: fwtypes.NewSetValueOfMust[types.Int64](ctx, []attr.Value{})},
					Target:     &awsModel{},
					WantTarget: &awsModel{Field: &testXMLWrapperInt64{Items: []int64{}, Quantity: aws.Int32(0)}},
				},
				"single item": {
					Source:     &tfModel{Field: fwtypes.NewSetValueOfMust[types.Int64](ctx, []attr.Value{types.Int64Value(12345)})},
					Target:     &awsModel{},
					WantTarget: &awsModel{Field: &testXMLWrapperInt64{Items: []int64{12345}, Quantity: aws.Int32(1)}},
				},
			}
		}(),
	}

	for testName, cases := range testCases {
		t.Run(testName, func(t *testing.T) {
			t.Parallel()

			runAutoExpandTestCases(t, cases, runChecks{})
		})
	}
}

// Test Rule 1: XML wrappers with Items/Quantity only (struct elements)
func TestExpandXMLWrapperRule1StructElements(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	type tfModel struct {
		Field fwtypes.SetNestedObjectValueOf[testStructItemModel] `tfsdk:"field" autoflex:",xmlwrapper=Items,omitempty"`
	}
	type awsModel struct {
		Field *testXMLWrapperStruct
	}

	testCases := map[string]autoFlexTestCases{
		"TestXMLWrapperStruct": {
			"null set": {
				Source:     &tfModel{Field: fwtypes.NewSetNestedObjectValueOfNull[testStructItemModel](ctx)},
				Target:     &awsModel{},
				WantTarget: &awsModel{Field: nil},
			},
			"empty set": {
				Source:     &tfModel{Field: fwtypes.NewSetNestedObjectValueOfValueSliceMust(ctx, []testStructItemModel{})},
				Target:     &awsModel{},
				WantTarget: &awsModel{Field: &testXMLWrapperStruct{Items: []testStructItem{}, Quantity: aws.Int32(0)}},
			},
			"single item": {
				Source: &tfModel{Field: fwtypes.NewSetNestedObjectValueOfValueSliceMust(ctx, []testStructItemModel{
					{
						Name:  types.StringValue("test"),
						Value: types.Int32Value(42),
					},
				})},
				Target: &awsModel{},
				WantTarget: &awsModel{Field: &testXMLWrapperStruct{
					Items: []testStructItem{
						{
							Name:  aws.String("test"),
							Value: aws.Int32(42),
						},
					},
					Quantity: aws.Int32(1),
				}},
			},
		},
	}

	for testName, cases := range testCases {
		t.Run(testName, func(t *testing.T) {
			t.Parallel()

			runAutoExpandTestCases(t, cases, runChecks{})
		})
	}
}

// Test Rule 1 Flatten: XML wrappers with Items/Quantity only (scalar elements)
func TestFlattenXMLWrapperRule1ScalarElements(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	// Source struct containing XML wrapper
	type sourceStruct struct {
		XMLWrapper *testXMLWrapperScalar
	}

	// Target struct containing collection
	type targetStruct struct {
		XMLWrapper fwtypes.SetValueOf[types.String] `autoflex:",xmlwrapper=Items"`
	}

	testCases := map[string]autoFlexTestCases{
		"TestXMLWrapperScalar": {
			"nil source": {
				Source:     &sourceStruct{XMLWrapper: nil},
				Target:     &targetStruct{},
				WantTarget: &targetStruct{XMLWrapper: fwtypes.NewSetValueOfNull[types.String](ctx)},
			},
			"empty items": {
				Source:     &sourceStruct{XMLWrapper: &testXMLWrapperScalar{Items: []string{}, Quantity: aws.Int32(0)}},
				Target:     &targetStruct{},
				WantTarget: &targetStruct{XMLWrapper: fwtypes.NewSetValueOfMust[types.String](ctx, []attr.Value{})},
			},
			"single item": {
				Source:     &sourceStruct{XMLWrapper: &testXMLWrapperScalar{Items: []string{"item1"}, Quantity: aws.Int32(1)}},
				Target:     &targetStruct{},
				WantTarget: &targetStruct{XMLWrapper: fwtypes.NewSetValueOfMust[types.String](ctx, []attr.Value{types.StringValue("item1")})},
			},
		},
	}

	for testName, cases := range testCases {
		t.Run(testName, func(t *testing.T) {
			t.Parallel()

			runAutoFlattenTestCases(t, cases, runChecks{})
		})
	}
}

// Test Rule 1 Flatten: XML wrappers with Items/Quantity only (struct elements)
func TestFlattenXMLWrapperRule1StructElements(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	// Source struct containing XML wrapper
	type sourceStruct struct {
		XMLWrapper *testXMLWrapperStruct
	}

	// Target struct containing collection
	type targetStruct struct {
		XMLWrapper fwtypes.SetNestedObjectValueOf[testStructItemModel] `autoflex:",xmlwrapper=Items"`
	}

	testCases := map[string]autoFlexTestCases{
		"TestXMLWrapperStruct": {
			"nil source": {
				Source:     &sourceStruct{XMLWrapper: nil},
				Target:     &targetStruct{},
				WantTarget: &targetStruct{XMLWrapper: fwtypes.NewSetNestedObjectValueOfNull[testStructItemModel](ctx)},
			},
			"empty items": {
				Source:     &sourceStruct{XMLWrapper: &testXMLWrapperStruct{Items: []testStructItem{}, Quantity: aws.Int32(0)}},
				Target:     &targetStruct{},
				WantTarget: &targetStruct{XMLWrapper: fwtypes.NewSetNestedObjectValueOfValueSliceMust(ctx, []testStructItemModel{})},
			},
			"single item": {
				Source: &sourceStruct{
					XMLWrapper: &testXMLWrapperStruct{
						Items: []testStructItem{
							{Name: aws.String("test"), Value: aws.Int32(42)},
						},
						Quantity: aws.Int32(1),
					},
				},
				Target: &targetStruct{},
				WantTarget: &targetStruct{
					XMLWrapper: fwtypes.NewSetNestedObjectValueOfValueSliceMust(ctx, []testStructItemModel{
						{Name: types.StringValue("test"), Value: types.Int32Value(42)},
					}),
				},
			},
		},
	}

	for testName, cases := range testCases {
		t.Run(testName, func(t *testing.T) {
			t.Parallel()

			runAutoFlattenTestCases(t, cases, runChecks{})
		})
	}
}

// Test Rule 1 Symmetry: Verify expand→flatten produces identical results
func TestXMLWrapperRule1Symmetry(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	// Test scalar elements symmetry
	t.Run("ScalarElements", func(t *testing.T) {
		t.Parallel()

		type tfSource struct {
			XMLWrapper fwtypes.SetValueOf[types.String] `tfsdk:"xml_wrapper" autoflex:",xmlwrapper=Items"`
		}

		type awsTarget struct {
			XMLWrapper *testXMLWrapperScalar
		}

		// Original Terraform value
		original := tfSource{
			XMLWrapper: fwtypes.NewSetValueOfMust[types.String](ctx, []attr.Value{
				types.StringValue("item1"),
				types.StringValue("item2"),
			}),
		}

		// Expand: TF → AWS
		var awsStruct awsTarget
		expandDiags := Expand(ctx, original, &awsStruct)
		if expandDiags.HasError() {
			t.Fatalf("Expand failed: %v", expandDiags)
		}

		// Verify expand result
		if awsStruct.XMLWrapper == nil {
			t.Fatal("Expected non-nil XMLWrapper")
		}
		if len(awsStruct.XMLWrapper.Items) != 2 || *awsStruct.XMLWrapper.Quantity != 2 {
			t.Errorf("Expand produced incorrect result: Items=%v, Quantity=%v", awsStruct.XMLWrapper.Items, *awsStruct.XMLWrapper.Quantity)
		}

		// Flatten: AWS → TF
		var targetStruct tfSource
		flattenDiags := Flatten(ctx, &awsStruct, &targetStruct)
		if flattenDiags.HasError() {
			t.Fatalf("Flatten failed: %v", flattenDiags)
		}

		// Verify symmetry: flattened result should match original
		if !original.XMLWrapper.Equal(targetStruct.XMLWrapper) {
			t.Errorf("Symmetry broken: original=%v, flattened=%v", original.XMLWrapper, targetStruct.XMLWrapper)
		}
	})

	// Test struct elements symmetry
	t.Run("StructElements", func(t *testing.T) {
		t.Parallel()

		type tfSource struct {
			XMLWrapper fwtypes.SetNestedObjectValueOf[testStructItemModel] `tfsdk:"xml_wrapper" autoflex:",xmlwrapper=Items"`
		}

		type awsTarget struct {
			XMLWrapper *testXMLWrapperStruct
		}

		// Original Terraform value
		original := tfSource{
			XMLWrapper: fwtypes.NewSetNestedObjectValueOfValueSliceMust(ctx, []testStructItemModel{
				{Name: types.StringValue("test"), Value: types.Int32Value(42)},
			}),
		}

		// Expand: TF → AWS
		var awsStruct awsTarget
		expandDiags := Expand(ctx, original, &awsStruct)
		if expandDiags.HasError() {
			t.Fatalf("Expand failed: %v", expandDiags)
		}

		// Verify expand result
		if awsStruct.XMLWrapper == nil {
			t.Fatal("Expected non-nil XMLWrapper")
		}
		if len(awsStruct.XMLWrapper.Items) != 1 || *awsStruct.XMLWrapper.Quantity != 1 {
			t.Errorf("Expand produced incorrect result: Items=%v, Quantity=%v", awsStruct.XMLWrapper.Items, *awsStruct.XMLWrapper.Quantity)
		}

		// Flatten: AWS → TF
		var targetStruct tfSource
		flattenDiags := Flatten(ctx, &awsStruct, &targetStruct)
		if flattenDiags.HasError() {
			t.Fatalf("Flatten failed: %v", flattenDiags)
		}

		// Verify symmetry: flattened result should match original
		if !original.XMLWrapper.Equal(targetStruct.XMLWrapper) {
			t.Errorf("Symmetry broken: original=%v, flattened=%v", original.XMLWrapper, targetStruct.XMLWrapper)
		}
	})
}

// Test Rule 1: XML wrapper with complex struct items (like Origins)
func TestFlattenXMLWrapperRule1ComplexStructItems(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	// AWS types: Origins with Items/Quantity
	type awsOrigin struct {
		DomainName *string
		Id         *string
	}

	type awsOrigins struct {
		Items    []awsOrigin
		Quantity *int32
	}

	type awsDistributionConfig struct {
		Origins *awsOrigins
		Comment *string
	}

	// Terraform models
	type tfOriginModel struct {
		DomainName types.String `tfsdk:"domain_name"`
		Id         types.String `tfsdk:"id"`
	}

	type tfDistributionModel struct {
		Origin  fwtypes.SetNestedObjectValueOf[tfOriginModel] `tfsdk:"origin" autoflex:",xmlwrapper=Items"`
		Comment types.String                                  `tfsdk:"comment"`
	}

	t.Run("flatten origins", func(t *testing.T) {
		t.Parallel()

		source := &awsDistributionConfig{
			Origins: &awsOrigins{
				Items: []awsOrigin{
					{DomainName: aws.String("example.com"), Id: aws.String("origin1")},
					{DomainName: aws.String("cdn.example.com"), Id: aws.String("origin2")},
				},
				Quantity: aws.Int32(2),
			},
			Comment: aws.String("test distribution"),
		}

		var target tfDistributionModel
		diags := Flatten(ctx, source, &target)

		if diags.HasError() {
			t.Fatalf("Flatten failed: %v", diags)
		}

		if target.Origin.IsNull() {
			t.Fatal("Expected non-null origin set")
		}

		elements := target.Origin.Elements()
		if len(elements) != 2 {
			t.Errorf("Expected 2 origins, got %d", len(elements))
		}
	})
}

// Declared at package level: function-local types renumber the local type names
// recorded in other tests' golden files.
type awsEnumPointerWrapper struct {
	Items    []*testEnum
	Quantity *int32
}

type awsEnumPointerWrapperModel struct {
	Wrapper *awsEnumPointerWrapper
}

type tfEnumPointerWrapperModel struct {
	Wrapper fwtypes.ListValueOf[fwtypes.StringEnum[testEnum]] `autoflex:",xmlwrapper=Items"`
}

func TestXMLWrapperItemElements(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	enums := fwtypes.NewListValueOfMust[fwtypes.StringEnum[testEnum]](ctx, []attr.Value{fwtypes.StringEnumValue(testEnumList)})

	t.Run("pointer enum items", func(t *testing.T) {
		t.Parallel()

		var got tfEnumPointerWrapperModel
		diags := Flatten(ctx, awsEnumPointerWrapperModel{Wrapper: &awsEnumPointerWrapper{Items: []*testEnum{nil, new(testEnumList)}, Quantity: aws.Int32(2)}}, &got)
		if diags.HasError() {
			t.Fatalf("Flatten: %v", diags)
		}
		if !got.Wrapper.Equal(enums) {
			t.Errorf("got %s, want %s", got.Wrapper, enums)
		}

		var expanded awsEnumPointerWrapperModel
		diags = Expand(ctx, got, &expanded)
		if diags.HasError() {
			t.Fatalf("Expand: %v", diags)
		}
		want := awsEnumPointerWrapperModel{Wrapper: &awsEnumPointerWrapper{Items: []*testEnum{new(testEnumList)}, Quantity: aws.Int32(1)}}
		if diff := cmp.Diff(expanded, want); diff != "" {
			t.Errorf("unexpected diff (+want, -got): %s", diff)
		}
	})

	t.Run("unknown", func(t *testing.T) {
		t.Parallel()

		var expanded awsEnumPointerWrapperModel
		diags := Expand(ctx, tfEnumPointerWrapperModel{Wrapper: fwtypes.NewListValueOfUnknown[fwtypes.StringEnum[testEnum]](ctx)}, &expanded)
		if diags.HasError() {
			t.Fatalf("Expand: %v", diags)
		}
		want := awsEnumPointerWrapperModel{Wrapper: &awsEnumPointerWrapper{Items: []*testEnum{new(testEnumList)}[:0], Quantity: aws.Int32(0)}}
		if diff := cmp.Diff(expanded, want); diff != "" {
			t.Errorf("unexpected diff (+want, -got): %s", diff)
		}
	})
}

// Test that structs with Items/Quantity but NO xmlwrapper tag are NOT treated as XML wrappers
func TestExpandNoXMLWrapperTag(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	// AWS types
	type awsFunctionAssociation struct {
		FunctionArn *string
		EventType   string
	}

	type awsFunctionAssociations struct {
		Items    []awsFunctionAssociation
		Quantity *int32
	}

	// Terraform types (NO xmlwrapper tag)
	type tfFunctionAssociation struct {
		EventType   types.String `tfsdk:"event_type"`
		FunctionArn types.String `tfsdk:"function_arn"`
	}

	type tfFunctionAssociations struct {
		Items    fwtypes.ListNestedObjectValueOf[tfFunctionAssociation] `tfsdk:"items"`
		Quantity types.Int64                                            `tfsdk:"quantity"`
	}

	// Source with nested struct containing Items/Quantity
	source := tfFunctionAssociations{
		Items: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfFunctionAssociation{
			{
				EventType:   types.StringValue("viewer-request"),
				FunctionArn: types.StringValue("arn:aws:cloudfront::123456789012:function/test-1"),
			},
		}),
		Quantity: types.Int64Value(1),
	}

	var target awsFunctionAssociations
	diags := Expand(ctx, source, &target)

	if diags.HasError() {
		t.Fatalf("Expand failed: %v", diags)
	}

	// Without xmlwrapper tag, should map fields directly (not treat as wrapper)
	if len(target.Items) != 1 {
		t.Errorf("Expected 1 item, got %d", len(target.Items))
	}
	if target.Quantity == nil || *target.Quantity != 1 {
		t.Errorf("Expected Quantity=1, got %v", target.Quantity)
	}
}

func TestFlattenNoXMLWrapperTag(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	// AWS types
	type awsFunctionAssociation struct {
		FunctionArn *string
		EventType   string
	}

	type awsFunctionAssociations struct {
		Items    []awsFunctionAssociation
		Quantity *int32
	}

	// Terraform types (NO xmlwrapper tag)
	type tfFunctionAssociation struct {
		EventType   types.String `tfsdk:"event_type"`
		FunctionArn types.String `tfsdk:"function_arn"`
	}

	type tfFunctionAssociations struct {
		Items    fwtypes.ListNestedObjectValueOf[tfFunctionAssociation] `tfsdk:"items"`
		Quantity types.Int64                                            `tfsdk:"quantity"`
	}

	source := awsFunctionAssociations{
		Quantity: aws.Int32(1),
		Items: []awsFunctionAssociation{
			{
				EventType:   "viewer-request",
				FunctionArn: aws.String("arn:aws:cloudfront::123456789012:function/test-1"),
			},
		},
	}

	var target tfFunctionAssociations
	diags := Flatten(ctx, source, &target)

	if diags.HasError() {
		t.Fatalf("Flatten failed: %v", diags)
	}

	// Without xmlwrapper tag, should map fields directly (not treat as wrapper)
	if target.Items.IsNull() {
		t.Error("Expected non-null Items")
	}
	if target.Quantity.IsNull() || target.Quantity.ValueInt64() != 1 {
		t.Errorf("Expected Quantity=1, got %v", target.Quantity)
	}
}

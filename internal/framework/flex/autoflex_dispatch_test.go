// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package flex

// Verifies dispatcher selection (Expander/TypedExpander/Interface/Flattener/TypedFlattener),
// enforces interface contracts, and snapshots trace logging—behavior/routing focus, not data
// mapping.
//
// This test file uses golden snapshots for log verification. These can be found in
// testdata/autoflex/dispatch/*.golden

import (
	"context"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
)

type tfListNestedObject[T any] struct {
	Field1 fwtypes.ListNestedObjectValueOf[T] `tfsdk:"field1"`
}

type tfSetNestedObject[T any] struct {
	Field1 fwtypes.SetNestedObjectValueOf[T] `tfsdk:"field1"`
}

type tfObjectValue[T any] struct {
	Field1 fwtypes.ObjectValueOf[T] `tfsdk:"field1"`
}

type tfInterfaceFlexer struct {
	Impl fwtypes.ListNestedObjectValueOf[tfImpl] `tfsdk:"impl"`
}

type tfImpl struct {
	ImplField1 types.String `tfsdk:"impl_field1"`
}

var (
	_ Expander  = tfInterfaceFlexer{}
	_ Flattener = &tfInterfaceFlexer{}
)

func (t tfInterfaceFlexer) Expand(ctx context.Context) (any, diag.Diagnostics) {
	var v awsInterfaceInterface
	switch {
	case !t.Impl.IsNull():
		data, _ := t.Impl.ToPtr(ctx)
		v = &awsInterfaceInterfaceImpl{
			Value: awsInterfaceInterfaceImplValue{
				ImplField1: StringValueFromFramework(ctx, data.ImplField1),
			},
		}
	}

	return v, nil
}

func (t *tfInterfaceFlexer) Flatten(ctx context.Context, v any) (diags diag.Diagnostics) {
	switch val := v.(type) {
	case awsInterfaceInterfaceImpl:
		data := tfImpl{
			ImplField1: StringValueToFramework(ctx, val.Value.ImplField1),
		}
		t.Impl = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &data)

		// awsInterfaceInterfaceUnmappedImpl is intentionally not mapped
	}

	return diags
}

type tfInterfaceIncompatibleExpander struct {
	Field1 types.String `tfsdk:"field1"`
}

var _ Expander = tfInterfaceIncompatibleExpander{}

func (t tfInterfaceIncompatibleExpander) Expand(ctx context.Context) (any, diag.Diagnostics) {
	return &awsInterfaceIncompatibleImpl{
		AWSField: StringValueFromFramework(ctx, t.Field1),
	}, nil
}

type awsInterfaceIncompatibleImpl struct {
	AWSField string
}

type awsInterfaceSingle struct {
	Field1 awsInterfaceInterface
}

type awsInterfaceSlice struct {
	Field1 []awsInterfaceInterface
}

type awsInterfaceInterface interface {
	isAWSInterfaceInterface()
}

type awsInterfaceInterfaceImpl struct {
	Value awsInterfaceInterfaceImplValue
}

type awsInterfaceInterfaceImplValue struct {
	ImplField1 string
}

var _ awsInterfaceInterface = &awsInterfaceInterfaceImpl{}

func (t *awsInterfaceInterfaceImpl) isAWSInterfaceInterface() {} // nosemgrep:ci.aws-in-func-name

// awsInterfaceInterfaceUnmappedImpl should not be mapped in tfInterfaceFlexer's Flatten function
// to simulate silently ignoring cases, such as unrecognized tagged union types.
type awsInterfaceInterfaceUnmappedImpl struct {
	Value awsInterfaceInterfaceUnmappedImplValue
}

var _ awsInterfaceInterface = &awsInterfaceInterfaceUnmappedImpl{}

func (t *awsInterfaceInterfaceUnmappedImpl) isAWSInterfaceInterface() {} // nosemgrep:ci.aws-in-func-name

type awsInterfaceInterfaceUnmappedImplValue struct {
	UnmappedField1 string
}

type tfFlexer struct {
	Field1 types.String `tfsdk:"field1"`
}

var (
	_ Expander  = tfFlexer{}
	_ Flattener = &tfFlexer{}
)

func (t tfFlexer) Expand(ctx context.Context) (any, diag.Diagnostics) {
	return &awsExpander{
		AWSField: StringValueFromFramework(ctx, t.Field1),
	}, nil
}

func (t *tfFlexer) Flatten(ctx context.Context, v any) (diags diag.Diagnostics) {
	switch val := v.(type) {
	case awsExpander:
		t.Field1 = StringValueToFramework(ctx, val.AWSField)
		return diags

	case *awsExpander:
		if val != nil {
			t.Field1 = StringValueToFramework(ctx, val.AWSField)
		} else {
			t.Field1 = types.StringNull()
		}
		return diags

	default:
		return diags
	}
}

type tfExpanderListNestedObject tfListNestedObject[tfFlexer]

type tfExpanderSetNestedObject tfSetNestedObject[tfFlexer]

type tfExpanderObjectValue tfObjectValue[tfFlexer]

type tfTypedExpanderListNestedObject tfListNestedObject[tfTypedExpander]

type tfTypedExpanderSetNestedObject tfSetNestedObject[tfTypedExpander]

type tfTypedExpanderObjectValue tfObjectValue[tfTypedExpander]

type tfExpanderToString struct {
	Field1 types.String `tfsdk:"field1"`
}

var _ Expander = tfExpanderToString{}

func (t tfExpanderToString) Expand(ctx context.Context) (any, diag.Diagnostics) {
	return StringValueFromFramework(ctx, t.Field1), nil
}

type tfExpanderToNil struct {
	Field1 types.String `tfsdk:"field1"`
}

var _ Expander = tfExpanderToNil{}

func (t tfExpanderToNil) Expand(ctx context.Context) (any, diag.Diagnostics) {
	return nil, nil
}

type tfTypedExpander struct {
	Field1 types.String `tfsdk:"field1"`
}

var _ TypedExpander = tfTypedExpander{}

func (t tfTypedExpander) ExpandTo(ctx context.Context, targetType reflect.Type) (any, diag.Diagnostics) {
	return &awsExpander{
		AWSField: StringValueFromFramework(ctx, t.Field1),
	}, nil
}

type tfTypedExpanderToNil struct {
	Field1 types.String `tfsdk:"field1"`
}

var _ TypedExpander = tfTypedExpanderToNil{}

func (t tfTypedExpanderToNil) ExpandTo(ctx context.Context, targetType reflect.Type) (any, diag.Diagnostics) {
	return nil, nil
}

type tfInterfaceTypedExpander struct {
	Impl fwtypes.ListNestedObjectValueOf[tfImpl] `tfsdk:"impl"`
}

var _ TypedExpander = tfInterfaceTypedExpander{}

func (t tfInterfaceTypedExpander) ExpandTo(ctx context.Context, targetType reflect.Type) (any, diag.Diagnostics) {
	switch targetType {
	case reflect.TypeFor[awsInterfaceInterface]():
		var v awsInterfaceInterface
		switch {
		case !t.Impl.IsNull():
			data, _ := t.Impl.ToPtr(ctx)
			v = &awsInterfaceInterfaceImpl{
				Value: awsInterfaceInterfaceImplValue{
					ImplField1: StringValueFromFramework(ctx, data.ImplField1),
				},
			}
		}
		return v, nil
	}

	return nil, nil
}

type tfInterfaceIncompatibleTypedExpander struct {
	Field1 types.String `tfsdk:"field1"`
}

var _ TypedExpander = tfInterfaceIncompatibleTypedExpander{}

func (t tfInterfaceIncompatibleTypedExpander) ExpandTo(ctx context.Context, targetType reflect.Type) (any, diag.Diagnostics) {
	return &awsInterfaceIncompatibleImpl{
		AWSField: StringValueFromFramework(ctx, t.Field1),
	}, nil
}

type awsExpander struct {
	AWSField string
}

type awsExpanderIncompatible struct {
	Incompatible int
}

type awsExpanderSingleStruct struct {
	Field1 awsExpander
}

type awsExpanderSinglePtr struct {
	Field1 *awsExpander
}

type awsExpanderStructSlice struct {
	Field1 []awsExpander
}

type awsExpanderPtrSlice struct {
	Field1 []*awsExpander
}

func TestExpandLogging_collections(t *testing.T) {
	t.Parallel()

	testCases := autoFlexTestCases{
		"Collection of primitive types Source and slice or map of primtive types Target": {
			Source: &tfCollectionsOfPrimitiveElements{
				Field1: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("a"),
					types.StringValue("b"),
				}),
				Field2: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("a"),
					types.StringValue("b"),
				}),
				Field3: types.SetValueMust(types.StringType, []attr.Value{
					types.StringValue("a"),
					types.StringValue("b"),
				}),
				Field4: types.SetValueMust(types.StringType, []attr.Value{
					types.StringValue("a"),
					types.StringValue("b"),
				}),
				Field5: types.MapValueMust(types.StringType, map[string]attr.Value{
					"A": types.StringValue("a"),
					"B": types.StringValue("b"),
				}),
				Field6: types.MapValueMust(types.StringType, map[string]attr.Value{
					"A": types.StringValue("a"),
					"B": types.StringValue("b"),
				}),
			},
			Target: &awsCollectionsOfPrimitiveElements{},
			WantTarget: &awsCollectionsOfPrimitiveElements{
				Field1: []string{"a", "b"},
				Field2: aws.StringSlice([]string{"a", "b"}),
				Field3: []string{"a", "b"},
				Field4: aws.StringSlice([]string{"a", "b"}),
				Field5: map[string]string{"A": "a", "B": "b"},
				Field6: aws.StringMap(map[string]string{"A": "a", "B": "b"}),
			},
		},
	}

	runAutoExpandTestCases(t, testCases, runChecks{})
}

func TestExpandInterfaceContract(t *testing.T) {
	t.Parallel()

	testCases := autoFlexTestCases{
		"source field does not implement attr.Value Source": {
			Source:        &awsSingleStringValue{Field1: "a"},
			Target:        &awsSingleStringValue{},
			ExpectedDiags: diagAF[string](diagExpandingSourceDoesNotImplementAttrValue),
		},
	}

	runAutoExpandTestCases(t, testCases, runChecks{})
}

func TestExpandExpander(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	testCases := autoFlexTestCases{
		"top level struct Target": {
			Source: tfFlexer{
				Field1: types.StringValue("value1"),
			},
			Target: &awsExpander{},
			WantTarget: &awsExpander{
				AWSField: "value1",
			},
		},
		"top level string Target": {
			Source: tfExpanderToString{
				Field1: types.StringValue("value1"),
			},
			Target:     aws.String(""),
			WantTarget: aws.String("value1"),
		},
		"top level incompatible struct Target": {
			Source: tfFlexer{
				Field1: types.StringValue("value1"),
			},
			Target:        &awsExpanderIncompatible{},
			ExpectedDiags: diagAF2[awsExpander, awsExpanderIncompatible](diagCannotBeAssigned),
		},
		"top level expands to nil": {
			Source: tfExpanderToNil{
				Field1: types.StringValue("value1"),
			},
			Target:        &awsExpander{},
			ExpectedDiags: diagAF[tfExpanderToNil](diagExpandsToNil),
		},
		"top level incompatible non-struct Target": {
			Source: tfExpanderToString{
				Field1: types.StringValue("value1"),
			},
			Target:        aws.Int64(0),
			ExpectedDiags: diagAF2[string, int64](diagCannotBeAssigned),
		},
		"single list Source and single struct Target": {
			Source: tfExpanderListNestedObject{
				Field1: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfFlexer{
					{
						Field1: types.StringValue("value1"),
					},
				}),
			},
			Target: &awsExpanderSingleStruct{},
			WantTarget: &awsExpanderSingleStruct{
				Field1: awsExpander{
					AWSField: "value1",
				},
			},
		},
		"single set Source and single struct Target": {
			Source: tfExpanderSetNestedObject{
				Field1: fwtypes.NewSetNestedObjectValueOfValueSliceMust(ctx, []tfFlexer{
					{
						Field1: types.StringValue("value1"),
					},
				}),
			},
			Target: &awsExpanderSingleStruct{},
			WantTarget: &awsExpanderSingleStruct{
				Field1: awsExpander{
					AWSField: "value1",
				},
			},
		},
		"single list Source and single *struct Target": {
			Source: tfExpanderListNestedObject{
				Field1: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfFlexer{
					{
						Field1: types.StringValue("value1"),
					},
				}),
			},
			Target: &awsExpanderSinglePtr{},
			WantTarget: &awsExpanderSinglePtr{
				Field1: &awsExpander{
					AWSField: "value1",
				},
			},
		},
		"single set Source and single *struct Target": {
			Source: tfExpanderSetNestedObject{
				Field1: fwtypes.NewSetNestedObjectValueOfValueSliceMust(ctx, []tfFlexer{
					{
						Field1: types.StringValue("value1"),
					},
				}),
			},
			Target: &awsExpanderSinglePtr{},
			WantTarget: &awsExpanderSinglePtr{
				Field1: &awsExpander{
					AWSField: "value1",
				},
			},
		},
		"empty list Source and empty struct Target": {
			Source: tfExpanderListNestedObject{
				Field1: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfFlexer{}),
			},
			Target: &awsExpanderStructSlice{},
			WantTarget: &awsExpanderStructSlice{
				Field1: []awsExpander{},
			},
		},
		"non-empty list Source and non-empty struct Target": {
			Source: tfExpanderListNestedObject{
				Field1: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfFlexer{
					{
						Field1: types.StringValue("value1"),
					},
					{
						Field1: types.StringValue("value2"),
					},
				}),
			},
			Target: &awsExpanderStructSlice{},
			WantTarget: &awsExpanderStructSlice{
				Field1: []awsExpander{
					{
						AWSField: "value1",
					},
					{
						AWSField: "value2",
					},
				},
			},
		},
		"empty list Source and empty *struct Target": {
			Source: tfExpanderListNestedObject{
				Field1: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfFlexer{}),
			},
			Target: &awsExpanderPtrSlice{},
			WantTarget: &awsExpanderPtrSlice{
				Field1: []*awsExpander{},
			},
		},
		"non-empty list Source and non-empty *struct Target": {
			Source: tfExpanderListNestedObject{
				Field1: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfFlexer{
					{
						Field1: types.StringValue("value1"),
					},
					{
						Field1: types.StringValue("value2"),
					},
				}),
			},
			Target: &awsExpanderPtrSlice{},
			WantTarget: &awsExpanderPtrSlice{
				Field1: []*awsExpander{
					{
						AWSField: "value1",
					},
					{
						AWSField: "value2",
					},
				},
			},
		},
		"empty set Source and empty struct Target": {
			Source: tfExpanderSetNestedObject{
				Field1: fwtypes.NewSetNestedObjectValueOfValueSliceMust(ctx, []tfFlexer{}),
			},
			Target: &awsExpanderStructSlice{},
			WantTarget: &awsExpanderStructSlice{
				Field1: []awsExpander{},
			},
		},
		"non-empty set Source and non-empty struct Target": {
			Source: tfExpanderSetNestedObject{
				Field1: fwtypes.NewSetNestedObjectValueOfValueSliceMust(ctx, []tfFlexer{
					{
						Field1: types.StringValue("value1"),
					},
					{
						Field1: types.StringValue("value2"),
					},
				}),
			},
			Target: &awsExpanderStructSlice{},
			WantTarget: &awsExpanderStructSlice{
				Field1: []awsExpander{
					{
						AWSField: "value1",
					},
					{
						AWSField: "value2",
					},
				},
			},
		},
		"empty set Source and empty *struct Target": {
			Source: tfExpanderSetNestedObject{
				Field1: fwtypes.NewSetNestedObjectValueOfValueSliceMust(ctx, []tfFlexer{}),
			},
			Target: &awsExpanderPtrSlice{},
			WantTarget: &awsExpanderPtrSlice{
				Field1: []*awsExpander{},
			},
		},
		"non-empty set Source and non-empty *struct Target": {
			Source: tfExpanderSetNestedObject{
				Field1: fwtypes.NewSetNestedObjectValueOfValueSliceMust(ctx, []tfFlexer{
					{
						Field1: types.StringValue("value1"),
					},
					{
						Field1: types.StringValue("value2"),
					},
				}),
			},
			Target: &awsExpanderPtrSlice{},
			WantTarget: &awsExpanderPtrSlice{
				Field1: []*awsExpander{
					{
						AWSField: "value1",
					},
					{
						AWSField: "value2",
					},
				},
			},
		},
		"object value Source and struct Target": {
			Source: tfExpanderObjectValue{
				Field1: fwtypes.NewObjectValueOfMust(ctx, &tfFlexer{
					Field1: types.StringValue("value1"),
				}),
			},
			Target: &awsExpanderSingleStruct{},
			WantTarget: &awsExpanderSingleStruct{
				Field1: awsExpander{
					AWSField: "value1",
				},
			},
		},
		"object value Source and *struct Target": {
			Source: tfExpanderObjectValue{
				Field1: fwtypes.NewObjectValueOfMust(ctx, &tfFlexer{
					Field1: types.StringValue("value1"),
				}),
			},
			Target: &awsExpanderSinglePtr{},
			WantTarget: &awsExpanderSinglePtr{
				Field1: &awsExpander{
					AWSField: "value1",
				},
			},
		},
	}
	runAutoExpandTestCases(t, testCases, runChecks{})
}

func testFlexAWSInterfaceInterfacePtr(v awsInterfaceInterface) *awsInterfaceInterface { // nosemgrep:ci.aws-in-func-name
	return new(v)
}

func TestExpandInterface(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	var targetInterface awsInterfaceInterface

	testCases := autoFlexTestCases{
		"top level": {
			Source: tfInterfaceFlexer{
				Impl: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfImpl{
					{
						ImplField1: types.StringValue("value1"),
					},
				}),
			},
			Target: &targetInterface,
			WantTarget: testFlexAWSInterfaceInterfacePtr(&awsInterfaceInterfaceImpl{
				Value: awsInterfaceInterfaceImplValue{
					ImplField1: "value1",
				},
			}),
		},
		"top level return value does not implement target interface": {
			Source: tfInterfaceIncompatibleExpander{
				Field1: types.StringValue("value1"),
			},
			Target:        &targetInterface,
			ExpectedDiags: diagAF2[*awsInterfaceIncompatibleImpl, awsInterfaceInterface](diagExpandedTypeDoesNotImplement),
		},
		"single list Source and single interface Target": {
			Source: tfListNestedObject[tfInterfaceFlexer]{
				Field1: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfInterfaceFlexer{
					{
						Impl: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfImpl{
							{
								ImplField1: types.StringValue("value1"),
							},
						}),
					},
				}),
			},
			Target: &awsInterfaceSingle{},
			WantTarget: &awsInterfaceSingle{
				Field1: &awsInterfaceInterfaceImpl{
					Value: awsInterfaceInterfaceImplValue{
						ImplField1: "value1",
					},
				},
			},
		},
		"single list non-Expander Source and single interface Target": {
			Source: tfListNestedObject[tfSingleStringField]{
				Field1: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfSingleStringField{
					{
						Field1: types.StringValue("value1"),
					},
				}),
			},
			Target: &awsInterfaceSingle{},
			WantTarget: &awsInterfaceSingle{
				Field1: nil,
			},
		},
		"single set Source and single interface Target": {
			Source: tfSetNestedObject[tfInterfaceFlexer]{
				Field1: fwtypes.NewSetNestedObjectValueOfValueSliceMust(ctx, []tfInterfaceFlexer{
					{
						Impl: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfImpl{
							{
								ImplField1: types.StringValue("value1"),
							},
						}),
					},
				}),
			},
			Target: &awsInterfaceSingle{},
			WantTarget: &awsInterfaceSingle{
				Field1: &awsInterfaceInterfaceImpl{
					Value: awsInterfaceInterfaceImplValue{
						ImplField1: "value1",
					},
				},
			},
		},
		"empty list Source and empty interface Target": {
			Source: tfListNestedObject[tfInterfaceFlexer]{
				Field1: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfInterfaceFlexer{}),
			},
			Target: &awsInterfaceSlice{},
			WantTarget: &awsInterfaceSlice{
				Field1: []awsInterfaceInterface{},
			},
		},
		"non-empty list Source and non-empty interface Target": {
			Source: tfListNestedObject[tfInterfaceFlexer]{
				Field1: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfInterfaceFlexer{
					{
						Impl: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfImpl{
							{
								ImplField1: types.StringValue("value1"),
							},
						}),
					},
					{
						Impl: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfImpl{
							{
								ImplField1: types.StringValue("value2"),
							},
						}),
					},
				}),
			},
			Target: &awsInterfaceSlice{},
			WantTarget: &awsInterfaceSlice{
				Field1: []awsInterfaceInterface{
					&awsInterfaceInterfaceImpl{
						Value: awsInterfaceInterfaceImplValue{
							ImplField1: "value1",
						},
					},
					&awsInterfaceInterfaceImpl{
						Value: awsInterfaceInterfaceImplValue{
							ImplField1: "value2",
						},
					},
				},
			},
		},
		"empty set Source and empty interface Target": {
			Source: tfSetNestedObject[tfInterfaceFlexer]{
				Field1: fwtypes.NewSetNestedObjectValueOfValueSliceMust(ctx, []tfInterfaceFlexer{}),
			},
			Target: &awsInterfaceSlice{},
			WantTarget: &awsInterfaceSlice{
				Field1: []awsInterfaceInterface{},
			},
		},
		"non-empty set Source and non-empty interface Target": {
			Source: tfSetNestedObject[tfInterfaceFlexer]{
				Field1: fwtypes.NewSetNestedObjectValueOfValueSliceMust(ctx, []tfInterfaceFlexer{
					{
						Impl: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfImpl{
							{
								ImplField1: types.StringValue("value1"),
							},
						}),
					},
					{
						Impl: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfImpl{
							{
								ImplField1: types.StringValue("value2"),
							},
						}),
					},
				}),
			},
			Target: &awsInterfaceSlice{},
			WantTarget: &awsInterfaceSlice{
				Field1: []awsInterfaceInterface{
					&awsInterfaceInterfaceImpl{
						Value: awsInterfaceInterfaceImplValue{
							ImplField1: "value1",
						},
					},
					&awsInterfaceInterfaceImpl{
						Value: awsInterfaceInterfaceImplValue{
							ImplField1: "value2",
						},
					},
				},
			},
		},
		"object value Source and struct Target": {
			Source: tfObjectValue[tfInterfaceFlexer]{
				Field1: fwtypes.NewObjectValueOfMust(ctx, &tfInterfaceFlexer{
					Impl: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfImpl{
						{
							ImplField1: types.StringValue("value1"),
						},
					}),
				}),
			},
			Target: &awsInterfaceSingle{},
			WantTarget: &awsInterfaceSingle{
				Field1: &awsInterfaceInterfaceImpl{
					Value: awsInterfaceInterfaceImplValue{
						ImplField1: "value1",
					},
				},
			},
		},
	}
	runAutoExpandTestCases(t, testCases, runChecks{})
}

func TestExpandInterfaceTypedExpander(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	var targetInterface awsInterfaceInterface

	testCases := autoFlexTestCases{
		"top level": {
			Source: tfInterfaceTypedExpander{
				Impl: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfImpl{
					{
						ImplField1: types.StringValue("value1"),
					},
				}),
			},
			Target: &targetInterface,
			WantTarget: testFlexAWSInterfaceInterfacePtr(&awsInterfaceInterfaceImpl{
				Value: awsInterfaceInterfaceImplValue{
					ImplField1: "value1",
				},
			}),
		},
		"top level return value does not implement target interface": {
			Source: tfInterfaceIncompatibleTypedExpander{
				Field1: types.StringValue("value1"),
			},
			Target:        &targetInterface,
			ExpectedDiags: diagAF2[*awsInterfaceIncompatibleImpl, awsInterfaceInterface](diagExpandedTypeDoesNotImplement),
		},
		"single list Source and single interface Target": {
			Source: tfListNestedObject[tfInterfaceTypedExpander]{
				Field1: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfInterfaceTypedExpander{
					{
						Impl: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfImpl{
							{
								ImplField1: types.StringValue("value1"),
							},
						}),
					},
				}),
			},
			Target: &awsInterfaceSingle{},
			WantTarget: &awsInterfaceSingle{
				Field1: &awsInterfaceInterfaceImpl{
					Value: awsInterfaceInterfaceImplValue{
						ImplField1: "value1",
					},
				},
			},
		},
		"single list non-Expander Source and single interface Target": {
			Source: tfListNestedObject[tfSingleStringField]{
				Field1: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfSingleStringField{
					{
						Field1: types.StringValue("value1"),
					},
				}),
			},
			Target: &awsInterfaceSingle{},
			WantTarget: &awsInterfaceSingle{
				Field1: nil,
			},
		},
		"single set Source and single interface Target": {
			Source: tfSetNestedObject[tfInterfaceTypedExpander]{
				Field1: fwtypes.NewSetNestedObjectValueOfValueSliceMust(ctx, []tfInterfaceTypedExpander{
					{
						Impl: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfImpl{
							{
								ImplField1: types.StringValue("value1"),
							},
						}),
					},
				}),
			},
			Target: &awsInterfaceSingle{},
			WantTarget: &awsInterfaceSingle{
				Field1: &awsInterfaceInterfaceImpl{
					Value: awsInterfaceInterfaceImplValue{
						ImplField1: "value1",
					},
				},
			},
		},
		"empty list Source and empty interface Target": {
			Source: tfListNestedObject[tfInterfaceTypedExpander]{
				Field1: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfInterfaceTypedExpander{}),
			},
			Target: &awsInterfaceSlice{},
			WantTarget: &awsInterfaceSlice{
				Field1: []awsInterfaceInterface{},
			},
		},
		"non-empty list Source and non-empty interface Target": {
			Source: tfListNestedObject[tfInterfaceTypedExpander]{
				Field1: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfInterfaceTypedExpander{
					{
						Impl: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfImpl{
							{
								ImplField1: types.StringValue("value1"),
							},
						}),
					},
					{
						Impl: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfImpl{
							{
								ImplField1: types.StringValue("value2"),
							},
						}),
					},
				}),
			},
			Target: &awsInterfaceSlice{},
			WantTarget: &awsInterfaceSlice{
				Field1: []awsInterfaceInterface{
					&awsInterfaceInterfaceImpl{
						Value: awsInterfaceInterfaceImplValue{
							ImplField1: "value1",
						},
					},
					&awsInterfaceInterfaceImpl{
						Value: awsInterfaceInterfaceImplValue{
							ImplField1: "value2",
						},
					},
				},
			},
		},
		"empty set Source and empty interface Target": {
			Source: tfSetNestedObject[tfInterfaceTypedExpander]{
				Field1: fwtypes.NewSetNestedObjectValueOfValueSliceMust(ctx, []tfInterfaceTypedExpander{}),
			},
			Target: &awsInterfaceSlice{},
			WantTarget: &awsInterfaceSlice{
				Field1: []awsInterfaceInterface{},
			},
		},
		"non-empty set Source and non-empty interface Target": {
			Source: tfSetNestedObject[tfInterfaceTypedExpander]{
				Field1: fwtypes.NewSetNestedObjectValueOfValueSliceMust(ctx, []tfInterfaceTypedExpander{
					{
						Impl: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfImpl{
							{
								ImplField1: types.StringValue("value1"),
							},
						}),
					},
					{
						Impl: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfImpl{
							{
								ImplField1: types.StringValue("value2"),
							},
						}),
					},
				}),
			},
			Target: &awsInterfaceSlice{},
			WantTarget: &awsInterfaceSlice{
				Field1: []awsInterfaceInterface{
					&awsInterfaceInterfaceImpl{
						Value: awsInterfaceInterfaceImplValue{
							ImplField1: "value1",
						},
					},
					&awsInterfaceInterfaceImpl{
						Value: awsInterfaceInterfaceImplValue{
							ImplField1: "value2",
						},
					},
				},
			},
		},
		"object value Source and struct Target": {
			Source: tfObjectValue[tfInterfaceTypedExpander]{
				Field1: fwtypes.NewObjectValueOfMust(ctx, &tfInterfaceTypedExpander{
					Impl: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfImpl{
						{
							ImplField1: types.StringValue("value1"),
						},
					}),
				}),
			},
			Target: &awsInterfaceSingle{},
			WantTarget: &awsInterfaceSingle{
				Field1: &awsInterfaceInterfaceImpl{
					Value: awsInterfaceInterfaceImplValue{
						ImplField1: "value1",
					},
				},
			},
		},
	}
	runAutoExpandTestCases(t, testCases, runChecks{})
}

func TestExpandTypedExpander(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	testCases := autoFlexTestCases{
		"top level struct Target": {
			Source: tfTypedExpander{
				Field1: types.StringValue("value1"),
			},
			Target: &awsExpander{},
			WantTarget: &awsExpander{
				AWSField: "value1",
			},
		},
		"top level incompatible struct Target": {
			Source: tfTypedExpander{
				Field1: types.StringValue("value1"),
			},
			Target:        &awsExpanderIncompatible{},
			ExpectedDiags: diagAF2[awsExpander, awsExpanderIncompatible](diagCannotBeAssigned),
		},
		"top level expands to nil": {
			Source: tfTypedExpanderToNil{
				Field1: types.StringValue("value1"),
			},
			Target:        &awsExpander{},
			ExpectedDiags: diagAF[tfTypedExpanderToNil](diagExpandsToNil),
		},
		"single list Source and single struct Target": {
			Source: tfTypedExpanderListNestedObject{
				Field1: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfTypedExpander{
					{
						Field1: types.StringValue("value1"),
					},
				}),
			},
			Target: &awsExpanderSingleStruct{},
			WantTarget: &awsExpanderSingleStruct{
				Field1: awsExpander{
					AWSField: "value1",
				},
			},
		},
		"single set Source and single struct Target": {
			Source: tfSetNestedObject[tfTypedExpander]{
				Field1: fwtypes.NewSetNestedObjectValueOfValueSliceMust(ctx, []tfTypedExpander{
					{
						Field1: types.StringValue("value1"),
					},
				}),
			},
			Target: &awsExpanderSingleStruct{},
			WantTarget: &awsExpanderSingleStruct{
				Field1: awsExpander{
					AWSField: "value1",
				},
			},
		},
		"single list Source and single *struct Target": {
			Source: tfTypedExpanderListNestedObject{
				Field1: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfTypedExpander{
					{
						Field1: types.StringValue("value1"),
					},
				}),
			},
			Target: &awsExpanderSinglePtr{},
			WantTarget: &awsExpanderSinglePtr{
				Field1: &awsExpander{
					AWSField: "value1",
				},
			},
		},
		"single set Source and single *struct Target": {
			Source: tfTypedExpanderSetNestedObject{
				Field1: fwtypes.NewSetNestedObjectValueOfValueSliceMust(ctx, []tfTypedExpander{
					{
						Field1: types.StringValue("value1"),
					},
				}),
			},
			Target: &awsExpanderSinglePtr{},
			WantTarget: &awsExpanderSinglePtr{
				Field1: &awsExpander{
					AWSField: "value1",
				},
			},
		},
		"empty list Source and empty struct Target": {
			Source: tfTypedExpanderListNestedObject{
				Field1: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfTypedExpander{}),
			},
			Target: &awsExpanderStructSlice{},
			WantTarget: &awsExpanderStructSlice{
				Field1: []awsExpander{},
			},
		},
		"non-empty list Source and non-empty struct Target": {
			Source: tfTypedExpanderListNestedObject{
				Field1: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfTypedExpander{
					{
						Field1: types.StringValue("value1"),
					},
					{
						Field1: types.StringValue("value2"),
					},
				}),
			},
			Target: &awsExpanderStructSlice{},
			WantTarget: &awsExpanderStructSlice{
				Field1: []awsExpander{
					{
						AWSField: "value1",
					},
					{
						AWSField: "value2",
					},
				},
			},
		},
		"empty list Source and empty *struct Target": {
			Source: tfTypedExpanderListNestedObject{
				Field1: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfTypedExpander{}),
			},
			Target: &awsExpanderPtrSlice{},
			WantTarget: &awsExpanderPtrSlice{
				Field1: []*awsExpander{},
			},
		},
		"non-empty list Source and non-empty *struct Target": {
			Source: tfTypedExpanderListNestedObject{
				Field1: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfTypedExpander{
					{
						Field1: types.StringValue("value1"),
					},
					{
						Field1: types.StringValue("value2"),
					},
				}),
			},
			Target: &awsExpanderPtrSlice{},
			WantTarget: &awsExpanderPtrSlice{
				Field1: []*awsExpander{
					{
						AWSField: "value1",
					},
					{
						AWSField: "value2",
					},
				},
			},
		},
		"empty set Source and empty struct Target": {
			Source: tfTypedExpanderSetNestedObject{
				Field1: fwtypes.NewSetNestedObjectValueOfValueSliceMust(ctx, []tfTypedExpander{}),
			},
			Target: &awsExpanderStructSlice{},
			WantTarget: &awsExpanderStructSlice{
				Field1: []awsExpander{},
			},
		},
		"non-empty set Source and non-empty struct Target": {
			Source: tfTypedExpanderSetNestedObject{
				Field1: fwtypes.NewSetNestedObjectValueOfValueSliceMust(ctx, []tfTypedExpander{
					{
						Field1: types.StringValue("value1"),
					},
					{
						Field1: types.StringValue("value2"),
					},
				}),
			},
			Target: &awsExpanderStructSlice{},
			WantTarget: &awsExpanderStructSlice{
				Field1: []awsExpander{
					{
						AWSField: "value1",
					},
					{
						AWSField: "value2",
					},
				},
			},
		},
		"empty set Source and empty *struct Target": {
			Source: tfTypedExpanderSetNestedObject{
				Field1: fwtypes.NewSetNestedObjectValueOfValueSliceMust(ctx, []tfTypedExpander{}),
			},
			Target: &awsExpanderPtrSlice{},
			WantTarget: &awsExpanderPtrSlice{
				Field1: []*awsExpander{},
			},
		},
		"non-empty set Source and non-empty *struct Target": {
			Source: tfTypedExpanderSetNestedObject{
				Field1: fwtypes.NewSetNestedObjectValueOfValueSliceMust(ctx, []tfTypedExpander{
					{
						Field1: types.StringValue("value1"),
					},
					{
						Field1: types.StringValue("value2"),
					},
				}),
			},
			Target: &awsExpanderPtrSlice{},
			WantTarget: &awsExpanderPtrSlice{
				Field1: []*awsExpander{
					{
						AWSField: "value1",
					},
					{
						AWSField: "value2",
					},
				},
			},
		},
		"object value Source and struct Target": {
			Source: tfTypedExpanderObjectValue{
				Field1: fwtypes.NewObjectValueOfMust(ctx, &tfTypedExpander{
					Field1: types.StringValue("value1"),
				}),
			},
			Target: &awsExpanderSingleStruct{},
			WantTarget: &awsExpanderSingleStruct{
				Field1: awsExpander{
					AWSField: "value1",
				},
			},
		},
		"object value Source and *struct Target": {
			Source: tfTypedExpanderObjectValue{
				Field1: fwtypes.NewObjectValueOfMust(ctx, &tfTypedExpander{
					Field1: types.StringValue("value1"),
				}),
			},
			Target: &awsExpanderSinglePtr{},
			WantTarget: &awsExpanderSinglePtr{
				Field1: &awsExpander{
					AWSField: "value1",
				},
			},
		},
	}
	runAutoExpandTestCases(t, testCases, runChecks{})
}

func TestFlattenLogging_collections(t *testing.T) {
	t.Parallel()

	testCases := autoFlexTestCases{
		"zero value slice or map of primitive types Source and Collection of primtive types Target": {
			Source: &awsCollectionsOfPrimitiveElements{},
			Target: &tfCollectionsOfPrimitiveElements{},
			WantTarget: &tfCollectionsOfPrimitiveElements{
				Field1: types.ListNull(types.StringType),
				Field2: types.ListNull(types.StringType),
				Field3: types.SetNull(types.StringType),
				Field4: types.SetNull(types.StringType),
				Field5: types.MapNull(types.StringType),
				Field6: types.MapNull(types.StringType),
			},
		},
		"slice or map of primitive types Source and Collection of primitive types Target": {
			Source: &awsCollectionsOfPrimitiveElements{
				Field1: []string{"a", "b"},
				Field2: aws.StringSlice([]string{"a", "b"}),
				Field3: []string{"a", "b"},
				Field4: aws.StringSlice([]string{"a", "b"}),
				Field5: map[string]string{"A": "a", "B": "b"},
				Field6: aws.StringMap(map[string]string{"A": "a", "B": "b"}),
			},
			Target: &tfCollectionsOfPrimitiveElements{},
			WantTarget: &tfCollectionsOfPrimitiveElements{
				Field1: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("a"),
					types.StringValue("b"),
				}),
				Field2: types.ListValueMust(types.StringType, []attr.Value{
					types.StringValue("a"),
					types.StringValue("b"),
				}),
				Field3: types.SetValueMust(types.StringType, []attr.Value{
					types.StringValue("a"),
					types.StringValue("b"),
				}),
				Field4: types.SetValueMust(types.StringType, []attr.Value{
					types.StringValue("a"),
					types.StringValue("b"),
				}),
				Field5: types.MapValueMust(types.StringType, map[string]attr.Value{
					"A": types.StringValue("a"),
					"B": types.StringValue("b"),
				}),
				Field6: types.MapValueMust(types.StringType, map[string]attr.Value{
					"A": types.StringValue("a"),
					"B": types.StringValue("b"),
				}),
			},
		},
	}

	runAutoFlattenTestCases(t, testCases, runChecks{})
}

func TestFlattenInterfaceContract(t *testing.T) {
	t.Parallel()

	testCases := autoFlexTestCases{
		"target field does not implement attr.Value Target": {
			Source:        &awsSingleStringValue{Field1: "a"},
			Target:        &awsSingleStringValue{},
			ExpectedDiags: diagAF[string](diagFlatteningTargetDoesNotImplementAttrValue),
		},
		"source struct field to non-attr.Value": {
			Source:        &awsRFC3339TimeValue{},
			Target:        &awsRFC3339TimeValue{},
			ExpectedDiags: diagAF[time.Time](diagFlatteningTargetDoesNotImplementAttrValue),
		},
		"source struct ptr field to non-attr.Value": {
			Source:        &awsRFC3339TimePointer{},
			Target:        &awsRFC3339TimeValue{},
			ExpectedDiags: diagAF[time.Time](diagFlatteningTargetDoesNotImplementAttrValue),
		},
		"source struct field to non-attr.Value ptr": {
			Source:        &awsRFC3339TimeValue{},
			Target:        &awsRFC3339TimePointer{},
			ExpectedDiags: diagAF[*time.Time](diagFlatteningTargetDoesNotImplementAttrValue),
		},
		"source struct ptr field to non-attr.Value ptr": {
			Source:        &awsRFC3339TimePointer{},
			Target:        &awsRFC3339TimePointer{},
			ExpectedDiags: diagAF[*time.Time](diagFlatteningTargetDoesNotImplementAttrValue),
		},
	}

	runAutoFlattenTestCases(t, testCases, runChecks{})
}

func TestFlattenInterface(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	testCases := autoFlexTestCases{
		"nil interface Source and list Target": {
			Source: awsInterfaceSingle{
				Field1: nil,
			},
			Target: &tfListNestedObject[tfInterfaceFlexer]{},
			WantTarget: &tfListNestedObject[tfInterfaceFlexer]{
				Field1: fwtypes.NewListNestedObjectValueOfNull[tfInterfaceFlexer](ctx),
			},
		},
		"single interface Source and single list Target": {
			Source: awsInterfaceSingle{
				Field1: &awsInterfaceInterfaceImpl{
					Value: awsInterfaceInterfaceImplValue{
						ImplField1: "value1",
					},
				},
			},
			Target: &tfListNestedObject[tfInterfaceFlexer]{},
			WantTarget: &tfListNestedObject[tfInterfaceFlexer]{
				Field1: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfInterfaceFlexer{
					{
						Impl: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfImpl{
							{
								ImplField1: types.StringValue("value1"),
							},
						}),
					},
				}),
			},
		},
		"single unmapped interface Source and list Target": {
			Source: awsInterfaceSingle{
				Field1: &awsInterfaceInterfaceUnmappedImpl{
					Value: awsInterfaceInterfaceUnmappedImplValue{
						UnmappedField1: "value1",
					},
				},
			},
			Target: &tfListNestedObject[tfInterfaceFlexer]{},
			WantTarget: &tfListNestedObject[tfInterfaceFlexer]{
				Field1: fwtypes.NewListNestedObjectValueOfNull[tfInterfaceFlexer](ctx),
			},
		},
		"nil interface Source and non-Flattener list Target": {
			Source: awsInterfaceSingle{
				Field1: nil,
			},
			Target: &tfListNestedObject[tfSingleStringField]{},
			WantTarget: &tfListNestedObject[tfSingleStringField]{
				Field1: fwtypes.NewListNestedObjectValueOfNull[tfSingleStringField](ctx),
			},
		},
		"single interface Source and non-Flattener list Target": {
			Source: awsInterfaceSingle{
				Field1: &awsInterfaceInterfaceImpl{
					Value: awsInterfaceInterfaceImplValue{
						ImplField1: "value1",
					},
				},
			},
			Target: &tfListNestedObject[tfSingleStringField]{},
			WantTarget: &tfListNestedObject[tfSingleStringField]{
				Field1: fwtypes.NewListNestedObjectValueOfNull[tfSingleStringField](ctx),
			},
		},

		"nil interface Source and set Target": {
			Source: awsInterfaceSingle{
				Field1: nil,
			},
			Target: &tfSetNestedObject[tfInterfaceFlexer]{},
			WantTarget: &tfSetNestedObject[tfInterfaceFlexer]{
				Field1: fwtypes.NewSetNestedObjectValueOfNull[tfInterfaceFlexer](ctx),
			},
		},
		"single interface Source and single set Target": {
			Source: awsInterfaceSingle{
				Field1: &awsInterfaceInterfaceImpl{
					Value: awsInterfaceInterfaceImplValue{
						ImplField1: "value1",
					},
				},
			},
			Target: &tfSetNestedObject[tfInterfaceFlexer]{},
			WantTarget: &tfSetNestedObject[tfInterfaceFlexer]{
				Field1: fwtypes.NewSetNestedObjectValueOfValueSliceMust(ctx, []tfInterfaceFlexer{
					{
						Impl: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfImpl{
							{
								ImplField1: types.StringValue("value1"),
							},
						}),
					},
				}),
			},
		},
		"single unmapped interface Source and set Target": {
			Source: awsInterfaceSingle{
				Field1: &awsInterfaceInterfaceUnmappedImpl{
					Value: awsInterfaceInterfaceUnmappedImplValue{
						UnmappedField1: "value1",
					},
				},
			},
			Target: &tfSetNestedObject[tfInterfaceFlexer]{},
			WantTarget: &tfSetNestedObject[tfInterfaceFlexer]{
				Field1: fwtypes.NewSetNestedObjectValueOfNull[tfInterfaceFlexer](ctx),
			},
		},

		"nil interface list Source and empty list Target": {
			Source: awsInterfaceSlice{
				Field1: nil,
			},
			Target: &tfListNestedObject[tfInterfaceFlexer]{},
			WantTarget: &tfListNestedObject[tfInterfaceFlexer]{
				Field1: fwtypes.NewListNestedObjectValueOfNull[tfInterfaceFlexer](ctx),
			},
		},
		"empty interface list Source and empty list Target": {
			Source: awsInterfaceSlice{
				Field1: []awsInterfaceInterface{},
			},
			Target: &tfListNestedObject[tfInterfaceFlexer]{},
			WantTarget: &tfListNestedObject[tfInterfaceFlexer]{
				Field1: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfInterfaceFlexer{}),
			},
		},
		"non-empty interface list Source and non-empty list Target": {
			Source: awsInterfaceSlice{
				Field1: []awsInterfaceInterface{
					&awsInterfaceInterfaceImpl{
						Value: awsInterfaceInterfaceImplValue{
							ImplField1: "value1",
						},
					},
					&awsInterfaceInterfaceImpl{
						Value: awsInterfaceInterfaceImplValue{
							ImplField1: "value2",
						},
					},
				},
			},
			Target: &tfListNestedObject[tfInterfaceFlexer]{},
			WantTarget: &tfListNestedObject[tfInterfaceFlexer]{
				Field1: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfInterfaceFlexer{
					{
						Impl: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfImpl{
							{
								ImplField1: types.StringValue("value1"),
							},
						}),
					},
					{
						Impl: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfImpl{
							{
								ImplField1: types.StringValue("value2"),
							},
						}),
					},
				}),
			},
		},

		"nil interface list Source and empty set Target": {
			Source: awsInterfaceSlice{
				Field1: nil,
			},
			Target: &tfSetNestedObject[tfInterfaceFlexer]{},
			WantTarget: &tfSetNestedObject[tfInterfaceFlexer]{
				Field1: fwtypes.NewSetNestedObjectValueOfNull[tfInterfaceFlexer](ctx),
			},
		},
		"empty interface list Source and empty set Target": {
			Source: awsInterfaceSlice{
				Field1: []awsInterfaceInterface{},
			},
			Target: &tfSetNestedObject[tfInterfaceFlexer]{},
			WantTarget: &tfSetNestedObject[tfInterfaceFlexer]{
				Field1: fwtypes.NewSetNestedObjectValueOfValueSliceMust(ctx, []tfInterfaceFlexer{}),
			},
		},
		"non-empty interface list Source and non-empty set Target": {
			Source: awsInterfaceSlice{
				Field1: []awsInterfaceInterface{
					&awsInterfaceInterfaceImpl{
						Value: awsInterfaceInterfaceImplValue{
							ImplField1: "value1",
						},
					},
					&awsInterfaceInterfaceImpl{
						Value: awsInterfaceInterfaceImplValue{
							ImplField1: "value2",
						},
					},
				},
			},
			Target: &tfSetNestedObject[tfInterfaceFlexer]{},
			WantTarget: &tfSetNestedObject[tfInterfaceFlexer]{
				Field1: fwtypes.NewSetNestedObjectValueOfValueSliceMust(ctx, []tfInterfaceFlexer{
					{
						Impl: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfImpl{
							{
								ImplField1: types.StringValue("value1"),
							},
						}),
					},
					{
						Impl: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfImpl{
							{
								ImplField1: types.StringValue("value2"),
							},
						}),
					},
				}),
			},
		},
		"nil interface Source and nested object Target": {
			Source: awsInterfaceSingle{
				Field1: nil,
			},
			Target: &tfObjectValue[tfInterfaceFlexer]{},
			WantTarget: &tfObjectValue[tfInterfaceFlexer]{
				Field1: fwtypes.NewObjectValueOfNull[tfInterfaceFlexer](ctx),
			},
		},
		"interface Source and nested object Target": {
			Source: awsInterfaceSingle{
				Field1: &awsInterfaceInterfaceImpl{
					Value: awsInterfaceInterfaceImplValue{
						ImplField1: "value1",
					},
				},
			},
			Target: &tfObjectValue[tfInterfaceFlexer]{},
			WantTarget: &tfObjectValue[tfInterfaceFlexer]{
				Field1: fwtypes.NewObjectValueOfMust(ctx, &tfInterfaceFlexer{
					Impl: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfImpl{
						{
							ImplField1: types.StringValue("value1"),
						},
					}),
				}),
			},
		},
	}
	runAutoFlattenTestCases(t, testCases, runChecks{})
}

func TestFlattenFlattener(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	testCases := autoFlexTestCases{
		"top level struct Source": {
			Source: awsExpander{
				AWSField: "value1",
			},
			Target: &tfFlexer{},
			WantTarget: &tfFlexer{
				Field1: types.StringValue("value1"),
			},
		},
		"top level incompatible struct Target": {
			Source: awsExpanderIncompatible{
				Incompatible: 123,
			},
			Target: &tfFlexer{},
			WantTarget: &tfFlexer{
				Field1: types.StringNull(),
			},
		},
		"single struct Source and single list Target": {
			Source: awsExpanderSingleStruct{
				Field1: awsExpander{
					AWSField: "value1",
				},
			},
			Target: &tfExpanderListNestedObject{},
			WantTarget: &tfExpanderListNestedObject{
				Field1: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfFlexer{
					{
						Field1: types.StringValue("value1"),
					},
				}),
			},
		},
		"nil *struct Source and null list Target": {
			Source: awsExpanderSinglePtr{
				Field1: nil,
			},
			Target: &tfExpanderListNestedObject{},
			WantTarget: &tfExpanderListNestedObject{
				Field1: fwtypes.NewListNestedObjectValueOfNull[tfFlexer](ctx),
			},
		},
		"single struct Source and single set Target": {
			Source: awsExpanderSingleStruct{
				Field1: awsExpander{
					AWSField: "value1",
				},
			},
			Target: &tfExpanderSetNestedObject{},
			WantTarget: &tfExpanderSetNestedObject{
				Field1: fwtypes.NewSetNestedObjectValueOfValueSliceMust(ctx, []tfFlexer{
					{
						Field1: types.StringValue("value1"),
					},
				}),
			},
		},
		"single *struct Source and single list Target": {
			Source: awsExpanderSinglePtr{
				Field1: &awsExpander{
					AWSField: "value1",
				},
			},
			Target: &tfExpanderListNestedObject{},
			WantTarget: &tfExpanderListNestedObject{
				Field1: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfFlexer{
					{
						Field1: types.StringValue("value1"),
					},
				}),
			},
		},
		"single *struct Source and single set Target": {
			Source: awsExpanderSinglePtr{
				Field1: &awsExpander{
					AWSField: "value1",
				},
			},
			Target: &tfExpanderSetNestedObject{},
			WantTarget: &tfExpanderSetNestedObject{
				Field1: fwtypes.NewSetNestedObjectValueOfValueSliceMust(ctx, []tfFlexer{
					{
						Field1: types.StringValue("value1"),
					},
				}),
			},
		},
		"nil *struct Source and null set Target": {
			Source: awsExpanderSinglePtr{
				Field1: nil,
			},
			Target: &tfExpanderSetNestedObject{},
			WantTarget: &tfExpanderSetNestedObject{
				Field1: fwtypes.NewSetNestedObjectValueOfNull[tfFlexer](ctx),
			},
		},

		"empty struct list Source and empty list Target": {
			Source: &awsExpanderStructSlice{
				Field1: []awsExpander{},
			},
			Target: &tfExpanderListNestedObject{},
			WantTarget: &tfExpanderListNestedObject{
				Field1: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfFlexer{}),
			},
		},
		"non-empty struct list Source and non-empty list Target": {
			Source: &awsExpanderStructSlice{
				Field1: []awsExpander{
					{
						AWSField: "value1",
					},
					{
						AWSField: "value2",
					},
				},
			},
			Target: &tfExpanderListNestedObject{},
			WantTarget: &tfExpanderListNestedObject{
				Field1: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfFlexer{
					{
						Field1: types.StringValue("value1"),
					},
					{
						Field1: types.StringValue("value2"),
					},
				}),
			},
		},
		"empty *struct list Source and empty list Target": {
			Source: &awsExpanderPtrSlice{
				Field1: []*awsExpander{},
			},
			Target: &tfExpanderListNestedObject{},
			WantTarget: &tfExpanderListNestedObject{
				Field1: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfFlexer{}),
			},
		},
		"non-empty *struct list Source and non-empty list Target": {
			Source: &awsExpanderPtrSlice{
				Field1: []*awsExpander{
					{
						AWSField: "value1",
					},
					{
						AWSField: "value2",
					},
				},
			},
			Target: &tfExpanderListNestedObject{},
			WantTarget: &tfExpanderListNestedObject{
				Field1: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfFlexer{
					{
						Field1: types.StringValue("value1"),
					},
					{
						Field1: types.StringValue("value2"),
					},
				}),
			},
		},
		"empty struct list Source and empty set Target": {
			Source: awsExpanderStructSlice{
				Field1: []awsExpander{},
			},
			Target: &tfExpanderSetNestedObject{},
			WantTarget: &tfExpanderSetNestedObject{
				Field1: fwtypes.NewSetNestedObjectValueOfValueSliceMust(ctx, []tfFlexer{}),
			},
		},
		"non-empty struct list Source and set Target": {
			Source: awsExpanderStructSlice{
				Field1: []awsExpander{
					{
						AWSField: "value1",
					},
					{
						AWSField: "value2",
					},
				},
			},
			Target: &tfExpanderSetNestedObject{},
			WantTarget: &tfExpanderSetNestedObject{
				Field1: fwtypes.NewSetNestedObjectValueOfValueSliceMust(ctx, []tfFlexer{
					{
						Field1: types.StringValue("value1"),
					},
					{
						Field1: types.StringValue("value2"),
					},
				}),
			},
		},
		"empty *struct list Source and empty set Target": {
			Source: awsExpanderPtrSlice{
				Field1: []*awsExpander{},
			},
			Target: &tfExpanderSetNestedObject{},
			WantTarget: &tfExpanderSetNestedObject{
				Field1: fwtypes.NewSetNestedObjectValueOfValueSliceMust(ctx, []tfFlexer{}),
			},
		},
		"non-empty *struct list Source and non-empty set Target": {
			Source: awsExpanderPtrSlice{
				Field1: []*awsExpander{
					{
						AWSField: "value1",
					},
					{
						AWSField: "value2",
					},
				},
			},
			Target: &tfExpanderSetNestedObject{},
			WantTarget: &tfExpanderSetNestedObject{
				Field1: fwtypes.NewSetNestedObjectValueOfValueSliceMust(ctx, []tfFlexer{
					{
						Field1: types.StringValue("value1"),
					},
					{
						Field1: types.StringValue("value2"),
					},
				}),
			},
		},
		"struct Source and object value Target": {
			Source: awsExpanderSingleStruct{
				Field1: awsExpander{
					AWSField: "value1",
				},
			},
			Target: &tfExpanderObjectValue{},
			WantTarget: &tfExpanderObjectValue{
				Field1: fwtypes.NewObjectValueOfMust(ctx, &tfFlexer{
					Field1: types.StringValue("value1"),
				}),
			},
		},
		"*struct Source and object value Target": {
			Source: awsExpanderSinglePtr{
				Field1: &awsExpander{
					AWSField: "value1",
				},
			},
			Target: &tfExpanderObjectValue{},
			WantTarget: &tfExpanderObjectValue{
				Field1: fwtypes.NewObjectValueOfMust(ctx, &tfFlexer{
					Field1: types.StringValue("value1"),
				}),
			},
		},
	}
	runAutoFlattenTestCases(t, testCases, runChecks{})
}

// TestFlattenFlattener_PointerToListNestedObject tests that AutoFlex properly calls
// custom Flatteners when flattening *struct -> ListNestedObjectValueOf[Model].
// This is a regression test for the issue where AutoFlex detects the Flattener
// but doesn't call it because ListNestedObjectValueOf is treated as a List type.
func TestFlattenFlattener_PointerToListNestedObject(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	testCases := autoFlexTestCases{
		"*struct with custom Flattener to ListNestedObjectValueOf": {
			Source: awsFlattenerSinglePtr{
				Field1: &awsFlattenerUnion{
					FieldA: aws.String("value-a"),
				},
			},
			Target: &tfFlattenerListNestedObject{},
			WantTarget: &tfFlattenerListNestedObject{
				Field1: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfFlattenerUnionModel{
					{
						FieldA: types.StringValue("value-a"),
						FieldB: types.StringNull(),
					},
				}),
			},
		},
		"nil *struct to null ListNestedObjectValueOf": {
			Source: awsFlattenerSinglePtr{
				Field1: nil,
			},
			Target: &tfFlattenerListNestedObject{},
			WantTarget: &tfFlattenerListNestedObject{
				Field1: fwtypes.NewListNestedObjectValueOfNull[tfFlattenerUnionModel](ctx),
			},
		},
	}
	runAutoFlattenTestCases(t, testCases, runChecks{})
}

// Test types for TestFlattenFlattener_PointerToListNestedObject

type awsFlattenerUnion struct {
	FieldA *string
	FieldB *string
}

type awsFlattenerSinglePtr struct {
	Field1 *awsFlattenerUnion
}

type tfFlattenerUnionModel struct {
	FieldA types.String `tfsdk:"field_a"`
	FieldB types.String `tfsdk:"field_b"`
}

var _ Flattener = &tfFlattenerUnionModel{}

func (m *tfFlattenerUnionModel) Flatten(ctx context.Context, v any) (diags diag.Diagnostics) {
	val, ok := v.(awsFlattenerUnion)
	if !ok {
		m.FieldA = types.StringNull()
		m.FieldB = types.StringNull()
		return diags
	}

	if val.FieldA != nil {
		m.FieldA = types.StringValue(*val.FieldA)
	} else {
		m.FieldA = types.StringNull()
	}

	if val.FieldB != nil {
		m.FieldB = types.StringValue(*val.FieldB)
	} else {
		m.FieldB = types.StringNull()
	}

	return diags
}

type tfFlattenerListNestedObject tfListNestedObject[tfFlattenerUnionModel]

// TestFlattenFlattener_StructValue tests that custom Flatteners receive struct values
// (not pointers) when flattening *struct -> ListNestedObjectValueOf[Model].
// This is a regression test for issue #46761 where the S3 lifecycleRuleAndOperatorModel
// Flattener broke because it received *LifecycleRuleAndOperator instead of LifecycleRuleAndOperator.
func TestFlattenFlattener_StructValue(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	testCases := autoFlexTestCases{
		"Flattener receives struct value, not pointer": {
			Source: awsFlattenerSinglePtr{
				Field1: &awsFlattenerUnion{
					FieldA: aws.String("test-value"),
				},
			},
			Target: &tfFlattenerStructValueListNestedObject{},
			WantTarget: &tfFlattenerStructValueListNestedObject{
				Field1: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfFlattenerStructValueModel{
					{
						FieldA: types.StringValue("test-value"),
					},
				}),
			},
		},
	}
	runAutoFlattenTestCases(t, testCases, runChecks{})
}

// tfFlattenerStructValueModel is a Flattener that strictly requires a struct value.
// It returns an error diagnostic if it receives a pointer, catching regressions
// where AutoFlex incorrectly passes pointers to Flatteners.
type tfFlattenerStructValueModel struct {
	FieldA types.String `tfsdk:"field_a"`
}

var _ Flattener = &tfFlattenerStructValueModel{}

func (m *tfFlattenerStructValueModel) Flatten(ctx context.Context, v any) (diags diag.Diagnostics) {
	// This Flattener strictly expects a struct value, not a pointer.
	// If AutoFlex passes a pointer, this type assertion fails and we return an error.
	val, ok := v.(awsFlattenerUnion)
	if !ok {
		diags.AddError(
			"Flattener received wrong type",
			fmt.Sprintf("Expected awsFlattenerUnion (struct), got %T. AutoFlex should dereference pointers before calling Flatteners.", v),
		)
		return diags
	}

	if val.FieldA != nil {
		m.FieldA = types.StringValue(*val.FieldA)
	} else {
		m.FieldA = types.StringNull()
	}
	return diags
}

type tfFlattenerStructValueListNestedObject tfListNestedObject[tfFlattenerStructValueModel]

func TestFlattenFlattener_PrePopulatesNestedObjects(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	testCases := autoFlexTestCases{
		"*struct to ListNestedObjectValueOf": {
			Source: awsFlattenerSinglePtr{
				Field1: &awsFlattenerUnion{},
			},
			Target: &tfFlattenerPrePopulatedListNestedObject{},
			WantTarget: &tfFlattenerPrePopulatedListNestedObject{
				Field1: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfFlattenerPrePopulatedModel{
					{
						Nested: fwtypes.NewListNestedObjectValueOfNull[tfFlattenerUnionModel](ctx),
					},
				}),
			},
		},
	}
	runAutoFlattenTestCases(t, testCases, runChecks{SkipGoldenLogs: true})
}

type tfFlattenerPrePopulatedModel struct {
	Nested fwtypes.ListNestedObjectValueOf[tfFlattenerUnionModel] `tfsdk:"nested"`
}

var _ Flattener = &tfFlattenerPrePopulatedModel{}

func (m *tfFlattenerPrePopulatedModel) Flatten(ctx context.Context, _ any) (diags diag.Diagnostics) {
	// A zero value has no element type.
	if m.Nested.ElementType(ctx) == nil {
		diags.AddError("Not pre-populated", "Nested is a zero value")
	}
	return diags
}

type tfFlattenerPrePopulatedListNestedObject tfListNestedObject[tfFlattenerPrePopulatedModel]

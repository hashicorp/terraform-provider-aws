// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package flex

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
)

// Rule 1 + Simple Type: Mammals/Whales example from context
func TestExpandXMLWrapperRule1SimpleType(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// AWS types
	type Whales struct {
		Quantity *int32
		Items    []string
	}
	type Mammals struct {
		Whales *Whales
	}

	// TF model (collapsed)
	type mammalModel struct {
		Whales fwtypes.ListValueOf[types.String] `tfsdk:"whales" autoflex:",xmlwrapper=Items,omitempty"`
	}

	testCases := autoFlexTestCases{
		"null": {
			Source:     &mammalModel{Whales: fwtypes.NewListValueOfNull[types.String](ctx)},
			Target:     &Mammals{},
			WantTarget: &Mammals{Whales: nil},
		},
		"empty": {
			Source:     &mammalModel{Whales: fwtypes.NewListValueOfMust[types.String](ctx, []attr.Value{})},
			Target:     &Mammals{},
			WantTarget: &Mammals{Whales: &Whales{Items: []string{}, Quantity: aws.Int32(0)}},
		},
		"single": {
			Source: &mammalModel{Whales: fwtypes.NewListValueOfMust[types.String](ctx, []attr.Value{
				types.StringValue("blue"),
			})},
			Target:     &Mammals{},
			WantTarget: &Mammals{Whales: &Whales{Items: []string{"blue"}, Quantity: aws.Int32(1)}},
		},
		"multiple": {
			Source: &mammalModel{Whales: fwtypes.NewListValueOfMust[types.String](ctx, []attr.Value{
				types.StringValue("blue"),
				types.StringValue("humpback"),
			})},
			Target:     &Mammals{},
			WantTarget: &Mammals{Whales: &Whales{Items: []string{"blue", "humpback"}, Quantity: aws.Int32(2)}},
		},
	}

	runAutoExpandTestCases(t, testCases, runChecks{})
}

// Rule 1 + Complex Type: Fruits/Apples/Apple example from context
func TestExpandXMLWrapperRule1ComplexType(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// AWS types
	type Apple struct {
		Name  *string
		Color *string
	}
	type Apples struct {
		Quantity *int32
		Items    []Apple
	}
	type Fruits struct {
		Apples *Apples
	}

	// TF models (collapsed)
	type appleModel struct {
		Name  types.String `tfsdk:"name"`
		Color types.String `tfsdk:"color"`
	}
	type fruitModel struct {
		Apple fwtypes.ListNestedObjectValueOf[appleModel] `tfsdk:"apple" autoflex:",xmlwrapper=Items,omitempty"`
	}

	testCases := autoFlexTestCases{
		"null": {
			Source:     &fruitModel{Apple: fwtypes.NewListNestedObjectValueOfNull[appleModel](ctx)},
			Target:     &Fruits{},
			WantTarget: &Fruits{Apples: nil},
		},
		"empty": {
			Source:     &fruitModel{Apple: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []appleModel{})},
			Target:     &Fruits{},
			WantTarget: &Fruits{Apples: &Apples{Items: []Apple{}, Quantity: aws.Int32(0)}},
		},
		"single": {
			Source: &fruitModel{Apple: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []appleModel{
				{Name: types.StringValue("Fuji"), Color: types.StringValue("red")},
			})},
			Target: &Fruits{},
			WantTarget: &Fruits{Apples: &Apples{
				Items:    []Apple{{Name: aws.String("Fuji"), Color: aws.String("red")}},
				Quantity: aws.Int32(1),
			}},
		},
	}

	runAutoExpandTestCases(t, testCases, runChecks{})
}

// Flatten tests for Rule 1 + Simple Type
func TestFlattenXMLWrapperRule1SimpleType(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// AWS types
	type Whales struct {
		Quantity *int32
		Items    []string
	}
	type Mammals struct {
		Whales *Whales
	}

	// TF model (collapsed)
	type mammalModel struct {
		Whales fwtypes.ListValueOf[types.String] `tfsdk:"whales" autoflex:",xmlwrapper=Items,omitempty"`
	}

	testCases := autoFlexTestCases{
		"null": {
			Source:     &Mammals{Whales: nil},
			Target:     &mammalModel{},
			WantTarget: &mammalModel{Whales: fwtypes.NewListValueOfNull[types.String](ctx)},
		},
		"empty": {
			Source:     &Mammals{Whales: &Whales{Items: []string{}, Quantity: aws.Int32(0)}},
			Target:     &mammalModel{},
			WantTarget: &mammalModel{Whales: fwtypes.NewListValueOfMust[types.String](ctx, []attr.Value{})},
		},
		"single": {
			Source:     &Mammals{Whales: &Whales{Items: []string{"blue"}, Quantity: aws.Int32(1)}},
			Target:     &mammalModel{},
			WantTarget: &mammalModel{Whales: fwtypes.NewListValueOfMust[types.String](ctx, []attr.Value{types.StringValue("blue")})},
		},
		"multiple": {
			Source: &Mammals{Whales: &Whales{Items: []string{"blue", "humpback"}, Quantity: aws.Int32(2)}},
			Target: &mammalModel{},
			WantTarget: &mammalModel{Whales: fwtypes.NewListValueOfMust[types.String](ctx, []attr.Value{
				types.StringValue("blue"),
				types.StringValue("humpback"),
			})},
		},
	}

	runAutoFlattenTestCases(t, testCases, runChecks{})
}

// Flatten tests for Rule 1 + Complex Type
func TestFlattenXMLWrapperRule1ComplexType(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// AWS types
	type Apple struct {
		Name  *string
		Color *string
	}
	type Apples struct {
		Quantity *int32
		Items    []Apple
	}
	type Fruits struct {
		Apples *Apples
	}

	// TF models (collapsed)
	type appleModel struct {
		Name  types.String `tfsdk:"name"`
		Color types.String `tfsdk:"color"`
	}
	type fruitModel struct {
		Apple fwtypes.ListNestedObjectValueOf[appleModel] `tfsdk:"apple" autoflex:",xmlwrapper=Items,omitempty"`
	}

	testCases := autoFlexTestCases{
		"null": {
			Source:     &Fruits{Apples: nil},
			Target:     &fruitModel{},
			WantTarget: &fruitModel{Apple: fwtypes.NewListNestedObjectValueOfNull[appleModel](ctx)},
		},
		"empty": {
			Source:     &Fruits{Apples: &Apples{Items: []Apple{}, Quantity: aws.Int32(0)}},
			Target:     &fruitModel{},
			WantTarget: &fruitModel{Apple: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []appleModel{})},
		},
		"single": {
			Source: &Fruits{Apples: &Apples{
				Items:    []Apple{{Name: aws.String("Fuji"), Color: aws.String("red")}},
				Quantity: aws.Int32(1),
			}},
			Target: &fruitModel{},
			WantTarget: &fruitModel{Apple: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []appleModel{
				{Name: types.StringValue("Fuji"), Color: types.StringValue("red")},
			})},
		},
	}

	runAutoFlattenTestCases(t, testCases, runChecks{PrintLogs: true})
}

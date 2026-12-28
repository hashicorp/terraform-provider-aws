// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// Some AWS APIs, mainly CloudFront's, wrap each list in a struct of the form
// {Items []T, Quantity *int32}. A collection field tagged `autoflex:",xmlwrapper=Items"`
// maps to such a struct: the items are converted like any other slice.

package flex

import (
	"context"
	"fmt"
	"reflect"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	tfreflect "github.com/hashicorp/terraform-provider-aws/internal/reflect"
)

const (
	xmlWrapperFieldQuantity = "Quantity"
)

// isPlainXMLWrapper reports whether t is a struct whose only exported fields are itemsFieldName and Quantity.
func isPlainXMLWrapper(t reflect.Type, itemsFieldName string) bool {
	if t.Kind() != reflect.Struct {
		return false
	}

	var hasItems, hasQuantity bool
	for field := range tfreflect.ExportedStructFields(t) {
		switch {
		case field.Name == itemsFieldName && field.Type.Kind() == reflect.Slice:
			hasItems = true
		case field.Name == xmlWrapperFieldQuantity && field.Type == reflect.TypeFor[*int32]():
			hasQuantity = true
		default:
			return false
		}
	}

	return hasItems && hasQuantity
}

// expandsToXMLWrapper reports whether vFrom supplies the items of the wrapper struct (or pointer to struct) tTo.
// A nested block targeting a wrapper with additional fields is instead a single block describing the whole struct.
func expandsToXMLWrapper(vFrom attr.Value, tTo reflect.Type, itemsFieldName string) bool {
	if tTo.Kind() == reflect.Pointer {
		tTo = tTo.Elem()
	}
	if tTo.Kind() != reflect.Struct {
		return false
	}

	switch vFrom.(type) {
	case fwtypes.NestedObjectCollectionValue:
		return isPlainXMLWrapper(tTo, itemsFieldName)
	case basetypes.ListValuable, basetypes.SetValuable:
		return true
	}

	return false
}

// expandXMLWrapper expands a collection into the items of a wrapper struct (or pointer to struct) and sets Quantity.
// An unknown collection expands to an empty wrapper.
func expandXMLWrapper(ctx context.Context, expander *autoExpander, sourcePath path.Path, vFrom attr.Value, targetPath path.Path, vTo reflect.Value, itemsFieldName string) diag.Diagnostics {
	var diags diag.Diagnostics

	if vTo.Kind() == reflect.Pointer {
		wrapper := reflect.New(vTo.Type().Elem())
		diags.Append(expandXMLWrapper(ctx, expander, sourcePath, vFrom, targetPath, wrapper.Elem(), itemsFieldName)...)
		if !diags.HasError() {
			vTo.Set(wrapper)
		}
		return diags
	}

	itemsField := vTo.FieldByName(itemsFieldName)
	quantityField := vTo.FieldByName(xmlWrapperFieldQuantity)
	if !itemsField.IsValid() || itemsField.Kind() != reflect.Slice || !quantityField.IsValid() {
		diags.Append(diagExpandingIncompatibleTypes(reflect.TypeOf(vFrom), vTo.Type()))
		return diags
	}

	tflog.SubsystemTrace(ctx, subsystemName, "Expanding XML wrapper items", map[string]any{
		logAttrKeyWrapperField: itemsFieldName,
	})

	if vFrom.IsUnknown() {
		itemsField.Set(reflect.MakeSlice(itemsField.Type(), 0, 0))
	} else {
		diags.Append(expandConvert(ctx, expander, sourcePath, reflect.ValueOf(vFrom), targetPath.AtName(itemsFieldName), itemsField, fieldOpts{})...)
		if diags.HasError() {
			return diags
		}
	}

	if err := setXMLWrapperQuantityField(quantityField, int32(itemsField.Len())); err != nil {
		diags.Append(diagExpandingIncompatibleTypes(reflect.TypeOf(vFrom), vTo.Type()))
	}

	return diags
}

// setXMLWrapperQuantityField sets the Quantity field in XML wrapper struct.
func setXMLWrapperQuantityField(quantityField reflect.Value, count int32) error {
	if !quantityField.CanSet() || quantityField.Type().Kind() != reflect.Pointer {
		return fmt.Errorf("quantity field cannot be set")
	}

	quantityPtr := reflect.New(quantityField.Type().Elem())
	quantityPtr.Elem().Set(reflect.ValueOf(count))
	quantityField.Set(quantityPtr)
	return nil
}

// setXMLWrapperQuantity sets the Quantity field based on Items field length.
func setXMLWrapperQuantity(vStruct reflect.Value, itemsFieldName string) {
	if vStruct.Kind() == reflect.Pointer {
		if vStruct.IsNil() {
			return
		}
		vStruct = vStruct.Elem()
	}

	itemsField := vStruct.FieldByName(itemsFieldName)
	quantityField := vStruct.FieldByName(xmlWrapperFieldQuantity)

	if itemsField.IsValid() && itemsField.Kind() == reflect.Slice && quantityField.IsValid() {
		count := int32(itemsField.Len())
		_ = setXMLWrapperQuantityField(quantityField, count)
	}
}

// flattenXMLWrapperRule1 flattens the items of the wrapper struct vFrom into a collection.
// Nil items flatten to null and nil elements are dropped.
func flattenXMLWrapperRule1(ctx context.Context, flattener *autoFlattener, sourcePath path.Path, itemsFieldName string, vFrom reflect.Value, targetPath path.Path, vTo reflect.Value) diag.Diagnostics {
	var diags diag.Diagnostics

	items := vFrom.FieldByName(itemsFieldName)
	if !items.IsValid() || items.Kind() != reflect.Slice {
		tflog.SubsystemError(ctx, subsystemName, "XML wrapper struct missing Items field")
		diags.Append(DiagFlatteningIncompatibleTypes(vFrom.Type(), reflect.TypeOf(vTo.Interface())))
		return diags
	}

	if items.Type().Elem().Kind() == reflect.Pointer && !items.IsNil() {
		nonNil := reflect.MakeSlice(items.Type(), 0, items.Len())
		for i := range items.Len() {
			if item := items.Index(i); !item.IsNil() {
				nonNil = reflect.Append(nonNil, item)
			}
		}
		items = nonNil
	}

	tflog.SubsystemTrace(ctx, subsystemName, "Flattening XML wrapper items", map[string]any{
		logAttrKeyWrapperField: itemsFieldName,
	})

	diags.Append(flattenConvert(ctx, flattener, sourcePath.AtName(itemsFieldName), items, targetPath, vTo, fieldOpts{})...)

	return diags
}

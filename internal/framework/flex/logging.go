// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package flex

import (
	"context"
	"fmt"
	"reflect"

	"github.com/hashicorp/go-hclog"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

const (
	subsystemName = "autoflex"
)

const (
	logAttrKeySourceFieldname   = "autoflex.source.fieldname"
	logAttrKeySourcePath        = "autoflex.source.path"
	logAttrKeySourceSize        = "autoflex.source.size"
	logAttrKeySourceType        = "autoflex.source.type"
	logAttrKeySourceTypeLiteral = "source_type"

	logAttrKeyTargetType      = "autoflex.target.type"
	logAttrKeyTargetFieldname = "autoflex.target.fieldname"
	logAttrKeyTargetPath      = "autoflex.target.path"

	logAttrKeyError        = "error"
	logAttrKeyFrom         = "from"
	logAttrKeyTo           = "to"
	logAttrKeyWrapperField = "wrapper_field"
)

const (
	defaultLogLevel = hclog.Error
	envvar          = "TF_LOG_AWS_AUTOFLEX"
)

func fullTypeName(t reflect.Type) string {
	if t == nil {
		return "<nil>"
	}
	if t.Kind() == reflect.Pointer {
		return "*" + fullTypeName(t.Elem())
	}
	if t.Kind() == reflect.Slice {
		return "[]" + fullTypeName(t.Elem())
	}
	if t.Kind() == reflect.Map {
		return "map[" + fullTypeName(t.Key()) + "]" + fullTypeName(t.Elem())
	}
	if path := t.PkgPath(); path != "" {
		return fmt.Sprintf("%s.%s", path, t.Name())
	}
	return t.Name()
}

func setLogFields(ctx context.Context, fields map[string]any) context.Context {
	for k, v := range fields {
		ctx = tflog.SubsystemSetField(ctx, subsystemName, k, v) //nolint:fatcontext // waiting for tflog.SubsystemSetFields
	}
	return ctx
}

// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package stringvalidator

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/fwdiag"
)

var _ validator.String = warnShouldBeComputedOnlyValidator{}

type warnShouldBeComputedOnlyValidator struct{}

func (v warnShouldBeComputedOnlyValidator) Description(ctx context.Context) string {
	return v.MarkdownDescription(ctx)
}

func (warnShouldBeComputedOnlyValidator) MarkdownDescription(context.Context) string {
	return "warns when the attribute is configured because it should be Computed only"
}

func (warnShouldBeComputedOnlyValidator) ValidateString(_ context.Context, request validator.StringRequest, response *validator.StringResponse) {
	if request.ConfigValue.IsNull() {
		return
	}

	response.Diagnostics.Append(fwdiag.WarningShouldBeComputedOnlyDiagnostic(request.Path))
}

// WarnShouldBeComputedOnly is a validator for an Optional+Computed String attribute that should be
// Computed only: the provider sets it and ignores a configured value. It warns when the attribute is
// configured, including with an unknown value. The attribute stays Optional so existing configurations
// keep working until a future version makes it Computed only
// (https://github.com/hashicorp/terraform-provider-aws/issues/50581).
//
// For SDKv2 attributes, use sdkv2.WarnShouldBeComputedOnly.
func WarnShouldBeComputedOnly() validator.String {
	return warnShouldBeComputedOnlyValidator{}
}

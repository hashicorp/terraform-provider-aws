// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package fwdiag

import (
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
)

// WarningInvalidAttributeCombinationDiagnostic returns a warning Diagnostic to be used when a schemavalidator of attributes is invalid.
func WarningInvalidAttributeCombinationDiagnostic(path path.Path, description string) diag.Diagnostic {
	return diag.NewAttributeWarningDiagnostic(
		path,
		"Invalid Attribute Combination",
		description+"\n\nThis will be an error in a future version of the provider",
	)
}

// WarningShouldBeComputedOnlyDiagnostic returns a warning Diagnostic to be used when an Optional+Computed
// attribute that should be Computed only has been configured.
func WarningShouldBeComputedOnlyDiagnostic(path path.Path) diag.Diagnostic {
	return diag.NewAttributeWarningDiagnostic(
		path,
		errs.ShouldBeComputedOnlySummary,
		errs.ShouldBeComputedOnlyDetail,
	)
}

// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package stringvalidator_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	tfstringvalidator "github.com/hashicorp/terraform-provider-aws/internal/framework/validators/stringvalidator"
)

func TestWarnShouldBeComputedOnly(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		in           types.String
		wantWarnings int
	}{
		"null": {
			in: types.StringNull(),
		},
		"empty": {
			in:           types.StringValue(""),
			wantWarnings: 1,
		},
		"value": {
			in:           types.StringValue("v"),
			wantWarnings: 1,
		},
		"unknown": {
			in:           types.StringUnknown(),
			wantWarnings: 1,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			request := validator.StringRequest{
				Path:           path.Root("attr"),
				PathExpression: path.MatchRoot("attr"),
				ConfigValue:    tc.in,
			}
			var response validator.StringResponse

			tfstringvalidator.WarnShouldBeComputedOnly().ValidateString(t.Context(), request, &response)

			if got := len(response.Diagnostics); got != tc.wantWarnings {
				t.Fatalf("got %d diagnostics, want %d", got, tc.wantWarnings)
			}
			for _, d := range response.Diagnostics {
				if d.Severity() != diag.SeverityWarning {
					t.Errorf("got severity %s, want warning", d.Severity())
				}
				if d.Summary() != errs.ShouldBeComputedOnlySummary {
					t.Errorf("got summary %q, want %q", d.Summary(), errs.ShouldBeComputedOnlySummary)
				}
				if withPath, ok := d.(diag.DiagnosticWithPath); !ok || !withPath.Path().Equal(path.Root("attr")) {
					t.Errorf("diagnostic %v doesn't have the attribute path", d)
				}
			}
		})
	}
}

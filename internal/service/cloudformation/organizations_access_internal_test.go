// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cloudformation

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestValidateOrganizationsAccessAccount(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name       string
		stored     string
		configured string
		wantError  bool
	}{
		{"same account", "111111111111", "111111111111", false},
		{"different account", "111111111111", "222222222222", true},
		{"missing stored account", "", "111111111111", true},
		{"missing configured account", "111111111111", "", true},
		{"both accounts missing", "", "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			var schemaResp resource.SchemaResponse
			r := &organizationsAccessResource{}
			r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
			state := tfsdk.State{Schema: schemaResp.Schema}
			if diags := state.Set(ctx, &organizationsAccessResourceModel{AccountID: types.StringValue(tc.stored)}); diags.HasError() {
				t.Fatal(diags)
			}
			diags := validateOrganizationsAccessAccount(ctx, state, tc.configured)
			if diags.HasError() != tc.wantError {
				t.Errorf("got diagnostics %v, want error = %t", diags, tc.wantError)
			}
		})
	}
}

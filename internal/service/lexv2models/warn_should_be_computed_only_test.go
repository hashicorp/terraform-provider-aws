// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package lexv2models_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	tflexv2models "github.com/hashicorp/terraform-provider-aws/internal/service/lexv2models"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestWarnShouldBeComputedOnly(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		newResource func(t *testing.T) resource.Resource
		attribute   string
	}{
		"aws_lexv2models_bot_locale name": {
			newResource: func(t *testing.T) resource.Resource {
				t.Helper()
				r, err := tflexv2models.ResourceBotLocale(t.Context())
				if err != nil {
					t.Fatal(err)
				}
				return r
			},
			attribute: names.AttrName,
		},
		"aws_lexv2models_bot_version bot_version": {
			newResource: func(t *testing.T) resource.Resource {
				t.Helper()
				r, err := tflexv2models.ResourceBotVersion(t.Context())
				if err != nil {
					t.Fatal(err)
				}
				return r
			},
			attribute: "bot_version",
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var resp resource.SchemaResponse
			tc.newResource(t).Schema(t.Context(), resource.SchemaRequest{}, &resp)

			attr, ok := resp.Schema.Attributes[tc.attribute].(schema.StringAttribute)
			if !ok {
				t.Fatalf("attribute %q is not a String attribute", tc.attribute)
			}

			var warnings int
			for _, v := range attr.Validators {
				request := validator.StringRequest{
					Path:        path.Root(tc.attribute),
					ConfigValue: types.StringValue("v"),
				}
				var response validator.StringResponse
				v.ValidateString(t.Context(), request, &response)
				for _, d := range response.Diagnostics {
					if d.Summary() == errs.ShouldBeComputedOnlySummary {
						warnings++
					}
				}
			}
			if warnings != 1 {
				t.Errorf("got %d computed-argument warnings, want 1", warnings)
			}
		})
	}
}

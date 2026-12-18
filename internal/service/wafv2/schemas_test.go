// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package wafv2

import (
	"strings"
	"testing"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// nameValidator returns the ValidateFunc applied to the `name` attribute of the
// named `field_to_match` block, e.g. "single_header" or "single_query_argument".
func nameValidator(t *testing.T, block string) schema.SchemaValidateFunc {
	t.Helper()

	elem, ok := fieldToMatchBaseSchema().SchemaMap()[block].Elem.(*schema.Resource)
	if !ok {
		t.Fatalf("%s Elem is not a *schema.Resource", block)
	}

	validate := elem.SchemaMap()[names.AttrName].ValidateFunc
	if validate == nil {
		t.Fatalf("%s.name has no ValidateFunc", block)
	}

	return validate
}

func TestFieldToMatchSingleHeaderName(t *testing.T) {
	t.Parallel()

	validate := nameValidator(t, "single_header")

	testCases := map[string]struct {
		name    string
		wantErr bool
	}{
		"simple": {
			name: "user-agent",
		},
		"underscore": {
			name: "x_custom_header",
		},
		// The AWS WAF API documents SingleHeader.Name as `.*\S.*`, and the
		// CloudFront console creates rules using dotted pseudo-header names.
		"dotted pseudo-header": {
			name: "httprequest.headers.2.value",
		},
		"maximum length": {
			name: strings.Repeat("a", 64),
		},
		"minimum length": {
			name: "a",
		},
		"empty": {
			name:    "",
			wantErr: true,
		},
		"only whitespace": {
			name:    "   ",
			wantErr: true,
		},
		"too long": {
			name:    strings.Repeat("a", 65),
			wantErr: true,
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, errs := validate(testCase.name, names.AttrName)

			if got, want := len(errs) > 0, testCase.wantErr; got != want {
				t.Errorf("got error = %t (%v), want error = %t", got, errs, want)
			}
		})
	}
}

func TestFieldToMatchSingleQueryArgumentName(t *testing.T) {
	t.Parallel()

	validate := nameValidator(t, "single_query_argument")

	testCases := map[string]struct {
		name    string
		wantErr bool
	}{
		"simple": {
			name: "session-id",
		},
		"dotted": {
			name: "user.id",
		},
		"maximum length": {
			name: strings.Repeat("a", 30),
		},
		"empty": {
			name:    "",
			wantErr: true,
		},
		"only whitespace": {
			name:    "  ",
			wantErr: true,
		},
		"too long": {
			name:    strings.Repeat("a", 31),
			wantErr: true,
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, errs := validate(testCase.name, names.AttrName)

			if got, want := len(errs) > 0, testCase.wantErr; got != want {
				t.Errorf("got error = %t (%v), want error = %t", got, errs, want)
			}
		})
	}
}

func TestRequestBodyDefaultSizeInspectionLimit(t *testing.T) {
	t.Parallel()

	requestBody, ok := requestBodySchema().Elem.(*schema.Resource)
	if !ok {
		t.Fatal("request_body Elem is not a *schema.Resource")
	}

	testCases := map[string]struct {
		resourceType string
		limit        string
		wantErr      bool
	}{
		"application_load_balancer KB_8": {
			resourceType: "application_load_balancer",
			limit:        "KB_8",
		},
		"application_load_balancer KB_64": {
			resourceType: "application_load_balancer",
			limit:        "KB_64",
		},
		"application_load_balancer invalid": {
			resourceType: "application_load_balancer",
			limit:        "KB_12",
			wantErr:      true,
		},
		"api_gateway KB_8": {
			resourceType: "api_gateway",
			limit:        "KB_8",
			wantErr:      true,
		},
		"api_gateway KB_16": {
			resourceType: "api_gateway",
			limit:        "KB_16",
		},
		"app_runner_service KB_8": {
			resourceType: "app_runner_service",
			limit:        "KB_8",
			wantErr:      true,
		},
		"cloudfront KB_8": {
			resourceType: "cloudfront",
			limit:        "KB_8",
			wantErr:      true,
		},
		"cloudfront KB_64": {
			resourceType: "cloudfront",
			limit:        "KB_64",
		},
		"cognito_user_pool KB_8": {
			resourceType: "cognito_user_pool",
			limit:        "KB_8",
			wantErr:      true,
		},
		"verified_access_instance KB_8": {
			resourceType: "verified_access_instance",
			limit:        "KB_8",
			wantErr:      true,
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			block, ok := requestBody.SchemaMap()[testCase.resourceType]
			if !ok {
				t.Fatalf("request_body has no %q block", testCase.resourceType)
			}

			elem, ok := block.Elem.(*schema.Resource)
			if !ok {
				t.Fatalf("%s Elem is not a *schema.Resource", testCase.resourceType)
			}

			validate := elem.SchemaMap()["default_size_inspection_limit"].ValidateDiagFunc
			if validate == nil {
				t.Fatalf("%s.default_size_inspection_limit has no ValidateDiagFunc", testCase.resourceType)
			}

			diags := validate(testCase.limit, cty.GetAttrPath("default_size_inspection_limit"))

			if got, want := diags.HasError(), testCase.wantErr; got != want {
				t.Errorf("got error = %t (%v), want error = %t", got, diags, want)
			}
		})
	}
}

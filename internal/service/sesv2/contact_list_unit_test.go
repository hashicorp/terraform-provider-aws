// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package sesv2

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/sesv2/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestContactListAttributesSchemaValidation(t *testing.T) {
	t.Parallel()

	for _, value := range []string{"STRING", "NUMBER", "BOOLEAN", "DATE", "string", "INVALID"} {
		config := terraform.NewResourceConfigRaw(map[string]any{
			"contact_list_name": "test",
			"attributes_schema": map[string]any{"city": "STRING", "other": value},
		})
		diags := resourceContactList().Validate(config)
		if wantError := value == "string" || value == "INVALID"; diags.HasError() != wantError {
			t.Errorf("validating %q: unexpected diagnostics %v", value, diags)
		}
	}
}

func TestContactListAttributesSchema(t *testing.T) {
	t.Parallel()

	if got := expandContactAttributesSchema(nil); got == nil || len(got) != 0 {
		t.Errorf("expected an explicit empty map on removal, got %#v", got)
	}
	got := expandContactAttributesSchema(map[string]any{"address.city": "STRING", "joined": "DATE"})
	if got["address.city"] != types.ContactAttributeTypeString || got["joined"] != types.ContactAttributeTypeDate {
		t.Errorf("unexpected schema: %#v", got)
	}
	attrs := flattenContactAttributesSchema(map[string]types.ContactAttributesSchemaDetail{
		"address.city": {Type: types.ContactAttributeTypeString, Status: types.ContactAttributesSchemaStatusActive},
		"joined":       {Type: types.ContactAttributeTypeDate, Status: types.ContactAttributesSchemaStatusPending},
	})
	if len(attrs) != 2 || attrs["address.city"] != "STRING" || attrs["joined"] != "DATE" {
		t.Errorf("unexpected attributes: %#v", attrs)
	}
}

// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package sesv2

import (
	"reflect"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sesv2/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestConfigurationSetContactListOptionsDiff(t *testing.T) {
	r := resourceConfigurationSet()
	managed := []any{map[string]any{"contact_list_name": "customers"}}
	none := []any{map[string]any{}}

	for _, tc := range []struct {
		name    string
		options map[string]any
		invalid bool
	}{
		{"absent", nil, false},
		{"empty", map[string]any{}, true},
		{"explicit none", map[string]any{"no_contact_list_options": none}, false},
		{"managed", map[string]any{"list_management_options": managed}, false},
		{"both", map[string]any{"list_management_options": managed, "no_contact_list_options": none}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw := map[string]any{"configuration_set_name": "example"}
			if tc.options != nil {
				raw["contact_list_options"] = []any{tc.options}
			}
			config := terraform.NewResourceConfigRaw(raw)
			if diags := r.Validate(config); diags.HasError() {
				t.Fatalf("unexpected validation errors: %v", diags)
			}
			_, err := r.Diff(t.Context(), nil, config, nil)
			if tc.invalid {
				if err == nil || !strings.Contains(err.Error(), "exactly one") {
					t.Fatalf("expected union validation error, got %v", err)
				}
			} else if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestConfigurationSetContactListOptionsNames(t *testing.T) {
	for _, list := range []map[string]any{
		{"topic_name": "news"},
		{"contact_list_name": ""},
		{"contact_list_name": "customers", "topic_name": " "},
	} {
		config := terraform.NewResourceConfigRaw(map[string]any{
			"configuration_set_name": "example",
			"contact_list_options":   []any{map[string]any{"list_management_options": []any{list}}},
		})
		if diags := resourceConfigurationSet().Validate(config); !diags.HasError() {
			t.Errorf("expected validation error for %v", list)
		}
	}
}

func TestConfigurationSetContactListOptionsRoundTrip(t *testing.T) {
	none := &types.ContactListOptionsMemberNoContactListOptions{}
	for _, want := range []types.ContactListOptions{
		nil,
		none,
		&types.ContactListOptionsMemberListManagementOptions{Value: types.ConfigurationSetListManagementOptions{
			ContactListName: aws.String("customers"),
		}},
		&types.ContactListOptionsMemberListManagementOptions{Value: types.ConfigurationSetListManagementOptions{
			ContactListName: aws.String("customers"),
			TopicName:       aws.String("news"),
		}},
	} {
		d := resourceConfigurationSet().Data(nil)
		if err := d.Set("contact_list_options", flattenContactListOptions(want, true)); err != nil {
			t.Fatal(err)
		}
		if got := expandContactListOptions(d.Get("contact_list_options").([]any)); !reflect.DeepEqual(got, want) {
			t.Errorf("got %#v, want %#v", got, want)
		}
	}
	if got := flattenContactListOptions(none, false); got != nil {
		t.Errorf("removed block reappeared: %v", got)
	}
	if got := expandContactListOptions([]any{map[string]any{"no_contact_list_options": []any{nil}}}); !reflect.DeepEqual(got, none) {
		t.Errorf("nil empty block expanded to %#v", got)
	}
}

func TestConfigurationSetContactListOptionsRemoval(t *testing.T) {
	r := resourceConfigurationSet()
	d := r.Data(nil)
	d.SetId("example")
	if err := d.Set("configuration_set_name", "example"); err != nil {
		t.Fatal(err)
	}
	list := &types.ContactListOptionsMemberListManagementOptions{
		Value: types.ConfigurationSetListManagementOptions{ContactListName: aws.String("customers")},
	}
	if err := d.Set("contact_list_options", flattenContactListOptions(list, true)); err != nil {
		t.Fatal(err)
	}
	config := terraform.NewResourceConfigRaw(map[string]any{"configuration_set_name": "example"})
	diff, err := r.Diff(t.Context(), d.State(), config, nil)
	if err != nil {
		t.Fatal(err)
	}
	if diff == nil || diff.RequiresNew() || diff.Attributes["contact_list_options.#"] == nil {
		t.Fatalf("expected an in-place removal, got %v", diff)
	}
	if err := d.Set("contact_list_options", flattenContactListOptions(&types.ContactListOptionsMemberNoContactListOptions{}, false)); err != nil {
		t.Fatal(err)
	}
	if got := expandContactListOptions(d.Get("contact_list_options").([]any)); got != nil {
		t.Fatalf("removed contact list retained in state: %#v", got)
	}
	diff, err = r.Diff(t.Context(), d.State(), config, nil)
	if err != nil {
		t.Fatal(err)
	}
	if diff != nil && diff.Attributes["contact_list_options.#"] != nil {
		t.Fatalf("unexpected second removal: %v", diff)
	}
}

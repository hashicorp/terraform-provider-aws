// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package iam

import (
	"fmt"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	awstypes "github.com/aws/aws-sdk-go-v2/service/iam/types"
	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestOIDCContextProviderRoundTrip(t *testing.T) {
	t.Parallel()

	for name, want := range map[string]*awstypes.ContextProvider{
		"absent": nil,
		"static subject type": {
			SubjectSourceKey: aws.String("sub"),
			SubjectTypeValue: aws.String("workload"),
			KeyDefinitionList: []awstypes.ContextProviderKeyDefinition{
				{SourceKey: aws.String("repository_id"), TargetKey: aws.String("repositoryId")},
			},
		},
		"subject type claim": {
			SubjectSourceKey:     aws.String("sub"),
			SubjectTypeSourceKey: aws.String("principal_type"),
			KeyDefinitionList: []awstypes.ContextProviderKeyDefinition{
				{SourceKey: aws.String("environment_name")},
			},
		},
		"subject only": {SubjectSourceKey: aws.String("sub")},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			r := resourceOpenIDConnectProvider()
			d := schema.TestResourceDataRaw(t, r.SchemaMap(), nil)
			if err := d.Set("context_provider", flattenOIDCContextProvider(want)); err != nil {
				t.Fatal(err)
			}

			got := expandOIDCContextProvider(d.Get("context_provider").([]any))
			if diff := cmp.Diff(want, got, cmp.AllowUnexported(awstypes.ContextProvider{}, awstypes.ContextProviderKeyDefinition{})); diff != "" {
				t.Errorf("context provider round trip (-want +got):\n%s", diff)
			}

			if err := d.Set("context_provider", flattenOIDCContextProvider(nil)); err != nil {
				t.Fatal(err)
			}
			if got := expandOIDCContextProvider(d.Get("context_provider").([]any)); got != nil {
				t.Errorf("cleared context provider: got %#v", got)
			}
		})
	}
}

func TestOIDCContextProviderKeyDefinitionHash(t *testing.T) {
	t.Parallel()

	contextProvider := resourceOpenIDConnectProvider().SchemaMap()["context_provider"].Elem.(*schema.Resource)
	hash := contextProvider.SchemaMap()["key_definition"].Set

	omitted := map[string]any{"source_key": "tenant"}
	defaulted := map[string]any{"source_key": "tenant", "target_key": "tenant"}
	renamed := map[string]any{"source_key": "tenant", "target_key": "tenantID"}

	if hash(omitted) != hash(defaulted) {
		t.Error("omitted and IAM-defaulted target keys hashed differently")
	}
	if hash(defaulted) == hash(renamed) {
		t.Error("renaming the target key did not change the hash")
	}
}

func TestOIDCContextProviderValidation(t *testing.T) {
	t.Parallel()

	mappings := make([]any, 11)
	for i := range mappings {
		mappings[i] = map[string]any{
			"source_key": fmt.Sprintf("claim_%d", i),
			"target_key": fmt.Sprintf("context_%d", i),
		}
	}

	for _, tc := range []struct {
		name   string
		blocks []any
		block  map[string]any
		valid  bool
	}{
		{name: "absent", valid: true},
		{name: "subject only", block: map[string]any{"subject_source_key": "sub"}, valid: true},
		{name: "static subject type", block: map[string]any{"subject_source_key": "sub", "subject_type_value": "workload"}, valid: true},
		{name: "subject type claim", block: map[string]any{"subject_source_key": "sub", "subject_type_source_key": "claim"}, valid: true},
		{name: "both subject types", block: map[string]any{"subject_source_key": "sub", "subject_type_value": "workload", "subject_type_source_key": "claim"}},
		{name: "missing subject", block: map[string]any{"subject_type_value": "workload"}},
		{name: "invalid claim spacing", block: map[string]any{"subject_source_key": "a  b"}},
		{name: "invalid claim character", block: map[string]any{"subject_source_key": "a$b"}},
		{name: "subject claim too long", block: map[string]any{"subject_source_key": strings.Repeat("a", 129)}},
		{name: "subject type value too long", block: map[string]any{"subject_source_key": "sub", "subject_type_value": strings.Repeat("a", 129)}},
		{
			name: "optional target",
			block: map[string]any{
				"subject_source_key": "sub",
				"key_definition": []any{map[string]any{
					"source_key": "https://example.com/claim#key",
				}},
			},
			valid: true,
		},
		{
			name: "invalid target",
			block: map[string]any{
				"subject_source_key": "sub",
				"key_definition": []any{map[string]any{
					"source_key": "sub",
					"target_key": " trailing ",
				}},
			},
		},
		{
			name: "static subject type with maximum mappings",
			block: map[string]any{
				"subject_source_key": strings.Repeat("a", 128),
				"subject_type_value": strings.Repeat("b", 128),
				"key_definition":     mappings[:10],
			},
			valid: true,
		},
		{
			name: "subject type claim with mixed mappings",
			block: map[string]any{
				"subject_source_key":      "subject claim",
				"subject_type_source_key": "principal_type",
				"key_definition": []any{
					map[string]any{"source_key": "department", "target_key": "departmentName"},
					map[string]any{"source_key": "tenant"},
				},
			},
			valid: true,
		},
		{
			name: "too many mappings",
			block: map[string]any{
				"subject_source_key": "sub",
				"key_definition":     mappings,
			},
		},
		{
			name: "mapping missing source",
			block: map[string]any{
				"subject_source_key": "sub",
				"key_definition":     []any{map[string]any{"target_key": "departmentName"}},
			},
		},
		{
			name: "multiple context providers",
			blocks: []any{
				map[string]any{"subject_source_key": "sub"},
				map[string]any{"subject_source_key": "subject"},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			config := map[string]any{
				"client_id_list": []any{"sts.amazonaws.com"},
				names.AttrURL:    "https://idp.example.com",
			}
			if tc.blocks != nil {
				config["context_provider"] = tc.blocks
			}
			if tc.block != nil {
				config["context_provider"] = []any{tc.block}
			}
			diags := resourceOpenIDConnectProvider().Validate(terraform.NewResourceConfigRaw(config))
			if diags.HasError() == tc.valid {
				t.Errorf("valid = %t, got diagnostics: %v", tc.valid, diags)
			}
		})
	}
}

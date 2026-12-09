// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package iam

import (
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awstypes "github.com/aws/aws-sdk-go-v2/service/iam/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestDataSourcePolicySchema(t *testing.T) {
	t.Parallel()

	schemaMap := dataSourcePolicy().SchemaFunc()

	for _, name := range []string{"create_date", "default_version_id", "update_date"} {
		attr, ok := schemaMap[name]
		if !ok {
			t.Fatalf("schema missing %q attribute", name)
		}
		if attr.Type != schema.TypeString {
			t.Errorf("%q Type = %v, want %v", name, attr.Type, schema.TypeString)
		}
		if !attr.Computed {
			t.Errorf("%q Computed = false, want true", name)
		}
		if attr.Optional || attr.Required {
			t.Errorf("%q Optional, Required = %t, %t, want false, false", name, attr.Optional, attr.Required)
		}
	}
}

func TestDataSourcePolicyFlatten(t *testing.T) {
	t.Parallel()

	createDate := time.Date(2024, time.August, 19, 16, 12, 55, 0, time.UTC)
	updateDate := time.Date(2024, time.August, 19, 16, 12, 55, 0, time.UTC)

	testCases := map[string]struct {
		policy               *awstypes.Policy
		wantCreateDate       string
		wantDefaultVersionID string
		wantUpdateDate       string
	}{
		"all fields set": {
			policy: &awstypes.Policy{
				CreateDate:       aws.Time(createDate),
				DefaultVersionId: aws.String("v6"),
				UpdateDate:       aws.Time(updateDate),
			},
			wantCreateDate:       "2024-08-19T16:12:55Z",
			wantDefaultVersionID: "v6",
			wantUpdateDate:       "2024-08-19T16:12:55Z",
		},
		"nil fields": {
			policy:               &awstypes.Policy{},
			wantCreateDate:       "",
			wantDefaultVersionID: "",
			wantUpdateDate:       "",
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			d := schema.TestResourceDataRaw(t, dataSourcePolicy().SchemaFunc(), map[string]any{})

			dataSourcePolicyFlatten(tc.policy, d)

			if got := d.Get("create_date").(string); got != tc.wantCreateDate {
				t.Errorf("create_date = %q, want %q", got, tc.wantCreateDate)
			}
			if got := d.Get("default_version_id").(string); got != tc.wantDefaultVersionID {
				t.Errorf("default_version_id = %q, want %q", got, tc.wantDefaultVersionID)
			}
			if got := d.Get("update_date").(string); got != tc.wantUpdateDate {
				t.Errorf("update_date = %q, want %q", got, tc.wantUpdateDate)
			}
		})
	}
}

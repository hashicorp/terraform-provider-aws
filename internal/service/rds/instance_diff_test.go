// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package rds

import (
	"strconv"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/rds"
	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestDBInstancePopulateModifyEngineLifecycleSupport(t *testing.T) {
	t.Parallel()

	const attr = "engine_lifecycle_support"
	testCases := map[string]struct {
		prior  string
		config string
		want   *string
	}{
		"disable extended support": {
			prior: engineLifecycleSupport, config: engineLifecycleSupportDisabled,
			want: aws.String(engineLifecycleSupportDisabled),
		},
		"enable extended support": {
			prior: engineLifecycleSupportDisabled, config: engineLifecycleSupport,
			want: aws.String(engineLifecycleSupport),
		},
		"unchanged": {
			prior: engineLifecycleSupport, config: engineLifecycleSupport,
		},
		"omitted with a prior value": {
			prior: engineLifecycleSupportDisabled,
		},
		"omitted from legacy state and config": {},
		"configured on legacy state": {
			config: engineLifecycleSupportDisabled,
			want:   aws.String(engineLifecycleSupportDisabled),
		},
	}

	for name, test := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			resource := resourceInstance()
			schemaMap := resource.SchemaMap()
			state := &terraform.InstanceState{
				ID: "db-ABCDEFGHIJKLMNOPQRSTUVWXYZ",
				Attributes: map[string]string{
					names.AttrAutoMinorVersionUpgrade: strconv.FormatBool(schemaMap[names.AttrAutoMinorVersionUpgrade].Default.(bool)),
					"instance_class":                  "db.t3.micro",
				},
			}
			if test.prior != "" {
				state.Attributes[attr] = test.prior
			}
			config := map[string]any{"instance_class": "db.t3.micro"}
			if test.config != "" {
				config[attr] = test.config
			}

			diff, err := resource.Diff(t.Context(), state, terraform.NewResourceConfigRaw(config), nil)
			if err != nil {
				t.Fatal(err)
			}
			if diff.RequiresNew() {
				t.Fatal("expected an in-place change")
			}

			data, err := schema.InternalMap(schemaMap).Data(state, diff)
			if err != nil {
				t.Fatal(err)
			}
			input := &rds.ModifyDBInstanceInput{}
			needsModify, diags := dbInstancePopulateModify(input, data)
			if diags.HasError() {
				t.Fatalf("unexpected diagnostics: %v", diags)
			}
			if diff := cmp.Diff(test.want, input.EngineLifecycleSupport); diff != "" {
				t.Errorf("unexpected EngineLifecycleSupport (-want +got):\n%s", diff)
			}
			if want := test.want != nil; needsModify != want {
				t.Errorf("needsModify = %t, want %t", needsModify, want)
			}
		})
	}
}

func TestInstanceReplicateSourceDBSuppressDiff(t *testing.T) {
	t.Parallel()

	type testCase struct {
		old, new string
		expected bool
	}
	testCases := map[string]testCase{
		"no values": {
			old:      "",
			new:      "",
			expected: false,
		},

		"old ARN same identifier": {
			old:      "arn:aws:rds:us-west-2:123456789012:db:test", //lintignore:AWSAT003,AWSAT005
			new:      "test",
			expected: true,
		},

		"old ARN different identifier": {
			old:      "arn:aws:rds:us-west-2:123456789012:db:test1", //lintignore:AWSAT003,AWSAT005
			new:      "test2",
			expected: false,
		},

		"new ARN same identifier": {
			old:      "test",
			new:      "arn:aws:rds:us-west-2:123456789012:db:test", //lintignore:AWSAT003,AWSAT005
			expected: true,
		},

		"new ARN different identifier": {
			old:      "test2",
			new:      "arn:aws:rds:us-west-2:123456789012:db:test1", //lintignore:AWSAT003,AWSAT005
			expected: false,
		},

		"both ARN": {
			old:      "arn:aws:rds:us-west-2:123456789012:db:test1", //lintignore:AWSAT003,AWSAT005
			new:      "arn:aws:rds:us-west-2:123456789012:db:test2", //lintignore:AWSAT003,AWSAT005
			expected: false,
		},

		"neither ARN": {
			old:      "test1",
			new:      "test2",
			expected: false,
		},
	}

	for name, test := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			v := instanceReplicateSourceDBSuppressDiff("", test.old, test.new, nil)
			if e, a := test.expected, v; e != a {
				t.Errorf("unexpected result: expected %t, got %t", e, a)
			}
		})
	}
}

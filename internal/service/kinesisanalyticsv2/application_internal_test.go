// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package kinesisanalyticsv2

import (
	"testing"

	awstypes "github.com/aws/aws-sdk-go-v2/service/kinesisanalyticsv2/types"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

const systemRollbackConfigurationAttribute = "application_system_rollback_configuration"

func TestApplicationSystemRollbackConfigurationSchemaLeavesUnconfiguredApplicationsWithoutDiff(t *testing.T) {
	t.Parallel()

	applicationConfiguration := resourceApplication().SchemaMap()["application_configuration"].Elem.(*schema.Resource).Schema
	block, ok := applicationConfiguration[systemRollbackConfigurationAttribute]
	if !ok {
		t.Fatalf("attribute %q missing from application_configuration", systemRollbackConfigurationAttribute)
	}

	type args struct {
		attribute *schema.Schema
	}
	type want struct {
		Type                         schema.ValueType
		Optional, Computed, Required bool
		MaxItems                     int
	}
	cases := map[string]struct {
		args args
		want want
	}{
		"Block": {
			args: args{attribute: block},
			want: want{Type: schema.TypeList, Optional: true, Computed: true, MaxItems: 1},
		},
		"RollbackEnabled": {
			args: args{attribute: block.Elem.(*schema.Resource).Schema["rollback_enabled"]},
			want: want{Type: schema.TypeBool, Required: true},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := want{
				Type:     tc.args.attribute.Type,
				Optional: tc.args.attribute.Optional,
				Computed: tc.args.attribute.Computed,
				Required: tc.args.attribute.Required,
				MaxItems: tc.args.attribute.MaxItems,
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("-want +got:\n%s", diff)
			}
		})
	}
}

func TestExpandApplicationSystemRollbackConfiguration(t *testing.T) {
	t.Parallel()

	type args struct {
		block []any
	}
	type want struct {
		Create *awstypes.ApplicationSystemRollbackConfiguration
		Update *awstypes.ApplicationSystemRollbackConfigurationUpdate
	}
	cases := map[string]struct {
		args args
		want want
	}{
		"Unset": {
			args: args{block: []any{}},
			want: want{},
		},
		"Enabled": {
			args: args{block: []any{map[string]any{"rollback_enabled": true}}},
			want: want{
				Create: &awstypes.ApplicationSystemRollbackConfiguration{RollbackEnabled: new(true)},
				Update: &awstypes.ApplicationSystemRollbackConfigurationUpdate{RollbackEnabledUpdate: new(true)},
			},
		},
		"DisabledIsSentExplicitly": {
			args: args{block: []any{map[string]any{"rollback_enabled": false}}},
			want: want{
				Create: &awstypes.ApplicationSystemRollbackConfiguration{RollbackEnabled: new(false)},
				Update: &awstypes.ApplicationSystemRollbackConfigurationUpdate{RollbackEnabledUpdate: new(false)},
			},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			applicationConfiguration := []any{map[string]any{systemRollbackConfigurationAttribute: tc.args.block}}
			got := want{
				Create: expandApplicationConfiguration(applicationConfiguration).ApplicationSystemRollbackConfiguration,
				Update: expandApplicationSystemRollbackConfigurationUpdate(tc.args.block),
			}
			ignoreUnexported := cmpopts.IgnoreUnexported(
				awstypes.ApplicationSystemRollbackConfiguration{},
				awstypes.ApplicationSystemRollbackConfigurationUpdate{},
			)
			if diff := cmp.Diff(tc.want, got, ignoreUnexported); diff != "" {
				t.Errorf("-want +got:\n%s", diff)
			}
		})
	}
}

func TestFlattenApplicationSystemRollbackConfigurationIntoState(t *testing.T) {
	t.Parallel()

	type args struct {
		description *awstypes.ApplicationSystemRollbackConfigurationDescription
	}
	type want struct {
		Block []any
	}
	cases := map[string]struct {
		args args
		want want
	}{
		"NotReturned": {
			args: args{},
			want: want{},
		},
		"Enabled": {
			args: args{description: &awstypes.ApplicationSystemRollbackConfigurationDescription{RollbackEnabled: new(true)}},
			want: want{Block: []any{map[string]any{"rollback_enabled": true}}},
		},
		"Disabled": {
			args: args{description: &awstypes.ApplicationSystemRollbackConfigurationDescription{RollbackEnabled: new(false)}},
			want: want{Block: []any{map[string]any{"rollback_enabled": false}}},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			d := schema.TestResourceDataRaw(t, resourceApplication().SchemaMap(), map[string]any{})
			flattened := flattenApplicationConfigurationDescription(&awstypes.ApplicationConfigurationDescription{
				ApplicationSystemRollbackConfigurationDescription: tc.args.description,
			})
			if err := d.Set("application_configuration", flattened); err != nil {
				t.Fatalf("setting application_configuration: %s", err)
			}

			got := want{Block: d.Get("application_configuration.0." + systemRollbackConfigurationAttribute).([]any)}
			if diff := cmp.Diff(tc.want, got, cmpopts.EquateEmpty()); diff != "" {
				t.Errorf("-want +got:\n%s", diff)
			}
		})
	}
}

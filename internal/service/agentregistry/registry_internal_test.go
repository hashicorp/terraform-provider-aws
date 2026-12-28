// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package agentregistry

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/agentregistrycontrol"
	awstypes "github.com/aws/aws-sdk-go-v2/service/agentregistrycontrol/types"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
)

func TestRegistryCustomJWTAuthorizerValidation(t *testing.T) {
	t.Parallel()

	for name, testCase := range map[string]struct {
		customClaim bool
		emptyClaims bool
		wantError   bool
	}{
		"custom claim only": {customClaim: true},
		"null claims":       {wantError: true},
		"empty claims":      {emptyClaims: true, wantError: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			r, err := newRegistryResource(ctx)
			if err != nil {
				t.Fatal(err)
			}
			var schemaResponse resource.SchemaResponse
			r.Schema(ctx, resource.SchemaRequest{}, &schemaResponse)
			discoveryBlock := schemaResponse.Schema.Blocks["discovery_configuration"].(schema.ListNestedBlock)
			authorizerBlock := discoveryBlock.NestedObject.Blocks["authorizer_configuration"].(schema.ListNestedBlock)
			jwtBlock := authorizerBlock.NestedObject.Blocks["custom_jwt_authorizer"].(schema.ListNestedBlock)

			model, diags := fwtypes.Nullified[customJWTAuthorizerConfigurationModel](ctx)
			if diags.HasError() {
				t.Fatal(diags)
			}
			model.DiscoveryURL = types.StringValue("https://accounts.google.com/.well-known/openid-configuration")
			if testCase.emptyClaims {
				model.CustomClaims = fwtypes.NewSetNestedObjectValueOfValueSliceMust(ctx, []customClaimValidationTypeModel{})
			}
			if testCase.customClaim {
				model.CustomClaims = fwtypes.NewSetNestedObjectValueOfPtrMust(ctx, &customClaimValidationTypeModel{
					InboundTokenClaimName:      types.StringValue("claim_99"),
					InboundTokenClaimValueType: fwtypes.StringEnumValue(awstypes.InboundTokenClaimValueTypeString),
					AuthorizingClaimMatchValue: fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &authorizingClaimMatchValueTypeModel{
						ClaimMatchOperator: fwtypes.StringEnumValue(awstypes.ClaimMatchOperatorTypeEquals),
						ClaimMatchValue: fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &claimMatchValueTypeModel{
							MatchValueString:     types.StringValue("value01"),
							MatchValueStringList: fwtypes.NewSetValueOfNull[types.String](ctx),
						}),
					}),
				})
			}

			state := tfsdk.State{Schema: schemaResponse.Schema, Raw: tftypes.NewValue(schemaResponse.Schema.Type().TerraformType(ctx), nil)}
			discovery := fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &discoveryConfigurationModel{
				AuthorizerType: fwtypes.StringEnumValue(awstypes.RegistryAuthorizerTypeCustomJwt),
				AuthorizerConfiguration: fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &authorizerConfigurationModel{
					CustomJWTAuthorizer: fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &model),
				}),
			})
			if diags := state.SetAttribute(ctx, path.Root("discovery_configuration"), discovery); diags.HasError() {
				t.Fatal(diags)
			}
			request := validator.ObjectRequest{
				Config:         tfsdk.Config{Schema: schemaResponse.Schema, Raw: state.Raw},
				ConfigValue:    fwtypes.NewObjectValueOfMust(ctx, &model).ObjectValue,
				Path:           path.Root("discovery_configuration").AtListIndex(0).AtName("authorizer_configuration").AtListIndex(0).AtName("custom_jwt_authorizer").AtListIndex(0),
				PathExpression: path.MatchRoot("discovery_configuration").AtListIndex(0).AtName("authorizer_configuration").AtListIndex(0).AtName("custom_jwt_authorizer").AtListIndex(0),
			}
			var response validator.ObjectResponse
			for _, v := range jwtBlock.NestedObject.Validators {
				v.ValidateObject(ctx, request, &response)
			}
			if got := response.Diagnostics.HasError(); got != testCase.wantError {
				t.Fatalf("HasError = %t, want %t; diagnostics: %v", got, testCase.wantError, response.Diagnostics)
			}
			if testCase.wantError {
				if got := response.Diagnostics.Errors(); len(got) != 1 || got[0].Summary() != "Invalid Attribute Combination" {
					t.Fatalf("unexpected diagnostics: %v", got)
				}
			}
		})
	}
}

func TestRegistryRecordTypeSchemaOverrideValidation(t *testing.T) {
	t.Parallel()

	override := func(recordType fwtypes.StringEnum[awstypes.RecordType], schema string) recordTypeSchemaOverrideModel {
		return recordTypeSchemaOverrideModel{
			RecordType: recordType,
			Schema:     jsontypes.NewNormalizedValue(schema),
		}
	}
	mcp := fwtypes.StringEnumValue(awstypes.RecordTypeMcp)
	agent := fwtypes.StringEnumValue(awstypes.RecordTypeAgent)
	unknown := fwtypes.StringEnumUnknown[awstypes.RecordType]()

	for name, testCase := range map[string]struct {
		overrides  []recordTypeSchemaOverrideModel
		wantErrors int
	}{
		"distinct record types": {
			overrides: []recordTypeSchemaOverrideModel{
				override(mcp, `{"type":"object"}`),
				override(agent, `{"type":"object"}`),
			},
		},
		"duplicate record type": {
			overrides: []recordTypeSchemaOverrideModel{
				override(mcp, `{"type":"object"}`),
				override(mcp, `{"type":"object","properties":{"team":{"type":"string"}}}`),
				override(agent, `{"type":"object"}`),
			},
			wantErrors: 1,
		},
		"duplicate record types": {
			overrides: []recordTypeSchemaOverrideModel{
				override(mcp, `{"type":"object"}`),
				override(mcp, `{"type":"object","properties":{"team":{"type":"string"}}}`),
				override(agent, `{"type":"object"}`),
				override(agent, `{"type":"object","properties":{"team":{"type":"string"}}}`),
			},
			wantErrors: 2,
		},
		"unknown record types": {
			overrides: []recordTypeSchemaOverrideModel{
				override(mcp, `{"type":"object"}`),
				override(unknown, `{"type":"object","properties":{"team":{"type":"string"}}}`),
				override(unknown, `{"type":"object","properties":{"owner":{"type":"string"}}}`),
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			r, err := newRegistryResource(ctx)
			if err != nil {
				t.Fatal(err)
			}
			var schemaResponse resource.SchemaResponse
			r.Schema(ctx, resource.SchemaRequest{}, &schemaResponse)
			configurationBlock := schemaResponse.Schema.Blocks["custom_metadata_schema_configuration"].(schema.ListNestedBlock)
			overrideBlock := configurationBlock.NestedObject.Blocks["record_type_schema_override"].(schema.SetNestedBlock)

			overrides := fwtypes.NewSetNestedObjectValueOfValueSliceMust(ctx, testCase.overrides)
			request := validator.SetRequest{
				ConfigValue:    overrides.SetValue,
				Path:           path.Root("custom_metadata_schema_configuration").AtListIndex(0).AtName("record_type_schema_override"),
				PathExpression: path.MatchRoot("custom_metadata_schema_configuration").AtListIndex(0).AtName("record_type_schema_override"),
			}
			var response validator.SetResponse
			for _, v := range overrideBlock.Validators {
				v.ValidateSet(ctx, request, &response)
			}
			if got := response.Diagnostics.ErrorsCount(); got != testCase.wantErrors {
				t.Fatalf("ErrorsCount = %d, want %d; diagnostics: %v", got, testCase.wantErrors, response.Diagnostics)
			}
			for _, d := range response.Diagnostics.Errors() {
				if got, want := d.Summary(), "Duplicate Record Type"; got != want {
					t.Errorf("Summary = %q, want %q", got, want)
				}
			}
		})
	}
}

func TestRecordVisibilityConfigurationUpdate(t *testing.T) {
	t.Parallel()

	const (
		current = `{"statements":[{"effect":"Allow","principal":"*","resource":{"recordType":{"StringEquals":"MCP"}},"sid":"visible"}],"version":"1"}`
		updated = `{"statements":[{"effect":"Allow","principal":"*","resource":{"recordType":{"StringEquals":"AGENT"}},"sid":"visible"}],"version":"1"}`
		// current, formatted differently and with the keys in another order.
		reformatted = `{
  "version": "1",
  "statements": [
    {"sid": "visible", "effect": "Allow", "principal": "*", "resource": {"recordType": {"StringEquals": "MCP"}}}
  ]
}`
	)
	registry := func(status awstypes.RegistryStatus, pending bool) *agentregistrycontrol.GetRegistryOutput {
		state := &awstypes.RecordVisibilityConfigurationState{
			Current: &awstypes.CurrentRecordVisibilityConfiguration{
				Document: aws.String(current),
			},
		}
		if pending {
			state.Pending = &awstypes.PendingRecordVisibilityConfiguration{}
		}
		return &agentregistrycontrol.GetRegistryOutput{
			Status:                             status,
			RecordVisibilityConfigurationState: state,
		}
	}
	put := func(document string) awstypes.RecordVisibilityConfigurationUpdate {
		return &awstypes.RecordVisibilityConfigurationUpdateMemberPut{
			Value: awstypes.RecordVisibilityConfigurationPut{
				Document: aws.String(document),
			},
		}
	}
	del := &awstypes.RecordVisibilityConfigurationUpdateMemberDelete{}

	for name, testCase := range map[string]struct {
		plan, state jsontypes.Normalized
		registry    *agentregistrycontrol.GetRegistryOutput
		want        awstypes.RecordVisibilityConfigurationUpdate
	}{
		"no change": {
			plan:     jsontypes.NewNormalizedValue(current),
			state:    jsontypes.NewNormalizedValue(current),
			registry: registry(awstypes.RegistryStatusReady, false),
		},
		"no change, no configuration": {
			plan:     jsontypes.NewNormalizedNull(),
			state:    jsontypes.NewNormalizedNull(),
			registry: &agentregistrycontrol.GetRegistryOutput{Status: awstypes.RegistryStatusReady},
		},
		"no change, registry not read": {
			plan:  jsontypes.NewNormalizedValue(current),
			state: jsontypes.NewNormalizedValue(current),
		},
		"reformatted": {
			plan:     jsontypes.NewNormalizedValue(reformatted),
			state:    jsontypes.NewNormalizedValue(current),
			registry: registry(awstypes.RegistryStatusReady, false),
		},
		"reformatted, update failed, change pending": {
			plan:     jsontypes.NewNormalizedValue(reformatted),
			state:    jsontypes.NewNormalizedValue(current),
			registry: registry(awstypes.RegistryStatusUpdateFailed, true),
			want:     put(reformatted),
		},
		"changed": {
			plan:  jsontypes.NewNormalizedValue(updated),
			state: jsontypes.NewNormalizedValue(current),
			want:  put(updated),
		},
		"added": {
			plan:  jsontypes.NewNormalizedValue(current),
			state: jsontypes.NewNormalizedNull(),
			want:  put(current),
		},
		"removed": {
			plan:  jsontypes.NewNormalizedNull(),
			state: jsontypes.NewNormalizedValue(current),
			want:  del,
		},
		"update failed, change pending, planned value": {
			plan:     jsontypes.NewNormalizedValue(current),
			state:    jsontypes.NewNormalizedValue(current),
			registry: registry(awstypes.RegistryStatusUpdateFailed, true),
			want:     put(current),
		},
		"update failed, change pending, no planned value": {
			plan:  jsontypes.NewNormalizedNull(),
			state: jsontypes.NewNormalizedNull(),
			registry: &agentregistrycontrol.GetRegistryOutput{
				Status: awstypes.RegistryStatusUpdateFailed,
				RecordVisibilityConfigurationState: &awstypes.RecordVisibilityConfigurationState{
					Pending: &awstypes.PendingRecordVisibilityConfiguration{},
				},
			},
			want: del,
		},
		"update failed, nothing pending": {
			plan:     jsontypes.NewNormalizedValue(current),
			state:    jsontypes.NewNormalizedValue(current),
			registry: registry(awstypes.RegistryStatusUpdateFailed, false),
		},
		"update failed, no visibility state": {
			plan:     jsontypes.NewNormalizedNull(),
			state:    jsontypes.NewNormalizedNull(),
			registry: &agentregistrycontrol.GetRegistryOutput{Status: awstypes.RegistryStatusUpdateFailed},
		},
		"change pending, not failed": {
			plan:     jsontypes.NewNormalizedValue(current),
			state:    jsontypes.NewNormalizedValue(current),
			registry: registry(awstypes.RegistryStatusReady, true),
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			unchanged, diags := recordVisibilityConfigurationUnchanged(t.Context(), testCase.plan, testCase.state)
			if diags.HasError() {
				t.Fatalf("unexpected error: %v", diags)
			}

			got := recordVisibilityConfigurationUpdate(t.Context(), testCase.plan, unchanged, testCase.registry)
			if diff := cmp.Diff(testCase.want, got, cmpopts.IgnoreUnexported(
				awstypes.RecordVisibilityConfigurationUpdateMemberPut{},
				awstypes.RecordVisibilityConfigurationPut{},
				awstypes.RecordVisibilityConfigurationUpdateMemberDelete{},
				awstypes.RecordVisibilityConfigurationDelete{},
			)); diff != "" {
				t.Errorf("unexpected diff (-want +got): %s", diff)
			}
		})
	}
}

func TestRecordVisibilityConfigurationUnchanged(t *testing.T) {
	t.Parallel()

	const (
		current     = `{"statements":[{"effect":"Allow","principal":"*","sid":"visible"}],"version":"1"}`
		reformatted = `{
  "version": "1",
  "statements": [{"sid": "visible", "effect": "Allow", "principal": "*"}]
}`
		updated = `{"statements":[{"effect":"Deny","principal":"*","sid":"visible"}],"version":"1"}`
	)

	for name, testCase := range map[string]struct {
		plan, state jsontypes.Normalized
		want        bool
	}{
		"equal":            {plan: jsontypes.NewNormalizedValue(current), state: jsontypes.NewNormalizedValue(current), want: true},
		"both null":        {plan: jsontypes.NewNormalizedNull(), state: jsontypes.NewNormalizedNull(), want: true},
		"reformatted":      {plan: jsontypes.NewNormalizedValue(reformatted), state: jsontypes.NewNormalizedValue(current), want: true},
		"changed":          {plan: jsontypes.NewNormalizedValue(updated), state: jsontypes.NewNormalizedValue(current)},
		"added":            {plan: jsontypes.NewNormalizedValue(current), state: jsontypes.NewNormalizedNull()},
		"removed":          {plan: jsontypes.NewNormalizedNull(), state: jsontypes.NewNormalizedValue(current)},
		"unknown":          {plan: jsontypes.NewNormalizedUnknown(), state: jsontypes.NewNormalizedValue(current)},
		"unknown in state": {plan: jsontypes.NewNormalizedValue(current), state: jsontypes.NewNormalizedUnknown()},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, diags := recordVisibilityConfigurationUnchanged(t.Context(), testCase.plan, testCase.state)
			if diags.HasError() {
				t.Fatalf("unexpected error: %v", diags)
			}
			if got != testCase.want {
				t.Errorf("recordVisibilityConfigurationUnchanged() = %t, want %t", got, testCase.want)
			}
		})
	}
}

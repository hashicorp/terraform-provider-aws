// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package bedrockagentcore

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/hashicorp/aws-sdk-go-base/v2/endpoints"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/provider/framework/resourceattribute"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/names"
)

type harnessTestRoundTripper func(*http.Request) (*http.Response, error)

func (f harnessTestRoundTripper) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

func TestHarnessUpdateTagsOnlyPreservesComputedAttributes(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	state, diags := fwtypes.Nullified[harnessResourceModel](ctx)
	if diags.HasError() {
		t.Fatal(diags)
	}

	state.Timeouts = timeouts.Value{
		Object: types.ObjectNull(map[string]attr.Type{
			"create": types.StringType,
			"update": types.StringType,
			"delete": types.StringType,
		}),
	}
	state.EnvironmentVariables = fwtypes.NewMapValueOfMust[types.String](ctx, map[string]attr.Value{
		"SECRET": types.StringValue("value"),
	})
	state.TagsAll, diags = tftags.NewMapValue(map[string]attr.Value{
		"billing": types.StringValue("a"),
	})
	if diags.HasError() {
		t.Fatal(diags)
	}

	runtime, diags := fwtypes.Nullified[harnessAgentCoreRuntimeEnvironmentModel](ctx)
	if diags.HasError() {
		t.Fatal(diags)
	}
	runtime.AgentRuntimeARN = types.StringValue("arn:aws:bedrock-agentcore:us-east-1:123456789012:runtime/test-123")
	runtime.AgentRuntimeID = types.StringValue("test-123")
	runtime.AgentRuntimeName = types.StringValue("test")
	state.EnvironmentActual = fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []harnessEnvironmentProviderModel{{
		AgentCoreRuntimeEnvironment: fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &runtime),
	}})

	disabled, diags := fwtypes.Nullified[harnessDisabledMemoryConfigurationModel](ctx)
	if diags.HasError() {
		t.Fatal(diags)
	}
	memory, diags := fwtypes.Nullified[harnessMemoryConfigurationModel](ctx)
	if diags.HasError() {
		t.Fatal(diags)
	}
	memory.Disabled = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &disabled)
	state.MemoryActual = fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []harnessMemoryConfigurationModel{memory})

	plan := state
	plan.EnvironmentActual = fwtypes.NewListNestedObjectValueOfUnknown[harnessEnvironmentProviderModel](ctx)
	plan.EnvironmentVariables = fwtypes.NewMapValueOfUnknown[types.String](ctx)
	plan.MemoryActual = fwtypes.NewListNestedObjectValueOfUnknown[harnessMemoryConfigurationModel](ctx)
	plan.TagsAll, diags = tftags.NewMapValue(map[string]attr.Value{
		"billing": types.StringValue("b"),
	})
	if diags.HasError() {
		t.Fatal(diags)
	}

	client := new(conns.AWSClient)
	client.SetHTTPClient(ctx, &http.Client{
		Transport: harnessTestRoundTripper(func(request *http.Request) (*http.Response, error) {
			return nil, fmt.Errorf("unexpected AWS request: %s %s", request.Method, request.URL)
		}),
	})
	client.SetServicePackages(ctx, map[string]conns.ServicePackage{names.BedrockAgentCore: &servicePackage{}})
	providerConfig := conns.Config{
		AccessKey:               "test",
		SecretKey:               "test",
		Region:                  endpoints.UsEast1RegionID,
		SkipCredsValidation:     true,
		SkipRequestingAccountId: true,
		MaxRetries:              0,
		SharedConfigFiles:       []string{},
		SharedCredentialsFiles:  []string{},
	}
	client, configureDiags := providerConfig.ConfigureProvider(ctx, client)
	if configureDiags.HasError() {
		t.Fatal(configureDiags)
	}

	resourceWithConfigure, err := newHarnessResource(ctx)
	if err != nil {
		t.Fatal(err)
	}
	raw := resourceWithConfigure.(*harnessResource)

	var configureResponse resource.ConfigureResponse
	raw.Configure(ctx, resource.ConfigureRequest{ProviderData: client}, &configureResponse)
	if configureResponse.Diagnostics.HasError() {
		t.Fatal(configureResponse.Diagnostics)
	}

	var schemaResponse resource.SchemaResponse
	raw.Schema(ctx, resource.SchemaRequest{}, &schemaResponse)
	if schemaResponse.Diagnostics.HasError() {
		t.Fatal(schemaResponse.Diagnostics)
	}
	schemaResponse.Schema.Attributes[names.AttrRegion] = resourceattribute.Region()

	request := resource.UpdateRequest{
		Config: tfsdk.Config{Schema: schemaResponse.Schema},
		Plan:   tfsdk.Plan{Schema: schemaResponse.Schema},
		State:  tfsdk.State{Schema: schemaResponse.Schema},
	}
	if diags := request.Plan.Set(ctx, plan); diags.HasError() {
		t.Fatal(diags)
	}
	if diags := request.State.Set(ctx, state); diags.HasError() {
		t.Fatal(diags)
	}
	configPlan := tfsdk.Plan{Schema: schemaResponse.Schema}
	if diags := configPlan.Set(ctx, state); diags.HasError() {
		t.Fatal(diags)
	}
	request.Config.Raw = configPlan.Raw

	response := resource.UpdateResponse{
		State: tfsdk.State{Schema: schemaResponse.Schema, Raw: request.Plan.Raw},
	}
	raw.Update(ctx, request, &response)
	if response.Diagnostics.HasError() {
		t.Fatal(response.Diagnostics)
	}

	var got harnessResourceModel
	if diags := response.State.Get(ctx, &got); diags.HasError() {
		t.Fatal(diags)
	}
	if got.EnvironmentActual.IsUnknown() {
		t.Error("environment_actual is unknown after tag-only update")
	}
	if !got.EnvironmentActual.Equal(state.EnvironmentActual) {
		t.Error("environment_actual did not preserve state during tag-only update")
	}
	if got.EnvironmentVariables.IsUnknown() {
		t.Error("environment_variables is unknown after tag-only update")
	}
	if !got.EnvironmentVariables.Equal(state.EnvironmentVariables) {
		t.Error("environment_variables did not preserve state during tag-only update")
	}
	if got.MemoryActual.IsUnknown() {
		t.Error("memory_actual is unknown after tag-only update")
	}
	if !got.MemoryActual.Equal(state.MemoryActual) {
		t.Error("memory_actual did not preserve state during tag-only update")
	}
}

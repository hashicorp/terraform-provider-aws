// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package odb

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	odbtypes "github.com/aws/aws-sdk-go-v2/service/odb/types"
	"github.com/hashicorp/aws-sdk-go-base/v2/endpoints"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-log/tflogtest"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/provider/framework/resourceattribute"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestCloudAutonomousVMClusterScalingSchema(t *testing.T) {
	ctx := t.Context()
	r, err := newResourceCloudAutonomousVmCluster(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var response resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &response)
	for _, name := range []string{"cpu_core_count_per_node", "autonomous_data_storage_size_in_tbs", "total_container_databases"} {
		t.Run(name, func(t *testing.T) {
			switch a := response.Schema.Attributes[name].(type) {
			case schema.Int32Attribute:
				request := planmodifier.Int32Request{Plan: tfsdk.Plan{Raw: tftypes.NewValue(tftypes.String, "plan")}, State: tfsdk.State{Raw: tftypes.NewValue(tftypes.String, names.AttrState)}, PlanValue: types.Int32Value(20), StateValue: types.Int32Value(10), ConfigValue: types.Int32Value(20)}
				result := planmodifier.Int32Response{PlanValue: request.PlanValue}
				for _, modifier := range a.PlanModifiers {
					modifier.PlanModifyInt32(ctx, request, &result)
				}
				if result.RequiresReplace {
					t.Fatal("scaling must update the existing cluster")
				}
			case schema.Float64Attribute:
				request := planmodifier.Float64Request{Plan: tfsdk.Plan{Raw: tftypes.NewValue(tftypes.String, "plan")}, State: tfsdk.State{Raw: tftypes.NewValue(tftypes.String, names.AttrState)}, PlanValue: types.Float64Value(20), StateValue: types.Float64Value(10), ConfigValue: types.Float64Value(20)}
				result := planmodifier.Float64Response{PlanValue: request.PlanValue}
				for _, modifier := range a.PlanModifiers {
					modifier.PlanModifyFloat64(ctx, request, &result)
				}
				if result.RequiresReplace {
					t.Fatal("scaling must update the existing cluster")
				}
			default:
				t.Fatalf("unexpected scaling attribute type: %T", a)
			}
		})
	}

	for _, name := range []string{names.AttrDisplayName, names.AttrDescription, "license_model", "time_zone"} {
		t.Run("immutable "+name, func(t *testing.T) {
			a := response.Schema.Attributes[name].(schema.StringAttribute)
			request := planmodifier.StringRequest{
				Plan:      tfsdk.Plan{Raw: tftypes.NewValue(tftypes.String, "plan")},
				State:     tfsdk.State{Raw: tftypes.NewValue(tftypes.String, names.AttrState)},
				PlanValue: types.StringValue("new"), StateValue: types.StringValue("old"), ConfigValue: types.StringValue("new"),
			}
			result := planmodifier.StringResponse{PlanValue: request.PlanValue}
			for _, modifier := range a.PlanModifiers {
				modifier.PlanModifyString(ctx, request, &result)
			}
			if !result.RequiresReplace {
				t.Fatal("non-scaling changes must retain their replacement behavior")
			}
		})
	}

	for _, name := range []string{
		"autonomous_data_storage_percentage", "available_autonomous_data_storage_size_in_tbs", "available_container_databases", "available_cpus", "cpu_core_count", "cpu_percentage",
		"data_storage_size_in_gbs", "data_storage_size_in_tbs", "odb_node_storage_size_in_gbs", "exadata_storage_in_tbs_lowest_scaled_value", "max_acds_lowest_scaled_value", "memory_size_in_gbs",
		"non_provisionable_autonomous_container_databases", "percent_progress", "provisionable_autonomous_container_databases", "provisioned_autonomous_container_databases", "provisioned_cpus", "reclaimable_cpus", "reserved_cpus", names.AttrStatus, names.AttrStatusReason,
	} {
		t.Run(name, func(t *testing.T) {
			switch a := response.Schema.Attributes[name].(type) {
			case schema.Int32Attribute:
				request := planmodifier.Int32Request{Plan: tfsdk.Plan{Raw: tftypes.NewValue(tftypes.String, "plan")}, State: tfsdk.State{Raw: tftypes.NewValue(tftypes.String, names.AttrState)}, PlanValue: types.Int32Unknown(), StateValue: types.Int32Value(10), ConfigValue: types.Int32Null()}
				result := planmodifier.Int32Response{PlanValue: request.PlanValue}
				for _, modifier := range a.PlanModifiers {
					modifier.PlanModifyInt32(ctx, request, &result)
				}
				if !result.PlanValue.IsUnknown() {
					t.Fatal("derived capacity must remain unknown until scaling completes")
				}
			case schema.Float32Attribute:
				request := planmodifier.Float32Request{Plan: tfsdk.Plan{Raw: tftypes.NewValue(tftypes.String, "plan")}, State: tfsdk.State{Raw: tftypes.NewValue(tftypes.String, names.AttrState)}, PlanValue: types.Float32Unknown(), StateValue: types.Float32Value(10), ConfigValue: types.Float32Null()}
				result := planmodifier.Float32Response{PlanValue: request.PlanValue}
				for _, modifier := range a.PlanModifiers {
					modifier.PlanModifyFloat32(ctx, request, &result)
				}
				if !result.PlanValue.IsUnknown() {
					t.Fatal("derived capacity must remain unknown until scaling completes")
				}
			case schema.Float64Attribute:
				request := planmodifier.Float64Request{Plan: tfsdk.Plan{Raw: tftypes.NewValue(tftypes.String, "plan")}, State: tfsdk.State{Raw: tftypes.NewValue(tftypes.String, names.AttrState)}, PlanValue: types.Float64Unknown(), StateValue: types.Float64Value(10), ConfigValue: types.Float64Null()}
				result := planmodifier.Float64Response{PlanValue: request.PlanValue}
				for _, modifier := range a.PlanModifiers {
					modifier.PlanModifyFloat64(ctx, request, &result)
				}
				if !result.PlanValue.IsUnknown() {
					t.Fatal("derived capacity must remain unknown until scaling completes")
				}
			case schema.StringAttribute:
				request := planmodifier.StringRequest{Plan: tfsdk.Plan{Raw: tftypes.NewValue(tftypes.String, "plan")}, State: tfsdk.State{Raw: tftypes.NewValue(tftypes.String, names.AttrState)}, PlanValue: types.StringUnknown(), StateValue: types.StringValue("AVAILABLE"), ConfigValue: types.StringNull()}
				result := planmodifier.StringResponse{PlanValue: request.PlanValue}
				for _, modifier := range a.PlanModifiers {
					modifier.PlanModifyString(ctx, request, &result)
				}
				if !result.PlanValue.IsUnknown() {
					t.Fatal("lifecycle state must remain unknown until scaling completes")
				}
			default:
				t.Fatalf("unexpected derived attribute type: %T", a)
			}
		})
	}
}

func TestCloudAutonomousVMClusterUpdate(t *testing.T) {
	tests := map[string]struct {
		cpu             int32
		storage         float64
		containers      int32
		wantPayload     string
		getStatus       string
		updateError     bool
		getError        bool
		emptyGet        bool
		pendingFirst    bool
		staleFirst      bool
		partialCPU      int32
		oldContainers   int32
		updateTags      bool
		cancel          bool
		unknown         bool
		timeout         bool
		mutationTimeout bool
		ambiguousError  bool
		wantError       bool
	}{
		"CPU up":              {cpu: 48, storage: 5, containers: 1, wantPayload: `{"cpuCoreCountPerNode":48}`},
		"CPU down":            {cpu: 32, storage: 5, containers: 1, wantPayload: `{"cpuCoreCountPerNode":32}`},
		"storage up":          {cpu: 40, storage: 6.5, containers: 1, wantPayload: `{"autonomousDataStorageSizeInTBs":6.5}`},
		"storage down":        {cpu: 40, storage: 4, containers: 1, wantPayload: `{"autonomousDataStorageSizeInTBs":4}`},
		"containers up":       {cpu: 40, storage: 5, containers: 2, wantPayload: `{"totalContainerDatabases":2}`},
		"containers down":     {cpu: 40, storage: 5, containers: 1, oldContainers: 2, wantPayload: `{"totalContainerDatabases":1}`},
		"combined":            {cpu: 48, storage: 6, containers: 2, wantPayload: `{"cpuCoreCountPerNode":48,"autonomousDataStorageSizeInTBs":6,"totalContainerDatabases":2}`},
		"tag-only":            {cpu: 40, storage: 5, containers: 1, updateTags: true},
		"stale first read":    {cpu: 48, storage: 5, containers: 1, wantPayload: `{"cpuCoreCountPerNode":48}`, staleFirst: true},
		"canceled":            {cpu: 48, storage: 5, containers: 1, wantPayload: `{"cpuCoreCountPerNode":48}`, getStatus: "UPDATING", cancel: true, wantError: true},
		"unchanged":           {cpu: 40, storage: 5, containers: 1},
		"asynchronous":        {cpu: 48, storage: 5, containers: 1, wantPayload: `{"cpuCoreCountPerNode":48}`, pendingFirst: true},
		"update rejected":     {cpu: 48, storage: 5, containers: 1, wantPayload: `{"cpuCoreCountPerNode":48}`, updateError: true, updateTags: true, wantError: true},
		"failed partial":      {cpu: 48, storage: 5, containers: 1, wantPayload: `{"cpuCoreCountPerNode":48}`, getStatus: "FAILED", partialCPU: 44, updateTags: true, wantError: true},
		"read failed":         {cpu: 48, storage: 5, containers: 1, wantPayload: `{"cpuCoreCountPerNode":48}`, getError: true, wantError: true},
		"empty read":          {cpu: 48, storage: 5, containers: 1, wantPayload: `{"cpuCoreCountPerNode":48}`, emptyGet: true, wantError: true},
		"unknown capacity":    {cpu: 48, storage: 5, containers: 1, unknown: true, wantError: true},
		"ambiguous API error": {cpu: 48, storage: 5, containers: 1, wantPayload: `{"cpuCoreCountPerNode":48}`, updateError: true, ambiguousError: true, partialCPU: 44, getStatus: "UPDATING", updateTags: true, wantError: true},
		"mutation timeout":    {cpu: 48, storage: 5, containers: 1, wantPayload: `{"cpuCoreCountPerNode":48}`, mutationTimeout: true, wantError: true},
		"timeout preserves":   {cpu: 48, storage: 5, containers: 1, wantPayload: `{"cpuCoreCountPerNode":48}`, getStatus: "UPDATING", timeout: true, wantError: true},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			var logs bytes.Buffer
			ctx, cancel := context.WithCancel(tflogtest.RootLogger(t.Context(), &logs))
			defer cancel()
			state, diags := fwtypes.Nullified[cloudAutonomousVmClusterResourceModel](ctx)
			if diags.HasError() {
				t.Fatal(diags)
			}
			state.CloudAutonomousVmClusterId = types.StringValue("avmc-test")
			state.CpuCoreCountPerNode = types.Int32Value(40)
			state.AutonomousDataStorageSizeInTBs = types.Float64Value(5)
			state.TotalContainerDatabases = types.Int32Value(1)
			if test.oldContainers > 0 {
				state.TotalContainerDatabases = types.Int32Value(test.oldContainers)
			}
			state.Description = types.StringValue("sensitive-metadata-marker")
			state.Status = fwtypes.StringEnumValue(odbtypes.ResourceStatusAvailable)
			plan := state
			plan.CpuCoreCountPerNode = types.Int32Value(test.cpu)
			plan.AutonomousDataStorageSizeInTBs = types.Float64Value(test.storage)
			plan.TotalContainerDatabases = types.Int32Value(test.containers)
			if test.updateTags {
				plan.Tags = tftags.FlattenStringValueMap(ctx, map[string]string{"Name": "changed"})
				plan.TagsAll = plan.Tags
			}
			if test.unknown {
				plan.CpuCoreCountPerNode = types.Int32Unknown()
			}
			updateCalls, getCalls := 0, 0
			var payload map[string]any
			r := testCloudAutonomousVMClusterResource(t, cloudAutonomousVMClusterTestTransport(func(request *http.Request) (*http.Response, error) {
				body, status := "", http.StatusOK
				switch request.Header.Get("X-Amz-Target") {
				case "Odb.UpdateCloudAutonomousVmCluster":
					updateCalls++
					if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
						t.Fatal(err)
					}
					if test.mutationTimeout {
						<-request.Context().Done()
						return nil, request.Context().Err()
					}
					body = `{"cloudAutonomousVmClusterId":"avmc-test","status":"UPDATING"}`
					if test.updateError {
						body, status = `{"__type":"ValidationException","message":"capacity is unavailable"}`, http.StatusBadRequest
						if test.ambiguousError {
							body, status = `{"__type":"InternalServerException","message":"request failed after acceptance"}`, http.StatusInternalServerError
						}
					}
				case "Odb.GetCloudAutonomousVmCluster":
					getCalls++
					resourceStatus := test.getStatus
					if resourceStatus == "" {
						resourceStatus = "AVAILABLE"
					}
					if test.pendingFirst && getCalls == 1 {
						resourceStatus = "UPDATING"
					}
					readCPU := test.cpu
					if test.updateError && !test.ambiguousError {
						readCPU = 40
					}
					if test.partialCPU != 0 {
						readCPU = test.partialCPU
					}
					if test.staleFirst && getCalls == 1 {
						readCPU = 40
					}
					if test.cancel && getCalls == 2 {
						cancel()
						return nil, context.Canceled
					}
					body = fmt.Sprintf(`{"cloudAutonomousVmCluster":{"cloudAutonomousVmClusterId":"avmc-test","status":%q,"statusReason":"safe failure explanation","cpuCoreCountPerNode":%d,"autonomousDataStorageSizeInTBs":%g,"totalContainerDatabases":%d,"cpuCoreCount":96,"availableCpus":72}}`, resourceStatus, readCPU, test.storage, test.containers)
					if test.getError {
						body, status = `{"__type":"AccessDeniedException","message":"cannot read cluster"}`, http.StatusForbidden
					}
					if test.emptyGet {
						body = `{}`
					}
				default:
					t.Fatalf("unexpected AWS operation: %s", request.Header.Get("X-Amz-Target"))
				}
				return &http.Response{StatusCode: status, Header: http.Header{"Content-Type": {"application/x-amz-json-1.0"}}, Body: io.NopCloser(strings.NewReader(body)), Request: request}, nil
			}))
			if test.timeout || test.mutationTimeout {
				r.SetDefaultUpdateTimeout(100 * time.Millisecond)
			}
			response := testCloudAutonomousVMClusterUpdate(ctx, t, r, plan, state)
			if got := response.Diagnostics.HasError(); got != test.wantError {
				t.Fatalf("error diagnostics = %t, want %t: %s", got, test.wantError, response.Diagnostics)
			}
			wantUpdateCalls := 0
			if test.wantPayload != "" {
				wantUpdateCalls = 1
				var expected map[string]any
				if err := json.Unmarshal([]byte(test.wantPayload), &expected); err != nil {
					t.Fatal(err)
				}
				expected["cloudAutonomousVmClusterId"] = "avmc-test"
				if !reflect.DeepEqual(payload, expected) {
					t.Errorf("update payload = %#v, want %#v", payload, expected)
				}
			}
			if updateCalls != wantUpdateCalls {
				t.Errorf("update calls = %d, want %d", updateCalls, wantUpdateCalls)
			}
			if !test.updateError && !test.unknown && !test.mutationTimeout && getCalls == 0 {
				t.Error("update must read back AWS state")
			}
			if (test.pendingFirst || test.staleFirst) && getCalls < 2 {
				t.Error("update did not wait for AVAILABLE")
			}
			var result cloudAutonomousVmClusterResourceModel
			if diags := response.State.Get(ctx, &result); diags.HasError() {
				t.Fatal(diags)
			}
			wantCPU := test.cpu
			if test.partialCPU != 0 {
				wantCPU = test.partialCPU
			}
			if (test.updateError && !test.ambiguousError) || test.getError || test.emptyGet || test.unknown || test.mutationTimeout {
				wantCPU = 40
			}
			if got := result.CpuCoreCountPerNode.ValueInt32(); got != wantCPU {
				t.Errorf("saved CPU = %d, want last observed %d", got, wantCPU)
			}
			if result.CloudAutonomousVmClusterId.ValueString() != "avmc-test" {
				t.Error("update must preserve the cluster ID")
			}
			if test.getStatus == "FAILED" && result.Status.ValueEnum() != odbtypes.ResourceStatusFailed {
				t.Errorf("partial failure state not saved: %s", result.Status)
			}
			if !test.wantError && result.CpuCoreCount.ValueInt32() != 96 {
				t.Error("derived capacity was not refreshed from Get")
			}
			if test.updateTags && !result.Tags.Equal(plan.Tags) {
				t.Error("update lost planned tags")
			}
			if test.getStatus == "FAILED" && response.Diagnostics.HasError() && !strings.Contains(response.Diagnostics.Errors()[0].Detail(), "safe failure explanation") {
				t.Error("failure diagnostic is missing the AWS status reason")
			}
			if strings.Contains(logs.String(), "sensitive-metadata-marker") {
				t.Error("update logged sensitive metadata")
			}
		})
	}
}

type cloudAutonomousVMClusterTestTransport func(*http.Request) (*http.Response, error)

func (f cloudAutonomousVMClusterTestTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

func testCloudAutonomousVMClusterResource(t *testing.T, transport http.RoundTripper) *resourceCloudAutonomousVmCluster {
	t.Helper()
	ctx := t.Context()
	client := new(conns.AWSClient)
	client.SetHTTPClient(ctx, &http.Client{Transport: transport})
	client.SetServicePackages(ctx, map[string]conns.ServicePackage{names.ODB: &servicePackage{}})
	// MaxRetries configures total SDK attempts; zero would use the SDK default.
	providerConfig := conns.Config{AccessKey: "test", SecretKey: "test", Region: endpoints.UsEast1RegionID, SkipCredsValidation: true, SkipRequestingAccountId: true, MaxRetries: 1, SharedConfigFiles: []string{}, SharedCredentialsFiles: []string{}}
	client, diagnostics := providerConfig.ConfigureProvider(ctx, client)
	if diagnostics.HasError() {
		t.Fatal(diagnostics)
	}
	raw, err := newResourceCloudAutonomousVmCluster(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var response resource.ConfigureResponse
	raw.Configure(ctx, resource.ConfigureRequest{ProviderData: client}, &response)
	if response.Diagnostics.HasError() {
		t.Fatal(response.Diagnostics)
	}
	return raw.(*resourceCloudAutonomousVmCluster)
}

func testCloudAutonomousVMClusterUpdate(ctx context.Context, t *testing.T, r *resourceCloudAutonomousVmCluster, plan, state cloudAutonomousVmClusterResourceModel) resource.UpdateResponse {
	t.Helper()
	var schemaResponse resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResponse)
	schemaResponse.Schema.Attributes[names.AttrRegion] = resourceattribute.Region()
	timeoutsValue := timeouts.Value{Object: types.ObjectNull(map[string]attr.Type{"create": types.StringType, "update": types.StringType, "delete": types.StringType})}
	plan.Timeouts, state.Timeouts = timeoutsValue, timeoutsValue
	request := resource.UpdateRequest{Plan: tfsdk.Plan{Schema: schemaResponse.Schema}, State: tfsdk.State{Schema: schemaResponse.Schema}}
	if diags := request.Plan.Set(ctx, plan); diags.HasError() {
		t.Fatal(diags)
	}
	if diags := request.State.Set(ctx, state); diags.HasError() {
		t.Fatal(diags)
	}
	response := resource.UpdateResponse{State: request.State}
	r.Update(ctx, request, &response)
	return response
}

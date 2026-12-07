// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package odb

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"reflect"
	"slices"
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

func TestCloudVmClusterScalingSchema(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	raw, err := newResourceCloudVmCluster(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var response resource.SchemaResponse
	raw.Schema(ctx, resource.SchemaRequest{}, &response)
	state := tfsdk.State{Raw: tftypes.NewValue(tftypes.String, "existing")}
	plan := tfsdk.Plan{Raw: tftypes.NewValue(tftypes.String, "existing")}
	for _, name := range []string{"cpu_core_count", "memory_size_in_gbs", "db_node_storage_size_in_gbs"} {
		t.Run(name, func(t *testing.T) {
			attribute := response.Schema.Attributes[name].(schema.Int32Attribute)
			request := planmodifier.Int32Request{State: state, Plan: plan, StateValue: types.Int32Value(16), PlanValue: types.Int32Value(32), ConfigValue: types.Int32Value(32)}
			for _, modifier := range attribute.PlanModifiers {
				result := planmodifier.Int32Response{PlanValue: request.PlanValue}
				modifier.PlanModifyInt32(ctx, request, &result)
				if result.Diagnostics.HasError() || result.RequiresReplace {
					t.Errorf("scaling requires replacement: %v", result.Diagnostics)
				}
			}
		})
	}
	for _, modifier := range response.Schema.Attributes["data_storage_size_in_tbs"].(schema.Float64Attribute).PlanModifiers {
		result := planmodifier.Float64Response{PlanValue: types.Float64Value(30.5)}
		modifier.PlanModifyFloat64(ctx, planmodifier.Float64Request{State: state, Plan: plan, StateValue: types.Float64Value(20.5), PlanValue: result.PlanValue, ConfigValue: result.PlanValue}, &result)
		if result.Diagnostics.HasError() || result.RequiresReplace {
			t.Errorf("data storage scaling requires replacement: %v", result.Diagnostics)
		}
	}
	for _, modifier := range response.Schema.Attributes["db_servers"].(schema.SetAttribute).PlanModifiers {
		result := planmodifier.SetResponse{PlanValue: testCloudVmClusterServers(ctx, "server-a", "server-c").SetValue}
		modifier.PlanModifySet(ctx, planmodifier.SetRequest{State: state, Plan: plan, StateValue: testCloudVmClusterServers(ctx, "server-a", "server-b").SetValue, PlanValue: result.PlanValue, ConfigValue: result.PlanValue}, &result)
		if result.Diagnostics.HasError() || result.RequiresReplace {
			t.Errorf("membership scaling requires replacement: %v", result.Diagnostics)
		}
	}
	for _, name := range []string{"node_count", "storage_size_in_gbs", "memory_size_in_gbs", "db_node_storage_size_in_gbs"} {
		attribute := response.Schema.Attributes[name].(schema.Int32Attribute)
		for _, modifier := range attribute.PlanModifiers {
			result := planmodifier.Int32Response{PlanValue: types.Int32Unknown()}
			modifier.PlanModifyInt32(ctx, planmodifier.Int32Request{State: state, Plan: plan, StateValue: types.Int32Value(16), PlanValue: result.PlanValue, ConfigValue: types.Int32Null()}, &result)
			if !result.PlanValue.IsUnknown() {
				t.Errorf("%s freezes computed capacity during scaling", name)
			}
		}
	}
	storage := response.Schema.Attributes["storage_size_in_gbs"].(schema.Int32Attribute)
	if !storage.Computed || storage.Optional || storage.Required {
		t.Error("storage_size_in_gbs must remain computed only")
	}
	for _, name := range []string{names.AttrDisplayName, "gi_version", "hostname_prefix", "license_model"} {
		attribute := response.Schema.Attributes[name].(schema.StringAttribute)
		requiresReplace := false
		for _, modifier := range attribute.PlanModifiers {
			result := planmodifier.StringResponse{PlanValue: types.StringValue("after")}
			modifier.PlanModifyString(ctx, planmodifier.StringRequest{State: state, Plan: plan, StateValue: types.StringValue("before"), PlanValue: result.PlanValue, ConfigValue: result.PlanValue}, &result)
			requiresReplace = requiresReplace || result.RequiresReplace
		}
		if !requiresReplace {
			t.Errorf("unrelated attribute %s became mutable", name)
		}
	}
}

func TestCloudVmClusterUpdateCapacity(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		change func(*cloudVmClusterResourceModel)
		want   map[string]any
	}{
		"CPU up":      {func(v *cloudVmClusterResourceModel) { v.CpuCoreCount = types.Int32Value(32) }, map[string]any{"cpuCoreCount": float64(32)}},
		"CPU down":    {func(v *cloudVmClusterResourceModel) { v.CpuCoreCount = types.Int32Value(8) }, map[string]any{"cpuCoreCount": float64(8)}},
		"CPU zero":    {func(v *cloudVmClusterResourceModel) { v.CpuCoreCount = types.Int32Value(0) }, map[string]any{"cpuCoreCount": float64(0)}},
		"memory up":   {func(v *cloudVmClusterResourceModel) { v.MemorySizeInGbs = types.Int32Value(120) }, map[string]any{"memorySizeInGBs": float64(120)}},
		"memory down": {func(v *cloudVmClusterResourceModel) { v.MemorySizeInGbs = types.Int32Value(30) }, map[string]any{"memorySizeInGBs": float64(30)}},
		"data up":     {func(v *cloudVmClusterResourceModel) { v.DataStorageSizeInTBs = types.Float64Value(30.5) }, map[string]any{"dataStorageSizeInTBs": 30.5}},
		"data down":   {func(v *cloudVmClusterResourceModel) { v.DataStorageSizeInTBs = types.Float64Value(10.5) }, map[string]any{"dataStorageSizeInTBs": 10.5}},
		"local up":    {func(v *cloudVmClusterResourceModel) { v.DbNodeStorageSizeInGBs = types.Int32Value(240) }, map[string]any{"dbNodeStorageSizeInGBs": float64(240)}},
		"local down":  {func(v *cloudVmClusterResourceModel) { v.DbNodeStorageSizeInGBs = types.Int32Value(60) }, map[string]any{"dbNodeStorageSizeInGBs": float64(60)}},
		"no change":   {func(v *cloudVmClusterResourceModel) {}, nil},
		"computed only": {func(v *cloudVmClusterResourceModel) {
			v.StorageSizeInGBs = types.Int32Unknown()
			v.NodeCount = types.Int32Unknown()
		}, nil},
		"combined": {func(v *cloudVmClusterResourceModel) {
			v.CpuCoreCount = types.Int32Value(32)
			v.MemorySizeInGbs = types.Int32Value(120)
			v.DataStorageSizeInTBs = types.Float64Value(30.5)
			v.DbNodeStorageSizeInGBs = types.Int32Value(240)
		}, map[string]any{"cpuCoreCount": float64(32), "memorySizeInGBs": float64(120), "dataStorageSizeInTBs": 30.5, "dbNodeStorageSizeInGBs": float64(240)}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			state := testCloudVmClusterScalingModel(t)
			plan := state
			tc.change(&plan)
			api := newCloudVmClusterScalingAPI()
			result, resp := testCloudVmClusterScalingUpdate(t, t.Context(), plan, state, plan, api)
			if resp.Diagnostics.HasError() {
				t.Fatal(resp.Diagnostics)
			}
			if tc.want == nil {
				if len(api.mutations) != 0 {
					t.Fatalf("unexpected mutation: %v", api.mutations)
				}
			} else {
				want := map[string]any{"cloudVmClusterId": "vmc-test"}
				maps.Copy(want, tc.want)
				if len(api.mutations) != 1 || api.mutations[0].operation != "UpdateCloudVmCluster" || !reflect.DeepEqual(api.mutations[0].payload, want) {
					t.Fatalf("mutations = %v, want UpdateCloudVmCluster %v", api.mutations, want)
				}
			}
			if !result.CpuCoreCount.Equal(plan.CpuCoreCount) || !result.MemorySizeInGbs.Equal(plan.MemorySizeInGbs) || !result.DataStorageSizeInTBs.Equal(plan.DataStorageSizeInTBs) || !result.DbNodeStorageSizeInGBs.Equal(plan.DbNodeStorageSizeInGBs) {
				t.Errorf("capacity readback does not match plan")
			}
			if result.CloudVmClusterId.ValueString() != "vmc-test" || result.StorageSizeInGBs.ValueInt32() != 1000 || result.NodeCount.ValueInt32() != 2 {
				t.Errorf("identity or computed capacity not preserved: id=%s storage=%v nodes=%v", result.CloudVmClusterId.ValueString(), result.StorageSizeInGBs, result.NodeCount)
			}
		})
	}
}

func TestCloudVmClusterUpdateComputedCapacity(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"null", "unknown", "different computed", "removed configuration"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			state := testCloudVmClusterScalingModel(t)
			plan := state
			plan.CpuCoreCount = types.Int32Value(32)
			switch name {
			case "null", "removed configuration":
				plan.MemorySizeInGbs, plan.DbNodeStorageSizeInGBs = types.Int32Null(), types.Int32Null()
			case "unknown":
				plan.MemorySizeInGbs, plan.DbNodeStorageSizeInGBs = types.Int32Unknown(), types.Int32Unknown()
			case "different computed":
				plan.MemorySizeInGbs, plan.DbNodeStorageSizeInGBs = types.Int32Value(500), types.Int32Value(900)
			}
			config := plan
			config.MemorySizeInGbs, config.DbNodeStorageSizeInGBs = types.Int32Null(), types.Int32Null()
			api := newCloudVmClusterScalingAPI()
			result, resp := testCloudVmClusterScalingUpdate(t, t.Context(), plan, state, config, api)
			if resp.Diagnostics.HasError() {
				t.Fatal(resp.Diagnostics)
			}
			want := map[string]any{"cloudVmClusterId": "vmc-test", "cpuCoreCount": float64(32)}
			if len(api.mutations) != 1 || !reflect.DeepEqual(api.mutations[0].payload, want) {
				t.Errorf("mutations = %v, want %v", api.mutations, want)
			}
			if result.MemorySizeInGbs.ValueInt32() != 60 || result.DbNodeStorageSizeInGBs.ValueInt32() != 120 {
				t.Errorf("computed capacity not read back")
			}
		})
	}
}

func TestCloudVmClusterUpdateUnknownCapacity(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"cpu", "null CPU", "data", "null data", "memory", "local", "servers", "null servers", "server element", "null server element"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			state := testCloudVmClusterScalingModel(t)
			plan := state
			switch name {
			case "cpu":
				plan.CpuCoreCount = types.Int32Unknown()
			case "null CPU":
				plan.CpuCoreCount = types.Int32Null()
			case "data":
				plan.DataStorageSizeInTBs = types.Float64Unknown()
			case "null data":
				plan.DataStorageSizeInTBs = types.Float64Null()
			case "memory":
				plan.MemorySizeInGbs = types.Int32Unknown()
			case "local":
				plan.DbNodeStorageSizeInGBs = types.Int32Unknown()
			case "servers":
				plan.DbServers = fwtypes.NewSetValueOfUnknown[types.String](t.Context())
			case "null servers":
				plan.DbServers = fwtypes.NewSetValueOfNull[types.String](t.Context())
			case "server element":
				plan.DbServers = fwtypes.NewSetValueOfMust[types.String](t.Context(), []attr.Value{types.StringValue("server-a"), types.StringUnknown()})
			case "null server element":
				plan.DbServers = fwtypes.NewSetValueOfMust[types.String](t.Context(), []attr.Value{types.StringValue("server-a"), types.StringNull()})
			}
			api := newCloudVmClusterScalingAPI()
			result, resp := testCloudVmClusterScalingUpdate(t, t.Context(), plan, state, plan, api)
			if !resp.Diagnostics.HasError() {
				t.Error("expected unresolved plan diagnostic")
			}
			if len(api.mutations) != 0 {
				t.Errorf("unknown values reached mutation: %v", api.mutations)
			}
			if result.CloudVmClusterId.ValueString() != "vmc-test" || !result.CpuCoreCount.Equal(state.CpuCoreCount) {
				t.Error("unresolved plan changed state")
			}
		})
	}
}

func TestCloudVmClusterUpdateDBServers(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		servers     []string
		operations  []string
		add, remove []string
	}{
		"add":        {[]string{"server-a", "server-b", "server-c"}, []string{"AssociateVirtualMachinesToCloudVmCluster"}, []string{"server-c"}, nil},
		"remove":     {[]string{"server-a"}, []string{"DisassociateVirtualMachinesFromCloudVmCluster"}, nil, []string{"server-b"}},
		"swap":       {[]string{"server-a", "server-c"}, []string{"AssociateVirtualMachinesToCloudVmCluster", "DisassociateVirtualMachinesFromCloudVmCluster"}, []string{"server-c"}, []string{"server-b"}},
		"multiple":   {[]string{"server-c", "server-d"}, []string{"AssociateVirtualMachinesToCloudVmCluster", "DisassociateVirtualMachinesFromCloudVmCluster"}, []string{"server-c", "server-d"}, []string{"server-a", "server-b"}},
		"order only": {[]string{"server-b", "server-a"}, nil, nil, nil},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			state := testCloudVmClusterScalingModel(t)
			plan := state
			plan.DbServers = testCloudVmClusterServers(t.Context(), tc.servers...)
			api := newCloudVmClusterScalingAPI()
			result, resp := testCloudVmClusterScalingUpdate(t, t.Context(), plan, state, plan, api)
			if resp.Diagnostics.HasError() {
				t.Fatal(resp.Diagnostics)
			}
			var operations []string
			for _, mutation := range api.mutations {
				operations = append(operations, mutation.operation)
				wantServers := tc.add
				if mutation.operation == "DisassociateVirtualMachinesFromCloudVmCluster" {
					wantServers = tc.remove
				}
				want := map[string]any{"cloudVmClusterId": "vmc-test", "dbServers": testCloudVmClusterJSONStrings(wantServers)}
				if !reflect.DeepEqual(mutation.payload, want) {
					t.Errorf("%s payload = %v, want %v", mutation.operation, mutation.payload, want)
				}
			}
			if !slices.Equal(operations, tc.operations) {
				t.Errorf("operations = %v, want %v", operations, tc.operations)
			}
			if !result.DbServers.Equal(plan.DbServers) || result.CloudVmClusterId.ValueString() != "vmc-test" || result.NodeCount.ValueInt32() != int32(len(tc.servers)) {
				t.Error("membership or node count not read back in place")
			}
		})
	}
}

func TestCloudVmClusterUpdateSerializedScaling(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"pure swap", "combined"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			state := testCloudVmClusterScalingModel(t)
			plan := state
			if name == "combined" {
				plan.CpuCoreCount = types.Int32Value(8)
			}
			plan.DbServers = testCloudVmClusterServers(t.Context(), "server-a", "server-c")
			api := newCloudVmClusterScalingAPI()
			api.membershipChangesCapacity = true
			api.staleMembershipAfterReconcile = true
			result, resp := testCloudVmClusterScalingUpdate(t, t.Context(), plan, state, plan, api)
			if resp.Diagnostics.HasError() {
				t.Fatal(resp.Diagnostics)
			}
			want := []string{"AssociateVirtualMachinesToCloudVmCluster", "DisassociateVirtualMachinesFromCloudVmCluster", "UpdateCloudVmCluster"}
			var got []string
			for _, m := range api.mutations {
				got = append(got, m.operation)
			}
			if !slices.Equal(got, want) {
				t.Errorf("operations = %v, want %v", got, want)
			}
			if !result.CpuCoreCount.Equal(plan.CpuCoreCount) || !result.DbServers.Equal(plan.DbServers) || !result.MemorySizeInGbs.Equal(plan.MemorySizeInGbs) {
				t.Error("membership-induced capacity change not reconciled")
			}
			if !api.returnedStaleMembership || api.getCalls < 4 {
				t.Error("final reconciliation did not wait through stale membership")
			}
		})
	}
}

func TestCloudVmClusterUpdateCapacityFailureAfterMembership(t *testing.T) {
	t.Parallel()
	state := testCloudVmClusterScalingModel(t)
	plan := state
	plan.CpuCoreCount = types.Int32Value(32)
	plan.DbServers = testCloudVmClusterServers(t.Context(), "server-a", "server-c")
	api := newCloudVmClusterScalingAPI()
	api.failure = "UpdateCloudVmCluster"
	result, resp := testCloudVmClusterScalingUpdate(t, t.Context(), plan, state, plan, api)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected capacity failure")
	}
	if !result.DbServers.Equal(plan.DbServers) || !result.CpuCoreCount.Equal(state.CpuCoreCount) || result.CloudVmClusterId.ValueString() != "vmc-test" {
		t.Error("successful membership changes were not saved after capacity failure")
	}
}

func TestCloudVmClusterUpdateFailures(t *testing.T) {
	t.Parallel()
	for _, failure := range []string{"UpdateCloudVmCluster", "AssociateVirtualMachinesToCloudVmCluster", "DisassociateVirtualMachinesFromCloudVmCluster", "FAILED", "empty", "not found", "read error"} {
		t.Run(failure, func(t *testing.T) {
			t.Parallel()
			state := testCloudVmClusterScalingModel(t)
			plan := state
			plan.CpuCoreCount = types.Int32Value(32)
			if strings.Contains(failure, "VirtualMachines") {
				plan.DbServers = testCloudVmClusterServers(t.Context(), "server-a", "server-c")
			}
			api := newCloudVmClusterScalingAPI()
			api.failure = failure
			result, resp := testCloudVmClusterScalingUpdate(t, t.Context(), plan, state, plan, api)
			if !resp.Diagnostics.HasError() {
				t.Fatal("expected update failure")
			}
			if result.CloudVmClusterId.ValueString() != "vmc-test" {
				t.Error("failure removed resource identity")
			}
			if failure == "DisassociateVirtualMachinesFromCloudVmCluster" {
				if !result.DbServers.Equal(testCloudVmClusterServers(t.Context(), "server-a", "server-b", "server-c")) || result.CpuCoreCount.ValueInt32() != 16 {
					t.Error("partial successful operations not saved to state")
				}
			} else if failure == "UpdateCloudVmCluster" || failure == "AssociateVirtualMachinesToCloudVmCluster" {
				if !result.CpuCoreCount.Equal(state.CpuCoreCount) || !result.DbServers.Equal(state.DbServers) {
					t.Error("rejected operation wrote planned state")
				}
			}
		})
	}
}

func TestCloudVmClusterUpdatePolling(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"pending", "stale capacity", "stale membership", "canceled", names.AttrTimeout} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			state := testCloudVmClusterScalingModel(t)
			plan := state
			plan.CpuCoreCount = types.Int32Value(32)
			api := newCloudVmClusterScalingAPI()
			switch name {
			case "pending":
				api.pendingFirst = true
			case "stale capacity":
				api.staleFirst = true
			case "stale membership":
				api.staleFirst = true
				plan.DbServers = testCloudVmClusterServers(ctx, "server-a", "server-b", "server-c")
			case "canceled":
				api.cancel = cancel
				api.pendingFirst = true
			case "timeout":
				api.pendingFirst = true
				plan.Timeouts = timeouts.Value{Object: types.ObjectValueMust(map[string]attr.Type{"create": types.StringType, "update": types.StringType, "delete": types.StringType}, map[string]attr.Value{"create": types.StringNull(), "update": types.StringValue("30ms"), "delete": types.StringNull()})}
			}
			started := time.Now()
			result, resp := testCloudVmClusterScalingUpdate(t, ctx, plan, state, plan, api)
			wantError := name == "canceled" || name == names.AttrTimeout
			if resp.Diagnostics.HasError() != wantError {
				t.Fatalf("HasError=%t, want %t: %v", resp.Diagnostics.HasError(), wantError, resp.Diagnostics)
			}
			if !wantError && api.getCalls < 2 {
				t.Error("waiter accepted pending or stale AVAILABLE result")
			}
			if wantError && time.Since(started) > 2*time.Second {
				t.Error("update did not promptly respect cancellation/timeout")
			}
			if result.CloudVmClusterId.ValueString() != "vmc-test" {
				t.Error("poll failure lost identity")
			}
		})
	}
}

func TestCloudVmClusterUpdateLogging(t *testing.T) {
	t.Parallel()
	var logs bytes.Buffer
	ctx := tflogtest.RootLogger(t.Context(), &logs)
	state := testCloudVmClusterScalingModel(t)
	plan := state
	plan.CpuCoreCount = types.Int32Value(32)
	plan.DbServers = testCloudVmClusterServers(ctx, "server-a", "server-c")
	_, resp := testCloudVmClusterScalingUpdate(t, ctx, plan, state, plan, newCloudVmClusterScalingAPI())
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	for _, operation := range []string{"UpdateCloudVmCluster", "AssociateVirtualMachinesToCloudVmCluster", "DisassociateVirtualMachinesFromCloudVmCluster"} {
		if !strings.Contains(logs.String(), operation) {
			t.Errorf("missing operation log for %s", operation)
		}
	}
	if strings.Contains(logs.String(), "sensitive-ssh-key-marker") {
		t.Error("scaling logged SSH keys")
	}
}

func TestCloudVmClusterUpdateTagsOnly(t *testing.T) {
	t.Parallel()
	state := testCloudVmClusterScalingModel(t)
	plan := state
	plan.Tags = tftags.FlattenStringValueMap(t.Context(), map[string]string{"Name": "updated"})
	plan.TagsAll = plan.Tags
	api := newCloudVmClusterScalingAPI()
	result, resp := testCloudVmClusterScalingUpdate(t, t.Context(), plan, state, plan, api)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	if len(api.mutations) != 0 {
		t.Errorf("tags-only update invoked scaling: %v", api.mutations)
	}
	if !result.Tags.Equal(plan.Tags) || !result.TagsAll.Equal(plan.TagsAll) {
		t.Error("tags updated by framework interceptor were lost")
	}
}

type cloudVmClusterScalingMutation struct {
	operation string
	payload   map[string]any
}

type cloudVmClusterScalingAPI struct {
	actual                                                 map[string]any
	mutations                                              []cloudVmClusterScalingMutation
	pending                                                bool
	failure                                                string
	membershipChangesCapacity                              bool
	getCalls                                               int
	pendingFirst, staleFirst                               bool
	cancel                                                 context.CancelFunc
	staleMembershipAfterReconcile, returnedStaleMembership bool
}

func newCloudVmClusterScalingAPI() *cloudVmClusterScalingAPI {
	return &cloudVmClusterScalingAPI{actual: map[string]any{
		"cloudVmClusterId": "vmc-test", names.AttrStatus: "AVAILABLE", "cpuCoreCount": float64(16), "memorySizeInGBs": float64(60),
		"dataStorageSizeInTBs": 20.5, "dbNodeStorageSizeInGBs": float64(120), "storageSizeInGBs": float64(1000),
		"dbServers": []any{"server-a", "server-b"}, "nodeCount": float64(2),
		"sshPublicKeys": []any{"sensitive-ssh-key-marker"},
	}}
}

func (a *cloudVmClusterScalingAPI) RoundTrip(req *http.Request) (*http.Response, error) {
	operation := strings.TrimPrefix(req.Header.Get("X-Amz-Target"), "Odb.")
	var payload map[string]any
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		return nil, err
	}
	statusCode := http.StatusOK
	var body any = map[string]any{"cloudVmClusterId": "vmc-test", names.AttrStatus: "UPDATING"}
	if operation == "GetCloudVmCluster" {
		a.getCalls++
		a.pending = false
		switch a.failure {
		case "empty":
			body = map[string]any{}
		case "not found":
			statusCode, body = http.StatusNotFound, map[string]any{"__type": "ResourceNotFoundException", names.AttrMessage: "missing"}
		case "read error":
			statusCode, body = http.StatusBadRequest, map[string]any{"__type": "ValidationException", names.AttrMessage: "cannot read cluster"}
		default:
			if a.failure == "FAILED" {
				a.actual[names.AttrStatus], a.actual["statusReason"] = "FAILED", "scaling failed"
			}
			body = map[string]any{"cloudVmCluster": a.actual}
			if a.getCalls == 1 && a.staleFirst {
				body = map[string]any{"cloudVmCluster": newCloudVmClusterScalingAPI().actual}
			}
			if a.getCalls == 1 && a.pendingFirst {
				pending := newCloudVmClusterScalingAPI().actual
				pending[names.AttrStatus] = "UPDATING"
				body = map[string]any{"cloudVmCluster": pending}
			}
			if a.cancel != nil {
				a.cancel()
			}
			if a.staleMembershipAfterReconcile && len(a.mutations) == 3 && a.mutations[2].operation == "UpdateCloudVmCluster" && !a.returnedStaleMembership {
				stale := maps.Clone(a.actual)
				stale["dbServers"], stale["nodeCount"] = []any{"server-a", "server-b", "server-c"}, float64(3)
				body = map[string]any{"cloudVmCluster": stale}
				a.returnedStaleMembership = true
			}
		}
	} else {
		if a.pending {
			return nil, fmt.Errorf("mutation %s started before previous operation was read back", operation)
		}
		a.mutations = append(a.mutations, cloudVmClusterScalingMutation{operation, payload})
		if operation == a.failure {
			statusCode, body = http.StatusBadRequest, map[string]any{"__type": "ValidationException", names.AttrMessage: "capacity request rejected"}
		} else {
			a.pending = true
			switch operation {
			case "UpdateCloudVmCluster":
				for k, v := range payload {
					if k != "cloudVmClusterId" {
						a.actual[k] = v
					}
				}
			case "AssociateVirtualMachinesToCloudVmCluster":
				a.actual["dbServers"] = append(a.actual["dbServers"].([]any), payload["dbServers"].([]any)...)
			case "DisassociateVirtualMachinesFromCloudVmCluster":
				remove := payload["dbServers"].([]any)
				a.actual["dbServers"] = slices.DeleteFunc(a.actual["dbServers"].([]any), func(v any) bool { return slices.Contains(remove, v) })
			default:
				return nil, fmt.Errorf("unexpected operation %s", operation)
			}
			if strings.Contains(operation, "VirtualMachines") {
				a.actual["nodeCount"] = float64(len(a.actual["dbServers"].([]any)))
				if a.membershipChangesCapacity {
					a.actual["cpuCoreCount"] = a.actual["cpuCoreCount"].(float64) + 4
				}
			}
		}
	}
	encoded, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	return &http.Response{StatusCode: statusCode, Header: http.Header{"Content-Type": {"application/x-amz-json-1.0"}}, Body: io.NopCloser(strings.NewReader(string(encoded))), Request: req}, nil
}

func testCloudVmClusterScalingModel(t *testing.T) cloudVmClusterResourceModel {
	t.Helper()
	v, diags := fwtypes.Nullified[cloudVmClusterResourceModel](t.Context())
	if diags.HasError() {
		t.Fatal(diags)
	}
	v.CloudVmClusterId = types.StringValue("vmc-test")
	v.CpuCoreCount, v.MemorySizeInGbs, v.DbNodeStorageSizeInGBs = types.Int32Value(16), types.Int32Value(60), types.Int32Value(120)
	v.DataStorageSizeInTBs, v.StorageSizeInGBs, v.NodeCount = types.Float64Value(20.5), types.Int32Value(1000), types.Int32Value(2)
	v.DbServers = testCloudVmClusterServers(t.Context(), "server-a", "server-b")
	v.Status = fwtypes.StringEnumValue(odbtypes.ResourceStatusAvailable)
	v.SshPublicKeys = testCloudVmClusterServers(t.Context(), "sensitive-ssh-key-marker")
	v.Timeouts = timeouts.Value{Object: types.ObjectNull(map[string]attr.Type{"create": types.StringType, "update": types.StringType, "delete": types.StringType})}
	return v
}

func testCloudVmClusterServers(ctx context.Context, servers ...string) fwtypes.SetValueOf[types.String] {
	values := make([]attr.Value, len(servers))
	for i, server := range servers {
		values[i] = types.StringValue(server)
	}
	return fwtypes.NewSetValueOfMust[types.String](ctx, values)
}

func testCloudVmClusterJSONStrings(values []string) []any {
	result := make([]any, len(values))
	for i, v := range values {
		result[i] = v
	}
	return result
}

func testCloudVmClusterScalingUpdate(t *testing.T, ctx context.Context, plan, state, config cloudVmClusterResourceModel, transport http.RoundTripper) (cloudVmClusterResourceModel, resource.UpdateResponse) {
	t.Helper()
	client := new(conns.AWSClient)
	client.SetHTTPClient(ctx, &http.Client{Transport: transport})
	client.SetServicePackages(ctx, map[string]conns.ServicePackage{names.ODB: &servicePackage{}})
	providerConfig := conns.Config{AccessKey: "test", SecretKey: "test", Region: endpoints.UsEast1RegionID, SkipCredsValidation: true, SkipRequestingAccountId: true, MaxRetries: 0, SharedConfigFiles: []string{}, SharedCredentialsFiles: []string{}}
	client, diagnostics := providerConfig.ConfigureProvider(ctx, client)
	if diagnostics.HasError() {
		t.Fatal(diagnostics)
	}
	raw, err := newResourceCloudVmCluster(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var configureResponse resource.ConfigureResponse
	raw.Configure(ctx, resource.ConfigureRequest{ProviderData: client}, &configureResponse)
	if configureResponse.Diagnostics.HasError() {
		t.Fatal(configureResponse.Diagnostics)
	}
	var schemaResponse resource.SchemaResponse
	raw.Schema(ctx, resource.SchemaRequest{}, &schemaResponse)
	schemaResponse.Schema.Attributes[names.AttrRegion] = resourceattribute.Region()
	request := resource.UpdateRequest{Plan: tfsdk.Plan{Schema: schemaResponse.Schema}, State: tfsdk.State{Schema: schemaResponse.Schema}, Config: tfsdk.Config{Schema: schemaResponse.Schema}}
	if diags := request.Plan.Set(ctx, plan); diags.HasError() {
		t.Fatal(diags)
	}
	if diags := request.State.Set(ctx, state); diags.HasError() {
		t.Fatal(diags)
	}
	configPlan := tfsdk.Plan{Schema: schemaResponse.Schema}
	if diags := configPlan.Set(ctx, config); diags.HasError() {
		t.Fatal(diags)
	}
	request.Config.Raw = configPlan.Raw
	response := resource.UpdateResponse{State: tfsdk.State{Schema: schemaResponse.Schema, Raw: request.State.Raw}}
	raw.Update(ctx, request, &response)
	var result cloudVmClusterResourceModel
	if diags := response.State.Get(ctx, &result); diags.HasError() {
		t.Fatal(diags)
	}
	return result, response
}

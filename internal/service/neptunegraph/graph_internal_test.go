// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package neptunegraph

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestExpandUpdateGraphInput(t *testing.T) {
	for _, tc := range []struct {
		name           string
		prior, planned int32
		want           *int32
	}{
		{"increase", 0, 2, aws.Int32(2)},
		{"zero", 1, 0, aws.Int32(0)},
		{"unchanged", 1, 1, nil},
		{"unchanged zero", 0, 0, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			prior := graphResourceModel{
				ID:                 types.StringValue("g-test"),
				ReplicaCount:       types.Int32Value(tc.prior),
				PublicConnectivity: types.BoolValue(false),
			}
			plan := prior
			plan.ReplicaCount = types.Int32Value(tc.planned)
			plan.PublicConnectivity = types.BoolValue(true)

			input, diags := expandUpdateGraphInput(t.Context(), prior, plan)
			if diags.HasError() {
				t.Fatal(diags)
			}
			if aws.ToString(input.GraphIdentifier) != "g-test" || !aws.ToBool(input.PublicConnectivity) {
				t.Fatalf("unexpected update input: %+v", input)
			}
			if tc.want == nil {
				if input.ReplicaCount != nil {
					t.Errorf("unexpected replica count %d", *input.ReplicaCount)
				}
			} else if input.ReplicaCount == nil || *input.ReplicaCount != *tc.want {
				t.Errorf("expected replica count %d, got %+v", *tc.want, input)
			}
		})
	}
}

func TestGraphReplicaCountPlan(t *testing.T) {
	ctx := t.Context()
	var resp resource.SchemaResponse
	(&graphResource{}).Schema(ctx, resource.SchemaRequest{}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	attr := resp.Schema.Attributes["replica_count"].(schema.Int32Attribute)
	raw := func(count int64) tftypes.Value {
		return tftypes.NewValue(tftypes.Object{AttributeTypes: map[string]tftypes.Type{
			"replica_count": tftypes.Number,
		}}, map[string]tftypes.Value{
			"replica_count": tftypes.NewValue(tftypes.Number, count),
		})
	}
	req := planmodifier.Int32Request{
		Config:      tfsdk.Config{Raw: raw(0)},
		Plan:        tfsdk.Plan{Raw: raw(0)},
		State:       tfsdk.State{Raw: raw(1)},
		ConfigValue: types.Int32Value(0),
		PlanValue:   types.Int32Value(0),
		StateValue:  types.Int32Value(1),
	}
	for _, modifier := range attr.PlanModifiers {
		result := planmodifier.Int32Response{PlanValue: req.PlanValue}
		modifier.PlanModifyInt32(ctx, req, &result)
		if result.Diagnostics.HasError() || result.RequiresReplace || !result.PlanValue.Equal(req.ConfigValue) {
			t.Fatalf("%T did not plan an in-place change to zero: %+v", modifier, result)
		}
	}
}

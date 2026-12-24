// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package odb

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestNetworkPeeringConnectionUpdateTagsOnlyPersistsTags(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	r := &resourceNetworkPeeringConnection{}

	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("unexpected schema diagnostics: %v", schemaResp.Diagnostics)
	}
	sch := schemaResp.Schema
	// The region attribute is injected by the provider wrapper, not by Schema().
	sch.Attributes[names.AttrRegion] = schema.StringAttribute{Optional: true, Computed: true}
	objType := sch.Type().TerraformType(ctx).(tftypes.Object)

	build := func(tags map[string]string) tftypes.Value {
		vals := make(map[string]tftypes.Value, len(objType.AttributeTypes))
		for name, typ := range objType.AttributeTypes {
			vals[name] = tftypes.NewValue(typ, nil)
		}
		tagMap := map[string]tftypes.Value{}
		for k, v := range tags {
			tagMap[k] = tftypes.NewValue(tftypes.String, v)
		}
		for _, name := range []string{"tags", "tags_all"} {
			vals[name] = tftypes.NewValue(objType.AttributeTypes[name], tagMap)
		}
		return tftypes.NewValue(objType, vals)
	}

	req := resource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: sch, Raw: build(nil)},
		State: tfsdk.State{Schema: sch, Raw: build(map[string]string{"example-key": "example-value"})},
	}
	resp := resource.UpdateResponse{State: tfsdk.State{Schema: sch, Raw: req.State.Raw.Copy()}}

	r.Update(ctx, req, &resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}
	if !resp.State.Raw.Equal(build(nil)) {
		t.Errorf("expected tags and tags_all to be cleared in state, got %s", resp.State.Raw)
	}
}

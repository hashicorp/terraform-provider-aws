// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package lambdamicrovms

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/lambdamicrovms"
	awstypes "github.com/aws/aws-sdk-go-v2/service/lambdamicrovms/types"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
)

func newTestImageModel(ctx context.Context, baseImgVer, desc types.String) imageResourceModel {
	return imageResourceModel{
		AdditionalOSCapabilities: fwtypes.NewListValueOfNull[fwtypes.StringEnum[awstypes.Capability]](ctx),
		ARN:                      types.StringNull(),
		BaseImageARN:             fwtypes.ARNNull(),
		BaseImageVersion:         baseImgVer,
		BuildRoleARN:             fwtypes.ARNNull(),
		CodeArtifact:             fwtypes.NewListNestedObjectValueOfNull[codeArtifactModel](ctx),
		CPUConfiguration:         fwtypes.NewListNestedObjectValueOfNull[cpuConfigurationModel](ctx),
		CreatedAt:                timetypes.NewRFC3339Null(),
		Description:              desc,
		EgressNetworkConnectors:  fwtypes.NewListValueOfNull[types.String](ctx),
		EnvironmentVariables:     fwtypes.NewMapValueOfNull[types.String](ctx),
		ImageVersion:             types.StringNull(),
		LatestActiveImageVersion: types.StringNull(),
		LatestFailedImageVersion: types.StringNull(),
		Name:                     types.StringNull(),
		State:                    fwtypes.StringEnumNull[awstypes.MicrovmImageState](),
		Tags:                     tftags.NewMapValueNull(),
		TagsAll:                  tftags.NewMapValueNull(),
		Timeouts: timeouts.Value{
			Object: types.ObjectNull(map[string]attr.Type{
				"create": types.StringType,
				"update": types.StringType,
				"delete": types.StringType,
			}),
		},
		UpdatedAt: timetypes.NewRFC3339Null(),
	}
}

func TestImageBaseImageVersionPlanHandling(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	r := &imageResource{}
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)

	attr, ok := schemaResp.Schema.Attributes["base_image_version"].(schema.StringAttribute)
	if !ok {
		t.Fatalf("expected base_image_version to be schema.StringAttribute, got %T", schemaResp.Schema.Attributes["base_image_version"])
	}
	if !attr.Optional || !attr.Computed {
		t.Fatalf("expected base_image_version Optional && Computed, got Optional=%v Computed=%v", attr.Optional, attr.Computed)
	}
	if len(attr.PlanModifiers) != 0 {
		t.Fatalf("expected base_image_version to have no PlanModifiers so service-side minor bumps do not cause inconsistent result errors, got %d", len(attr.PlanModifiers))
	}

	state := newTestImageModel(ctx, types.StringValue("4.2"), types.StringValue("v1"))
	planTagOnly := newTestImageModel(ctx, types.StringUnknown(), types.StringValue("v1"))
	diff, diags := fwflex.Diff(ctx, planTagOnly, state)
	if diags.HasError() {
		t.Fatalf("unexpected diff diagnostics: %v", diags)
	}
	if diff.HasChanges() {
		t.Fatalf("expected no diff changes when only base_image_version is unknown, got %v", diff.ChangedFieldNames())
	}

	planUpdate := newTestImageModel(ctx, types.StringUnknown(), types.StringValue("v2"))
	diffUpdate, diags := fwflex.Diff(ctx, planUpdate, state)
	if diags.HasError() {
		t.Fatalf("unexpected diff diagnostics: %v", diags)
	}
	if !diffUpdate.HasChanges() {
		t.Fatalf("expected diff changes when description changes")
	}
	var input lambdamicrovms.UpdateMicrovmImageInput
	if diags := fwflex.Expand(ctx, planUpdate, &input, fwflex.WithFieldNamePrefix("Image")); diags.HasError() {
		t.Fatalf("unexpected expand diagnostics: %v", diags)
	}
	if input.BaseImageVersion != nil {
		t.Fatalf("expected nil input.BaseImageVersion when unconfigured, got %q", *input.BaseImageVersion)
	}
}

func TestImageResourceUpdateTagOnlyCarriesForwardUnknownBaseImageVersion(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	r := &imageResource{}
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("unexpected schema diagnostics: %v", schemaResp.Diagnostics)
	}

	testSchema := schemaResp.Schema
	if _, ok := testSchema.Attributes["region"]; !ok {
		testSchema.Attributes["region"] = schema.StringAttribute{Optional: true, Computed: true}
	}

	stateModel := newTestImageModel(ctx, types.StringValue("4.2"), types.StringValue("v1"))
	stateModel.ImageVersion = types.StringValue("1")
	planModel := newTestImageModel(ctx, types.StringUnknown(), types.StringValue("v1"))
	planModel.ImageVersion = types.StringUnknown()

	reqState := tfsdk.State{Schema: testSchema}
	if diags := reqState.Set(ctx, stateModel); diags.HasError() {
		t.Fatalf("unexpected state setup diagnostics: %v", diags)
	}
	reqPlan := tfsdk.Plan{Schema: testSchema}
	if diags := reqPlan.Set(ctx, planModel); diags.HasError() {
		t.Fatalf("unexpected plan setup diagnostics: %v", diags)
	}

	updateResp := resource.UpdateResponse{State: tfsdk.State{Schema: testSchema}}
	r.Update(ctx, resource.UpdateRequest{Plan: reqPlan, State: reqState}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("unexpected update diagnostics: %v", updateResp.Diagnostics)
	}

	var got imageResourceModel
	if diags := updateResp.State.Get(ctx, &got); diags.HasError() {
		t.Fatalf("unexpected state read diagnostics: %v", diags)
	}
	if !got.BaseImageVersion.Equal(types.StringValue("4.2")) {
		t.Fatalf("expected BaseImageVersion to carry forward \"4.2\", got %s", got.BaseImageVersion)
	}
	if !got.ImageVersion.Equal(types.StringValue("1")) {
		t.Fatalf("expected ImageVersion to carry forward \"1\", got %s", got.ImageVersion)
	}
}

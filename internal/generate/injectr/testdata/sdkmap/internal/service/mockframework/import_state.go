// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mockframework

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/mockframework"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkResource("aws_mockframework_quux", name="Quux")
func newQuuxResource(context.Context) (resource.ResourceWithConfigure, error) {
	return &quuxResource{}, nil
}

type quuxResource struct {
	framework.ResourceWithModel[quuxResourceModel]
	framework.WithNoUpdate
}

func (r *quuxResource) Create(ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse) {
	var data quuxResourceModel
	smerr.AddEnrich(ctx, &response.Diagnostics, request.Plan.Get(ctx, &data))
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().MockFrameworkClient(ctx)

	input := mockframework.EnableQuuxInput{
		FooId: fwflex.StringFromFramework(ctx, data.FooID),
	}
	if _, err := conn.EnableQuux(ctx, &input); err != nil {
		smerr.AddError(ctx, &response.Diagnostics, err, names.AttrID, data.FooID.ValueString())
		return
	}

	data.ID = data.FooID
	smerr.AddEnrich(ctx, &response.Diagnostics, response.State.Set(ctx, data))
}

func (r *quuxResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	var data quuxResourceModel
	smerr.AddEnrich(ctx, &response.Diagnostics, request.State.Get(ctx, &data))
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().MockFrameworkClient(ctx)

	if _, err := findFooByID(ctx, conn, data.ID.ValueString()); err != nil {
		smerr.AddError(ctx, &response.Diagnostics, err, names.AttrID, data.ID.ValueString())
		return
	}

	smerr.AddEnrich(ctx, &response.Diagnostics, response.State.Set(ctx, &data))
}

func (r *quuxResource) Delete(ctx context.Context, request resource.DeleteRequest, response *resource.DeleteResponse) {
	var data quuxResourceModel
	smerr.AddEnrich(ctx, &response.Diagnostics, request.State.Get(ctx, &data))
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().MockFrameworkClient(ctx)

	input := mockframework.DisableQuuxInput{
		FooId: fwflex.StringFromFramework(ctx, data.ID),
	}
	if _, err := conn.DisableQuux(ctx, &input); err != nil {
		smerr.AddError(ctx, &response.Diagnostics, err, names.AttrID, data.ID.ValueString())
	}
}

// ImportState is still only a passthrough.
func (r *quuxResource) ImportState(ctx context.Context, request resource.ImportStateRequest, response *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root(names.AttrID), request, response)
	resource.ImportStatePassthroughID(ctx, path.Root("foo_id"), request, response)
}

type quuxResourceModel struct {
	framework.WithRegionModel
	FooID types.String `tfsdk:"foo_id"`
	ID    types.String `tfsdk:"id"`
}

// @FrameworkResource("aws_mockframework_xyzzy", name="Xyzzy")
func newXyzzyResource(context.Context) (resource.ResourceWithConfigure, error) {
	return &xyzzyResource{}, nil
}

type xyzzyResource struct {
	framework.ResourceWithModel[xyzzyResourceModel]
	framework.WithNoUpdate
}

func (r *xyzzyResource) Create(ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse) {
	var data xyzzyResourceModel
	smerr.AddEnrich(ctx, &response.Diagnostics, request.Plan.Get(ctx, &data))
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().MockFrameworkClient(ctx)

	var input mockframework.CreateXyzzyInput
	smerr.AddEnrich(ctx, &response.Diagnostics, fwflex.Expand(ctx, data, &input))
	if response.Diagnostics.HasError() {
		return
	}

	output, err := conn.CreateXyzzy(ctx, &input)
	if err != nil {
		smerr.AddError(ctx, &response.Diagnostics, err, names.AttrName, data.Name.ValueString())
		return
	}

	data.ID = fwflex.StringToFramework(ctx, output.XyzzyId)
	smerr.AddEnrich(ctx, &response.Diagnostics, response.State.Set(ctx, data))
}

func (r *xyzzyResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	var data xyzzyResourceModel
	smerr.AddEnrich(ctx, &response.Diagnostics, request.State.Get(ctx, &data))
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().MockFrameworkClient(ctx)

	input := mockframework.GetXyzzyInput{
		XyzzyId: fwflex.StringFromFramework(ctx, data.ID),
	}
	output, err := conn.GetXyzzy(ctx, &input)
	if err != nil {
		smerr.AddError(ctx, &response.Diagnostics, err, names.AttrID, data.ID.ValueString())
		return
	}

	smerr.AddEnrich(ctx, &response.Diagnostics, fwflex.Flatten(ctx, output, &data))
	if response.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &response.Diagnostics, response.State.Set(ctx, &data))
}

func (r *xyzzyResource) Delete(ctx context.Context, request resource.DeleteRequest, response *resource.DeleteResponse) {
	var data xyzzyResourceModel
	smerr.AddEnrich(ctx, &response.Diagnostics, request.State.Get(ctx, &data))
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().MockFrameworkClient(ctx)

	input := mockframework.DeleteXyzzyInput{
		XyzzyId: fwflex.StringFromFramework(ctx, data.ID),
	}
	if _, err := conn.DeleteXyzzy(ctx, &input); err != nil {
		smerr.AddError(ctx, &response.Diagnostics, err, names.AttrID, data.ID.ValueString())
	}
}

// ImportState isn't only a passthrough.
func (r *xyzzyResource) ImportState(ctx context.Context, request resource.ImportStateRequest, response *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root(names.AttrID), request, response)
	// Set prepare to its default value on import.
	response.Diagnostics.Append(response.State.SetAttribute(ctx, path.Root("prepare"), true)...)
}

type xyzzyResourceModel struct {
	framework.WithRegionModel
	ID      types.String `tfsdk:"id"`
	Name    types.String `tfsdk:"name"`
	Prepare types.Bool   `tfsdk:"prepare"`
}

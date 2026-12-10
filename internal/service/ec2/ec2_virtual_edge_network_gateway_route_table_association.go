// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ec2

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	awstypes "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/hashicorp/aws-sdk-go-base/v2/tfawserr"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/fwdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkResource("aws_ec2_virtual_edge_network_gateway_route_table_association", name="VirtualEdgeNetworkGatewayRouteTableAssociation")
// @Tags(identifierAttribute="id")
// @IdentityAttribute("id")
// @Testing(hasNoPreExistingResource=true)
// @Testing(tagsTest=false)
// @Testing(serialize=true)
// @Testing(generator=false)
func newVirtualEdgeNetworkGatewayRouteTableAssociationResource(_ context.Context) (resource.ResourceWithConfigure, error) {
	r := &virtualEdgeNetworkGatewayRouteTableAssociationResource{}

	r.SetDefaultCreateTimeout(30 * time.Minute)
	r.SetDefaultDeleteTimeout(30 * time.Minute)

	return r, nil
}

type virtualEdgeNetworkGatewayRouteTableAssociationResource struct {
	framework.ResourceWithModel[virtualEdgeNetworkGatewayRouteTableAssociationResourceModel]
	framework.WithTimeouts
	framework.WithImportByIdentity
}

func (r *virtualEdgeNetworkGatewayRouteTableAssociationResource) Schema(ctx context.Context, request resource.SchemaRequest, response *resource.SchemaResponse) {
	response.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			names.AttrARN: framework.ARNAttributeComputedOnly(),
			names.AttrAvailabilityZone: schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"availability_zone_id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			names.AttrID: framework.IDAttribute(),
			names.AttrOwnerID: schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			names.AttrState: schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			names.AttrTags:    tftags.TagsAttribute(),
			names.AttrTagsAll: tftags.TagsAttributeComputedOnly(),
			"virtual_edge_network_gateway_route_table_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"secondary_subnet_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
		Blocks: map[string]schema.Block{
			// Blocks, not nested attributes: protocol 5 cannot represent nested attributes.
			// Blocks cannot be computed, so API defaults are only stored for blocks present in config.
			"bgp_options": schema.ListNestedBlock{
				CustomType: fwtypes.NewListNestedObjectTypeOf[virtualEdgeNetworkGatewayRouteTableAssociationBGPOptionsModel](ctx),
				Validators: []validator.List{
					listvalidator.SizeAtMost(1),
				},
				PlanModifiers: []planmodifier.List{
					listplanmodifier.RequiresReplace(),
				},
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"route_propagation_enabled": schema.BoolAttribute{
							Optional: true,
							Computed: true,
						},
					},
					Blocks: map[string]schema.Block{
						"route_filter": schema.ListNestedBlock{
							CustomType: fwtypes.NewListNestedObjectTypeOf[virtualEdgeNetworkGatewayRouteTableAssociationRouteFilterModel](ctx),
							Validators: []validator.List{
								listvalidator.SizeAtMost(1),
							},
							NestedObject: schema.NestedBlockObject{
								Attributes: map[string]schema.Attribute{
									"max_prefix_length": schema.Int64Attribute{
										Optional: true,
										Computed: true,
									},
								},
							},
						},
					},
				},
			},
			names.AttrTimeouts: timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Delete: true,
			}),
		},
	}
}

func (r *virtualEdgeNetworkGatewayRouteTableAssociationResource) Create(ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse) {
	var data virtualEdgeNetworkGatewayRouteTableAssociationResourceModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &data)...)
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().EC2Client(ctx)

	var input ec2.CreateVirtualEdgeNetworkGatewayRouteTableAssociationInput
	response.Diagnostics.Append(fwflex.Expand(ctx, data, &input)...)
	if response.Diagnostics.HasError() {
		return
	}
	input.TagSpecifications = getTagSpecificationsIn(ctx, awstypes.ResourceTypeVirtualEdgeNetworkGatewayRouteTableAssociation)

	output, err := conn.CreateVirtualEdgeNetworkGatewayRouteTableAssociation(ctx, &input)
	if err != nil {
		response.Diagnostics.AddError("creating EC2 Virtual Edge Network Gateway Route Table Association", err.Error())
		return
	}
	id := aws.ToString(output.VirtualEdgeNetworkGatewayRouteTableAssociation.VirtualEdgeNetworkGatewayRouteTableAssociationId)
	data.ID = fwflex.StringValueToFramework(ctx, id)

	waitOutput, err := waitVirtualEdgeNetworkGatewayRouteTableAssociationCreated(ctx, conn, id, r.CreateTimeout(ctx, data.Timeouts))
	if err != nil {
		response.Diagnostics.AddError(fmt.Sprintf("waiting for EC2 Virtual Edge Network Gateway Route Table Association (%s) create", id), err.Error())
		return
	}

	priorBGPOptions := data.BGPOptions
	response.Diagnostics.Append(fwflex.Flatten(ctx, waitOutput, &data, fwflex.WithFieldNamePrefix("VirtualEdgeNetworkGatewayRouteTableAssociation"))...)
	if response.Diagnostics.HasError() {
		return
	}
	data.BGPOptions = retainConfiguredBGPOptions(ctx, priorBGPOptions, data.BGPOptions, &response.Diagnostics)
	if response.Diagnostics.HasError() {
		return
	}

	setTagsOut(ctx, waitOutput.Tags)

	response.Diagnostics.Append(response.State.Set(ctx, data)...)
}

func (r *virtualEdgeNetworkGatewayRouteTableAssociationResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	var data virtualEdgeNetworkGatewayRouteTableAssociationResourceModel
	response.Diagnostics.Append(request.State.Get(ctx, &data)...)
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().EC2Client(ctx)
	id := data.ID.ValueString()

	output, err := findVirtualEdgeNetworkGatewayRouteTableAssociationByID(ctx, conn, id)
	if retry.NotFound(err) {
		response.Diagnostics.Append(fwdiag.NewResourceNotFoundWarningDiagnostic(err))
		response.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		response.Diagnostics.AddError(fmt.Sprintf("reading EC2 Virtual Edge Network Gateway Route Table Association (%s)", id), err.Error())
		return
	}

	priorBGPOptions := data.BGPOptions
	response.Diagnostics.Append(fwflex.Flatten(ctx, output, &data, fwflex.WithFieldNamePrefix("VirtualEdgeNetworkGatewayRouteTableAssociation"))...)
	if response.Diagnostics.HasError() {
		return
	}
	data.BGPOptions = retainConfiguredBGPOptions(ctx, priorBGPOptions, data.BGPOptions, &response.Diagnostics)
	if response.Diagnostics.HasError() {
		return
	}

	setTagsOut(ctx, output.Tags)

	response.Diagnostics.Append(response.State.Set(ctx, data)...)
}

func (r *virtualEdgeNetworkGatewayRouteTableAssociationResource) Delete(ctx context.Context, request resource.DeleteRequest, response *resource.DeleteResponse) {
	var data virtualEdgeNetworkGatewayRouteTableAssociationResourceModel
	response.Diagnostics.Append(request.State.Get(ctx, &data)...)
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().EC2Client(ctx)
	id := data.ID.ValueString()

	input := ec2.DeleteVirtualEdgeNetworkGatewayRouteTableAssociationInput{
		VirtualEdgeNetworkGatewayRouteTableAssociationId: aws.String(id),
	}

	_, err := conn.DeleteVirtualEdgeNetworkGatewayRouteTableAssociation(ctx, &input)
	if tfawserr.ErrCodeEquals(err, errCodeInvalidVirtualEdgeNetworkGatewayRouteTableAssociationIdNotFound) {
		return
	}
	// A resource that is already being deleted (or was deleted out of band) cannot be modified; wait for it to go.
	if isNotModifiableStateError(err) {
		err = nil
	}
	if err != nil {
		response.Diagnostics.AddError(fmt.Sprintf("deleting EC2 Virtual Edge Network Gateway Route Table Association (%s)", id), err.Error())
		return
	}

	if _, err := waitVirtualEdgeNetworkGatewayRouteTableAssociationDeleted(ctx, conn, id, r.DeleteTimeout(ctx, data.Timeouts)); err != nil {
		response.Diagnostics.AddError(fmt.Sprintf("waiting for EC2 Virtual Edge Network Gateway Route Table Association (%s) delete", id), err.Error())
		return
	}
}

// retainConfiguredBGPOptions keeps `bgp_options` (and its `route_filter`) empty when the
// prior plan/state has no such block. Blocks cannot be computed, so populating them
// from the API response would make the result differ from the plan.
func retainConfiguredBGPOptions(ctx context.Context, prior, current fwtypes.ListNestedObjectValueOf[virtualEdgeNetworkGatewayRouteTableAssociationBGPOptionsModel], diags *diag.Diagnostics) fwtypes.ListNestedObjectValueOf[virtualEdgeNetworkGatewayRouteTableAssociationBGPOptionsModel] {
	priorElems, d := prior.ToSlice(ctx)
	diags.Append(d...)
	if d.HasError() || len(priorElems) == 0 {
		return prior
	}
	currentElems, d := current.ToSlice(ctx)
	diags.Append(d...)
	if d.HasError() || len(currentElems) == 0 {
		return current
	}
	priorFilters, d := priorElems[0].RouteFilter.ToSlice(ctx)
	diags.Append(d...)
	if d.HasError() {
		return current
	}
	if len(priorFilters) == 0 {
		currentElems[0].RouteFilter = priorElems[0].RouteFilter
	}
	return fwtypes.NewListNestedObjectValueOfSliceMust(ctx, currentElems)
}

type virtualEdgeNetworkGatewayRouteTableAssociationResourceModel struct {
	framework.WithRegionModel
	ARN                                   types.String                                                                                   `tfsdk:"arn"`
	AvailabilityZone                      types.String                                                                                   `tfsdk:"availability_zone"`
	AvailabilityZoneID                    types.String                                                                                   `tfsdk:"availability_zone_id"`
	ID                                    types.String                                                                                   `tfsdk:"id"`
	OwnerID                               types.String                                                                                   `tfsdk:"owner_id"`
	State                                 types.String                                                                                   `tfsdk:"state"`
	Tags                                  tftags.Map                                                                                     `tfsdk:"tags"`
	TagsAll                               tftags.Map                                                                                     `tfsdk:"tags_all"`
	Timeouts                              timeouts.Value                                                                                 `tfsdk:"timeouts"`
	BGPOptions                            fwtypes.ListNestedObjectValueOf[virtualEdgeNetworkGatewayRouteTableAssociationBGPOptionsModel] `tfsdk:"bgp_options"`
	SecondarySubnetID                     types.String                                                                                   `tfsdk:"secondary_subnet_id"`
	VirtualEdgeNetworkGatewayRouteTableID types.String                                                                                   `tfsdk:"virtual_edge_network_gateway_route_table_id"`
}

type virtualEdgeNetworkGatewayRouteTableAssociationBGPOptionsModel struct {
	RouteFilter             fwtypes.ListNestedObjectValueOf[virtualEdgeNetworkGatewayRouteTableAssociationRouteFilterModel] `tfsdk:"route_filter"`
	RoutePropagationEnabled types.Bool                                                                                      `tfsdk:"route_propagation_enabled"`
}

type virtualEdgeNetworkGatewayRouteTableAssociationRouteFilterModel struct {
	MaxPrefixLength types.Int64 `tfsdk:"max_prefix_length"`
}

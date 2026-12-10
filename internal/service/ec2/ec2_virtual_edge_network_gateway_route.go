// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ec2

import (
	"context"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	awstypes "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/hashicorp/aws-sdk-go-base/v2/tfawserr"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/fwdiag"
	intflex "github.com/hashicorp/terraform-provider-aws/internal/flex"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkResource("aws_ec2_virtual_edge_network_gateway_route", name="Virtual Edge Network Gateway Route")
func newVirtualEdgeNetworkGatewayRouteResource(_ context.Context) (resource.ResourceWithConfigure, error) {
	return &virtualEdgeNetworkGatewayRouteResource{}, nil
}

type virtualEdgeNetworkGatewayRouteResource struct {
	framework.ResourceWithModel[virtualEdgeNetworkGatewayRouteResourceModel]
	framework.WithNoUpdate
}

func (r *virtualEdgeNetworkGatewayRouteResource) Schema(ctx context.Context, request resource.SchemaRequest, response *resource.SchemaResponse) {
	response.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"reachability_scopes": schema.SetAttribute{
				CustomType: fwtypes.SetOfStringEnumType[awstypes.VirtualEdgeNetworkGatewayRouteReachabilityScope](),
				Optional:   true,
				Computed:   true,
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplaceIfConfigured(),
					setplanmodifier.UseStateForUnknown(),
				},
			},
			"ipv4_destination_cidr_block": schema.StringAttribute{
				Optional: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.ExactlyOneOf(path.MatchRoot("ipv6_destination_cidr_block")),
				},
			},
			"ipv6_destination_cidr_block": schema.StringAttribute{
				Optional: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"route_preference": schema.Int64Attribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplaceIfConfigured(),
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"target_type": schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.VirtualEdgeNetworkGatewayRouteTargetType](),
				Required:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"virtual_edge_network_gateway_route_table_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
		Blocks: map[string]schema.Block{
			names.AttrTarget: schema.ListNestedBlock{
				CustomType: fwtypes.NewListNestedObjectTypeOf[virtualEdgeNetworkGatewayRouteTargetModel](ctx),
				PlanModifiers: []planmodifier.List{
					listplanmodifier.RequiresReplace(),
				},
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"ipv4_address": schema.StringAttribute{
							Optional: true,
							Computed: true,
						},
						"ipv6_address": schema.StringAttribute{
							Optional: true,
							Computed: true,
						},
						"secondary_interface_id": schema.StringAttribute{
							Optional: true,
							Computed: true,
						},
						"secondary_subnet_id": schema.StringAttribute{
							Optional: true,
							Computed: true,
						},
						names.AttrWeight: schema.Int64Attribute{
							Optional: true,
							Computed: true,
						},
					},
				},
			},
		},
	}
}

func (r *virtualEdgeNetworkGatewayRouteResource) Create(ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse) {
	var data virtualEdgeNetworkGatewayRouteResourceModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &data)...)
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().EC2Client(ctx)

	var route awstypes.VirtualEdgeNetworkGatewayRouteRequest
	response.Diagnostics.Append(fwflex.Expand(ctx, data, &route)...)
	if response.Diagnostics.HasError() {
		return
	}

	routeTableID := fwflex.StringValueFromFramework(ctx, data.VirtualEdgeNetworkGatewayRouteTableID)
	destination := data.destination()
	input := ec2.CreateVirtualEdgeNetworkGatewayRoutesInput{
		Routes:                                []awstypes.VirtualEdgeNetworkGatewayRouteRequest{route},
		VirtualEdgeNetworkGatewayRouteTableId: aws.String(routeTableID),
	}

	_, err := conn.CreateVirtualEdgeNetworkGatewayRoutes(ctx, &input)
	if err != nil {
		response.Diagnostics.AddError(fmt.Sprintf("creating EC2 Virtual Edge Network Gateway Route Table (%s) Route (%s)", routeTableID, destination), err.Error())
		return
	}

	output, err := tfresource.RetryWhenNotFound(ctx, ec2PropagationTimeout, func(ctx context.Context) (*awstypes.VirtualEdgeNetworkGatewayRoute, error) {
		return findVirtualEdgeNetworkGatewayRouteByTwoPartKey(ctx, conn, routeTableID, destination)
	})
	if err != nil {
		response.Diagnostics.AddError(fmt.Sprintf("waiting for EC2 Virtual Edge Network Gateway Route Table (%s) Route (%s) create", routeTableID, destination), err.Error())
		return
	}

	response.Diagnostics.Append(fwflex.Flatten(ctx, output, &data)...)
	if response.Diagnostics.HasError() {
		return
	}

	response.Diagnostics.Append(response.State.Set(ctx, data)...)
}

func (r *virtualEdgeNetworkGatewayRouteResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	var data virtualEdgeNetworkGatewayRouteResourceModel
	response.Diagnostics.Append(request.State.Get(ctx, &data)...)
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().EC2Client(ctx)
	routeTableID := fwflex.StringValueFromFramework(ctx, data.VirtualEdgeNetworkGatewayRouteTableID)
	destination := data.destination()

	output, err := findVirtualEdgeNetworkGatewayRouteByTwoPartKey(ctx, conn, routeTableID, destination)
	if retry.NotFound(err) {
		response.Diagnostics.Append(fwdiag.NewResourceNotFoundWarningDiagnostic(err))
		response.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		response.Diagnostics.AddError(fmt.Sprintf("reading EC2 Virtual Edge Network Gateway Route Table (%s) Route (%s)", routeTableID, destination), err.Error())
		return
	}

	response.Diagnostics.Append(fwflex.Flatten(ctx, output, &data)...)
	if response.Diagnostics.HasError() {
		return
	}

	response.Diagnostics.Append(response.State.Set(ctx, &data)...)
}

func (r *virtualEdgeNetworkGatewayRouteResource) Delete(ctx context.Context, request resource.DeleteRequest, response *resource.DeleteResponse) {
	var data virtualEdgeNetworkGatewayRouteResourceModel
	response.Diagnostics.Append(request.State.Get(ctx, &data)...)
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().EC2Client(ctx)
	routeTableID := fwflex.StringValueFromFramework(ctx, data.VirtualEdgeNetworkGatewayRouteTableID)
	destination := data.destination()

	input := ec2.DeleteVirtualEdgeNetworkGatewayRoutesInput{
		VirtualEdgeNetworkGatewayRouteTableId: aws.String(routeTableID),
	}
	if !data.IPv4DestinationCIDRBlock.IsNull() {
		input.Ipv4DestinationCidrBlocks = []string{destination}
	} else {
		input.Ipv6DestinationCidrBlocks = []string{destination}
	}

	_, err := conn.DeleteVirtualEdgeNetworkGatewayRoutes(ctx, &input)
	if tfawserr.ErrCodeEquals(err, errCodeInvalidVirtualEdgeNetworkGatewayRouteTableIdNotFound, errCodeInvalidRouteNotFound) {
		return
	}
	if err != nil {
		response.Diagnostics.AddError(fmt.Sprintf("deleting EC2 Virtual Edge Network Gateway Route Table (%s) Route (%s)", routeTableID, destination), err.Error())
		return
	}
}

func (r *virtualEdgeNetworkGatewayRouteResource) ImportState(ctx context.Context, request resource.ImportStateRequest, response *resource.ImportStateResponse) {
	const virtualEdgeNetworkGatewayRouteIDParts = 2
	parts, err := intflex.ExpandResourceId(request.ID, virtualEdgeNetworkGatewayRouteIDParts, false)
	if err != nil {
		response.Diagnostics.Append(fwdiag.NewParsingResourceIDErrorDiagnostic(err))
		return
	}

	response.Diagnostics.Append(response.State.SetAttribute(ctx, path.Root("virtual_edge_network_gateway_route_table_id"), parts[0])...)
	if strings.Contains(parts[1], ":") {
		response.Diagnostics.Append(response.State.SetAttribute(ctx, path.Root("ipv6_destination_cidr_block"), parts[1])...)
	} else {
		response.Diagnostics.Append(response.State.SetAttribute(ctx, path.Root("ipv4_destination_cidr_block"), parts[1])...)
	}
}

type virtualEdgeNetworkGatewayRouteResourceModel struct {
	framework.WithRegionModel
	ReachabilityScopes                    fwtypes.SetValueOf[fwtypes.StringEnum[awstypes.VirtualEdgeNetworkGatewayRouteReachabilityScope]] `tfsdk:"reachability_scopes"`
	IPv4DestinationCIDRBlock              types.String                                                                                     `tfsdk:"ipv4_destination_cidr_block"`
	IPv6DestinationCIDRBlock              types.String                                                                                     `tfsdk:"ipv6_destination_cidr_block"`
	RoutePreference                       types.Int64                                                                                      `tfsdk:"route_preference"`
	TargetType                            fwtypes.StringEnum[awstypes.VirtualEdgeNetworkGatewayRouteTargetType]                            `tfsdk:"target_type"`
	Targets                               fwtypes.ListNestedObjectValueOf[virtualEdgeNetworkGatewayRouteTargetModel]                       `tfsdk:"target"`
	VirtualEdgeNetworkGatewayRouteTableID types.String                                                                                     `tfsdk:"virtual_edge_network_gateway_route_table_id"`
}

// destination returns the configured IPv4 or IPv6 destination CIDR block.
func (m virtualEdgeNetworkGatewayRouteResourceModel) destination() string {
	if !m.IPv4DestinationCIDRBlock.IsNull() {
		return m.IPv4DestinationCIDRBlock.ValueString()
	}
	return m.IPv6DestinationCIDRBlock.ValueString()
}

type virtualEdgeNetworkGatewayRouteTargetModel struct {
	IPv4Address          types.String `tfsdk:"ipv4_address"`
	IPv6Address          types.String `tfsdk:"ipv6_address"`
	SecondaryInterfaceID types.String `tfsdk:"secondary_interface_id"`
	SecondarySubnetID    types.String `tfsdk:"secondary_subnet_id"`
	Weight               types.Int64  `tfsdk:"weight"`
}

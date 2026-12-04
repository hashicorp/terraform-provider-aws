// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ec2

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/ec2"
	awstypes "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/hashicorp/aws-sdk-go-base/v2/tfawserr"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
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
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkResource("aws_ec2_virtual_edge_network_gateway_allowed_advertisement", name="Virtual Edge Network Gateway Allowed Advertisement")
func newVirtualEdgeNetworkGatewayAllowedAdvertisementResource(_ context.Context) (resource.ResourceWithConfigure, error) {
	r := &virtualEdgeNetworkGatewayAllowedAdvertisementResource{}

	r.SetDefaultCreateTimeout(30 * time.Minute)
	r.SetDefaultDeleteTimeout(30 * time.Minute)

	return r, nil
}

type virtualEdgeNetworkGatewayAllowedAdvertisementResource struct {
	framework.ResourceWithModel[virtualEdgeNetworkGatewayAllowedAdvertisementResourceModel]
	framework.WithNoUpdate
	framework.WithTimeouts
}

func (r *virtualEdgeNetworkGatewayAllowedAdvertisementResource) Schema(ctx context.Context, request resource.SchemaRequest, response *resource.SchemaResponse) {
	response.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"ipam_pool_id": schema.StringAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplaceIfConfigured(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"ipv4_cidr_block": schema.StringAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplaceIfConfigured(),
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					stringvalidator.ConflictsWith(path.MatchRoot("ipv6_cidr_block")),
				},
			},
			"ipv4_netmask_length": schema.Int64Attribute{
				Optional: true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			},
			"ipv6_cidr_block": schema.StringAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplaceIfConfigured(),
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					stringvalidator.ConflictsWith(path.MatchRoot("ipv4_cidr_block")),
				},
			},
			"ipv6_netmask_length": schema.Int64Attribute{
				Optional: true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			},
			names.AttrState: schema.StringAttribute{
				Computed: true,
			},
			"types": schema.SetAttribute{
				CustomType: fwtypes.SetOfStringEnumType[awstypes.VirtualEdgeNetworkGatewayAllowedAdvertisementType](),
				Optional:   true,
				Computed:   true,
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplaceIfConfigured(),
					setplanmodifier.UseStateForUnknown(),
				},
			},
			"virtual_edge_network_gateway_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
		Blocks: map[string]schema.Block{
			names.AttrTimeouts: timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Delete: true,
			}),
		},
	}
}

func (r *virtualEdgeNetworkGatewayAllowedAdvertisementResource) Create(ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse) {
	var data virtualEdgeNetworkGatewayAllowedAdvertisementResourceModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &data)...)
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().EC2Client(ctx)

	var input ec2.CreateVirtualEdgeNetworkGatewayAllowedAdvertisementInput
	response.Diagnostics.Append(fwflex.Expand(ctx, data, &input)...)
	if response.Diagnostics.HasError() {
		return
	}

	gatewayID := fwflex.StringValueFromFramework(ctx, data.VirtualEdgeNetworkGatewayID)

	// When the service allocates the CIDR block (netmask length), the advertisement's key is
	// unknown until it exists, so remember what is there already.
	var existing []awstypes.VirtualEdgeNetworkGatewayAllowedAdvertisement
	if data.ipv4() == "" && data.ipv6() == "" {
		var err error
		existing, err = findVirtualEdgeNetworkGatewayAllowedAdvertisementsByGatewayID(ctx, conn, gatewayID)
		if err != nil {
			response.Diagnostics.AddError(fmt.Sprintf("reading EC2 Virtual Edge Network Gateway (%s) Allowed Advertisements", gatewayID), err.Error())
			return
		}
	}

	output, err := conn.CreateVirtualEdgeNetworkGatewayAllowedAdvertisement(ctx, &input)
	if err != nil {
		response.Diagnostics.AddError(fmt.Sprintf("creating EC2 Virtual Edge Network Gateway (%s) Allowed Advertisement", gatewayID), err.Error())
		return
	}

	// Set the (possibly IPAM-allocated) CIDR block, which is part of the resource's key.
	response.Diagnostics.Append(fwflex.Flatten(ctx, output.VirtualEdgeNetworkGatewayAllowedAdvertisement, &data)...)
	if response.Diagnostics.HasError() {
		return
	}

	if data.ipv4() == "" && data.ipv6() == "" {
		allocated, err := waitVirtualEdgeNetworkGatewayAllowedAdvertisementAllocated(ctx, conn, gatewayID, existing, r.CreateTimeout(ctx, data.Timeouts))
		if err != nil {
			response.Diagnostics.AddError(fmt.Sprintf("waiting for EC2 Virtual Edge Network Gateway (%s) Allowed Advertisement allocation", gatewayID), err.Error())
			return
		}

		response.Diagnostics.Append(fwflex.Flatten(ctx, allocated, &data)...)
		if response.Diagnostics.HasError() {
			return
		}
	}

	waitOutput, err := waitVirtualEdgeNetworkGatewayAllowedAdvertisementCreated(ctx, conn, gatewayID, data.ipv4(), data.ipv6(), r.CreateTimeout(ctx, data.Timeouts))
	if err != nil {
		response.Diagnostics.AddError(fmt.Sprintf("waiting for EC2 Virtual Edge Network Gateway (%s) Allowed Advertisement create", gatewayID), err.Error())
		return
	}

	response.Diagnostics.Append(fwflex.Flatten(ctx, waitOutput, &data)...)
	if response.Diagnostics.HasError() {
		return
	}

	response.Diagnostics.Append(response.State.Set(ctx, data)...)
}

func (r *virtualEdgeNetworkGatewayAllowedAdvertisementResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	var data virtualEdgeNetworkGatewayAllowedAdvertisementResourceModel
	response.Diagnostics.Append(request.State.Get(ctx, &data)...)
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().EC2Client(ctx)
	gatewayID := fwflex.StringValueFromFramework(ctx, data.VirtualEdgeNetworkGatewayID)

	output, err := findVirtualEdgeNetworkGatewayAllowedAdvertisementByThreePartKey(ctx, conn, gatewayID, data.ipv4(), data.ipv6())
	if retry.NotFound(err) {
		response.Diagnostics.Append(fwdiag.NewResourceNotFoundWarningDiagnostic(err))
		response.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		response.Diagnostics.AddError(fmt.Sprintf("reading EC2 Virtual Edge Network Gateway (%s) Allowed Advertisement", gatewayID), err.Error())
		return
	}

	response.Diagnostics.Append(fwflex.Flatten(ctx, output, &data)...)
	if response.Diagnostics.HasError() {
		return
	}

	response.Diagnostics.Append(response.State.Set(ctx, &data)...)
}

func (r *virtualEdgeNetworkGatewayAllowedAdvertisementResource) Delete(ctx context.Context, request resource.DeleteRequest, response *resource.DeleteResponse) {
	var data virtualEdgeNetworkGatewayAllowedAdvertisementResourceModel
	response.Diagnostics.Append(request.State.Get(ctx, &data)...)
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().EC2Client(ctx)
	gatewayID := fwflex.StringValueFromFramework(ctx, data.VirtualEdgeNetworkGatewayID)

	input := ec2.DeleteVirtualEdgeNetworkGatewayAllowedAdvertisementInput{
		VirtualEdgeNetworkGatewayId: &gatewayID,
	}
	if v := data.ipv4(); v != "" {
		input.Ipv4CidrBlock = &v
	}
	if v := data.ipv6(); v != "" {
		input.Ipv6CidrBlock = &v
	}

	_, err := conn.DeleteVirtualEdgeNetworkGatewayAllowedAdvertisement(ctx, &input)
	if tfawserr.ErrCodeEquals(err, errCodeInvalidVirtualEdgeNetworkGatewayIdNotFound, errCodeInvalidVirtualEdgeNetworkGatewayAllowedAdvertisementNotFound) {
		return
	}
	if err != nil {
		response.Diagnostics.AddError(fmt.Sprintf("deleting EC2 Virtual Edge Network Gateway (%s) Allowed Advertisement", gatewayID), err.Error())
		return
	}

	if _, err := waitVirtualEdgeNetworkGatewayAllowedAdvertisementDeleted(ctx, conn, gatewayID, data.ipv4(), data.ipv6(), r.DeleteTimeout(ctx, data.Timeouts)); err != nil {
		response.Diagnostics.AddError(fmt.Sprintf("waiting for EC2 Virtual Edge Network Gateway (%s) Allowed Advertisement delete", gatewayID), err.Error())
		return
	}
}

func (r *virtualEdgeNetworkGatewayAllowedAdvertisementResource) ImportState(ctx context.Context, request resource.ImportStateRequest, response *resource.ImportStateResponse) {
	const virtualEdgeNetworkGatewayAllowedAdvertisementIDParts = 2
	parts, err := intflex.ExpandResourceId(request.ID, virtualEdgeNetworkGatewayAllowedAdvertisementIDParts, false)
	if err != nil {
		response.Diagnostics.Append(fwdiag.NewParsingResourceIDErrorDiagnostic(err))
		return
	}

	response.Diagnostics.Append(response.State.SetAttribute(ctx, path.Root("virtual_edge_network_gateway_id"), parts[0])...)
	if strings.Contains(parts[1], ":") {
		response.Diagnostics.Append(response.State.SetAttribute(ctx, path.Root("ipv6_cidr_block"), parts[1])...)
	} else {
		response.Diagnostics.Append(response.State.SetAttribute(ctx, path.Root("ipv4_cidr_block"), parts[1])...)
	}
}

type virtualEdgeNetworkGatewayAllowedAdvertisementResourceModel struct {
	framework.WithRegionModel
	IPAMPoolID                  types.String                                                                                       `tfsdk:"ipam_pool_id"`
	IPv4CIDRBlock               types.String                                                                                       `tfsdk:"ipv4_cidr_block"`
	IPv4NetmaskLength           types.Int64                                                                                        `tfsdk:"ipv4_netmask_length"`
	IPv6CIDRBlock               types.String                                                                                       `tfsdk:"ipv6_cidr_block"`
	IPv6NetmaskLength           types.Int64                                                                                        `tfsdk:"ipv6_netmask_length"`
	State                       types.String                                                                                       `tfsdk:"state"`
	Timeouts                    timeouts.Value                                                                                     `tfsdk:"timeouts"`
	Types                       fwtypes.SetValueOf[fwtypes.StringEnum[awstypes.VirtualEdgeNetworkGatewayAllowedAdvertisementType]] `tfsdk:"types"`
	VirtualEdgeNetworkGatewayID types.String                                                                                       `tfsdk:"virtual_edge_network_gateway_id"`
}

func (m virtualEdgeNetworkGatewayAllowedAdvertisementResourceModel) ipv4() string {
	return m.IPv4CIDRBlock.ValueString()
}

func (m virtualEdgeNetworkGatewayAllowedAdvertisementResourceModel) ipv6() string {
	return m.IPv6CIDRBlock.ValueString()
}

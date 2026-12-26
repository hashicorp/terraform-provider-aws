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
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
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

// @FrameworkResource("aws_ec2_virtual_edge_network_route_server_peer", name="VirtualEdgeNetworkRouteServerPeer")
// @Tags(identifierAttribute="id")
// @IdentityAttribute("id")
// @Testing(hasNoPreExistingResource=true)
// @Testing(tagsTest=false)
// @Testing(serialize=true)
// @Testing(generator=false)
func newVirtualEdgeNetworkRouteServerPeerResource(_ context.Context) (resource.ResourceWithConfigure, error) {
	r := &virtualEdgeNetworkRouteServerPeerResource{}

	r.SetDefaultCreateTimeout(30 * time.Minute)
	r.SetDefaultDeleteTimeout(30 * time.Minute)

	return r, nil
}

type virtualEdgeNetworkRouteServerPeerResource struct {
	framework.ResourceWithModel[virtualEdgeNetworkRouteServerPeerResourceModel]
	framework.WithTimeouts
	framework.WithImportByIdentity
}

func (r *virtualEdgeNetworkRouteServerPeerResource) Schema(ctx context.Context, request resource.SchemaRequest, response *resource.SchemaResponse) {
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
			"secondary_subnet_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"amazon_side_asn": schema.Int64Attribute{
				Required: true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			},
			"ipv4_peer_address_range": schema.StringAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplaceIfConfigured(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"ipv6_peer_address_range": schema.StringAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplaceIfConfigured(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"route_server_endpoint": schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.VirtualEdgeNetworkRouteServerPeerEndpoint](),
				Required:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
		Blocks: map[string]schema.Block{
			"bgp_options": schema.ListNestedBlock{
				CustomType: fwtypes.NewListNestedObjectTypeOf[virtualEdgeNetworkRouteServerPeerBGPOptionsModel](ctx),
				Validators: []validator.List{
					listvalidator.IsRequired(),
					listvalidator.SizeAtLeast(1),
					listvalidator.SizeAtMost(1),
				},
				PlanModifiers: []planmodifier.List{
					listplanmodifier.RequiresReplace(),
				},
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"peer_asn": schema.Int64Attribute{
							Required: true,
							Validators: []validator.Int64{
								int64validator.Between(1, 4294967295),
							},
						},
						"peer_liveness_detection": schema.StringAttribute{
							CustomType: fwtypes.StringEnumType[awstypes.VirtualEdgeNetworkRouteServerPeerLivenessDetection](),
							Optional:   true,
							Computed:   true,
						},
					},
					Blocks: map[string]schema.Block{
						// Block, not a nested attribute: protocol 5 cannot represent nested attributes.
						// Blocks cannot be computed, so API defaults are only stored when configured.
						"bfd_configuration": schema.ListNestedBlock{
							CustomType: fwtypes.NewListNestedObjectTypeOf[virtualEdgeNetworkRouteServerPeerBFDConfigurationModel](ctx),
							Validators: []validator.List{
								listvalidator.SizeAtMost(1),
							},
							NestedObject: schema.NestedBlockObject{
								Attributes: map[string]schema.Attribute{
									names.AttrDuration: schema.Int64Attribute{
										Optional: true,
										Computed: true,
									},
									"multiplier": schema.Int64Attribute{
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

func (r *virtualEdgeNetworkRouteServerPeerResource) Create(ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse) {
	var data virtualEdgeNetworkRouteServerPeerResourceModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &data)...)
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().EC2Client(ctx)

	var input ec2.CreateVirtualEdgeNetworkRouteServerPeerInput
	response.Diagnostics.Append(fwflex.Expand(ctx, data, &input)...)
	if response.Diagnostics.HasError() {
		return
	}
	input.TagSpecifications = getTagSpecificationsIn(ctx, awstypes.ResourceTypeVirtualEdgeNetworkRouteServerPeer)

	output, err := conn.CreateVirtualEdgeNetworkRouteServerPeer(ctx, &input)
	if err != nil {
		response.Diagnostics.AddError("creating EC2 Virtual Edge Network Route Server Peer", err.Error())
		return
	}
	id := aws.ToString(output.VirtualEdgeNetworkRouteServerPeer.VirtualEdgeNetworkRouteServerPeerId)
	data.ID = fwflex.StringValueToFramework(ctx, id)

	waitOutput, err := waitVirtualEdgeNetworkRouteServerPeerCreated(ctx, conn, id, r.CreateTimeout(ctx, data.Timeouts))
	if err != nil {
		response.Diagnostics.AddError(fmt.Sprintf("waiting for EC2 Virtual Edge Network Route Server Peer (%s) create", id), err.Error())
		return
	}

	priorBGPOptions := data.BGPOptions
	response.Diagnostics.Append(fwflex.Flatten(ctx, waitOutput, &data, fwflex.WithFieldNamePrefix("VirtualEdgeNetworkRouteServerPeer"))...)
	if response.Diagnostics.HasError() {
		return
	}
	data.BGPOptions = retainConfiguredBFDConfiguration(ctx, priorBGPOptions, data.BGPOptions, &response.Diagnostics)
	if response.Diagnostics.HasError() {
		return
	}

	setTagsOut(ctx, waitOutput.Tags)

	response.Diagnostics.Append(response.State.Set(ctx, data)...)
}

func (r *virtualEdgeNetworkRouteServerPeerResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	var data virtualEdgeNetworkRouteServerPeerResourceModel
	response.Diagnostics.Append(request.State.Get(ctx, &data)...)
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().EC2Client(ctx)
	id := data.ID.ValueString()

	output, err := findVirtualEdgeNetworkRouteServerPeerByID(ctx, conn, id)
	if retry.NotFound(err) {
		response.Diagnostics.Append(fwdiag.NewResourceNotFoundWarningDiagnostic(err))
		response.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		response.Diagnostics.AddError(fmt.Sprintf("reading EC2 Virtual Edge Network Route Server Peer (%s)", id), err.Error())
		return
	}

	priorBGPOptions := data.BGPOptions
	response.Diagnostics.Append(fwflex.Flatten(ctx, output, &data, fwflex.WithFieldNamePrefix("VirtualEdgeNetworkRouteServerPeer"))...)
	if response.Diagnostics.HasError() {
		return
	}
	data.BGPOptions = retainConfiguredBFDConfiguration(ctx, priorBGPOptions, data.BGPOptions, &response.Diagnostics)
	if response.Diagnostics.HasError() {
		return
	}

	setTagsOut(ctx, output.Tags)

	response.Diagnostics.Append(response.State.Set(ctx, data)...)
}

func (r *virtualEdgeNetworkRouteServerPeerResource) Delete(ctx context.Context, request resource.DeleteRequest, response *resource.DeleteResponse) {
	var data virtualEdgeNetworkRouteServerPeerResourceModel
	response.Diagnostics.Append(request.State.Get(ctx, &data)...)
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().EC2Client(ctx)
	id := data.ID.ValueString()

	input := ec2.DeleteVirtualEdgeNetworkRouteServerPeerInput{
		VirtualEdgeNetworkRouteServerPeerId: aws.String(id),
	}

	_, err := conn.DeleteVirtualEdgeNetworkRouteServerPeer(ctx, &input)
	if tfawserr.ErrCodeEquals(err, errCodeInvalidVirtualEdgeNetworkRouteServerPeerIdNotFound) {
		return
	}
	// A resource that is already being deleted (or was deleted out of band) cannot be modified; wait for it to go.
	if isNotModifiableStateError(err) {
		err = nil
	}
	if err != nil {
		response.Diagnostics.AddError(fmt.Sprintf("deleting EC2 Virtual Edge Network Route Server Peer (%s)", id), err.Error())
		return
	}

	if _, err := waitVirtualEdgeNetworkRouteServerPeerDeleted(ctx, conn, id, r.DeleteTimeout(ctx, data.Timeouts)); err != nil {
		response.Diagnostics.AddError(fmt.Sprintf("waiting for EC2 Virtual Edge Network Route Server Peer (%s) delete", id), err.Error())
		return
	}
}

// retainConfiguredBFDConfiguration keeps `bfd_configuration` empty when the prior
// plan/state has no such block. Blocks cannot be computed, so populating it from the
// API response would make the result differ from the plan.
func retainConfiguredBFDConfiguration(ctx context.Context, prior, current fwtypes.ListNestedObjectValueOf[virtualEdgeNetworkRouteServerPeerBGPOptionsModel], diags *diag.Diagnostics) fwtypes.ListNestedObjectValueOf[virtualEdgeNetworkRouteServerPeerBGPOptionsModel] {
	priorElems, d := prior.ToSlice(ctx)
	diags.Append(d...)
	if d.HasError() || len(priorElems) == 0 {
		return current
	}
	currentElems, d := current.ToSlice(ctx)
	diags.Append(d...)
	if d.HasError() || len(currentElems) == 0 {
		return current
	}
	priorBFD, d := priorElems[0].BFDConfiguration.ToSlice(ctx)
	diags.Append(d...)
	if d.HasError() {
		return current
	}
	if len(priorBFD) == 0 {
		currentElems[0].BFDConfiguration = priorElems[0].BFDConfiguration
	}
	return fwtypes.NewListNestedObjectValueOfSliceMust(ctx, currentElems)
}

type virtualEdgeNetworkRouteServerPeerResourceModel struct {
	framework.WithRegionModel
	ARN                  types.String                                                                      `tfsdk:"arn"`
	AvailabilityZone     types.String                                                                      `tfsdk:"availability_zone"`
	AvailabilityZoneID   types.String                                                                      `tfsdk:"availability_zone_id"`
	ID                   types.String                                                                      `tfsdk:"id"`
	OwnerID              types.String                                                                      `tfsdk:"owner_id"`
	State                types.String                                                                      `tfsdk:"state"`
	Tags                 tftags.Map                                                                        `tfsdk:"tags"`
	TagsAll              tftags.Map                                                                        `tfsdk:"tags_all"`
	Timeouts             timeouts.Value                                                                    `tfsdk:"timeouts"`
	AmazonSideASN        types.Int64                                                                       `tfsdk:"amazon_side_asn"`
	BGPOptions           fwtypes.ListNestedObjectValueOf[virtualEdgeNetworkRouteServerPeerBGPOptionsModel] `tfsdk:"bgp_options"`
	IPv4PeerAddressRange types.String                                                                      `tfsdk:"ipv4_peer_address_range"`
	IPv6PeerAddressRange types.String                                                                      `tfsdk:"ipv6_peer_address_range"`
	RouteServerEndpoint  fwtypes.StringEnum[awstypes.VirtualEdgeNetworkRouteServerPeerEndpoint]            `tfsdk:"route_server_endpoint"`
	SecondarySubnetID    types.String                                                                      `tfsdk:"secondary_subnet_id"`
}

type virtualEdgeNetworkRouteServerPeerBGPOptionsModel struct {
	BFDConfiguration      fwtypes.ListNestedObjectValueOf[virtualEdgeNetworkRouteServerPeerBFDConfigurationModel] `tfsdk:"bfd_configuration"`
	PeerASN               types.Int64                                                                             `tfsdk:"peer_asn"`
	PeerLivenessDetection fwtypes.StringEnum[awstypes.VirtualEdgeNetworkRouteServerPeerLivenessDetection]         `tfsdk:"peer_liveness_detection"`
}

type virtualEdgeNetworkRouteServerPeerBFDConfigurationModel struct {
	Duration   types.Int64 `tfsdk:"duration"`
	Multiplier types.Int64 `tfsdk:"multiplier"`
}

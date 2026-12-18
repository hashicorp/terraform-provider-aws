// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ec2

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	awstypes "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/hashicorp/aws-sdk-go-base/v2/tfawserr"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/fwdiag"
	intflex "github.com/hashicorp/terraform-provider-aws/internal/flex"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfslices "github.com/hashicorp/terraform-provider-aws/internal/slices"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	inttypes "github.com/hashicorp/terraform-provider-aws/internal/types"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkResource("aws_ec2_transit_gateway_network_function_attachment_accepter", name="Transit Gateway Network Function Attachment Accepter")
// @IdentityAttribute("vpc_endpoint_service_id")
// @IdentityAttribute("transit_gateway_attachment_id")
// @ImportIDHandler("transitGatewayNetworkFunctionAttachmentAccepterImportID")
// @Testing(hasNoPreExistingResource=true)
// @Testing(serialize=true)
// @Testing(preCheck="testAccPreCheckTransitGateway")
// @Testing(existsType="github.com/aws/aws-sdk-go-v2/service/ec2/types;awstypes;[]awstypes.VpcEndpointConnection")
// @Testing(importStateIdFunc="testAccTransitGatewayNetworkFunctionAttachmentAccepterImportStateIDFunc")
// @Testing(importStateIdAttribute="transit_gateway_attachment_id")
func newTransitGatewayNetworkFunctionAttachmentAccepterResource(context.Context) (resource.ResourceWithConfigure, error) {
	r := &transitGatewayNetworkFunctionAttachmentAccepterResource{}

	r.SetDefaultCreateTimeout(10 * time.Minute)

	return r, nil
}

const (
	transitGatewayNetworkFunctionAttachmentAccepterIDParts = 2
)

type transitGatewayNetworkFunctionAttachmentAccepterResource struct {
	framework.ResourceWithModel[transitGatewayNetworkFunctionAttachmentAccepterResourceModel]
	framework.WithTimeouts
	framework.WithNoUpdate
	framework.WithImportByIdentity
}

func (r *transitGatewayNetworkFunctionAttachmentAccepterResource) Schema(ctx context.Context, request resource.SchemaRequest, response *resource.SchemaResponse) {
	response.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			names.AttrState: schema.StringAttribute{
				Computed: true,
			},
			names.AttrTransitGatewayAttachmentID: schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"transit_gateway_attachment_owner": schema.StringAttribute{
				Computed: true,
			},
			"vpc_endpoint_service_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
		Blocks: map[string]schema.Block{
			names.AttrTimeouts: timeouts.Block(ctx, timeouts.Opts{
				Create: true,
			}),
		},
	}
}

func (r *transitGatewayNetworkFunctionAttachmentAccepterResource) Create(ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse) {
	var data transitGatewayNetworkFunctionAttachmentAccepterResourceModel
	smerr.AddEnrich(ctx, &response.Diagnostics, request.Plan.Get(ctx, &data))
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().EC2Client(ctx)

	serviceID, attachmentID := fwflex.StringValueFromFramework(ctx, data.VPCEndpointServiceID), fwflex.StringValueFromFramework(ctx, data.TransitGatewayAttachmentID)
	id, err := intflex.FlattenResourceId([]string{serviceID, attachmentID}, transitGatewayNetworkFunctionAttachmentAccepterIDParts, false)
	if err != nil {
		smerr.AddError(ctx, &response.Diagnostics, err)
		return
	}
	input := ec2.AcceptVpcEndpointConnectionsInput{
		ServiceId:                   aws.String(serviceID),
		TransitGatewayAttachmentIds: []string{attachmentID},
		// The SDK validates VpcEndpointIds as required (non-nil) although the API wants either
		// VpcEndpointIds or TransitGatewayAttachmentIds, not both. An empty slice passes both checks.
		VpcEndpointIds: []string{},
	}
	output, err := conn.AcceptVpcEndpointConnections(ctx, &input)
	if err == nil && output != nil {
		err = unsuccessfulItemsError(output.Unsuccessful)
	}
	if err != nil {
		smerr.AddError(ctx, &response.Diagnostics, err, smerr.ID, id)
		return
	}

	connections, err := waitVPCEndpointConnectionsTransitGatewayAttachmentAccepted(ctx, conn, serviceID, attachmentID, r.CreateTimeout(ctx, data.Timeouts))
	if err != nil {
		data.State = types.StringNull()
		data.TransitGatewayAttachmentOwner = types.StringNull()
		smerr.AddEnrich(ctx, &response.Diagnostics, response.State.Set(ctx, data))
		smerr.AddError(ctx, &response.Diagnostics, err, smerr.ID, id)
		return
	}

	// The connections become available before the attachment does, and the attachment can't be
	// deleted until it is available. If the attachment isn't visible to this account (it belongs
	// to another account), skip the wait.
	_, err = findTransitGatewayNetworkFunctionAttachmentByID(ctx, conn, attachmentID)
	switch {
	case err == nil:
		_, err = waitTransitGatewayNetworkFunctionAttachmentCreated(ctx, conn, attachmentID, false, r.CreateTimeout(ctx, data.Timeouts))
	case retry.NotFound(err):
		err = nil
	}
	if err != nil {
		data.State = types.StringNull()
		data.TransitGatewayAttachmentOwner = types.StringNull()
		smerr.AddEnrich(ctx, &response.Diagnostics, response.State.Set(ctx, data))
		smerr.AddError(ctx, &response.Diagnostics, err, smerr.ID, id)
		return
	}

	flattenTransitGatewayNetworkFunctionAttachmentAccepter(connections, &data)

	smerr.AddEnrich(ctx, &response.Diagnostics, response.State.Set(ctx, data))
}

func (r *transitGatewayNetworkFunctionAttachmentAccepterResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	var data transitGatewayNetworkFunctionAttachmentAccepterResourceModel
	smerr.AddEnrich(ctx, &response.Diagnostics, request.State.Get(ctx, &data))
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().EC2Client(ctx)

	serviceID, attachmentID := fwflex.StringValueFromFramework(ctx, data.VPCEndpointServiceID), fwflex.StringValueFromFramework(ctx, data.TransitGatewayAttachmentID)
	id, err := intflex.FlattenResourceId([]string{serviceID, attachmentID}, transitGatewayNetworkFunctionAttachmentAccepterIDParts, false)
	if err != nil {
		smerr.AddError(ctx, &response.Diagnostics, err)
		return
	}
	connections, err := findVPCEndpointConnectionsByServiceIDAndTransitGatewayAttachmentID(ctx, conn, serviceID, attachmentID)

	// Adding an Availability Zone to the network function attachment adds a connection in
	// pendingAcceptance. Removing the accepter from state makes the next apply accept it.
	if err == nil {
		if state := vpcEndpointConnectionsState(connections); state == vpcEndpointStatePendingAcceptance {
			err = &retry.NotFoundError{
				Message: state,
			}
		}
	}
	if retry.NotFound(err) {
		response.Diagnostics.Append(fwdiag.NewResourceNotFoundWarningDiagnostic(err))
		response.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		smerr.AddError(ctx, &response.Diagnostics, err, smerr.ID, id)
		return
	}

	flattenTransitGatewayNetworkFunctionAttachmentAccepter(connections, &data)

	smerr.AddEnrich(ctx, &response.Diagnostics, response.State.Set(ctx, &data))
}

func (r *transitGatewayNetworkFunctionAttachmentAccepterResource) Delete(ctx context.Context, request resource.DeleteRequest, response *resource.DeleteResponse) {
	var data transitGatewayNetworkFunctionAttachmentAccepterResourceModel
	smerr.AddEnrich(ctx, &response.Diagnostics, request.State.Get(ctx, &data))
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().EC2Client(ctx)

	serviceID, attachmentID := fwflex.StringValueFromFramework(ctx, data.VPCEndpointServiceID), fwflex.StringValueFromFramework(ctx, data.TransitGatewayAttachmentID)
	id, err := intflex.FlattenResourceId([]string{serviceID, attachmentID}, transitGatewayNetworkFunctionAttachmentAccepterIDParts, false)
	if err != nil {
		smerr.AddError(ctx, &response.Diagnostics, err)
		return
	}
	connections, err := findVPCEndpointConnectionsByServiceIDAndTransitGatewayAttachmentID(ctx, conn, serviceID, attachmentID)
	if retry.NotFound(err) || tfawserr.ErrCodeEquals(err, errCodeInvalidVPCEndpointServiceIdNotFound) {
		return
	}
	if err != nil {
		smerr.AddError(ctx, &response.Diagnostics, err, smerr.ID, id)
		return
	}

	// Rejecting connections that are already accepted succeeds but leaves the attachment connected.
	if vpcEndpointConnectionsState(connections) == vpcEndpointStateAvailable {
		response.Diagnostics.AddWarning(
			"Transit Gateway Network Function Attachment still connected",
			fmt.Sprintf("Destroying the accepter does not disconnect an accepted attachment. The EC2 Transit Gateway Network Function Attachment (%s) remains connected to VPC Endpoint Service (%s) until the attachment is deleted.", attachmentID, serviceID),
		)
		return
	}

	input := ec2.RejectVpcEndpointConnectionsInput{
		ServiceId:                   aws.String(serviceID),
		TransitGatewayAttachmentIds: []string{attachmentID},
		VpcEndpointIds:              []string{},
	}
	output, err := conn.RejectVpcEndpointConnections(ctx, &input)
	if err == nil && output != nil {
		err = unsuccessfulItemsError(output.Unsuccessful)
	}
	if err != nil {
		smerr.AddError(ctx, &response.Diagnostics, err, smerr.ID, id)
		return
	}
}

var _ inttypes.ImportIDParser = transitGatewayNetworkFunctionAttachmentAccepterImportID{}

type transitGatewayNetworkFunctionAttachmentAccepterImportID struct{}

func (transitGatewayNetworkFunctionAttachmentAccepterImportID) Parse(id string) (string, map[string]any, error) {
	parts, err := intflex.ExpandResourceId(id, transitGatewayNetworkFunctionAttachmentAccepterIDParts, false)
	if err != nil {
		return "", nil, err
	}

	result := map[string]any{
		"vpc_endpoint_service_id":            parts[0],
		names.AttrTransitGatewayAttachmentID: parts[1],
	}

	return id, result, nil
}

func flattenTransitGatewayNetworkFunctionAttachmentAccepter(apiObjects []awstypes.VpcEndpointConnection, data *transitGatewayNetworkFunctionAttachmentAccepterResourceModel) {
	if len(apiObjects) == 0 {
		return
	}

	data.State = types.StringValue(vpcEndpointConnectionsState(apiObjects))
	data.TransitGatewayAttachmentOwner = types.StringPointerValue(apiObjects[0].TransitGatewayAttachmentOwner)
}

// vpcEndpointConnectionsState returns the combined state of a network function attachment's
// per-Availability Zone connections: pendingacceptance if any connection awaits acceptance,
// available if all are available, otherwise the first other state.
func vpcEndpointConnectionsState(apiObjects []awstypes.VpcEndpointConnection) string {
	states := tfslices.ApplyToAll(apiObjects, func(v awstypes.VpcEndpointConnection) string {
		return strings.ToLower(string(v.VpcEndpointState))
	})

	if slices.Contains(states, vpcEndpointStatePendingAcceptance) {
		return vpcEndpointStatePendingAcceptance
	}

	for _, state := range states {
		if state != vpcEndpointStateAvailable {
			return state
		}
	}

	return vpcEndpointStateAvailable
}

type transitGatewayNetworkFunctionAttachmentAccepterResourceModel struct {
	framework.WithRegionModel
	State                         types.String   `tfsdk:"state"`
	Timeouts                      timeouts.Value `tfsdk:"timeouts"`
	TransitGatewayAttachmentID    types.String   `tfsdk:"transit_gateway_attachment_id"`
	TransitGatewayAttachmentOwner types.String   `tfsdk:"transit_gateway_attachment_owner"`
	VPCEndpointServiceID          types.String   `tfsdk:"vpc_endpoint_service_id"`
}

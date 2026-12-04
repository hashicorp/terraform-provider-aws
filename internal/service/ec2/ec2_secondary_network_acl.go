// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ec2

import (
	"context"
	"fmt"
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
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/names"
	"time"
)

// @FrameworkResource("aws_ec2_secondary_network_acl", name="SecondaryNetworkAcl")
// @Tags(identifierAttribute="id")
// @IdentityAttribute("id")
// @Testing(hasNoPreExistingResource=true)
// @Testing(tagsTest=false)
// @Testing(serialize=true)
// @Testing(generator=false)
func newSecondaryNetworkAclResource(_ context.Context) (resource.ResourceWithConfigure, error) {
	r := &secondaryNetworkAclResource{}

	r.SetDefaultCreateTimeout(30 * time.Minute)
	r.SetDefaultDeleteTimeout(30 * time.Minute)

	return r, nil
}

type secondaryNetworkAclResource struct {
	framework.ResourceWithModel[secondaryNetworkAclResourceModel]
	framework.WithTimeouts
	framework.WithImportByIdentity
}

func (r *secondaryNetworkAclResource) Schema(ctx context.Context, request resource.SchemaRequest, response *resource.SchemaResponse) {
	response.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			names.AttrARN: framework.ARNAttributeComputedOnly(),
			"availability_zone": schema.StringAttribute{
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
			"owner_id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"state": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			names.AttrTags:    tftags.TagsAttribute(),
			names.AttrTagsAll: tftags.TagsAttributeComputedOnly(),
			"secondary_network_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"address_type": schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.SecondaryNetworkAclAddressType](),
				Required:   true,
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

func (r *secondaryNetworkAclResource) Create(ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse) {
	var data secondaryNetworkAclResourceModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &data)...)
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().EC2Client(ctx)

	var input ec2.CreateSecondaryNetworkAclInput
	response.Diagnostics.Append(fwflex.Expand(ctx, data, &input)...)
	if response.Diagnostics.HasError() {
		return
	}
	input.TagSpecifications = getTagSpecificationsIn(ctx, awstypes.ResourceTypeSecondaryNetworkAcl)

	output, err := conn.CreateSecondaryNetworkAcl(ctx, &input)
	if err != nil {
		response.Diagnostics.AddError("creating EC2 Secondary Network ACL", err.Error())
		return
	}
	id := aws.ToString(output.SecondaryNetworkAcl.SecondaryNetworkAclId)
	data.ID = fwflex.StringValueToFramework(ctx, id)

	waitOutput, err := waitSecondaryNetworkAclCreated(ctx, conn, id, r.CreateTimeout(ctx, data.Timeouts))
	if err != nil {
		response.Diagnostics.AddError(fmt.Sprintf("waiting for EC2 Secondary Network ACL (%s) create", id), err.Error())
		return
	}

	response.Diagnostics.Append(fwflex.Flatten(ctx, waitOutput, &data, fwflex.WithFieldNamePrefix("SecondaryNetworkAcl"))...)
	if response.Diagnostics.HasError() {
		return
	}

	setTagsOut(ctx, waitOutput.Tags)

	response.Diagnostics.Append(response.State.Set(ctx, data)...)
}

func (r *secondaryNetworkAclResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	var data secondaryNetworkAclResourceModel
	response.Diagnostics.Append(request.State.Get(ctx, &data)...)
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().EC2Client(ctx)
	id := data.ID.ValueString()

	output, err := findSecondaryNetworkAclByID(ctx, conn, id)
	if retry.NotFound(err) {
		response.Diagnostics.Append(fwdiag.NewResourceNotFoundWarningDiagnostic(err))
		response.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		response.Diagnostics.AddError(fmt.Sprintf("reading EC2 Secondary Network ACL (%s)", id), err.Error())
		return
	}

	response.Diagnostics.Append(fwflex.Flatten(ctx, output, &data, fwflex.WithFieldNamePrefix("SecondaryNetworkAcl"))...)
	if response.Diagnostics.HasError() {
		return
	}

	setTagsOut(ctx, output.Tags)

	response.Diagnostics.Append(response.State.Set(ctx, data)...)
}

func (r *secondaryNetworkAclResource) Delete(ctx context.Context, request resource.DeleteRequest, response *resource.DeleteResponse) {
	var data secondaryNetworkAclResourceModel
	response.Diagnostics.Append(request.State.Get(ctx, &data)...)
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().EC2Client(ctx)
	id := data.ID.ValueString()

	input := ec2.DeleteSecondaryNetworkAclInput{
		SecondaryNetworkAclId: aws.String(id),
	}

	_, err := conn.DeleteSecondaryNetworkAcl(ctx, &input)
	if tfawserr.ErrCodeEquals(err, errCodeInvalidSecondaryNetworkAclIdNotFound) {
		return
	}
	// A resource that is already being deleted (or was deleted out of band) cannot be modified; wait for it to go.
	if isNotModifiableStateError(err) {
		err = nil
	}
	if err != nil {
		response.Diagnostics.AddError(fmt.Sprintf("deleting EC2 Secondary Network ACL (%s)", id), err.Error())
		return
	}

	if _, err := waitSecondaryNetworkAclDeleted(ctx, conn, id, r.DeleteTimeout(ctx, data.Timeouts)); err != nil {
		response.Diagnostics.AddError(fmt.Sprintf("waiting for EC2 Secondary Network ACL (%s) delete", id), err.Error())
		return
	}
}

type secondaryNetworkAclResourceModel struct {
	framework.WithRegionModel
	ARN                types.String                                                `tfsdk:"arn"`
	AvailabilityZone   types.String                                                `tfsdk:"availability_zone"`
	AvailabilityZoneID types.String                                                `tfsdk:"availability_zone_id"`
	ID                 types.String                                                `tfsdk:"id"`
	OwnerID            types.String                                                `tfsdk:"owner_id"`
	State              types.String                                                `tfsdk:"state"`
	Tags               tftags.Map                                                  `tfsdk:"tags"`
	TagsAll            tftags.Map                                                  `tfsdk:"tags_all"`
	Timeouts           timeouts.Value                                              `tfsdk:"timeouts"`
	AddressType        fwtypes.StringEnum[awstypes.SecondaryNetworkAclAddressType] `tfsdk:"address_type"`
	SecondaryNetworkID types.String                                                `tfsdk:"secondary_network_id"`
}

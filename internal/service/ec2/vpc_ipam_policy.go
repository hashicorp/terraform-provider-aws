// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ec2

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	awstypes "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/hashicorp/aws-sdk-go-base/v2/tfawserr"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/create"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/fwdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkResource("aws_vpc_ipam_policy", name="IPAM Policy")
// @Tags(identifierAttribute="id")
// @IdentityAttribute("id")
// @Testing(existsType="github.com/aws/aws-sdk-go-v2/service/ec2/types;awstypes;awstypes.IpamPolicy")
// @Testing(tagsTest=false)
// @Testing(serialize=true)
// @Testing(hasNoPreExistingResource=true)
// @Testing(generator=false)
func newIPAMPolicyResource(_ context.Context) (resource.ResourceWithConfigure, error) {
	r := &ipamPolicyResource{}

	r.SetDefaultCreateTimeout(10 * time.Minute)
	r.SetDefaultDeleteTimeout(10 * time.Minute)

	return r, nil
}

type ipamPolicyResource struct {
	framework.ResourceWithModel[ipamPolicyResourceModel]
	framework.WithImportByIdentity
	framework.WithTimeouts
}

func (r *ipamPolicyResource) Schema(ctx context.Context, request resource.SchemaRequest, response *resource.SchemaResponse) {
	response.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			names.AttrARN: framework.ARNAttributeComputedOnly(),
			names.AttrID:  framework.IDAttribute(),
			"ipam_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			names.AttrOwnerID: schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			names.AttrTags:    tftags.TagsAttribute(),
			names.AttrTagsAll: tftags.TagsAttributeComputedOnly(),
		},
		Blocks: map[string]schema.Block{
			names.AttrTimeouts: timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Delete: true,
			}),
		},
	}
}

func (r *ipamPolicyResource) Create(ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse) {
	var plan ipamPolicyResourceModel
	smerr.AddEnrich(ctx, &response.Diagnostics, request.Plan.Get(ctx, &plan))
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().EC2Client(ctx)

	var input ec2.CreateIpamPolicyInput
	smerr.AddEnrich(ctx, &response.Diagnostics, fwflex.Expand(ctx, plan, &input))
	if response.Diagnostics.HasError() {
		return
	}

	input.ClientToken = aws.String(create.UniqueId(ctx))
	input.TagSpecifications = getTagSpecificationsIn(ctx, awstypes.ResourceTypeIpamPolicy)

	output, err := conn.CreateIpamPolicy(ctx, &input)
	if err != nil {
		smerr.AddError(ctx, &response.Diagnostics, err, smerr.ID, plan.IPAMID.String())
		return
	}

	policyID := aws.ToString(output.IpamPolicy.IpamPolicyId)
	plan.ID = fwflex.StringValueToFramework(ctx, policyID)

	policy, err := waitIPAMPolicyCreated(ctx, conn, policyID, r.CreateTimeout(ctx, plan.Timeouts))
	if err != nil {
		response.State.SetAttribute(ctx, path.Root(names.AttrID), plan.ID) // Set 'id' so as to taint the resource.
		smerr.AddError(ctx, &response.Diagnostics, err, smerr.ID, policyID)
		return
	}

	smerr.AddEnrich(ctx, &response.Diagnostics, fwflex.Flatten(ctx, policy, &plan, fwflex.WithFieldNamePrefix("IpamPolicy")))
	if response.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &response.Diagnostics, response.State.Set(ctx, plan))
}

func (r *ipamPolicyResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	var state ipamPolicyResourceModel
	smerr.AddEnrich(ctx, &response.Diagnostics, request.State.Get(ctx, &state))
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().EC2Client(ctx)

	policyID := fwflex.StringValueFromFramework(ctx, state.ID)
	policy, err := findIPAMPolicyByID(ctx, conn, policyID)

	if retry.NotFound(err) {
		response.Diagnostics.Append(fwdiag.NewResourceNotFoundWarningDiagnostic(err))
		response.State.RemoveResource(ctx)
		return
	}

	if err != nil {
		smerr.AddError(ctx, &response.Diagnostics, err, smerr.ID, policyID)
		return
	}

	smerr.AddEnrich(ctx, &response.Diagnostics, r.flatten(ctx, policy, &state))
	if response.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &response.Diagnostics, response.State.Set(ctx, &state))
}

func (r *ipamPolicyResource) Delete(ctx context.Context, request resource.DeleteRequest, response *resource.DeleteResponse) {
	var state ipamPolicyResourceModel
	smerr.AddEnrich(ctx, &response.Diagnostics, request.State.Get(ctx, &state))
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().EC2Client(ctx)

	policyID := fwflex.StringValueFromFramework(ctx, state.ID)
	input := ec2.DeleteIpamPolicyInput{
		IpamPolicyId: aws.String(policyID),
	}
	_, err := conn.DeleteIpamPolicy(ctx, &input)

	if tfawserr.ErrCodeEquals(err, errCodeInvalidIPAMPolicyIdNotFound) {
		return
	}

	if err != nil {
		smerr.AddError(ctx, &response.Diagnostics, err, smerr.ID, policyID)
		return
	}

	if _, err := waitIPAMPolicyDeleted(ctx, conn, policyID, r.DeleteTimeout(ctx, state.Timeouts)); err != nil {
		smerr.AddError(ctx, &response.Diagnostics, err, smerr.ID, policyID)
		return
	}
}

func (r *ipamPolicyResource) flatten(ctx context.Context, policy *awstypes.IpamPolicy, data *ipamPolicyResourceModel) diag.Diagnostics {
	diags := fwflex.Flatten(ctx, policy, data, fwflex.WithFieldNamePrefix("IpamPolicy"))
	if diags.HasError() {
		return diags
	}

	setTagsOut(ctx, policy.Tags)

	return diags
}

type ipamPolicyResourceModel struct {
	framework.WithRegionModel
	ARN      types.String   `tfsdk:"arn"`
	ID       types.String   `tfsdk:"id"`
	IPAMID   types.String   `tfsdk:"ipam_id"`
	OwnerID  types.String   `tfsdk:"owner_id"`
	Tags     tftags.Map     `tfsdk:"tags"`
	TagsAll  tftags.Map     `tfsdk:"tags_all"`
	Timeouts timeouts.Value `tfsdk:"timeouts"`
}

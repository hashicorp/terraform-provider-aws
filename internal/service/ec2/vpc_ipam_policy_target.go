// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ec2

import (
	"context"
	"fmt"
	"time"

	"github.com/YakDriver/regexache"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/hashicorp/aws-sdk-go-base/v2/tfawserr"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/fwdiag"
	intflex "github.com/hashicorp/terraform-provider-aws/internal/flex"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	lazystringvalidator "github.com/hashicorp/terraform-provider-aws/internal/framework/validators/stringvalidator/lazy"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	inttypes "github.com/hashicorp/terraform-provider-aws/internal/types"
	"github.com/hashicorp/terraform-provider-aws/names"
)

const (
	ipamPolicyOrganizationTargetPropagationTimeout = 10 * time.Minute
)

// @FrameworkResource("aws_vpc_ipam_policy_target", name="IPAM Policy Target")
// @IdentityAttribute("ipam_policy_id")
// @IdentityAttribute("organization_target_id", optional="true")
// @ImportIDHandler("ipamPolicyTargetImportID")
// @Testing(serialize=true)
// @Testing(hasNoPreExistingResource=true)
// @Testing(generator=false)
// @Testing(importStateIdAttribute="ipam_policy_id")
// @Testing(plannableImportAction="NoOp")
func newIPAMPolicyTargetResource(_ context.Context) (resource.ResourceWithConfigure, error) {
	r := &ipamPolicyTargetResource{}

	r.SetDefaultCreateTimeout(5 * time.Minute)
	r.SetDefaultDeleteTimeout(5 * time.Minute)

	return r, nil
}

type ipamPolicyTargetResource struct {
	framework.ResourceWithModel[ipamPolicyTargetResourceModel]
	framework.WithNoUpdate
	framework.WithImportByIdentity
	framework.WithTimeouts
}

func (r *ipamPolicyTargetResource) Schema(ctx context.Context, request resource.SchemaRequest, response *resource.SchemaResponse) {
	response.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"ipam_policy_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"organization_target_id": schema.StringAttribute{
				Optional: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					lazystringvalidator.RegexMatches(`^(\d{12}|ou-[0-9a-z]{4,32}-[0-9a-z]{8,32}|o-[0-9a-z]{10,32})$`, "must be an AWS account ID, an organizational unit (OU) ID or an organization ID"),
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

func (r *ipamPolicyTargetResource) Create(ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse) {
	var plan ipamPolicyTargetResourceModel
	smerr.AddEnrich(ctx, &response.Diagnostics, request.Plan.Get(ctx, &plan))
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().EC2Client(ctx)

	policyID, targetID := plan.key(ctx)
	id := plan.id(ctx)

	var input ec2.EnableIpamPolicyInput
	smerr.AddEnrich(ctx, &response.Diagnostics, fwflex.Expand(ctx, plan, &input))
	if response.Diagnostics.HasError() {
		return
	}

	// A new IPAM in the delegated administrator account rejects organization targets for a few minutes.
	if _, err := tfresource.RetryWhenAWSErrMessageContains(ctx, ipamPolicyOrganizationTargetPropagationTimeout, func(ctx context.Context) (*ec2.EnableIpamPolicyOutput, error) {
		return conn.EnableIpamPolicy(ctx, &input)
	}, errCodeUnsupportedOperation, "Only delegated administrators"); err != nil {
		smerr.AddError(ctx, &response.Diagnostics, err, smerr.ID, id)
		return
	}

	// Enable succeeds even when it has no effect (for example on a Free Tier IPAM),
	// and its effect is eventually consistent, so wait until the target is visible.
	if _, err := tfresource.RetryWhenNotFound(ctx, r.CreateTimeout(ctx, plan.Timeouts), func(ctx context.Context) (any, error) {
		return nil, findIPAMPolicyTargetByTwoPartKey(ctx, conn, policyID, targetID)
	}); err != nil {
		smerr.AddError(ctx, &response.Diagnostics, fmt.Errorf("waiting for IPAM Policy Target (%s) create: %w", id, err), smerr.ID, id)
		return
	}

	smerr.AddEnrich(ctx, &response.Diagnostics, response.State.Set(ctx, plan))
}

func (r *ipamPolicyTargetResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	var state ipamPolicyTargetResourceModel
	smerr.AddEnrich(ctx, &response.Diagnostics, request.State.Get(ctx, &state))
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().EC2Client(ctx)

	policyID, targetID := state.key(ctx)
	id := state.id(ctx)
	err := findIPAMPolicyTargetByTwoPartKey(ctx, conn, policyID, targetID)

	if retry.NotFound(err) {
		smerr.AddOne(ctx, &response.Diagnostics, fwdiag.NewResourceNotFoundWarningDiagnostic(err), smerr.ID, id)
		response.State.RemoveResource(ctx)
		return
	}

	if err != nil {
		smerr.AddError(ctx, &response.Diagnostics, err, smerr.ID, id)
		return
	}

	smerr.AddEnrich(ctx, &response.Diagnostics, response.State.Set(ctx, &state))
}

func (r *ipamPolicyTargetResource) Delete(ctx context.Context, request resource.DeleteRequest, response *resource.DeleteResponse) {
	var state ipamPolicyTargetResourceModel
	smerr.AddEnrich(ctx, &response.Diagnostics, request.State.Get(ctx, &state))
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().EC2Client(ctx)

	policyID, targetID := state.key(ctx)
	id := state.id(ctx)

	var input ec2.DisableIpamPolicyInput
	smerr.AddEnrich(ctx, &response.Diagnostics, fwflex.Expand(ctx, state, &input))
	if response.Diagnostics.HasError() {
		return
	}

	_, err := conn.DisableIpamPolicy(ctx, &input)

	// The policy is gone, or another policy enabled for the same target has replaced it.
	if tfawserr.ErrCodeEquals(err, errCodeInvalidIPAMPolicyIdNotFound) || tfawserr.ErrMessageContains(err, errCodeInvalidParameterValue, "does not match the enabled policy") {
		return
	}

	if err != nil {
		smerr.AddError(ctx, &response.Diagnostics, err, smerr.ID, id)
		return
	}

	if _, err := tfresource.RetryUntilNotFound(ctx, r.DeleteTimeout(ctx, state.Timeouts), func(ctx context.Context) (any, error) {
		return nil, findIPAMPolicyTargetByTwoPartKey(ctx, conn, policyID, targetID)
	}); err != nil {
		smerr.AddError(ctx, &response.Diagnostics, fmt.Errorf("waiting for IPAM Policy Target (%s) delete: %w", id, err), smerr.ID, id)
		return
	}
}

type ipamPolicyTargetResourceModel struct {
	framework.WithRegionModel
	IPAMPolicyID         types.String   `tfsdk:"ipam_policy_id"`
	OrganizationTargetID types.String   `tfsdk:"organization_target_id"`
	Timeouts             timeouts.Value `tfsdk:"timeouts"`
}

func (m ipamPolicyTargetResourceModel) key(ctx context.Context) (string, string) {
	return fwflex.StringValueFromFramework(ctx, m.IPAMPolicyID), fwflex.StringValueFromFramework(ctx, m.OrganizationTargetID)
}

func (m ipamPolicyTargetResourceModel) id(ctx context.Context) string {
	policyID, targetID := m.key(ctx)
	if targetID == "" {
		return policyID
	}

	return policyID + intflex.ResourceIdSeparator + targetID
}

var _ inttypes.ImportIDParser = ipamPolicyTargetImportID{}

type ipamPolicyTargetImportID struct{}

func (ipamPolicyTargetImportID) Parse(id string) (string, map[string]any, error) {
	if parts, err := intflex.ExpandResourceId(id, 2, false); err == nil {
		return id, map[string]any{
			"ipam_policy_id":         parts[0],
			"organization_target_id": parts[1],
		}, nil
	}

	if !regexache.MustCompile(`^ipam-policy-[0-9a-f]+$`).MatchString(id) {
		return "", nil, fmt.Errorf("id %q should be in the format <ipam-policy-id> or <ipam-policy-id>%s<organization-target-id>", id, intflex.ResourceIdSeparator)
	}

	return id, map[string]any{
		"ipam_policy_id": id,
	}, nil
}

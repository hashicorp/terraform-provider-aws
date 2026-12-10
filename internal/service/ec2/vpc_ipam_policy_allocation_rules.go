// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ec2

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/YakDriver/smarterr"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	awstypes "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/hashicorp/aws-sdk-go-base/v2/tfawserr"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/enum"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/fwdiag"
	intflex "github.com/hashicorp/terraform-provider-aws/internal/flex"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	inttypes "github.com/hashicorp/terraform-provider-aws/internal/types"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkResource("aws_vpc_ipam_policy_allocation_rules", name="IPAM Policy Allocation Rules")
// @IdentityAttribute("ipam_policy_id")
// @IdentityAttribute("locale")
// @IdentityAttribute("resource_type")
// @ImportIDHandler("ipamPolicyAllocationRulesImportID")
// @Testing(existsType="github.com/aws/aws-sdk-go-v2/service/ec2/types;awstypes;awstypes.IpamPolicyDocument")
// @Testing(serialize=true)
// @Testing(hasNoPreExistingResource=true)
// @Testing(generator=false)
// @Testing(importStateIdAttributes="ipam_policy_id;locale;resource_type", importStateIdAttributesSep="flex.ResourceIdSeparator")
// @Testing(plannableImportAction="NoOp")
func newIPAMPolicyAllocationRulesResource(_ context.Context) (resource.ResourceWithConfigure, error) {
	r := &ipamPolicyAllocationRulesResource{}

	r.SetDefaultCreateTimeout(10 * time.Minute)
	r.SetDefaultUpdateTimeout(10 * time.Minute)
	r.SetDefaultDeleteTimeout(10 * time.Minute)

	return r, nil
}

type ipamPolicyAllocationRulesResource struct {
	framework.ResourceWithModel[ipamPolicyAllocationRulesResourceModel]
	framework.WithImportByIdentity
	framework.WithTimeouts
}

func (r *ipamPolicyAllocationRulesResource) Schema(ctx context.Context, request resource.SchemaRequest, response *resource.SchemaResponse) {
	response.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"ipam_policy_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"locale": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			names.AttrResourceType: schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.IpamPolicyResourceType](),
				Required:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
		Blocks: map[string]schema.Block{
			"allocation_rule": schema.ListNestedBlock{
				CustomType: fwtypes.NewListNestedObjectTypeOf[ipamPolicyAllocationRuleModel](ctx),
				Validators: []validator.List{
					listvalidator.IsRequired(),
					listvalidator.SizeBetween(1, 10),
				},
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"source_ipam_pool_id": schema.StringAttribute{
							Required: true,
						},
					},
				},
			},
			names.AttrTimeouts: timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Update: true,
				Delete: true,
			}),
		},
	}
}

func (r *ipamPolicyAllocationRulesResource) Create(ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse) {
	var plan ipamPolicyAllocationRulesResourceModel
	smerr.AddEnrich(ctx, &response.Diagnostics, request.Plan.Get(ctx, &plan))
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().EC2Client(ctx)

	policyID, locale, resourceType := plan.key(ctx)
	id := plan.id(ctx)

	// ModifyIpamPolicyAllocationRules is an upsert. Refuse to take over rules that already exist.
	_, err := findIPAMPolicyAllocationRulesByThreePartKey(ctx, conn, policyID, locale, resourceType)
	switch {
	case err == nil:
		smerr.AddError(ctx, &response.Diagnostics, fmt.Errorf("IPAM Policy Allocation Rules (%s) already exist; import them to manage them with Terraform", id), smerr.ID, id)
		return
	case !retry.NotFound(err):
		smerr.AddError(ctx, &response.Diagnostics, err, smerr.ID, id)
		return
	}

	if err := r.modify(ctx, conn, &plan, r.CreateTimeout(ctx, plan.Timeouts)); err != nil {
		smerr.AddError(ctx, &response.Diagnostics, err, smerr.ID, id)
		return
	}

	smerr.AddEnrich(ctx, &response.Diagnostics, response.State.Set(ctx, plan))
}

func (r *ipamPolicyAllocationRulesResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	var state ipamPolicyAllocationRulesResourceModel
	smerr.AddEnrich(ctx, &response.Diagnostics, request.State.Get(ctx, &state))
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().EC2Client(ctx)

	policyID, locale, resourceType := state.key(ctx)
	id := state.id(ctx)
	output, err := findIPAMPolicyAllocationRulesByThreePartKey(ctx, conn, policyID, locale, resourceType)

	if retry.NotFound(err) {
		smerr.AddOne(ctx, &response.Diagnostics, fwdiag.NewResourceNotFoundWarningDiagnostic(err), smerr.ID, id)
		response.State.RemoveResource(ctx)
		return
	}

	if err != nil {
		smerr.AddError(ctx, &response.Diagnostics, err, smerr.ID, id)
		return
	}

	smerr.AddEnrich(ctx, &response.Diagnostics, fwflex.Flatten(ctx, output, &state))
	if response.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &response.Diagnostics, response.State.Set(ctx, &state))
}

func (r *ipamPolicyAllocationRulesResource) Update(ctx context.Context, request resource.UpdateRequest, response *resource.UpdateResponse) {
	var plan, state ipamPolicyAllocationRulesResourceModel
	smerr.AddEnrich(ctx, &response.Diagnostics, request.Plan.Get(ctx, &plan))
	if response.Diagnostics.HasError() {
		return
	}
	smerr.AddEnrich(ctx, &response.Diagnostics, request.State.Get(ctx, &state))
	if response.Diagnostics.HasError() {
		return
	}

	diff, d := fwflex.Diff(ctx, plan, state)
	smerr.AddEnrich(ctx, &response.Diagnostics, d)
	if response.Diagnostics.HasError() {
		return
	}

	if diff.HasChanges() {
		conn := r.Meta().EC2Client(ctx)

		if err := r.modify(ctx, conn, &plan, r.UpdateTimeout(ctx, plan.Timeouts)); err != nil {
			smerr.AddError(ctx, &response.Diagnostics, err, smerr.ID, plan.id(ctx))
			return
		}
	}

	smerr.AddEnrich(ctx, &response.Diagnostics, response.State.Set(ctx, &plan))
}

func (r *ipamPolicyAllocationRulesResource) Delete(ctx context.Context, request resource.DeleteRequest, response *resource.DeleteResponse) {
	var state ipamPolicyAllocationRulesResourceModel
	smerr.AddEnrich(ctx, &response.Diagnostics, request.State.Get(ctx, &state))
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().EC2Client(ctx)

	policyID, locale, resourceType := state.key(ctx)
	id := state.id(ctx)

	// Omitting the rules clears them for the locale and resource type.
	input := ec2.ModifyIpamPolicyAllocationRulesInput{
		AllocationRules: []awstypes.IpamPolicyAllocationRuleRequest{},
		IpamPolicyId:    aws.String(policyID),
		Locale:          aws.String(locale),
		ResourceType:    awstypes.IpamPolicyResourceType(resourceType),
	}
	timeout := r.DeleteTimeout(ctx, state.Timeouts)
	err := modifyIPAMPolicyAllocationRules(ctx, conn, &input, timeout)

	if tfawserr.ErrCodeEquals(err, errCodeInvalidIPAMPolicyIdNotFound, errCodeInvalidIPAMPolicyAllocationRulesNotFound) {
		return
	}

	if err != nil {
		smerr.AddError(ctx, &response.Diagnostics, err, smerr.ID, id)
		return
	}

	if err := waitIPAMPolicyModified(ctx, conn, policyID, timeout); err != nil && !retry.NotFound(err) {
		smerr.AddError(ctx, &response.Diagnostics, err, smerr.ID, id)
		return
	}
}

// modify waits for the policy to settle after replacing the rules.
func (r *ipamPolicyAllocationRulesResource) modify(ctx context.Context, conn *ec2.Client, data *ipamPolicyAllocationRulesResourceModel, timeout time.Duration) error {
	var input ec2.ModifyIpamPolicyAllocationRulesInput
	if diags := fwflex.Expand(ctx, data, &input); diags.HasError() {
		return smarterr.NewError(fwdiag.DiagnosticsError(diags))
	}

	if err := modifyIPAMPolicyAllocationRules(ctx, conn, &input, timeout); err != nil {
		return smarterr.NewError(err)
	}

	if err := waitIPAMPolicyModified(ctx, conn, aws.ToString(input.IpamPolicyId), timeout); err != nil {
		return smarterr.NewError(err)
	}

	return nil
}

// The API rejects a modify while another modify of the same policy is in progress,
// for example when several resources update one policy in parallel.
func modifyIPAMPolicyAllocationRules(ctx context.Context, conn *ec2.Client, input *ec2.ModifyIpamPolicyAllocationRulesInput, timeout time.Duration) error {
	_, err := tfresource.RetryWhenAWSErrCodeEquals(ctx, timeout, func(ctx context.Context) (*ec2.ModifyIpamPolicyAllocationRulesOutput, error) {
		return conn.ModifyIpamPolicyAllocationRules(ctx, input)
	}, errCodeConcurrentMutationLimitExceeded)

	return err
}

type ipamPolicyAllocationRulesResourceModel struct {
	framework.WithRegionModel
	AllocationRules fwtypes.ListNestedObjectValueOf[ipamPolicyAllocationRuleModel] `tfsdk:"allocation_rule"`
	IPAMPolicyID    types.String                                                   `tfsdk:"ipam_policy_id"`
	Locale          types.String                                                   `tfsdk:"locale"`
	ResourceType    fwtypes.StringEnum[awstypes.IpamPolicyResourceType]            `tfsdk:"resource_type"`
	Timeouts        timeouts.Value                                                 `tfsdk:"timeouts"`
}

func (m ipamPolicyAllocationRulesResourceModel) key(ctx context.Context) (string, string, string) {
	return fwflex.StringValueFromFramework(ctx, m.IPAMPolicyID), fwflex.StringValueFromFramework(ctx, m.Locale), m.ResourceType.ValueString()
}

func (m ipamPolicyAllocationRulesResourceModel) id(ctx context.Context) string {
	policyID, locale, resourceType := m.key(ctx)

	return policyID + intflex.ResourceIdSeparator + locale + intflex.ResourceIdSeparator + resourceType
}

type ipamPolicyAllocationRuleModel struct {
	SourceIPAMPoolID types.String `tfsdk:"source_ipam_pool_id"`
}

const ipamPolicyAllocationRulesImportIDPartCount = 3

var _ inttypes.ImportIDParser = ipamPolicyAllocationRulesImportID{}

type ipamPolicyAllocationRulesImportID struct{}

func (ipamPolicyAllocationRulesImportID) Parse(id string) (string, map[string]any, error) {
	parts, err := intflex.ExpandResourceId(id, ipamPolicyAllocationRulesImportIDPartCount, false)
	if err != nil {
		return "", nil, fmt.Errorf("id %q should be in the format <ipam-policy-id>%[2]s<locale>%[2]s<resource-type>: %w", id, intflex.ResourceIdSeparator, err)
	}

	policyID, locale, resourceType := parts[0], parts[1], parts[2]
	if !slices.Contains(enum.Values[awstypes.IpamPolicyResourceType](), resourceType) {
		return "", nil, fmt.Errorf("id %q: invalid resource type %q, expected one of %v", id, resourceType, enum.Values[awstypes.IpamPolicyResourceType]())
	}

	return id, map[string]any{
		"ipam_policy_id":       policyID,
		"locale":               locale,
		names.AttrResourceType: resourceType,
	}, nil
}

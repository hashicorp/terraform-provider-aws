// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ec2

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"time"

	"github.com/YakDriver/smarterr"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	awstypes "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/hashicorp/aws-sdk-go-base/v2/tfawserr"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int32planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/create"
	"github.com/hashicorp/terraform-provider-aws/internal/enum"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/fwdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	fwvalidators "github.com/hashicorp/terraform-provider-aws/internal/framework/validators"
	lazystringvalidator "github.com/hashicorp/terraform-provider-aws/internal/framework/validators/stringvalidator/lazy"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkResource("aws_ec2_networking_flex_cost_allocation_policy", name="Networking Flex Cost Allocation Policy")
// @Tags(identifierAttribute="id")
// @IdentityAttribute("id")
// @Testing(existsType="github.com/aws/aws-sdk-go-v2/service/ec2/types;awstypes;awstypes.FlexCostAllocationPolicyDescription")
// @Testing(hasNoPreExistingResource=true)
// @Testing(preCheck="testAccPreCheckNetworkingFlexCostAllocationPolicy")
// @Testing(generator=false)
func newNetworkingFlexCostAllocationPolicyResource(_ context.Context) (resource.ResourceWithConfigure, error) {
	r := &networkingFlexCostAllocationPolicyResource{}

	r.SetDefaultCreateTimeout(5 * time.Minute)
	r.SetDefaultUpdateTimeout(5 * time.Minute)
	r.SetDefaultDeleteTimeout(5 * time.Minute)

	return r, nil
}

type networkingFlexCostAllocationPolicyResource struct {
	framework.ResourceWithModel[networkingFlexCostAllocationPolicyResourceModel]
	framework.WithTimeouts
	framework.WithImportByIdentity
}

const (
	flexCostAllocationPrefixesTypeDestination = "destination-prefixes"
	flexCostAllocationPrefixesTypeSource      = "source-prefixes"
)

func (r *networkingFlexCostAllocationPolicyResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			names.AttrARN: framework.ARNAttributeComputedOnly(),
			names.AttrDescription: schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 1024),
				},
			},
			names.AttrID: framework.IDAttribute(),
			"latest_version": schema.Int32Attribute{
				Computed: true,
				PlanModifiers: []planmodifier.Int32{
					int32planmodifier.UseStateForUnknown(),
				},
			},
			"managed_by": schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.ManagedBy](),
				Computed:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"network_resource_type": schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.FlexCostAllocationNetworkResourceType](),
				Required:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"owner_account": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"policy_created_at": schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"show_back_enabled": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				Default:  booldefault.StaticBool(true),
			},
			names.AttrTags:    tftags.TagsAttribute(),
			names.AttrTagsAll: tftags.TagsAttributeComputedOnly(),
			"updated_at": schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"version_expected_effective_at": schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
		Blocks: map[string]schema.Block{
			"instance_policy_document": flexCostAllocationPolicyDocumentBlock(ctx,
				[]awstypes.FlexCostAllocationReportingGranularity{
					awstypes.FlexCostAllocationReportingGranularityAccount,
					awstypes.FlexCostAllocationReportingGranularityCidr,
					awstypes.FlexCostAllocationReportingGranularityEc2,
					awstypes.FlexCostAllocationReportingGranularityEni,
					awstypes.FlexCostAllocationReportingGranularitySubnet,
					awstypes.FlexCostAllocationReportingGranularityVpc,
				},
				[]awstypes.FlexCostAllocationCostDimension{
					awstypes.FlexCostAllocationCostDimensionDataTransfer,
				},
			),
			"nat_policy_document": flexCostAllocationPolicyDocumentBlock(ctx,
				[]awstypes.FlexCostAllocationReportingGranularity{
					awstypes.FlexCostAllocationReportingGranularityAccount,
					awstypes.FlexCostAllocationReportingGranularityCidr,
					awstypes.FlexCostAllocationReportingGranularityEc2,
					awstypes.FlexCostAllocationReportingGranularityEni,
					awstypes.FlexCostAllocationReportingGranularitySubnet,
					awstypes.FlexCostAllocationReportingGranularityVpc,
				},
				[]awstypes.FlexCostAllocationCostDimension{
					awstypes.FlexCostAllocationCostDimensionDataProcessing,
					awstypes.FlexCostAllocationCostDimensionDataTransfer,
				},
			),
			"pcx_policy_document": flexCostAllocationPolicyDocumentBlock(ctx,
				[]awstypes.FlexCostAllocationReportingGranularity{
					awstypes.FlexCostAllocationReportingGranularityAccount,
					awstypes.FlexCostAllocationReportingGranularityCidr,
					awstypes.FlexCostAllocationReportingGranularityEc2,
					awstypes.FlexCostAllocationReportingGranularityEni,
					awstypes.FlexCostAllocationReportingGranularityPeeringId,
					awstypes.FlexCostAllocationReportingGranularitySubnet,
					awstypes.FlexCostAllocationReportingGranularityVpc,
				},
				[]awstypes.FlexCostAllocationCostDimension{
					awstypes.FlexCostAllocationCostDimensionDataTransfer,
				},
			),
			names.AttrTimeouts: timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Update: true,
				Delete: true,
			}),
		},
	}
}

// Each network resource type allows a different set of reporting granularities
// and cost dimensions.
func flexCostAllocationPolicyDocumentBlock(ctx context.Context, granularities []awstypes.FlexCostAllocationReportingGranularity, dimensions []awstypes.FlexCostAllocationCostDimension) schema.ListNestedBlock {
	return schema.ListNestedBlock{
		CustomType: fwtypes.NewListNestedObjectTypeOf[flexCostAllocationPolicyDocumentModel](ctx),
		Validators: []validator.List{
			listvalidator.SizeAtMost(1),
		},
		NestedObject: schema.NestedBlockObject{
			Attributes: map[string]schema.Attribute{
				"dimensions": schema.SetAttribute{
					CustomType:  fwtypes.SetOfStringEnumType[awstypes.FlexCostAllocationCostDimension](),
					ElementType: fwtypes.StringEnumType[awstypes.FlexCostAllocationCostDimension](),
					Required:    true,
					Validators: []validator.Set{
						setvalidator.SizeAtLeast(1),
						setvalidator.ValueStringsAre(stringvalidator.OneOf(enum.Slice(dimensions...)...)),
					},
				},
				// The API takes a list but requires exactly one value.
				"reporting_granularity": schema.ListAttribute{
					CustomType:  fwtypes.ListOfStringEnumType[awstypes.FlexCostAllocationReportingGranularity](),
					ElementType: fwtypes.StringEnumType[awstypes.FlexCostAllocationReportingGranularity](),
					Required:    true,
					Validators: []validator.List{
						listvalidator.SizeBetween(1, 1),
						listvalidator.ValueStringsAre(stringvalidator.OneOf(enum.Slice(granularities...)...)),
					},
				},
			},
			Blocks: map[string]schema.Block{
				"cidr_range_specifications": schema.ListNestedBlock{
					CustomType: fwtypes.NewListNestedObjectTypeOf[flexCostAllocationCIDRRangeSpecificationsModel](ctx),
					Validators: []validator.List{
						listvalidator.SizeAtMost(1),
					},
					NestedObject: schema.NestedBlockObject{
						Attributes: map[string]schema.Attribute{
							"prefixes_type": schema.StringAttribute{
								Required: true,
								Validators: []validator.String{
									stringvalidator.OneOf(flexCostAllocationPrefixesTypeDestination, flexCostAllocationPrefixesTypeSource),
								},
							},
						},
						Blocks: map[string]schema.Block{
							// A set because the API returns prefixes sorted by CIDR range.
							names.AttrPrefix: schema.SetNestedBlock{
								CustomType: fwtypes.NewSetNestedObjectTypeOf[flexCostAllocationCIDRMappingModel](ctx),
								Validators: []validator.Set{
									setvalidator.IsRequired(),
									setvalidator.SizeBetween(1, 100),
								},
								NestedObject: schema.NestedBlockObject{
									CustomType: fwtypes.NewObjectTypeOf[flexCostAllocationCIDRMappingModel](ctx),
									Attributes: map[string]schema.Attribute{
										"cidr_label": schema.StringAttribute{
											Required: true,
											Validators: []validator.String{
												stringvalidator.LengthBetween(1, 64),
												lazystringvalidator.RegexMatches(`^[0-9A-Za-z][0-9A-Za-z_-]*$`, "must start with a letter or number and contain only letters, numbers, hyphens and underscores"),
											},
										},
										"cidr_range": schema.StringAttribute{
											Required: true,
											Validators: []validator.String{
												stringvalidator.Any(
													fwvalidators.IPv4CIDRNetworkAddress(),
													fwvalidators.IPv6CIDRNetworkAddress(),
												),
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

func (r *networkingFlexCostAllocationPolicyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	conn := r.Meta().EC2Client(ctx)

	var plan networkingFlexCostAllocationPolicyResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	var input ec2.CreateNetworkingFlexCostAllocationPolicyInput
	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Expand(ctx, plan, &input))
	if resp.Diagnostics.HasError() {
		return
	}

	input.ClientToken = aws.String(create.UniqueId(ctx))
	input.TagSpecifications = getTagSpecificationsIn(ctx, awstypes.ResourceTypeFcaPolicy)

	out, err := conn.CreateNetworkingFlexCostAllocationPolicy(ctx, &input)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err)
		return
	}
	if out == nil || out.FcaPolicyId == nil {
		smerr.AddError(ctx, &resp.Diagnostics, errors.New("empty output"))
		return
	}

	id := aws.ToString(out.FcaPolicyId)
	plan.ID = fwflex.StringValueToFramework(ctx, id)
	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.SetAttribute(ctx, path.Root(names.AttrID), plan.ID))
	if resp.Diagnostics.HasError() {
		return
	}

	policy, err := waitNetworkingFlexCostAllocationPolicyCreated(ctx, conn, id, r.CreateTimeout(ctx, plan.Timeouts))
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, flattenNetworkingFlexCostAllocationPolicyResource(ctx, policy, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, plan))
}

func (r *networkingFlexCostAllocationPolicyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	conn := r.Meta().EC2Client(ctx)

	var state networkingFlexCostAllocationPolicyResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.ID.ValueString()
	policy, err := findNetworkingFlexCostAllocationPolicyByID(ctx, conn, id)
	if retry.NotFound(err) {
		resp.Diagnostics.Append(fwdiag.NewResourceNotFoundWarningDiagnostic(err))
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, flattenNetworkingFlexCostAllocationPolicyResource(ctx, policy, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &state))
}

func (r *networkingFlexCostAllocationPolicyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	conn := r.Meta().EC2Client(ctx)

	var plan, state networkingFlexCostAllocationPolicyResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	diff, d := fwflex.Diff(ctx, plan, state)
	smerr.AddEnrich(ctx, &resp.Diagnostics, d)
	if resp.Diagnostics.HasError() {
		return
	}

	// Tags are updated by the transparent tagging interceptor. A Modify call
	// without any field fails with InvalidParameterCombination.
	if diff.HasChanges() {
		id := plan.ID.ValueString()

		var input ec2.ModifyNetworkingFlexCostAllocationPolicyInput
		smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Expand(ctx, plan, &input))
		if resp.Diagnostics.HasError() {
			return
		}

		input.ClientToken = aws.String(create.UniqueId(ctx))
		input.FcaPolicyId = aws.String(id)

		// Send only what changed. An omitted field keeps its current value.
		input.Description = nil
		if !plan.Description.Equal(state.Description) {
			// An empty string clears the description.
			input.Description = aws.String("")
			if !plan.Description.IsNull() {
				input.Description = plan.Description.ValueStringPointer()
			}
		}
		if plan.ShowBackEnabled.Equal(state.ShowBackEnabled) {
			input.ShowBackEnabled = nil
		}
		if flexCostAllocationPolicyDocumentsEqual(plan, state) {
			input.InstanceFcaPolicyDocument = nil
			input.NatFcaPolicyDocument = nil
			input.PcxFcaPolicyDocument = nil
		}

		out, err := conn.ModifyNetworkingFlexCostAllocationPolicy(ctx, &input)
		if err != nil {
			smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
			return
		}
		if out == nil {
			smerr.AddError(ctx, &resp.Diagnostics, errors.New("empty output"), smerr.ID, id)
			return
		}

		policy, err := waitNetworkingFlexCostAllocationPolicyVersion(ctx, conn, id, aws.ToInt32(out.Version), r.UpdateTimeout(ctx, plan.Timeouts))
		if err != nil {
			smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
			return
		}

		smerr.AddEnrich(ctx, &resp.Diagnostics, flattenNetworkingFlexCostAllocationPolicyResource(ctx, policy, &plan))
		if resp.Diagnostics.HasError() {
			return
		}
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &plan))
}

func (r *networkingFlexCostAllocationPolicyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	conn := r.Meta().EC2Client(ctx)

	var state networkingFlexCostAllocationPolicyResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.ID.ValueString()
	input := ec2.DeleteNetworkingFlexCostAllocationPoliciesInput{
		FcaPolicyIds: []string{id},
	}
	out, err := conn.DeleteNetworkingFlexCostAllocationPolicies(ctx, &input)
	if err == nil && out != nil {
		// Per-policy failures are returned in a successful response.
		err = flexCostAllocationOperationFailuresError(out.Failed)
	}
	if tfawserr.ErrCodeEquals(err, errCodeInvalidFlexCostAllocationPolicyIDNotFound, flexCostAllocationFailureCodeResourceNotFound) {
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}

	if _, err := waitNetworkingFlexCostAllocationPolicyDeleted(ctx, conn, id, r.DeleteTimeout(ctx, state.Timeouts)); err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}
}

func (r *networkingFlexCostAllocationPolicyResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}

	var plan, state networkingFlexCostAllocationPolicyResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	// A document or showback change creates a new policy version. Description
	// and tag changes don't, so the version attributes keep their state values.
	if flexCostAllocationPolicyVersionChanged(plan, state) {
		smerr.AddEnrich(ctx, &resp.Diagnostics, resp.Plan.SetAttribute(ctx, path.Root("latest_version"), types.Int32Unknown()))
		smerr.AddEnrich(ctx, &resp.Diagnostics, resp.Plan.SetAttribute(ctx, path.Root("updated_at"), timetypes.NewRFC3339Unknown()))
		smerr.AddEnrich(ctx, &resp.Diagnostics, resp.Plan.SetAttribute(ctx, path.Root("version_expected_effective_at"), timetypes.NewRFC3339Unknown()))
	}
}

func (r *networkingFlexCostAllocationPolicyResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config networkingFlexCostAllocationPolicyResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Config.Get(ctx, &config))
	if resp.Diagnostics.HasError() {
		return
	}

	documents := []struct {
		name         string
		resourceType awstypes.FlexCostAllocationNetworkResourceType
		value        fwtypes.ListNestedObjectValueOf[flexCostAllocationPolicyDocumentModel]
	}{
		{"instance_policy_document", awstypes.FlexCostAllocationNetworkResourceTypeEc2, config.InstanceFCAPolicyDocument},
		{"nat_policy_document", awstypes.FlexCostAllocationNetworkResourceTypeNatgw, config.NATFCAPolicyDocument},
		{"pcx_policy_document", awstypes.FlexCostAllocationNetworkResourceTypePcx, config.PCXFCAPolicyDocument},
	}

	var configured []int
	for i, document := range documents {
		if document.value.IsUnknown() {
			return
		}
		if document.value.Length(fwtypes.CollectionLengthUnhandledAsZero) > 0 {
			configured = append(configured, i)
		}
	}

	if len(configured) != 1 {
		resp.Diagnostics.AddAttributeError(path.Root("network_resource_type"), "Invalid Attribute Combination",
			"Exactly one of instance_policy_document, nat_policy_document or pcx_policy_document must be specified")
		return
	}

	document := documents[configured[0]]
	if resourceType := config.NetworkResourceType; !resourceType.IsUnknown() && resourceType.ValueEnum() != document.resourceType {
		resp.Diagnostics.AddAttributeError(path.Root(document.name), "Invalid Attribute Combination",
			fmt.Sprintf("%s requires network_resource_type %q, got %q", document.name, document.resourceType, resourceType.ValueString()))
		return
	}

	data, d := document.value.ToPtr(ctx)
	smerr.AddEnrich(ctx, &resp.Diagnostics, d)
	if resp.Diagnostics.HasError() || data == nil {
		return
	}

	specificationsPath := path.Root(document.name).AtListIndex(0).AtName("cidr_range_specifications")
	if data.ReportingGranularity.IsUnknown() || data.CIDRRangeSpecifications.IsUnknown() {
		return
	}

	isCIDR := false
	for _, v := range data.ReportingGranularity.Elements() {
		if g, ok := v.(fwtypes.StringEnum[awstypes.FlexCostAllocationReportingGranularity]); ok && g.ValueEnum() == awstypes.FlexCostAllocationReportingGranularityCidr {
			isCIDR = true
		}
	}
	hasSpecifications := data.CIDRRangeSpecifications.Length(fwtypes.CollectionLengthUnhandledAsZero) > 0

	if isCIDR && !hasSpecifications {
		resp.Diagnostics.AddAttributeError(specificationsPath, "Missing Attribute Configuration",
			fmt.Sprintf("cidr_range_specifications is required when reporting_granularity is %q", awstypes.FlexCostAllocationReportingGranularityCidr))
		return
	}
	if !isCIDR && hasSpecifications {
		resp.Diagnostics.AddAttributeError(specificationsPath, "Invalid Attribute Combination",
			fmt.Sprintf("cidr_range_specifications can only be specified when reporting_granularity is %q", awstypes.FlexCostAllocationReportingGranularityCidr))
		return
	}
	if !hasSpecifications {
		return
	}

	specifications, d := data.CIDRRangeSpecifications.ToPtr(ctx)
	smerr.AddEnrich(ctx, &resp.Diagnostics, d)
	if resp.Diagnostics.HasError() || specifications == nil || specifications.Prefixes.IsUnknown() {
		return
	}

	prefixes, d := specifications.Prefixes.ToSlice(ctx)
	smerr.AddEnrich(ctx, &resp.Diagnostics, d)
	if resp.Diagnostics.HasError() {
		return
	}

	// The API keeps only the first mapping for a CIDR range and silently drops
	// the others, which would show as a permanent diff.
	seen := make(map[string]struct{}, len(prefixes))
	for _, prefix := range prefixes {
		if prefix.CIDRRange.IsNull() || prefix.CIDRRange.IsUnknown() {
			continue
		}
		cidrRange := prefix.CIDRRange.ValueString()
		if _, ok := seen[cidrRange]; ok {
			resp.Diagnostics.AddAttributeError(specificationsPath.AtListIndex(0).AtName(names.AttrPrefix), "Duplicate CIDR Range",
				fmt.Sprintf("cidr_range %q is specified more than once", cidrRange))
			return
		}
		seen[cidrRange] = struct{}{}
	}
}

func flexCostAllocationPolicyDocumentsEqual(plan, state networkingFlexCostAllocationPolicyResourceModel) bool {
	return plan.InstanceFCAPolicyDocument.Equal(state.InstanceFCAPolicyDocument) &&
		plan.NATFCAPolicyDocument.Equal(state.NATFCAPolicyDocument) &&
		plan.PCXFCAPolicyDocument.Equal(state.PCXFCAPolicyDocument)
}

func flexCostAllocationPolicyVersionChanged(plan, state networkingFlexCostAllocationPolicyResourceModel) bool {
	return !flexCostAllocationPolicyDocumentsEqual(plan, state) || !plan.ShowBackEnabled.Equal(state.ShowBackEnabled)
}

func flattenNetworkingFlexCostAllocationPolicyResource(ctx context.Context, policy *awstypes.FlexCostAllocationPolicyDescription, data *networkingFlexCostAllocationPolicyResourceModel) diag.Diagnostics {
	var diags diag.Diagnostics

	diags.Append(fwflex.Flatten(ctx, policy, data, fwflex.WithFieldNamePrefix("FcaPolicy"))...)
	if diags.HasError() {
		return diags
	}

	// Clearing a description makes the API return "" instead of omitting it.
	if aws.ToString(policy.Description) == "" {
		data.Description = types.StringNull()
	}

	setTagsOut(ctx, policy.Tags)

	return diags
}

func waitNetworkingFlexCostAllocationPolicyCreated(ctx context.Context, conn *ec2.Client, id string, timeout time.Duration) (*awstypes.FlexCostAllocationPolicyDescription, error) {
	policy, err := tfresource.RetryWhenNotFound(ctx, timeout, func(ctx context.Context) (*awstypes.FlexCostAllocationPolicyDescription, error) {
		return findNetworkingFlexCostAllocationPolicyByID(ctx, conn, id)
	})

	return policy, smarterr.NewError(err)
}

// Describe can briefly return the previous version after Modify.
func waitNetworkingFlexCostAllocationPolicyVersion(ctx context.Context, conn *ec2.Client, id string, version int32, timeout time.Duration) (*awstypes.FlexCostAllocationPolicyDescription, error) {
	var policy *awstypes.FlexCostAllocationPolicyDescription
	err := tfresource.WaitUntil(ctx, timeout, func(ctx context.Context) (bool, error) {
		var err error
		policy, err = findNetworkingFlexCostAllocationPolicyByID(ctx, conn, id)
		if err != nil {
			return false, err
		}

		return aws.ToInt32(policy.LatestVersion) >= version, nil
	}, tfresource.WaitOpts{})

	return policy, smarterr.NewError(err)
}

func waitNetworkingFlexCostAllocationPolicyDeleted(ctx context.Context, conn *ec2.Client, id string, timeout time.Duration) (any, error) {
	out, err := tfresource.RetryUntilNotFound(ctx, timeout, func(ctx context.Context) (any, error) {
		return findNetworkingFlexCostAllocationPolicyByID(ctx, conn, id)
	})

	return out, smarterr.NewError(err)
}

func findNetworkingFlexCostAllocationPolicyByID(ctx context.Context, conn *ec2.Client, id string) (*awstypes.FlexCostAllocationPolicyDescription, error) {
	input := ec2.DescribeNetworkingFlexCostAllocationPoliciesInput{
		FcaPolicyIds: []string{id},
	}

	output, err := findNetworkingFlexCostAllocationPolicy(ctx, conn, &input)
	if err != nil {
		return nil, err
	}

	// Eventual consistency check.
	if aws.ToString(output.FcaPolicyId) != id {
		return nil, &retry.NotFoundError{}
	}

	return output, nil
}

func findNetworkingFlexCostAllocationPolicy(ctx context.Context, conn *ec2.Client, input *ec2.DescribeNetworkingFlexCostAllocationPoliciesInput) (*awstypes.FlexCostAllocationPolicyDescription, error) {
	output, err := findNetworkingFlexCostAllocationPolicies(ctx, conn, input)
	if err != nil {
		return nil, err
	}

	return tfresource.AssertSingleValueResult(output)
}

func findNetworkingFlexCostAllocationPolicies(ctx context.Context, conn *ec2.Client, input *ec2.DescribeNetworkingFlexCostAllocationPoliciesInput) ([]awstypes.FlexCostAllocationPolicyDescription, error) {
	var output []awstypes.FlexCostAllocationPolicyDescription
	for item, err := range listNetworkingFlexCostAllocationPolicies(ctx, conn, input) {
		if tfawserr.ErrCodeEquals(err, errCodeInvalidFlexCostAllocationPolicyIDNotFound) {
			return nil, &retry.NotFoundError{
				LastError: err,
			}
		}
		if err != nil {
			return nil, err
		}

		output = append(output, *item)
	}

	return output, nil
}

func listNetworkingFlexCostAllocationPolicies(ctx context.Context, conn *ec2.Client, input *ec2.DescribeNetworkingFlexCostAllocationPoliciesInput) iter.Seq2[*awstypes.FlexCostAllocationPolicyDescription, error] {
	return func(yield func(*awstypes.FlexCostAllocationPolicyDescription, error) bool) {
		pages := ec2.NewDescribeNetworkingFlexCostAllocationPoliciesPaginator(conn, input)
		for pages.HasMorePages() {
			page, err := pages.NextPage(ctx)
			if err != nil {
				yield(nil, smarterr.NewError(err))
				return
			}

			for i := range page.FlexCostAllocationPolicies {
				if !yield(&page.FlexCostAllocationPolicies[i], nil) {
					return
				}
			}
		}
	}
}

type networkingFlexCostAllocationPolicyResourceModel struct {
	framework.WithRegionModel
	ARN                        types.String                                                           `tfsdk:"arn"`
	Description                types.String                                                           `tfsdk:"description"`
	ID                         types.String                                                           `tfsdk:"id"`
	InstanceFCAPolicyDocument  fwtypes.ListNestedObjectValueOf[flexCostAllocationPolicyDocumentModel] `tfsdk:"instance_policy_document"`
	LatestVersion              types.Int32                                                            `tfsdk:"latest_version"`
	ManagedBy                  fwtypes.StringEnum[awstypes.ManagedBy]                                 `tfsdk:"managed_by"`
	NATFCAPolicyDocument       fwtypes.ListNestedObjectValueOf[flexCostAllocationPolicyDocumentModel] `tfsdk:"nat_policy_document"`
	NetworkResourceType        fwtypes.StringEnum[awstypes.FlexCostAllocationNetworkResourceType]     `tfsdk:"network_resource_type"`
	OwnerAccount               types.String                                                           `tfsdk:"owner_account"`
	PCXFCAPolicyDocument       fwtypes.ListNestedObjectValueOf[flexCostAllocationPolicyDocumentModel] `tfsdk:"pcx_policy_document"`
	PolicyCreatedAt            timetypes.RFC3339                                                      `tfsdk:"policy_created_at"`
	ShowBackEnabled            types.Bool                                                             `tfsdk:"show_back_enabled"`
	Tags                       tftags.Map                                                             `tfsdk:"tags"`
	TagsAll                    tftags.Map                                                             `tfsdk:"tags_all"`
	Timeouts                   timeouts.Value                                                         `tfsdk:"timeouts"`
	UpdatedAt                  timetypes.RFC3339                                                      `tfsdk:"updated_at"`
	VersionExpectedEffectiveAt timetypes.RFC3339                                                      `tfsdk:"version_expected_effective_at"`
}

type flexCostAllocationPolicyDocumentModel struct {
	CIDRRangeSpecifications fwtypes.ListNestedObjectValueOf[flexCostAllocationCIDRRangeSpecificationsModel] `tfsdk:"cidr_range_specifications"`
	Dimensions              fwtypes.SetOfStringEnum[awstypes.FlexCostAllocationCostDimension]               `tfsdk:"dimensions"`
	ReportingGranularity    fwtypes.ListOfStringEnum[awstypes.FlexCostAllocationReportingGranularity]       `tfsdk:"reporting_granularity"`
}

type flexCostAllocationCIDRRangeSpecificationsModel struct {
	Prefixes     fwtypes.SetNestedObjectValueOf[flexCostAllocationCIDRMappingModel] `tfsdk:"prefix"`
	PrefixesType types.String                                                       `tfsdk:"prefixes_type"`
}

type flexCostAllocationCIDRMappingModel struct {
	CIDRLabel types.String `tfsdk:"cidr_label"`
	CIDRRange types.String `tfsdk:"cidr_range"`
}

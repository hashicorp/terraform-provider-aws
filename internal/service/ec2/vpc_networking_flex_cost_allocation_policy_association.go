// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ec2

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"strings"
	"time"

	"github.com/YakDriver/regexache"
	"github.com/YakDriver/smarterr"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	awstypes "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/hashicorp/aws-sdk-go-base/v2/tfawserr"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/create"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/fwdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	lazystringvalidator "github.com/hashicorp/terraform-provider-aws/internal/framework/validators/stringvalidator/lazy"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkResource("aws_ec2_networking_flex_cost_allocation_policy_association", name="Networking Flex Cost Allocation Policy Association")
// @IdentityAttribute("id")
// @Testing(existsType="github.com/aws/aws-sdk-go-v2/service/ec2/types;awstypes;awstypes.FlexCostAllocationPolicyAssociationDescription")
// @Testing(hasNoPreExistingResource=true)
// @Testing(preCheck="testAccPreCheckNetworkingFlexCostAllocationPolicy")
// @Testing(generator=false)
func newNetworkingFlexCostAllocationPolicyAssociationResource(_ context.Context) (resource.ResourceWithConfigure, error) {
	r := &networkingFlexCostAllocationPolicyAssociationResource{}

	r.SetDefaultCreateTimeout(5 * time.Minute)
	r.SetDefaultDeleteTimeout(5 * time.Minute)

	return r, nil
}

type networkingFlexCostAllocationPolicyAssociationResource struct {
	framework.ResourceWithModel[networkingFlexCostAllocationPolicyAssociationResourceModel]
	framework.WithTimeouts
	framework.WithNoUpdate
	framework.WithImportByIdentity
}

func (r *networkingFlexCostAllocationPolicyAssociationResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"associated_at": schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"association_mode": schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.FlexCostAllocationAssociationMode](),
				Computed:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"expected_effective_at": schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			names.AttrID: framework.IDAttribute(),
			"managed_by": schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.ManagedBy](),
				Computed:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"network_resource_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"network_resource_scope_type": schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.FlexCostAllocationNetworkResourceScopeType](),
				Optional:   true,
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
			"policy_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					lazystringvalidator.RegexMatches(`^fcap-[0-9a-f]{17}$`, "must be a flex cost allocation policy ID"),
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

func (r *networkingFlexCostAllocationPolicyAssociationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	conn := r.Meta().EC2Client(ctx)

	var plan networkingFlexCostAllocationPolicyAssociationResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	resourceID := plan.NetworkResourceID.ValueString()
	input := ec2.AssociateNetworkingFlexCostAllocationPolicyInput{
		ClientToken: aws.String(create.UniqueId(ctx)),
		FcaPolicyId: plan.FCAPolicyID.ValueStringPointer(),
	}
	if plan.NetworkResourceScopeType.IsNull() {
		input.NetworkResourceIds = []string{resourceID}
	} else {
		input.NetworkResourceScope = &awstypes.FlexCostAllocationNetworkResourceScope{
			ResourceIds:  []string{resourceID},
			ResourceType: plan.NetworkResourceScopeType.ValueEnum(),
		}
	}

	out, err := conn.AssociateNetworkingFlexCostAllocationPolicy(ctx, &input)
	if err == nil && out != nil {
		// Per-resource failures are returned in a successful response.
		err = flexCostAllocationOperationFailuresError(out.FcaPolicyAssociationFailures)
	}
	if tfawserr.ErrCodeEquals(err, flexCostAllocationFailureCodeResourceAlreadyAssociated) {
		// A resource can have only one association, whatever the policy type.
		// Name the existing one so the user knows what to import or remove.
		if existing, findErr := findNetworkingFlexCostAllocationPolicyAssociationByResourceID(ctx, conn, resourceID); findErr == nil {
			err = fmt.Errorf("%w; existing association %s with policy %s", err, aws.ToString(existing.FcaPolicyAssociationId), aws.ToString(existing.FcaPolicyId))
		}
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, resourceID)
		return
	}
	if out == nil {
		smerr.AddError(ctx, &resp.Diagnostics, errors.New("empty output"), smerr.ID, resourceID)
		return
	}

	association, err := tfresource.AssertSingleValueResult(out.FcaPolicyAssociations)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, resourceID)
		return
	}

	id := aws.ToString(association.FcaPolicyAssociationId)
	plan.ID = fwflex.StringValueToFramework(ctx, id)
	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.SetAttribute(ctx, path.Root(names.AttrID), plan.ID))
	if resp.Diagnostics.HasError() {
		return
	}

	association, err = waitNetworkingFlexCostAllocationPolicyAssociationCreated(ctx, conn, id, r.CreateTimeout(ctx, plan.Timeouts))
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, flattenNetworkingFlexCostAllocationPolicyAssociationResource(ctx, association, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, plan))
}

func (r *networkingFlexCostAllocationPolicyAssociationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	conn := r.Meta().EC2Client(ctx)

	var state networkingFlexCostAllocationPolicyAssociationResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.ID.ValueString()
	association, err := findNetworkingFlexCostAllocationPolicyAssociationByID(ctx, conn, id)
	if retry.NotFound(err) {
		resp.Diagnostics.Append(fwdiag.NewResourceNotFoundWarningDiagnostic(err))
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, flattenNetworkingFlexCostAllocationPolicyAssociationResource(ctx, association, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &state))
}

func (r *networkingFlexCostAllocationPolicyAssociationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	conn := r.Meta().EC2Client(ctx)

	var state networkingFlexCostAllocationPolicyAssociationResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.ID.ValueString()
	input := ec2.DisassociateNetworkingFlexCostAllocationPolicyInput{
		FcaPolicyAssociationIds: []string{id},
	}
	out, err := conn.DisassociateNetworkingFlexCostAllocationPolicy(ctx, &input)
	if err == nil && out != nil {
		// Per-association failures are returned in a successful response.
		err = flexCostAllocationOperationFailuresError(out.FcaPolicyDisassociationFailures)
	}
	// Disassociating an association that no longer exists fails with InvalidResource.
	if tfawserr.ErrCodeEquals(err, errCodeInvalidAssociationIDNotFound, flexCostAllocationFailureCodeInvalidResource) {
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}

	if _, err := waitNetworkingFlexCostAllocationPolicyAssociationDeleted(ctx, conn, id, r.DeleteTimeout(ctx, state.Timeouts)); err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}
}

func (r *networkingFlexCostAllocationPolicyAssociationResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config networkingFlexCostAllocationPolicyAssociationResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Config.Get(ctx, &config))
	if resp.Diagnostics.HasError() {
		return
	}

	if config.NetworkResourceScopeType.IsNull() || config.NetworkResourceScopeType.IsUnknown() || config.NetworkResourceID.IsUnknown() {
		return
	}

	scopeType := config.NetworkResourceScopeType.ValueEnum()
	resourceID := config.NetworkResourceID.ValueString()
	if inferred, ok := flexCostAllocationNetworkResourceScopeTypeFromID(resourceID); !ok || inferred != scopeType {
		resp.Diagnostics.AddAttributeError(path.Root("network_resource_id"), "Invalid Attribute Combination",
			fmt.Sprintf("network_resource_scope_type %q requires network_resource_id to be %s, got %q", scopeType, flexCostAllocationScopeIDDescription(scopeType), resourceID))
	}
}

// flexCostAllocationNetworkResourceScopeTypeFromID returns the scope type
// that a scope ID belongs to. Describe returns the scope ID but not its type.
func flexCostAllocationNetworkResourceScopeTypeFromID(id string) (awstypes.FlexCostAllocationNetworkResourceScopeType, bool) {
	switch {
	case strings.HasPrefix(id, "vpc-"):
		return awstypes.FlexCostAllocationNetworkResourceScopeTypeVpc, true
	case strings.HasPrefix(id, "subnet-"):
		return awstypes.FlexCostAllocationNetworkResourceScopeTypeSubnet, true
	case regexache.MustCompile(`^[0-9]{12}$`).MatchString(id):
		return awstypes.FlexCostAllocationNetworkResourceScopeTypeAccount, true
	default:
		return "", false
	}
}

func flexCostAllocationScopeIDDescription(scopeType awstypes.FlexCostAllocationNetworkResourceScopeType) string {
	switch scopeType {
	case awstypes.FlexCostAllocationNetworkResourceScopeTypeAccount:
		return "a 12-digit account ID"
	case awstypes.FlexCostAllocationNetworkResourceScopeTypeSubnet:
		return "a subnet ID"
	case awstypes.FlexCostAllocationNetworkResourceScopeTypeVpc:
		return "a VPC ID"
	default:
		return "a valid scope ID"
	}
}

func flattenNetworkingFlexCostAllocationPolicyAssociationResource(ctx context.Context, association *awstypes.FlexCostAllocationPolicyAssociationDescription, data *networkingFlexCostAllocationPolicyAssociationResourceModel) diag.Diagnostics {
	var diags diag.Diagnostics

	diags.Append(fwflex.Flatten(ctx, association, data)...)
	if diags.HasError() {
		return diags
	}

	data.ID = fwflex.StringToFramework(ctx, association.FcaPolicyAssociationId)

	switch association.AssociationMode {
	case awstypes.FlexCostAllocationAssociationModeDirect:
		data.NetworkResourceScopeType = fwtypes.StringEnumNull[awstypes.FlexCostAllocationNetworkResourceScopeType]()
	case awstypes.FlexCostAllocationAssociationModeScope:
		if scopeType, ok := flexCostAllocationNetworkResourceScopeTypeFromID(aws.ToString(association.NetworkResourceId)); ok {
			data.NetworkResourceScopeType = fwtypes.StringEnumValue(scopeType)
		}
	}

	return diags
}

func waitNetworkingFlexCostAllocationPolicyAssociationCreated(ctx context.Context, conn *ec2.Client, id string, timeout time.Duration) (*awstypes.FlexCostAllocationPolicyAssociationDescription, error) {
	association, err := tfresource.RetryWhenNotFound(ctx, timeout, func(ctx context.Context) (*awstypes.FlexCostAllocationPolicyAssociationDescription, error) {
		return findNetworkingFlexCostAllocationPolicyAssociationByID(ctx, conn, id)
	})

	return association, smarterr.NewError(err)
}

func waitNetworkingFlexCostAllocationPolicyAssociationDeleted(ctx context.Context, conn *ec2.Client, id string, timeout time.Duration) (any, error) {
	out, err := tfresource.RetryUntilNotFound(ctx, timeout, func(ctx context.Context) (any, error) {
		return findNetworkingFlexCostAllocationPolicyAssociationByID(ctx, conn, id)
	})

	return out, smarterr.NewError(err)
}

func findNetworkingFlexCostAllocationPolicyAssociationByID(ctx context.Context, conn *ec2.Client, id string) (*awstypes.FlexCostAllocationPolicyAssociationDescription, error) {
	input := ec2.DescribeNetworkingFlexCostAllocationPolicyAssociationsInput{
		FcaPolicyAssociationIds: []string{id},
	}

	output, err := findNetworkingFlexCostAllocationPolicyAssociation(ctx, conn, &input)
	if err != nil {
		return nil, err
	}

	// Eventual consistency check.
	if aws.ToString(output.FcaPolicyAssociationId) != id {
		return nil, &retry.NotFoundError{}
	}

	return output, nil
}

func findNetworkingFlexCostAllocationPolicyAssociationByResourceID(ctx context.Context, conn *ec2.Client, resourceID string) (*awstypes.FlexCostAllocationPolicyAssociationDescription, error) {
	input := ec2.DescribeNetworkingFlexCostAllocationPolicyAssociationsInput{
		Filters: newAttributeFilterList(map[string]string{
			"resource-id": resourceID,
		}),
	}

	return findNetworkingFlexCostAllocationPolicyAssociation(ctx, conn, &input)
}

func findNetworkingFlexCostAllocationPolicyAssociation(ctx context.Context, conn *ec2.Client, input *ec2.DescribeNetworkingFlexCostAllocationPolicyAssociationsInput) (*awstypes.FlexCostAllocationPolicyAssociationDescription, error) {
	output, err := findNetworkingFlexCostAllocationPolicyAssociations(ctx, conn, input)
	if err != nil {
		return nil, err
	}

	return tfresource.AssertSingleValueResult(output)
}

func findNetworkingFlexCostAllocationPolicyAssociations(ctx context.Context, conn *ec2.Client, input *ec2.DescribeNetworkingFlexCostAllocationPolicyAssociationsInput) ([]awstypes.FlexCostAllocationPolicyAssociationDescription, error) {
	var output []awstypes.FlexCostAllocationPolicyAssociationDescription
	for item, err := range listNetworkingFlexCostAllocationPolicyAssociations(ctx, conn, input) {
		if tfawserr.ErrCodeEquals(err, errCodeInvalidAssociationIDNotFound) {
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

func listNetworkingFlexCostAllocationPolicyAssociations(ctx context.Context, conn *ec2.Client, input *ec2.DescribeNetworkingFlexCostAllocationPolicyAssociationsInput) iter.Seq2[*awstypes.FlexCostAllocationPolicyAssociationDescription, error] {
	return func(yield func(*awstypes.FlexCostAllocationPolicyAssociationDescription, error) bool) {
		pages := ec2.NewDescribeNetworkingFlexCostAllocationPolicyAssociationsPaginator(conn, input)
		for pages.HasMorePages() {
			page, err := pages.NextPage(ctx)
			if err != nil {
				yield(nil, smarterr.NewError(err))
				return
			}

			for i := range page.FcaPolicyAssociations {
				if !yield(&page.FcaPolicyAssociations[i], nil) {
					return
				}
			}
		}
	}
}

type networkingFlexCostAllocationPolicyAssociationResourceModel struct {
	framework.WithRegionModel
	AssociatedAt             timetypes.RFC3339                                                       `tfsdk:"associated_at"`
	AssociationMode          fwtypes.StringEnum[awstypes.FlexCostAllocationAssociationMode]          `tfsdk:"association_mode"`
	ExpectedEffectiveAt      timetypes.RFC3339                                                       `tfsdk:"expected_effective_at"`
	FCAPolicyID              types.String                                                            `tfsdk:"policy_id"`
	ID                       types.String                                                            `tfsdk:"id"`
	ManagedBy                fwtypes.StringEnum[awstypes.ManagedBy]                                  `tfsdk:"managed_by"`
	NetworkResourceID        types.String                                                            `tfsdk:"network_resource_id"`
	NetworkResourceScopeType fwtypes.StringEnum[awstypes.FlexCostAllocationNetworkResourceScopeType] `tfsdk:"network_resource_scope_type"`
	OwnerAccount             types.String                                                            `tfsdk:"owner_account"`
	Timeouts                 timeouts.Value                                                          `tfsdk:"timeouts"`
}

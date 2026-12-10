// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package route53globalresolver

import (
	"context"
	"time"

	"github.com/YakDriver/smarterr"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/route53globalresolver"
	awstypes "github.com/aws/aws-sdk-go-v2/service/route53globalresolver/types"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/create"
	"github.com/hashicorp/terraform-provider-aws/internal/enum"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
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

// Region changes report a status that is not modeled in the API.
const globalResolverStatusUpdatingRegions awstypes.CRResourceStatus = "UPDATING_REGIONS"

// @FrameworkResource("aws_route53globalresolver_global_resolver", name="Global Resolver")
// @IdentityAttribute("id")
// @Tags(identifierAttribute="arn")
// @Testing(existsType="github.com/aws/aws-sdk-go-v2/service/route53globalresolver;route53globalresolver.GetGlobalResolverOutput")
// @Testing(hasNoPreExistingResource=true)
// @Testing(altRegionTfVars=true)
// @Testing(preCheck="testAccPreCheck")
// @Testing(serialize=true)
// @Testing(skipEmptyTags=true)
func newGlobalResolverResource(_ context.Context) (resource.ResourceWithConfigure, error) {
	r := &globalResolverResource{}

	r.SetDefaultCreateTimeout(30 * time.Minute)
	r.SetDefaultUpdateTimeout(30 * time.Minute)
	r.SetDefaultDeleteTimeout(30 * time.Minute)

	return r, nil
}

var _ resource.ResourceWithModifyPlan = &globalResolverResource{}

type globalResolverResource struct {
	framework.ResourceWithModel[globalResolverResourceModel]
	framework.WithImportByIdentity
	framework.WithTimeouts
}

func (r *globalResolverResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			names.AttrARN: framework.ARNAttributeComputedOnly(),
			names.AttrDescription: schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 256),
				},
				PlanModifiers: []planmodifier.String{
					// The API cannot clear a description once set.
					stringplanmodifier.RequiresReplaceIf(func(ctx context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
						resp.RequiresReplace = !req.StateValue.IsNull() && req.PlanValue.IsNull()
					}, "Removing the description requires replacement.", "Removing the description requires replacement."),
				},
			},
			names.AttrDNSName: schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			names.AttrID: framework.IDAttribute(),
			names.AttrIPAddressType: schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.GlobalResolverIpAddressType](),
				Optional:   true,
				Computed:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"ipv4_addresses": schema.ListAttribute{
				CustomType:  fwtypes.ListOfStringType,
				ElementType: types.StringType,
				Computed:    true,
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
			},
			"ipv6_addresses": schema.ListAttribute{
				CustomType:  fwtypes.ListOfStringType,
				ElementType: types.StringType,
				Computed:    true,
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
			},
			names.AttrName: schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 64),
					lazystringvalidator.RegexMatches(`^[a-zA-Z0-9_/' -]+$`, "must contain only alphanumeric characters, hyphens, underscores, forward slashes, apostrophes, and spaces"),
					lazystringvalidator.RegexMatches(`[^0-9]`, "must not consist only of digits"),
				},
			},
			"observability_region": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					fwvalidators.AWSRegion(),
				},
			},
			"public_ip_status": schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.PublicIpStatus](),
				Optional:   true,
				Computed:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"regions": schema.SetAttribute{
				CustomType:  fwtypes.SetOfStringType,
				ElementType: types.StringType,
				Required:    true,
				Validators: []validator.Set{
					setvalidator.SizeAtLeast(2),
					setvalidator.ValueStringsAre(fwvalidators.AWSRegion()),
				},
			},
			names.AttrTags:    tftags.TagsAttribute(),
			names.AttrTagsAll: tftags.TagsAttributeComputedOnly(),
		},
		Blocks: map[string]schema.Block{
			names.AttrTimeouts: timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Update: true,
				Delete: true,
			}),
		},
	}
}

func (r *globalResolverResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan globalResolverResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().Route53GlobalResolverClient(ctx)

	name := fwflex.StringValueFromFramework(ctx, plan.Name)
	var input route53globalresolver.CreateGlobalResolverInput
	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Expand(ctx, plan, &input))
	if resp.Diagnostics.HasError() {
		return
	}

	input.ClientToken = aws.String(create.UniqueId(ctx))
	input.Tags = getTagsIn(ctx)

	out, err := conn.CreateGlobalResolver(ctx, &input)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, name)
		return
	}

	id := aws.ToString(out.Id)
	output, err := waitGlobalResolverCreated(ctx, conn, id, r.CreateTimeout(ctx, plan.Timeouts))
	if err != nil {
		// Taint the resource.
		resp.State.SetAttribute(ctx, path.Root(names.AttrID), id)
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Flatten(ctx, output, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, plan))
}

func (r *globalResolverResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state globalResolverResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().Route53GlobalResolverClient(ctx)

	id := fwflex.StringValueFromFramework(ctx, state.ID)
	output, err := findGlobalResolverByID(ctx, conn, id)
	if retry.NotFound(err) {
		resp.Diagnostics.Append(fwdiag.NewResourceNotFoundWarningDiagnostic(err))
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Flatten(ctx, output, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &state))
}

func (r *globalResolverResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state globalResolverResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().Route53GlobalResolverClient(ctx)

	id := fwflex.StringValueFromFramework(ctx, state.ID)

	diff, d := fwflex.Diff(ctx, plan, state)
	smerr.AddEnrich(ctx, &resp.Diagnostics, d)
	if resp.Diagnostics.HasError() {
		return
	}

	if diff.HasChanges() {
		// Only changed arguments are sent; omitted arguments keep their current values.
		input := route53globalresolver.UpdateGlobalResolverInput{
			GlobalResolverId: aws.String(id),
		}
		if !plan.Description.Equal(state.Description) {
			input.Description = fwflex.StringFromFramework(ctx, plan.Description)
		}
		if !plan.IPAddressType.IsUnknown() && !plan.IPAddressType.Equal(state.IPAddressType) {
			input.IpAddressType = plan.IPAddressType.ValueEnum()
		}
		if !plan.Name.Equal(state.Name) {
			input.Name = fwflex.StringFromFramework(ctx, plan.Name)
		}
		if !plan.ObservabilityRegion.Equal(state.ObservabilityRegion) {
			input.ObservabilityRegion = plan.ObservabilityRegion.ValueStringPointer()
			if input.ObservabilityRegion == nil {
				// An empty string disables query logging.
				input.ObservabilityRegion = aws.String("")
			}
		}
		if !plan.PublicIPStatus.IsUnknown() && !plan.PublicIPStatus.Equal(state.PublicIPStatus) {
			input.PublicIpStatus = plan.PublicIPStatus.ValueEnum()
		}
		if !plan.Regions.Equal(state.Regions) {
			input.Regions = fwflex.ExpandFrameworkStringValueSet(ctx, plan.Regions)
		}

		updateTimeout := r.UpdateTimeout(ctx, plan.Timeouts)
		if input.Description != nil || input.IpAddressType != "" || input.Name != nil || input.ObservabilityRegion != nil || input.PublicIpStatus != "" || input.Regions != nil {
			// Modification is rejected with ConflictException while the global resolver is CREATING or UPDATING.
			_, err := tfresource.RetryWhenIsA[*route53globalresolver.UpdateGlobalResolverOutput, *awstypes.ConflictException](ctx, updateTimeout, func(ctx context.Context) (*route53globalresolver.UpdateGlobalResolverOutput, error) {
				return conn.UpdateGlobalResolver(ctx, &input)
			})
			if err != nil {
				smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
				return
			}
		}

		output, err := waitGlobalResolverUpdated(ctx, conn, id, updateTimeout)
		if err != nil {
			smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
			return
		}

		smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Flatten(ctx, output, &plan))
		if resp.Diagnostics.HasError() {
			return
		}
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &plan))
}

func (r *globalResolverResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state globalResolverResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().Route53GlobalResolverClient(ctx)

	id := fwflex.StringValueFromFramework(ctx, state.ID)
	input := route53globalresolver.DeleteGlobalResolverInput{
		GlobalResolverId: aws.String(id),
	}

	deleteTimeout := r.DeleteTimeout(ctx, state.Timeouts)
	// Deletion is rejected with ConflictException while the global resolver is CREATING or UPDATING.
	_, err := tfresource.RetryWhenIsA[*route53globalresolver.DeleteGlobalResolverOutput, *awstypes.ConflictException](ctx, deleteTimeout, func(ctx context.Context) (*route53globalresolver.DeleteGlobalResolverOutput, error) {
		return conn.DeleteGlobalResolver(ctx, &input)
	})
	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}

	if _, err := waitGlobalResolverDeleted(ctx, conn, id, deleteTimeout); err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}
}

func findGlobalResolverByID(ctx context.Context, conn *route53globalresolver.Client, id string) (*route53globalresolver.GetGlobalResolverOutput, error) {
	input := route53globalresolver.GetGlobalResolverInput{
		GlobalResolverId: aws.String(id),
	}

	output, err := conn.GetGlobalResolver(ctx, &input)
	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return nil, smarterr.NewError(&retry.NotFoundError{
			LastError: err,
		})
	}
	if err != nil {
		return nil, smarterr.NewError(err)
	}

	if output == nil {
		return nil, smarterr.NewError(tfresource.NewEmptyResultError())
	}

	return output, nil
}

func statusGlobalResolver(conn *route53globalresolver.Client, id string) retry.StateRefreshFunc {
	return func(ctx context.Context) (any, string, error) {
		output, err := findGlobalResolverByID(ctx, conn, id)
		if retry.NotFound(err) {
			return nil, "", nil
		}
		if err != nil {
			return nil, "", smarterr.NewError(err)
		}

		return output, string(output.Status), nil
	}
}

func waitGlobalResolverCreated(ctx context.Context, conn *route53globalresolver.Client, id string, timeout time.Duration) (*route53globalresolver.GetGlobalResolverOutput, error) {
	stateConf := &retry.StateChangeConf{
		Pending: enum.Slice(awstypes.CRResourceStatusCreating),
		Target:  enum.Slice(awstypes.CRResourceStatusOperational),
		Refresh: statusGlobalResolver(conn, id),
		Timeout: timeout,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)
	if output, ok := outputRaw.(*route53globalresolver.GetGlobalResolverOutput); ok {
		return output, smarterr.NewError(err)
	}

	return nil, smarterr.NewError(err)
}

func waitGlobalResolverUpdated(ctx context.Context, conn *route53globalresolver.Client, id string, timeout time.Duration) (*route53globalresolver.GetGlobalResolverOutput, error) {
	stateConf := &retry.StateChangeConf{
		Pending: enum.Slice(awstypes.CRResourceStatusUpdating, globalResolverStatusUpdatingRegions),
		Target:  enum.Slice(awstypes.CRResourceStatusOperational),
		Refresh: statusGlobalResolver(conn, id),
		Timeout: timeout,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)
	if output, ok := outputRaw.(*route53globalresolver.GetGlobalResolverOutput); ok {
		return output, smarterr.NewError(err)
	}

	return nil, smarterr.NewError(err)
}

func waitGlobalResolverDeleted(ctx context.Context, conn *route53globalresolver.Client, id string, timeout time.Duration) (*route53globalresolver.GetGlobalResolverOutput, error) {
	stateConf := &retry.StateChangeConf{
		Pending: enum.Slice(awstypes.CRResourceStatusDeleting, awstypes.CRResourceStatusOperational),
		Target:  []string{},
		Refresh: statusGlobalResolver(conn, id),
		Timeout: timeout,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)
	if output, ok := outputRaw.(*route53globalresolver.GetGlobalResolverOutput); ok {
		return output, smarterr.NewError(err)
	}

	return nil, smarterr.NewError(err)
}

type globalResolverResourceModel struct {
	ARN                 types.String                                             `tfsdk:"arn"`
	Description         types.String                                             `tfsdk:"description"`
	DNSName             types.String                                             `tfsdk:"dns_name"`
	ID                  types.String                                             `tfsdk:"id"`
	IPAddressType       fwtypes.StringEnum[awstypes.GlobalResolverIpAddressType] `tfsdk:"ip_address_type"`
	IPv4Addresses       fwtypes.ListOfString                                     `tfsdk:"ipv4_addresses"`
	IPv6Addresses       fwtypes.ListOfString                                     `tfsdk:"ipv6_addresses"`
	Name                types.String                                             `tfsdk:"name"`
	ObservabilityRegion types.String                                             `tfsdk:"observability_region"`
	PublicIPStatus      fwtypes.StringEnum[awstypes.PublicIpStatus]              `tfsdk:"public_ip_status"`
	Regions             fwtypes.SetOfString                                      `tfsdk:"regions"`
	Tags                tftags.Map                                               `tfsdk:"tags"`
	TagsAll             tftags.Map                                               `tfsdk:"tags_all"`
	Timeouts            timeouts.Value                                           `tfsdk:"timeouts"`
}

func (r *globalResolverResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		return
	}

	var plan globalResolverResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	if req.State.Raw.IsNull() {
		// Public IP addresses can only be reserved after they have been enabled.
		if plan.PublicIPStatus.ValueEnum() == awstypes.PublicIpStatusDisabledReserved {
			resp.Diagnostics.AddAttributeError(
				path.Root("public_ip_status"),
				"Invalid Attribute Value",
				`"DISABLED_RESERVED" cannot be set when creating a global resolver; create it with "ENABLED_RESERVED" and then update to "DISABLED_RESERVED"`,
			)
		}
		return
	}

	var state globalResolverResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	from, to := state.PublicIPStatus.ValueEnum(), plan.PublicIPStatus.ValueEnum()
	if !plan.PublicIPStatus.IsUnknown() && from != to {
		switch {
		case (from == awstypes.PublicIpStatusEnabledReserved || from == "") && to == awstypes.PublicIpStatusDisabledReleased:
			resp.Diagnostics.AddAttributeError(
				path.Root("public_ip_status"),
				"Invalid Attribute Value",
				`public IP addresses must be disabled with "DISABLED_RESERVED" before they can be released with "DISABLED_RELEASED"`,
			)
		case from == awstypes.PublicIpStatusDisabledReleased && to == awstypes.PublicIpStatusDisabledReserved:
			resp.Diagnostics.AddAttributeError(
				path.Root("public_ip_status"),
				"Invalid Attribute Value",
				`released public IP addresses cannot be reserved again; set "ENABLED_RESERVED" to assign new addresses`,
			)
		}
	}

	if !plan.IPAddressType.IsUnknown() && !plan.IPAddressType.Equal(state.IPAddressType) && (isPublicIPDisabled(from) || isPublicIPDisabled(to)) {
		resp.Diagnostics.AddAttributeError(
			path.Root(names.AttrIPAddressType),
			"Invalid Attribute Value",
			`"ip_address_type" cannot be changed while public IP addresses are disabled; set "public_ip_status" to "ENABLED_RESERVED" in a separate apply first`,
		)
	}

	// The anycast addresses change only with the public IP status or the IP address type.
	if !plan.PublicIPStatus.Equal(state.PublicIPStatus) || !plan.IPAddressType.Equal(state.IPAddressType) {
		smerr.AddEnrich(ctx, &resp.Diagnostics, resp.Plan.SetAttribute(ctx, path.Root("ipv4_addresses"), fwtypes.NewListValueOfUnknown[types.String](ctx)))
		smerr.AddEnrich(ctx, &resp.Diagnostics, resp.Plan.SetAttribute(ctx, path.Root("ipv6_addresses"), fwtypes.NewListValueOfUnknown[types.String](ctx)))
	}
}

func isPublicIPDisabled(v awstypes.PublicIpStatus) bool {
	return v == awstypes.PublicIpStatusDisabledReserved || v == awstypes.PublicIpStatusDisabledReleased
}

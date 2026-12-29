// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package route53globalresolver

import (
	"context"
	"net/netip"
	"time"

	"github.com/YakDriver/smarterr"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/route53globalresolver"
	awstypes "github.com/aws/aws-sdk-go-v2/service/route53globalresolver/types"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/resourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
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
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkResource("aws_route53globalresolver_access_source", name="Access Source")
// @IdentityAttribute("id")
// @Tags(identifierAttribute="arn")
// @Testing(existsType="github.com/aws/aws-sdk-go-v2/service/route53globalresolver;route53globalresolver.GetAccessSourceOutput")
// @Testing(hasNoPreExistingResource=true)
// @Testing(altRegionTfVars=true)
// @Testing(preCheck="testAccPreCheck")
// @Testing(serialize=true)
// @Testing(skipEmptyTags=true)
func newAccessSourceResource(_ context.Context) (resource.ResourceWithConfigure, error) {
	r := &accessSourceResource{}

	r.SetDefaultCreateTimeout(30 * time.Minute)
	r.SetDefaultUpdateTimeout(30 * time.Minute)
	r.SetDefaultDeleteTimeout(30 * time.Minute)

	return r, nil
}

type accessSourceResource struct {
	framework.ResourceWithModel[accessSourceResourceModel]
	framework.WithImportByIdentity
	framework.WithTimeouts
}

func (r *accessSourceResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			names.AttrARN: framework.ARNAttributeComputedOnly(),
			"cidr": schema.StringAttribute{
				CustomType: fwtypes.CIDRBlockType,
				Optional:   true,
			},
			"core_network_endpoint_id": schema.StringAttribute{
				Optional: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"dns_view_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			names.AttrID: framework.IDAttribute(),
			names.AttrIPAddressType: schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.IpAddressType](),
				Optional:   true,
				Computed:   true,
			},
			names.AttrName: schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 32),
				},
				PlanModifiers: []planmodifier.String{
					// The API cannot clear a name.
					stringplanmodifier.RequiresReplaceIf(func(ctx context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
						resp.RequiresReplace = !req.StateValue.IsNull() && req.PlanValue.IsNull()
					}, "Removing the name requires replacement.", "Removing the name requires replacement."),
				},
			},
			names.AttrProtocol: schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.DnsProtocol](),
				Required:   true,
			},
			"segment": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 256),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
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

func (r *accessSourceResource) ConfigValidators(context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{
		resourcevalidator.ExactlyOneOf(
			path.MatchRoot("cidr"),
			path.MatchRoot("segment"),
		),
		resourcevalidator.RequiredTogether(
			path.MatchRoot("core_network_endpoint_id"),
			path.MatchRoot("segment"),
		),
	}
}

func (r *accessSourceResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config accessSourceResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Config.Get(ctx, &config))
	if resp.Diagnostics.HasError() {
		return
	}

	if config.IPAddressType.IsNull() || config.IPAddressType.IsUnknown() || config.CIDR.IsUnknown() || config.Segment.IsUnknown() {
		return
	}

	ipAddressType := config.IPAddressType.ValueEnum()
	attrPath := path.Root(names.AttrIPAddressType)

	if config.CIDR.IsNull() {
		// The API rejects IPV4 and IPV6 for Cloud WAN segment access sources.
		if ipAddressType != awstypes.IpAddressTypeNone {
			resp.Diagnostics.AddAttributeError(attrPath, "Invalid Attribute Combination", `"ip_address_type" must be "NONE" or omitted when "segment" is set.`)
		}
		return
	}

	want, ok := cidrIPAddressType(config.CIDR.ValueString())
	if ok && ipAddressType != want {
		resp.Diagnostics.AddAttributeError(attrPath, "Invalid Attribute Combination", `"ip_address_type" must match the address family of "cidr".`)
	}
}

func (r *accessSourceResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		return
	}

	var plan accessSourceResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	// The IP address type follows from the access source: the CIDR block's address family, or NONE for a Cloud WAN segment.
	if plan.IPAddressType.IsUnknown() && !plan.CIDR.IsUnknown() {
		if v, ok := accessSourceIPAddressType(plan); ok {
			plan.IPAddressType = fwtypes.StringEnumValue(v)
			smerr.AddEnrich(ctx, &resp.Diagnostics, resp.Plan.SetAttribute(ctx, path.Root(names.AttrIPAddressType), plan.IPAddressType))
		}
	}
}

func (r *accessSourceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan accessSourceResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().Route53GlobalResolverClient(ctx)

	dnsViewID := fwflex.StringValueFromFramework(ctx, plan.DNSViewID)
	var input route53globalresolver.CreateAccessSourceInput
	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Expand(ctx, plan, &input))
	if resp.Diagnostics.HasError() {
		return
	}

	// The API defaults to IPV4, so send the type for a CIDR block that was not known at plan time.
	if v, ok := accessSourceIPAddressType(plan); ok {
		input.IpAddressType = v
	}
	input.ClientToken = aws.String(create.UniqueId(ctx))
	input.Tags = getTagsIn(ctx)

	out, err := conn.CreateAccessSource(ctx, &input)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, dnsViewID)
		return
	}

	id := aws.ToString(out.Id)
	output, err := waitAccessSourceCreated(ctx, conn, id, r.CreateTimeout(ctx, plan.Timeouts))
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

func (r *accessSourceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state accessSourceResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().Route53GlobalResolverClient(ctx)

	id := fwflex.StringValueFromFramework(ctx, state.ID)
	output, err := findAccessSourceByID(ctx, conn, id)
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

func (r *accessSourceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state accessSourceResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().Route53GlobalResolverClient(ctx)

	id := fwflex.StringValueFromFramework(ctx, state.ID)

	// Only changed arguments are sent, plus the IP address type with any CIDR block change; omitted arguments keep
	// their current values.
	input := route53globalresolver.UpdateAccessSourceInput{
		AccessSourceId: aws.String(id),
	}
	if !plan.CIDR.Equal(state.CIDR) {
		input.Cidr = fwflex.StringFromFramework(ctx, plan.CIDR)
		// The API checks the CIDR block against the current IP address type unless a new one is sent, so a switch of
		// address family needs both.
		if v, ok := accessSourceIPAddressType(plan); ok {
			input.IpAddressType = v
		}
	}
	if !plan.Name.Equal(state.Name) {
		input.Name = fwflex.StringFromFramework(ctx, plan.Name)
	}
	if !plan.Protocol.Equal(state.Protocol) {
		input.Protocol = plan.Protocol.ValueEnum()
	}

	if input.Cidr != nil || input.Name != nil || input.Protocol != "" {
		updateTimeout := r.UpdateTimeout(ctx, plan.Timeouts)
		// Modification is rejected with ConflictException while the access source is changing state.
		_, err := tfresource.RetryWhenIsA[*route53globalresolver.UpdateAccessSourceOutput, *awstypes.ConflictException](ctx, updateTimeout, func(ctx context.Context) (*route53globalresolver.UpdateAccessSourceOutput, error) {
			return conn.UpdateAccessSource(ctx, &input)
		})
		if err != nil {
			smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
			return
		}

		output, err := waitAccessSourceUpdated(ctx, conn, id, updateTimeout)
		if err != nil {
			smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
			return
		}

		smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Flatten(ctx, output, &plan))
		if resp.Diagnostics.HasError() {
			return
		}
	}

	// A CIDR block unknown at plan time leaves the IP address type unknown, even when it resolves to the current value.
	if plan.IPAddressType.IsUnknown() {
		plan.IPAddressType = state.IPAddressType
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &plan))
}

func (r *accessSourceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state accessSourceResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().Route53GlobalResolverClient(ctx)

	id := fwflex.StringValueFromFramework(ctx, state.ID)
	input := route53globalresolver.DeleteAccessSourceInput{
		AccessSourceId: aws.String(id),
	}

	deleteTimeout := r.DeleteTimeout(ctx, state.Timeouts)
	// Deletion is rejected with ConflictException while the access source is changing state.
	_, err := tfresource.RetryWhenIsA[*route53globalresolver.DeleteAccessSourceOutput, *awstypes.ConflictException](ctx, deleteTimeout, func(ctx context.Context) (*route53globalresolver.DeleteAccessSourceOutput, error) {
		return conn.DeleteAccessSource(ctx, &input)
	})
	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}

	if _, err := waitAccessSourceDeleted(ctx, conn, id, deleteTimeout); err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}
}

// accessSourceIPAddressType returns the IP address type an access source needs: the configured value if known,
// otherwise the CIDR block's address family, or NONE for a Cloud WAN segment. It returns false if neither is known.
func accessSourceIPAddressType(m accessSourceResourceModel) (awstypes.IpAddressType, bool) {
	if !m.IPAddressType.IsNull() && !m.IPAddressType.IsUnknown() {
		return m.IPAddressType.ValueEnum(), true
	}
	if m.CIDR.IsUnknown() {
		return "", false
	}
	if m.CIDR.IsNull() {
		return awstypes.IpAddressTypeNone, true
	}
	return cidrIPAddressType(m.CIDR.ValueString())
}

// cidrIPAddressType returns the IP address type of a CIDR block, and false if it does not parse.
func cidrIPAddressType(cidr string) (awstypes.IpAddressType, bool) {
	prefix, err := netip.ParsePrefix(cidr)
	if err != nil {
		return "", false
	}

	if prefix.Addr().Is4() {
		return awstypes.IpAddressTypeIpv4, true
	}

	return awstypes.IpAddressTypeIpv6, true
}

func findAccessSourceByID(ctx context.Context, conn *route53globalresolver.Client, id string) (*route53globalresolver.GetAccessSourceOutput, error) {
	input := route53globalresolver.GetAccessSourceInput{
		AccessSourceId: aws.String(id),
	}

	output, err := conn.GetAccessSource(ctx, &input)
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

func statusAccessSource(conn *route53globalresolver.Client, id string) retry.StateRefreshFunc {
	return func(ctx context.Context) (any, string, error) {
		output, err := findAccessSourceByID(ctx, conn, id)
		if retry.NotFound(err) {
			return nil, "", nil
		}
		if err != nil {
			return nil, "", smarterr.NewError(err)
		}

		return output, string(output.Status), nil
	}
}

func waitAccessSource(ctx context.Context, conn *route53globalresolver.Client, id string, timeout time.Duration, pending, target []string) (*route53globalresolver.GetAccessSourceOutput, error) {
	stateConf := &retry.StateChangeConf{
		Pending: pending,
		Target:  target,
		Refresh: statusAccessSource(conn, id),
		Timeout: timeout,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)
	if output, ok := outputRaw.(*route53globalresolver.GetAccessSourceOutput); ok {
		return output, smarterr.NewError(err)
	}

	return nil, smarterr.NewError(err)
}

func waitAccessSourceCreated(ctx context.Context, conn *route53globalresolver.Client, id string, timeout time.Duration) (*route53globalresolver.GetAccessSourceOutput, error) {
	return waitAccessSource(ctx, conn, id, timeout, enum.Slice(awstypes.CRResourceStatusCreating), enum.Slice(awstypes.CRResourceStatusOperational))
}

func waitAccessSourceUpdated(ctx context.Context, conn *route53globalresolver.Client, id string, timeout time.Duration) (*route53globalresolver.GetAccessSourceOutput, error) {
	return waitAccessSource(ctx, conn, id, timeout, enum.Slice(awstypes.CRResourceStatusUpdating), enum.Slice(awstypes.CRResourceStatusOperational))
}

func waitAccessSourceDeleted(ctx context.Context, conn *route53globalresolver.Client, id string, timeout time.Duration) (*route53globalresolver.GetAccessSourceOutput, error) {
	return waitAccessSource(ctx, conn, id, timeout, enum.Slice(awstypes.CRResourceStatusDeleting, awstypes.CRResourceStatusOperational), []string{})
}

type accessSourceResourceModel struct {
	ARN                   types.String                               `tfsdk:"arn"`
	CIDR                  fwtypes.CIDRBlock                          `tfsdk:"cidr" autoflex:",omitempty"`
	CoreNetworkEndpointID types.String                               `tfsdk:"core_network_endpoint_id"`
	DNSViewID             types.String                               `tfsdk:"dns_view_id"`
	ID                    types.String                               `tfsdk:"id"`
	IPAddressType         fwtypes.StringEnum[awstypes.IpAddressType] `tfsdk:"ip_address_type"`
	Name                  types.String                               `tfsdk:"name"`
	Protocol              fwtypes.StringEnum[awstypes.DnsProtocol]   `tfsdk:"protocol"`
	Segment               types.String                               `tfsdk:"segment"`
	Tags                  tftags.Map                                 `tfsdk:"tags"`
	TagsAll               tftags.Map                                 `tfsdk:"tags_all"`
	Timeouts              timeouts.Value                             `tfsdk:"timeouts"`
}

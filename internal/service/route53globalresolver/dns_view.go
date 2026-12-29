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
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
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
	lazystringvalidator "github.com/hashicorp/terraform-provider-aws/internal/framework/validators/stringvalidator/lazy"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkResource("aws_route53globalresolver_dns_view", name="DNS View")
// @IdentityAttribute("id")
// @Tags(identifierAttribute="arn")
// @Testing(existsType="github.com/aws/aws-sdk-go-v2/service/route53globalresolver;route53globalresolver.GetDNSViewOutput")
// @Testing(hasNoPreExistingResource=true)
// @Testing(altRegionTfVars=true)
// @Testing(preCheck="testAccPreCheck")
// @Testing(serialize=true)
// @Testing(skipEmptyTags=true)
func newDNSViewResource(_ context.Context) (resource.ResourceWithConfigure, error) {
	r := &dnsViewResource{}

	r.SetDefaultCreateTimeout(30 * time.Minute)
	r.SetDefaultUpdateTimeout(30 * time.Minute)
	r.SetDefaultDeleteTimeout(30 * time.Minute)

	return r, nil
}

type dnsViewResource struct {
	framework.ResourceWithModel[dnsViewResourceModel]
	framework.WithImportByIdentity
	framework.WithTimeouts
}

func (r *dnsViewResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			names.AttrARN: framework.ARNAttributeComputedOnly(),
			names.AttrDescription: schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 256),
				},
				PlanModifiers: []planmodifier.String{
					// The API cannot clear a description.
					stringplanmodifier.RequiresReplaceIf(func(ctx context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
						resp.RequiresReplace = !req.StateValue.IsNull() && req.PlanValue.IsNull()
					}, "Removing the description requires replacement.", "Removing the description requires replacement."),
				},
			},
			"dnssec_validation": schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.DnsSecValidationType](),
				Optional:   true,
				Computed:   true,
				Default:    stringdefault.StaticString(string(awstypes.DnsSecValidationTypeDisabled)),
			},
			"edns_client_subnet": schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.EdnsClientSubnetType](),
				Optional:   true,
				Computed:   true,
				Default:    stringdefault.StaticString(string(awstypes.EdnsClientSubnetTypeDisabled)),
			},
			names.AttrEnabled: schema.BoolAttribute{
				Optional: true,
				Computed: true,
				Default:  booldefault.StaticBool(true),
			},
			"firewall_rules_fail_open": schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.FirewallRulesFailOpenType](),
				Optional:   true,
				Computed:   true,
				Default:    stringdefault.StaticString(string(awstypes.FirewallRulesFailOpenTypeDisabled)),
			},
			"global_resolver_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			names.AttrID: framework.IDAttribute(),
			names.AttrName: schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 64),
					lazystringvalidator.RegexMatches(`^[a-zA-Z0-9_/' -]+$`, "must contain only alphanumeric characters, hyphens, underscores, forward slashes, apostrophes, and spaces"),
					lazystringvalidator.RegexMatches(`[^0-9]`, "must not consist only of digits"),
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

func (r *dnsViewResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan dnsViewResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().Route53GlobalResolverClient(ctx)

	name := fwflex.StringValueFromFramework(ctx, plan.Name)
	var input route53globalresolver.CreateDNSViewInput
	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Expand(ctx, plan, &input))
	if resp.Diagnostics.HasError() {
		return
	}

	input.ClientToken = aws.String(create.UniqueId(ctx))
	input.Tags = getTagsIn(ctx)

	out, err := conn.CreateDNSView(ctx, &input)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, name)
		return
	}

	id := aws.ToString(out.Id)
	createTimeout := r.CreateTimeout(ctx, plan.Timeouts)
	output, err := waitDNSViewCreated(ctx, conn, id, createTimeout)
	if err != nil {
		// Taint the resource.
		resp.State.SetAttribute(ctx, path.Root(names.AttrID), id)
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}

	// A DNS view is always created enabled.
	if !plan.Enabled.ValueBool() {
		output, err = disableDNSView(ctx, conn, id, createTimeout)
		if err != nil {
			resp.State.SetAttribute(ctx, path.Root(names.AttrID), id)
			smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
			return
		}
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Flatten(ctx, output, &plan))
	if resp.Diagnostics.HasError() {
		return
	}
	plan.Enabled = isDNSViewEnabled(output.Status)

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, plan))
}

func (r *dnsViewResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state dnsViewResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().Route53GlobalResolverClient(ctx)

	id := fwflex.StringValueFromFramework(ctx, state.ID)
	output, err := findDNSViewByID(ctx, conn, id)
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
	state.Enabled = isDNSViewEnabled(output.Status)

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &state))
}

func (r *dnsViewResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state dnsViewResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().Route53GlobalResolverClient(ctx)

	id := fwflex.StringValueFromFramework(ctx, state.ID)
	updateTimeout := r.UpdateTimeout(ctx, plan.Timeouts)

	// Only changed arguments are sent; omitted arguments keep their current values.
	input := route53globalresolver.UpdateDNSViewInput{
		DnsViewId: aws.String(id),
	}
	if !plan.Description.Equal(state.Description) {
		input.Description = fwflex.StringFromFramework(ctx, plan.Description)
	}
	if !plan.DNSSECValidation.Equal(state.DNSSECValidation) {
		input.DnssecValidation = plan.DNSSECValidation.ValueEnum()
	}
	if !plan.EDNSClientSubnet.Equal(state.EDNSClientSubnet) {
		input.EdnsClientSubnet = plan.EDNSClientSubnet.ValueEnum()
	}
	if !plan.FirewallRulesFailOpen.Equal(state.FirewallRulesFailOpen) {
		input.FirewallRulesFailOpen = plan.FirewallRulesFailOpen.ValueEnum()
	}
	if !plan.Name.Equal(state.Name) {
		input.Name = fwflex.StringFromFramework(ctx, plan.Name)
	}

	var output *route53globalresolver.GetDNSViewOutput
	if input.Description != nil || input.DnssecValidation != "" || input.EdnsClientSubnet != "" || input.FirewallRulesFailOpen != "" || input.Name != nil {
		// Modification is rejected with ConflictException while the DNS view is changing state.
		_, err := tfresource.RetryWhenIsA[*route53globalresolver.UpdateDNSViewOutput, *awstypes.ConflictException](ctx, updateTimeout, func(ctx context.Context) (*route53globalresolver.UpdateDNSViewOutput, error) {
			return conn.UpdateDNSView(ctx, &input)
		})
		if err != nil {
			smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
			return
		}

		output, err = waitDNSViewUpdated(ctx, conn, id, updateTimeout)
		if err != nil {
			smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
			return
		}
	}

	if !plan.Enabled.Equal(state.Enabled) {
		var err error
		if plan.Enabled.ValueBool() {
			output, err = enableDNSView(ctx, conn, id, updateTimeout)
		} else {
			output, err = disableDNSView(ctx, conn, id, updateTimeout)
		}
		if err != nil {
			smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
			return
		}
	}

	if output != nil {
		smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Flatten(ctx, output, &plan))
		if resp.Diagnostics.HasError() {
			return
		}
		plan.Enabled = isDNSViewEnabled(output.Status)
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &plan))
}

func (r *dnsViewResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state dnsViewResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().Route53GlobalResolverClient(ctx)

	id := fwflex.StringValueFromFramework(ctx, state.ID)
	input := route53globalresolver.DeleteDNSViewInput{
		DnsViewId: aws.String(id),
	}

	deleteTimeout := r.DeleteTimeout(ctx, state.Timeouts)
	// Deletion is rejected with ConflictException while the DNS view is changing state.
	_, err := tfresource.RetryWhenIsA[*route53globalresolver.DeleteDNSViewOutput, *awstypes.ConflictException](ctx, deleteTimeout, func(ctx context.Context) (*route53globalresolver.DeleteDNSViewOutput, error) {
		return conn.DeleteDNSView(ctx, &input)
	})
	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}

	if _, err := waitDNSViewDeleted(ctx, conn, id, deleteTimeout); err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}
}

func enableDNSView(ctx context.Context, conn *route53globalresolver.Client, id string, timeout time.Duration) (*route53globalresolver.GetDNSViewOutput, error) {
	input := route53globalresolver.EnableDNSViewInput{
		DnsViewId: aws.String(id),
	}

	_, err := tfresource.RetryWhenIsA[*route53globalresolver.EnableDNSViewOutput, *awstypes.ConflictException](ctx, timeout, func(ctx context.Context) (*route53globalresolver.EnableDNSViewOutput, error) {
		return conn.EnableDNSView(ctx, &input)
	})
	if err != nil {
		return nil, smarterr.NewError(err)
	}

	return waitDNSViewEnabled(ctx, conn, id, timeout)
}

func disableDNSView(ctx context.Context, conn *route53globalresolver.Client, id string, timeout time.Duration) (*route53globalresolver.GetDNSViewOutput, error) {
	input := route53globalresolver.DisableDNSViewInput{
		DnsViewId: aws.String(id),
	}

	_, err := tfresource.RetryWhenIsA[*route53globalresolver.DisableDNSViewOutput, *awstypes.ConflictException](ctx, timeout, func(ctx context.Context) (*route53globalresolver.DisableDNSViewOutput, error) {
		return conn.DisableDNSView(ctx, &input)
	})
	if err != nil {
		return nil, smarterr.NewError(err)
	}

	return waitDNSViewDisabled(ctx, conn, id, timeout)
}

func findDNSViewByID(ctx context.Context, conn *route53globalresolver.Client, id string) (*route53globalresolver.GetDNSViewOutput, error) {
	input := route53globalresolver.GetDNSViewInput{
		DnsViewId: aws.String(id),
	}

	output, err := conn.GetDNSView(ctx, &input)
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

func statusDNSView(conn *route53globalresolver.Client, id string) retry.StateRefreshFunc {
	return func(ctx context.Context) (any, string, error) {
		output, err := findDNSViewByID(ctx, conn, id)
		if retry.NotFound(err) {
			return nil, "", nil
		}
		if err != nil {
			return nil, "", smarterr.NewError(err)
		}

		return output, string(output.Status), nil
	}
}

func waitDNSView(ctx context.Context, conn *route53globalresolver.Client, id string, timeout time.Duration, pending, target []string) (*route53globalresolver.GetDNSViewOutput, error) {
	stateConf := &retry.StateChangeConf{
		Pending: pending,
		Target:  target,
		Refresh: statusDNSView(conn, id),
		Timeout: timeout,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)
	if output, ok := outputRaw.(*route53globalresolver.GetDNSViewOutput); ok {
		return output, smarterr.NewError(err)
	}

	return nil, smarterr.NewError(err)
}

func waitDNSViewCreated(ctx context.Context, conn *route53globalresolver.Client, id string, timeout time.Duration) (*route53globalresolver.GetDNSViewOutput, error) {
	return waitDNSView(ctx, conn, id, timeout, enum.Slice(awstypes.ProfileResourceStatusCreating), enum.Slice(awstypes.ProfileResourceStatusOperational))
}

func waitDNSViewUpdated(ctx context.Context, conn *route53globalresolver.Client, id string, timeout time.Duration) (*route53globalresolver.GetDNSViewOutput, error) {
	return waitDNSView(ctx, conn, id, timeout, enum.Slice(awstypes.ProfileResourceStatusUpdating), enum.Slice(awstypes.ProfileResourceStatusOperational, awstypes.ProfileResourceStatusDisabled))
}

func waitDNSViewEnabled(ctx context.Context, conn *route53globalresolver.Client, id string, timeout time.Duration) (*route53globalresolver.GetDNSViewOutput, error) {
	return waitDNSView(ctx, conn, id, timeout, enum.Slice(awstypes.ProfileResourceStatusDisabled, awstypes.ProfileResourceStatusEnabling), enum.Slice(awstypes.ProfileResourceStatusOperational))
}

func waitDNSViewDisabled(ctx context.Context, conn *route53globalresolver.Client, id string, timeout time.Duration) (*route53globalresolver.GetDNSViewOutput, error) {
	return waitDNSView(ctx, conn, id, timeout, enum.Slice(awstypes.ProfileResourceStatusOperational, awstypes.ProfileResourceStatusDisabling), enum.Slice(awstypes.ProfileResourceStatusDisabled))
}

func waitDNSViewDeleted(ctx context.Context, conn *route53globalresolver.Client, id string, timeout time.Duration) (*route53globalresolver.GetDNSViewOutput, error) {
	return waitDNSView(ctx, conn, id, timeout, enum.Slice(awstypes.ProfileResourceStatusDeleting, awstypes.ProfileResourceStatusOperational, awstypes.ProfileResourceStatusDisabled), []string{})
}

// A DNS view is disabled while it is DISABLING or DISABLED.
func isDNSViewEnabled(status awstypes.ProfileResourceStatus) types.Bool {
	return types.BoolValue(status != awstypes.ProfileResourceStatusDisabled && status != awstypes.ProfileResourceStatusDisabling)
}

type dnsViewResourceModel struct {
	ARN                   types.String                                           `tfsdk:"arn"`
	Description           types.String                                           `tfsdk:"description"`
	DNSSECValidation      fwtypes.StringEnum[awstypes.DnsSecValidationType]      `tfsdk:"dnssec_validation"`
	EDNSClientSubnet      fwtypes.StringEnum[awstypes.EdnsClientSubnetType]      `tfsdk:"edns_client_subnet"`
	Enabled               types.Bool                                             `tfsdk:"enabled" autoflex:"-"`
	FirewallRulesFailOpen fwtypes.StringEnum[awstypes.FirewallRulesFailOpenType] `tfsdk:"firewall_rules_fail_open"`
	GlobalResolverID      types.String                                           `tfsdk:"global_resolver_id"`
	ID                    types.String                                           `tfsdk:"id"`
	Name                  types.String                                           `tfsdk:"name"`
	Tags                  tftags.Map                                             `tfsdk:"tags"`
	TagsAll               tftags.Map                                             `tfsdk:"tags_all"`
	Timeouts              timeouts.Value                                         `tfsdk:"timeouts"`
}

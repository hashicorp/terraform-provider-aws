// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package route53globalresolver

import (
	"context"
	"fmt"
	"net/netip"
	"strings"
	"time"

	"github.com/YakDriver/smarterr"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/aws/arn"
	"github.com/aws/aws-sdk-go-v2/service/networkmanager"
	networkmanagertypes "github.com/aws/aws-sdk-go-v2/service/networkmanager/types"
	"github.com/aws/aws-sdk-go-v2/service/route53globalresolver"
	awstypes "github.com/aws/aws-sdk-go-v2/service/route53globalresolver/types"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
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
	tfnetworkmanager "github.com/hashicorp/terraform-provider-aws/internal/service/networkmanager"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkResource("aws_route53globalresolver_core_network_endpoint", name="Core Network Endpoint")
// @IdentityAttribute("id")
// @Tags(identifierAttribute="arn")
// @Testing(existsType="github.com/aws/aws-sdk-go-v2/service/route53globalresolver;route53globalresolver.GetCoreNetworkEndpointOutput")
// @Testing(hasNoPreExistingResource=true)
// @Testing(altRegionTfVars=true)
// @Testing(preCheck="testAccPreCheck")
// @Testing(serialize=true)
// @Testing(tagsTest=false)
func newCoreNetworkEndpointResource(_ context.Context) (resource.ResourceWithConfigure, error) {
	r := &coreNetworkEndpointResource{}

	r.SetDefaultCreateTimeout(60 * time.Minute)
	r.SetDefaultUpdateTimeout(60 * time.Minute)
	r.SetDefaultDeleteTimeout(60 * time.Minute)

	return r, nil
}

type coreNetworkEndpointResource struct {
	framework.ResourceWithModel[coreNetworkEndpointResourceModel]
	framework.WithImportByIdentity
	framework.WithTimeouts
}

func (r *coreNetworkEndpointResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			names.AttrARN: framework.ARNAttributeComputedOnly(),
			"available_regions": schema.SetAttribute{
				CustomType:  fwtypes.SetOfStringType,
				ElementType: types.StringType,
				Computed:    true,
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.UseStateForUnknown(),
				},
			},
			"core_network_arn": schema.StringAttribute{
				CustomType: fwtypes.ARNType,
				Required:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"global_resolver_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			names.AttrID: framework.IDAttribute(),
			names.AttrName: schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 64),
				},
				PlanModifiers: []planmodifier.String{
					// The API cannot clear a name.
					stringplanmodifier.RequiresReplaceIf(func(ctx context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
						resp.RequiresReplace = !req.StateValue.IsNull() && req.PlanValue.IsNull()
					}, "Removing the name requires replacement.", "Removing the name requires replacement."),
				},
			},
			names.AttrTags:    tftags.TagsAttribute(),
			names.AttrTagsAll: tftags.TagsAttributeComputedOnly(),
		},
		Blocks: map[string]schema.Block{
			names.AttrIPAddress: schema.SetNestedBlock{
				CustomType: fwtypes.NewSetNestedObjectTypeOf[coreNetworkEndpointIPAddressModel](ctx),
				Validators: []validator.Set{
					setvalidator.IsRequired(),
					setvalidator.SizeBetween(1, 5),
				},
				NestedObject: schema.NestedBlockObject{
					CustomType: fwtypes.NewObjectTypeOf[coreNetworkEndpointIPAddressModel](ctx),
					Attributes: map[string]schema.Attribute{
						"dns_label": schema.StringAttribute{
							Required: true,
							Validators: []validator.String{
								stringvalidator.LengthBetween(1, 32),
								// The API lowercases labels.
								lazystringvalidator.RegexMatches(`^[^A-Z]+$`, "must not contain uppercase letters"),
							},
						},
						names.AttrDNSName: schema.StringAttribute{
							Computed: true,
						},
						"ipv4_address": schema.StringAttribute{
							Optional: true,
							Validators: []validator.String{
								fwvalidators.IPv4Address(),
								stringvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("ipv6_address")),
							},
						},
						"ipv6_address": schema.StringAttribute{
							Optional: true,
							Validators: []validator.String{
								fwvalidators.IPv6Address(),
							},
						},
						"region_scope": schema.StringAttribute{
							CustomType: fwtypes.StringEnumType[awstypes.RegionScopeType](),
							Required:   true,
						},
						"regions": schema.SetAttribute{
							CustomType:  fwtypes.SetOfStringType,
							ElementType: types.StringType,
							Optional:    true,
							Validators: []validator.Set{
								setvalidator.SizeAtLeast(2),
								setvalidator.ValueStringsAre(fwvalidators.AWSRegion()),
							},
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

func (r *coreNetworkEndpointResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config coreNetworkEndpointResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Config.Get(ctx, &config))
	if resp.Diagnostics.HasError() {
		return
	}

	if config.IPAddresses.IsNull() || config.IPAddresses.IsUnknown() {
		return
	}

	ipAddresses, diags := config.IPAddresses.ToSlice(ctx)
	smerr.AddEnrich(ctx, &resp.Diagnostics, diags)
	if resp.Diagnostics.HasError() {
		return
	}

	attrPath := path.Root(names.AttrIPAddress)
	seen := make(map[string]bool)
	for _, v := range ipAddresses {
		if !v.RegionScope.IsUnknown() && !v.Regions.IsUnknown() {
			switch v.RegionScope.ValueEnum() {
			case awstypes.RegionScopeTypeAll:
				if !v.Regions.IsNull() {
					resp.Diagnostics.AddAttributeError(attrPath, "Invalid Attribute Combination", `"regions" must not be set when "region_scope" is "ALL".`)
				}
			case awstypes.RegionScopeTypeRegional:
				if v.Regions.IsNull() {
					resp.Diagnostics.AddAttributeError(attrPath, "Invalid Attribute Combination", `"regions" must be set when "region_scope" is "REGIONAL".`)
				}
			}
		}

		key, ok := v.key()
		if !ok {
			continue
		}
		if seen[key] {
			resp.Diagnostics.AddAttributeError(attrPath, "Duplicate IP Address", fmt.Sprintf("IP address %s is configured more than once.", key))
		}
		seen[key] = true
	}
}

func (r *coreNetworkEndpointResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}

	var plan, state coreNetworkEndpointResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	if plan.IPAddresses.IsUnknown() {
		return
	}

	old, diags := ipAddressesByKey(ctx, state.IPAddresses)
	smerr.AddEnrich(ctx, &resp.Diagnostics, diags)
	newIPs, diags := plan.IPAddresses.ToSlice(ctx)
	smerr.AddEnrich(ctx, &resp.Diagnostics, diags)
	if resp.Diagnostics.HasError() {
		return
	}

	// The API changes only the Region scope of an existing IP address, never its DNS label.
	// The DNS name of an existing IP address therefore stays the same; carry it over from state
	// so that the plan shows only the addresses that actually change.
	var carried bool
	for _, v := range newIPs {
		key, ok := v.key()
		if !ok || v.DNSLabel.IsUnknown() {
			continue
		}
		o, ok := old[key]
		if !ok {
			continue
		}
		if !o.DNSLabel.Equal(v.DNSLabel) {
			resp.Diagnostics.AddAttributeError(path.Root(names.AttrIPAddress), "Unsupported Change",
				fmt.Sprintf("The DNS label of IP address %s cannot be changed from %s to %s. To use a new label, use a new IP address.", key, o.DNSLabel.ValueString(), v.DNSLabel.ValueString()))
			continue
		}
		if v.DNSName.IsUnknown() && !o.DNSName.IsNull() {
			v.DNSName = o.DNSName
			carried = true
		}
	}
	if resp.Diagnostics.HasError() || !carried {
		return
	}

	ipAddresses, diags := fwtypes.NewSetNestedObjectValueOfSlice(ctx, newIPs, nil)
	smerr.AddEnrich(ctx, &resp.Diagnostics, diags)
	if resp.Diagnostics.HasError() {
		return
	}
	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.Plan.SetAttribute(ctx, path.Root(names.AttrIPAddress), ipAddresses))
}

func (r *coreNetworkEndpointResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan coreNetworkEndpointResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().Route53GlobalResolverClient(ctx)

	var input route53globalresolver.CreateCoreNetworkEndpointInput
	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Expand(ctx, plan, &input))
	if resp.Diagnostics.HasError() {
		return
	}

	input.ClientToken = aws.String(create.UniqueId(ctx))
	input.Tags = getTagsIn(ctx)

	out, err := conn.CreateCoreNetworkEndpoint(ctx, &input)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, plan.GlobalResolverID.ValueString())
		return
	}

	id := aws.ToString(out.Id)
	output, err := waitCoreNetworkEndpointCreated(ctx, conn, id, r.CreateTimeout(ctx, plan.Timeouts))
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

func (r *coreNetworkEndpointResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state coreNetworkEndpointResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().Route53GlobalResolverClient(ctx)

	id := fwflex.StringValueFromFramework(ctx, state.ID)
	output, err := findCoreNetworkEndpointByID(ctx, conn, id)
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

func (r *coreNetworkEndpointResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state coreNetworkEndpointResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().Route53GlobalResolverClient(ctx)

	id := fwflex.StringValueFromFramework(ctx, state.ID)
	input := route53globalresolver.UpdateCoreNetworkEndpointInput{
		CoreNetworkEndpointId: aws.String(id),
	}
	if !plan.Name.Equal(state.Name) {
		input.Name = fwflex.StringFromFramework(ctx, plan.Name)
	}

	entries, diags := expandUpdateIPAddressEntries(ctx, state.IPAddresses, plan.IPAddresses)
	smerr.AddEnrich(ctx, &resp.Diagnostics, diags)
	if resp.Diagnostics.HasError() {
		return
	}
	input.UpdateIpAddresses = entries

	if input.Name != nil || len(input.UpdateIpAddresses) > 0 {
		updateTimeout := r.UpdateTimeout(ctx, plan.Timeouts)
		// Modification is rejected with ConflictException while the endpoint is changing state.
		_, err := tfresource.RetryWhenIsA[*route53globalresolver.UpdateCoreNetworkEndpointOutput, *awstypes.ConflictException](ctx, updateTimeout, func(ctx context.Context) (*route53globalresolver.UpdateCoreNetworkEndpointOutput, error) {
			return conn.UpdateCoreNetworkEndpoint(ctx, &input)
		})
		if err != nil {
			smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
			return
		}

		output, err := waitCoreNetworkEndpointUpdated(ctx, conn, id, updateTimeout)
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

func (r *coreNetworkEndpointResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state coreNetworkEndpointResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().Route53GlobalResolverClient(ctx)

	id := fwflex.StringValueFromFramework(ctx, state.ID)
	input := route53globalresolver.DeleteCoreNetworkEndpointInput{
		CoreNetworkEndpointId: aws.String(id),
	}

	deleteTimeout := r.DeleteTimeout(ctx, state.Timeouts)
	// Deletion is rejected with ConflictException while the endpoint is changing state, and while the
	// global resolver has DNS views but no public IP addresses (GR-ERR11400). Destroying such a
	// configuration deletes the DNS views at the same time, so both clear.
	_, err := tfresource.RetryWhen(ctx, deleteTimeout, func(ctx context.Context) (*route53globalresolver.DeleteCoreNetworkEndpointOutput, error) {
		return conn.DeleteCoreNetworkEndpoint(ctx, &input)
	}, func(err error) (bool, error) {
		if errs.IsA[*awstypes.ConflictException](err) || errs.Contains(err, "GR-ERR11400") {
			return true, err
		}
		return false, err
	})
	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}

	if _, err := waitCoreNetworkEndpointDeleted(ctx, conn, id, deleteTimeout); err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}

	// The core network is UPDATING for a few minutes after the endpoint is gone and rejects changes,
	// including its own deletion, until it is AVAILABLE again.
	coreNetworkID, err := coreNetworkIDFromARN(state.CoreNetworkARN.ValueString())
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}
	if err := waitCoreNetworkAvailable(ctx, r.Meta().NetworkManagerClient(ctx), coreNetworkID, deleteTimeout); err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}
}

// expandUpdateIPAddressEntries diffs the old and new IP addresses by address. One request may hold any mix of
// operations; the API checks the 1 to 5 address limit on the result.
func expandUpdateIPAddressEntries(ctx context.Context, oldSet, newSet fwtypes.SetNestedObjectValueOf[coreNetworkEndpointIPAddressModel]) ([]awstypes.UpdateIpAddressEntry, diag.Diagnostics) { // nosemgrep:ci.semgrep.framework.manual-expander-functions
	var diags diag.Diagnostics

	old, d := ipAddressesByKey(ctx, oldSet)
	diags.Append(d...)
	newIPs, d := newSet.ToSlice(ctx)
	diags.Append(d...)
	if diags.HasError() {
		return nil, diags
	}

	var entries []awstypes.UpdateIpAddressEntry
	seen := make(map[string]bool)
	for _, v := range newIPs {
		key, _ := v.key()
		seen[key] = true

		o, ok := old[key]
		if !ok {
			entries = append(entries, awstypes.UpdateIpAddressEntry{
				Operation:   awstypes.UpdateIpAddressOperationAdd,
				DnsLabel:    fwflex.StringFromFramework(ctx, v.DNSLabel),
				Ipv4Address: fwflex.StringFromFramework(ctx, v.IPv4Address),
				Ipv6Address: fwflex.StringFromFramework(ctx, v.IPv6Address),
				RegionScope: v.RegionScope.ValueEnum(),
				Regions:     fwflex.ExpandFrameworkStringValueSet(ctx, v.Regions),
			})
			continue
		}

		if !o.RegionScope.Equal(v.RegionScope) || !o.Regions.Equal(v.Regions) {
			// An UPDATE entry must not carry the DNS label, even an unchanged one (GR-ERR11205).
			entries = append(entries, awstypes.UpdateIpAddressEntry{
				Operation:   awstypes.UpdateIpAddressOperationUpdate,
				Ipv4Address: fwflex.StringFromFramework(ctx, o.IPv4Address),
				Ipv6Address: fwflex.StringFromFramework(ctx, o.IPv6Address),
				RegionScope: v.RegionScope.ValueEnum(),
				Regions:     fwflex.ExpandFrameworkStringValueSet(ctx, v.Regions),
			})
		}
	}

	for key, o := range old {
		if seen[key] {
			continue
		}
		entries = append(entries, awstypes.UpdateIpAddressEntry{
			Operation:   awstypes.UpdateIpAddressOperationRemove,
			Ipv4Address: fwflex.StringFromFramework(ctx, o.IPv4Address),
			Ipv6Address: fwflex.StringFromFramework(ctx, o.IPv6Address),
		})
	}

	return entries, diags
}

func ipAddressesByKey(ctx context.Context, set fwtypes.SetNestedObjectValueOf[coreNetworkEndpointIPAddressModel]) (map[string]*coreNetworkEndpointIPAddressModel, diag.Diagnostics) {
	ipAddresses, diags := set.ToSlice(ctx)
	if diags.HasError() {
		return nil, diags
	}

	m := make(map[string]*coreNetworkEndpointIPAddressModel, len(ipAddresses))
	for _, v := range ipAddresses {
		if key, ok := v.key(); ok {
			m[key] = v
		}
	}

	return m, diags
}

func coreNetworkIDFromARN(s string) (string, error) {
	v, err := arn.Parse(s)
	if err != nil {
		return "", err
	}

	// arn:aws:networkmanager::123456789012:core-network/core-network-0123456789abcdef0
	id, ok := strings.CutPrefix(v.Resource, "core-network/")
	if !ok {
		return "", fmt.Errorf("unexpected core network ARN format: %s", s)
	}

	return id, nil
}

func findCoreNetworkEndpointByID(ctx context.Context, conn *route53globalresolver.Client, id string) (*route53globalresolver.GetCoreNetworkEndpointOutput, error) {
	input := route53globalresolver.GetCoreNetworkEndpointInput{
		CoreNetworkEndpointId: aws.String(id),
	}

	output, err := conn.GetCoreNetworkEndpoint(ctx, &input)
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

func statusCoreNetworkEndpoint(conn *route53globalresolver.Client, id string) retry.StateRefreshFunc {
	return func(ctx context.Context) (any, string, error) {
		output, err := findCoreNetworkEndpointByID(ctx, conn, id)
		if retry.NotFound(err) {
			return nil, "", nil
		}
		if err != nil {
			return nil, "", smarterr.NewError(err)
		}

		return output, string(output.Status), nil
	}
}

func waitCoreNetworkEndpoint(ctx context.Context, conn *route53globalresolver.Client, id string, timeout time.Duration, pending, target []string) (*route53globalresolver.GetCoreNetworkEndpointOutput, error) {
	stateConf := &retry.StateChangeConf{
		Pending:      pending,
		Target:       target,
		Refresh:      statusCoreNetworkEndpoint(conn, id),
		Timeout:      timeout,
		PollInterval: 30 * time.Second,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)
	if output, ok := outputRaw.(*route53globalresolver.GetCoreNetworkEndpointOutput); ok {
		return output, smarterr.NewError(err)
	}

	return nil, smarterr.NewError(err)
}

func waitCoreNetworkEndpointCreated(ctx context.Context, conn *route53globalresolver.Client, id string, timeout time.Duration) (*route53globalresolver.GetCoreNetworkEndpointOutput, error) {
	return waitCoreNetworkEndpoint(ctx, conn, id, timeout, enum.Slice(awstypes.CRResourceStatusCreating), enum.Slice(awstypes.CRResourceStatusOperational))
}

func waitCoreNetworkEndpointUpdated(ctx context.Context, conn *route53globalresolver.Client, id string, timeout time.Duration) (*route53globalresolver.GetCoreNetworkEndpointOutput, error) {
	return waitCoreNetworkEndpoint(ctx, conn, id, timeout, enum.Slice(awstypes.CRResourceStatusUpdating), enum.Slice(awstypes.CRResourceStatusOperational))
}

func waitCoreNetworkEndpointDeleted(ctx context.Context, conn *route53globalresolver.Client, id string, timeout time.Duration) (*route53globalresolver.GetCoreNetworkEndpointOutput, error) {
	return waitCoreNetworkEndpoint(ctx, conn, id, timeout, enum.Slice(awstypes.CRResourceStatusDeleting, awstypes.CRResourceStatusOperational), []string{})
}

// coreNetworkStateNotFound is a target state for a core network deleted while waiting.
const coreNetworkStateNotFound = "NOT_FOUND"

func waitCoreNetworkAvailable(ctx context.Context, conn *networkmanager.Client, id string, timeout time.Duration) error {
	stateConf := &retry.StateChangeConf{
		Pending: enum.Slice(networkmanagertypes.CoreNetworkStateUpdating),
		Target:  append(enum.Slice(networkmanagertypes.CoreNetworkStateAvailable, networkmanagertypes.CoreNetworkStateDeleting), coreNetworkStateNotFound),
		Refresh: func(ctx context.Context) (any, string, error) {
			output, err := tfnetworkmanager.FindCoreNetworkByID(ctx, conn, id)
			if retry.NotFound(err) {
				return id, coreNetworkStateNotFound, nil
			}
			if err != nil {
				return nil, "", smarterr.NewError(err)
			}

			return output, string(output.State), nil
		},
		Timeout: timeout,
		// The core network can still read AVAILABLE just after the endpoint is gone.
		ContinuousTargetOccurence: 2,
		PollInterval:              15 * time.Second,
	}

	_, err := stateConf.WaitForStateContext(ctx)

	return smarterr.NewError(err)
}

type coreNetworkEndpointResourceModel struct {
	ARN              types.String                                                      `tfsdk:"arn"`
	AvailableRegions fwtypes.SetOfString                                               `tfsdk:"available_regions"`
	CoreNetworkARN   fwtypes.ARN                                                       `tfsdk:"core_network_arn"`
	GlobalResolverID types.String                                                      `tfsdk:"global_resolver_id"`
	ID               types.String                                                      `tfsdk:"id"`
	IPAddresses      fwtypes.SetNestedObjectValueOf[coreNetworkEndpointIPAddressModel] `tfsdk:"ip_address"`
	Name             types.String                                                      `tfsdk:"name"`
	Tags             tftags.Map                                                        `tfsdk:"tags"`
	TagsAll          tftags.Map                                                        `tfsdk:"tags_all"`
	Timeouts         timeouts.Value                                                    `tfsdk:"timeouts"`
}

type coreNetworkEndpointIPAddressModel struct {
	DNSLabel    types.String                                 `tfsdk:"dns_label"`
	DNSName     types.String                                 `tfsdk:"dns_name"`
	IPv4Address types.String                                 `tfsdk:"ipv4_address"`
	IPv6Address types.String                                 `tfsdk:"ipv6_address"`
	RegionScope fwtypes.StringEnum[awstypes.RegionScopeType] `tfsdk:"region_scope"`
	Regions     fwtypes.SetOfString                          `tfsdk:"regions"`
}

// key identifies an IP address entry by its address. IPv6 addresses are compared in canonical form.
// ok is false while the address is unknown.
func (m *coreNetworkEndpointIPAddressModel) key() (string, bool) {
	if m.IPv4Address.IsUnknown() || m.IPv6Address.IsUnknown() {
		return "", false
	}
	if v := m.IPv4Address.ValueString(); v != "" {
		return v, true
	}

	v := m.IPv6Address.ValueString()
	if addr, err := netip.ParseAddr(v); err == nil {
		return addr.String(), true
	}

	return v, true
}

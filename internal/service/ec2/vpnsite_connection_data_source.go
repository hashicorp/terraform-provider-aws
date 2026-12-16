// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// DONOTCOPY: Copying old resources spreads bad habits. Use skaff instead.

package ec2

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	awstypes "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/datasourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	"github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	tfslices "github.com/hashicorp/terraform-provider-aws/internal/slices"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkDataSource("aws_vpn_connection", name="VPN Connection")
// @Tags
// @Testing(tagsTest=false)
func newVPNConnectionDataSource(context.Context) (datasource.DataSourceWithConfigure, error) {
	return &vpnConnectionDataSource{}, nil
}

type vpnConnectionDataSource struct {
	framework.DataSourceWithModel[vpnConnectionDataSourceModel]
}

func (d *vpnConnectionDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"category": schema.StringAttribute{
				Computed: true,
			},
			"core_network_arn": schema.StringAttribute{
				Computed: true,
			},
			"core_network_attachment_arn": schema.StringAttribute{
				Computed: true,
			},
			"customer_gateway_configuration": schema.StringAttribute{
				Computed: true,
			},
			"customer_gateway_id": schema.StringAttribute{
				Computed: true,
			},
			"gateway_association_state": schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.GatewayAssociationState](),
				Computed:   true,
			},
			"pre_shared_key_arn": schema.StringAttribute{
				Computed: true,
			},
			"routes": framework.DataSourceComputedListOfObjectAttribute[vpnStaticRouteModel](ctx),
			names.AttrState: schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.VpnState](),
				Computed:   true,
			},
			names.AttrTags: tftags.TagsAttributeComputedOnly(),
			names.AttrTransitGatewayID: schema.StringAttribute{
				Computed: true,
			},
			"tunnel_options": framework.DataSourceComputedListOfObjectAttribute[vpnTunnelOptionModel](ctx),
			names.AttrType: schema.StringAttribute{
				Computed: true,
			},
			"vgw_telemetries": framework.DataSourceComputedListOfObjectAttribute[vgwTelemetryModel](ctx),
			"vpn_concentrator_id": schema.StringAttribute{
				Computed: true,
			},
			"vpn_connection_id": schema.StringAttribute{
				Optional: true,
				Computed: true,
			},
			"vpn_gateway_id": schema.StringAttribute{
				Computed: true,
			},
		},
		Blocks: map[string]schema.Block{
			names.AttrFilter: customFiltersBlock(ctx),
		},
	}
}

func (d *vpnConnectionDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	conn := d.Meta().EC2Client(ctx)
	var data vpnConnectionDataSourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Config.Get(ctx, &data))
	if resp.Diagnostics.HasError() {
		return
	}

	input := ec2.DescribeVpnConnectionsInput{}
	smerr.AddEnrich(ctx, &resp.Diagnostics, flex.Expand(ctx, data, &input, flex.WithIgnoredFieldNamesAppend("VpnConnectionId")), smerr.ID)

	if !data.VPNConnectionID.IsNull() && !data.VPNConnectionID.IsUnknown() {
		input.VpnConnectionIds = []string{data.VPNConnectionID.ValueString()}
	}

	out, err := findVPNConnection(ctx, conn, &input)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID)
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, flex.Flatten(ctx, out, &data), smerr.ID, data.VPNConnectionID.String())
	if resp.Diagnostics.HasError() {
		return
	}

	// Tunnel options are nested under Options, so AutoFlex doesn't reach them from the top-level flatten.
	var tunnelOptions []awstypes.TunnelOption
	if out.Options != nil {
		tunnelOptions = out.Options.TunnelOptions
	}
	smerr.AddEnrich(ctx, &resp.Diagnostics, flex.Flatten(ctx, tunnelOptions, &data.TunnelOptions), smerr.ID, data.VPNConnectionID.String())
	if resp.Diagnostics.HasError() {
		return
	}

	setTagsOut(ctx, out.Tags)
	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &data), smerr.ID, data.VPNConnectionID.String())
}

func (d *vpnConnectionDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.AtLeastOneOf(
			path.MatchRoot("vpn_connection_id"),
			path.MatchRoot(names.AttrFilter),
		),
	}
}

type vpnConnectionDataSourceModel struct {
	framework.WithRegionModel
	Category                     types.String                                          `tfsdk:"category"`
	CoreNetworkARN               types.String                                          `tfsdk:"core_network_arn"`
	CoreNetworkAttachmentARN     types.String                                          `tfsdk:"core_network_attachment_arn"`
	CustomerGatewayConfiguration types.String                                          `tfsdk:"customer_gateway_configuration"`
	CustomerGatewayID            types.String                                          `tfsdk:"customer_gateway_id"`
	Filters                      customFilters                                         `tfsdk:"filter"`
	GatewayAssociationState      fwtypes.StringEnum[awstypes.GatewayAssociationState]  `tfsdk:"gateway_association_state"`
	PreSharedKeyARN              types.String                                          `tfsdk:"pre_shared_key_arn"`
	Routes                       fwtypes.ListNestedObjectValueOf[vpnStaticRouteModel]  `tfsdk:"routes"`
	State                        fwtypes.StringEnum[awstypes.VpnState]                 `tfsdk:"state"`
	Tags                         tftags.Map                                            `tfsdk:"tags"`
	TransitGatewayID             types.String                                          `tfsdk:"transit_gateway_id"`
	TunnelOptions                fwtypes.ListNestedObjectValueOf[vpnTunnelOptionModel] `tfsdk:"tunnel_options"`
	Type                         types.String                                          `tfsdk:"type"`
	VGWTelemetry                 fwtypes.ListNestedObjectValueOf[vgwTelemetryModel]    `tfsdk:"vgw_telemetries"`
	VPNConcentratorID            types.String                                          `tfsdk:"vpn_concentrator_id"`
	VPNConnectionID              types.String                                          `tfsdk:"vpn_connection_id"`
	VPNGatewayID                 types.String                                          `tfsdk:"vpn_gateway_id"`
}

type vpnStaticRouteModel struct {
	DestinationCIDRBlock types.String                                      `tfsdk:"destination_cidr_block"`
	Source               fwtypes.StringEnum[awstypes.VpnStaticRouteSource] `tfsdk:"source"`
	State                fwtypes.StringEnum[awstypes.VpnState]             `tfsdk:"state"`
}

type vgwTelemetryModel struct {
	AcceptedRouteCount types.Int64                                  `tfsdk:"accepted_route_count"`
	LastStatusChange   timetypes.RFC3339                            `tfsdk:"last_status_change"`
	OutsideIPAddress   types.String                                 `tfsdk:"outside_ip_address"`
	Status             fwtypes.StringEnum[awstypes.TelemetryStatus] `tfsdk:"status"`
	StatusMessage      types.String                                 `tfsdk:"status_message"`
}

type vpnTunnelOptionModel struct {
	DPDTimeoutAction             types.String                                                   `tfsdk:"dpd_timeout_action"`
	DPDTimeoutSeconds            types.Int64                                                    `tfsdk:"dpd_timeout_seconds"`
	EnableTunnelLifecycleControl types.Bool                                                     `tfsdk:"enable_tunnel_lifecycle_control"`
	IKEVersions                  fwtypes.ListOfString                                           `tfsdk:"ike_versions"`
	LogOptions                   fwtypes.ListNestedObjectValueOf[vpnTunnelLogOptionsModel]      `tfsdk:"log_options"`
	OutsideIPAddress             types.String                                                   `tfsdk:"outside_ip_address"`
	Phase1AdditionalKeyExchange  fwtypes.ListNestedObjectValueOf[vpnAdditionalKeyExchangeModel] `tfsdk:"phase1_additional_key_exchange"`
	Phase1DHGroupNumbers         fwtypes.ListOfInt64                                            `tfsdk:"phase1_dh_group_numbers"`
	Phase1EncryptionAlgorithms   fwtypes.ListOfString                                           `tfsdk:"phase1_encryption_algorithms"`
	Phase1IntegrityAlgorithms    fwtypes.ListOfString                                           `tfsdk:"phase1_integrity_algorithms"`
	Phase1LifetimeSeconds        types.Int64                                                    `tfsdk:"phase1_lifetime_seconds"`
	Phase2AdditionalKeyExchange  fwtypes.ListNestedObjectValueOf[vpnAdditionalKeyExchangeModel] `tfsdk:"phase2_additional_key_exchange"`
	Phase2DHGroupNumbers         fwtypes.ListOfInt64                                            `tfsdk:"phase2_dh_group_numbers"`
	Phase2EncryptionAlgorithms   fwtypes.ListOfString                                           `tfsdk:"phase2_encryption_algorithms"`
	Phase2IntegrityAlgorithms    fwtypes.ListOfString                                           `tfsdk:"phase2_integrity_algorithms"`
	Phase2LifetimeSeconds        types.Int64                                                    `tfsdk:"phase2_lifetime_seconds"`
	RekeyFuzzPercentage          types.Int64                                                    `tfsdk:"rekey_fuzz_percentage"`
	RekeyMarginTimeSeconds       types.Int64                                                    `tfsdk:"rekey_margin_time_seconds"`
	ReplayWindowSize             types.Int64                                                    `tfsdk:"replay_window_size"`
	StartupAction                types.String                                                   `tfsdk:"startup_action"`
	TunnelInsideCIDR             types.String                                                   `tfsdk:"tunnel_inside_cidr"`
	TunnelInsideIPv6CIDR         types.String                                                   `tfsdk:"tunnel_inside_ipv6_cidr"`
}

var _ flex.Flattener = &vpnTunnelOptionModel{}

// Flatten maps a tunnel option by hand because the SDK wraps each list element
// in a single-field struct (for example, IKEVersionsListValue), which AutoFlex
// would flatten into a nested object rather than a plain list.
// PreSharedKey is deliberately not flattened, to keep tunnel secrets out of state.
func (m *vpnTunnelOptionModel) Flatten(ctx context.Context, v any) diag.Diagnostics {
	var diags diag.Diagnostics

	apiObject, ok := v.(awstypes.TunnelOption)
	if !ok {
		diags.AddError("Unexpected Type", fmt.Sprintf("tunnel option flatten: unexpected type %T", v))
		return diags
	}

	m.DPDTimeoutAction = flex.StringToFramework(ctx, apiObject.DpdTimeoutAction)
	m.DPDTimeoutSeconds = flex.Int32ToFrameworkInt64(ctx, apiObject.DpdTimeoutSeconds)
	m.EnableTunnelLifecycleControl = flex.BoolToFramework(ctx, apiObject.EnableTunnelLifecycleControl)
	m.IKEVersions = flex.FlattenFrameworkStringValueListOfString(ctx, tfslices.ApplyToAll(apiObject.IkeVersions, func(v awstypes.IKEVersionsListValue) string {
		return aws.ToString(v.Value)
	}))
	m.OutsideIPAddress = flex.StringToFramework(ctx, apiObject.OutsideIpAddress)
	m.Phase1EncryptionAlgorithms = flex.FlattenFrameworkStringValueListOfString(ctx, tfslices.ApplyToAll(apiObject.Phase1EncryptionAlgorithms, func(v awstypes.Phase1EncryptionAlgorithmsListValue) string {
		return aws.ToString(v.Value)
	}))
	m.Phase1IntegrityAlgorithms = flex.FlattenFrameworkStringValueListOfString(ctx, tfslices.ApplyToAll(apiObject.Phase1IntegrityAlgorithms, func(v awstypes.Phase1IntegrityAlgorithmsListValue) string {
		return aws.ToString(v.Value)
	}))
	m.Phase1LifetimeSeconds = flex.Int32ToFrameworkInt64(ctx, apiObject.Phase1LifetimeSeconds)
	m.Phase2EncryptionAlgorithms = flex.FlattenFrameworkStringValueListOfString(ctx, tfslices.ApplyToAll(apiObject.Phase2EncryptionAlgorithms, func(v awstypes.Phase2EncryptionAlgorithmsListValue) string {
		return aws.ToString(v.Value)
	}))
	m.Phase2IntegrityAlgorithms = flex.FlattenFrameworkStringValueListOfString(ctx, tfslices.ApplyToAll(apiObject.Phase2IntegrityAlgorithms, func(v awstypes.Phase2IntegrityAlgorithmsListValue) string {
		return aws.ToString(v.Value)
	}))
	m.Phase2LifetimeSeconds = flex.Int32ToFrameworkInt64(ctx, apiObject.Phase2LifetimeSeconds)
	m.RekeyFuzzPercentage = flex.Int32ToFrameworkInt64(ctx, apiObject.RekeyFuzzPercentage)
	m.RekeyMarginTimeSeconds = flex.Int32ToFrameworkInt64(ctx, apiObject.RekeyMarginTimeSeconds)
	m.ReplayWindowSize = flex.Int32ToFrameworkInt64(ctx, apiObject.ReplayWindowSize)
	m.StartupAction = flex.StringToFramework(ctx, apiObject.StartupAction)
	m.TunnelInsideCIDR = flex.StringToFramework(ctx, apiObject.TunnelInsideCidr)
	m.TunnelInsideIPv6CIDR = flex.StringToFramework(ctx, apiObject.TunnelInsideIpv6Cidr)

	diags.Append(flex.Flatten(ctx, tfslices.ApplyToAll(apiObject.Phase1DHGroupNumbers, func(v awstypes.Phase1DHGroupNumbersListValue) int32 {
		return aws.ToInt32(v.Value)
	}), &m.Phase1DHGroupNumbers)...)
	if diags.HasError() {
		return diags
	}

	diags.Append(flex.Flatten(ctx, tfslices.ApplyToAll(apiObject.Phase2DHGroupNumbers, func(v awstypes.Phase2DHGroupNumbersListValue) int32 {
		return aws.ToInt32(v.Value)
	}), &m.Phase2DHGroupNumbers)...)
	if diags.HasError() {
		return diags
	}

	diags.Append(flex.Flatten(ctx, apiObject.LogOptions, &m.LogOptions)...)
	if diags.HasError() {
		return diags
	}

	// AWS reports a disabled round as a round with no methods, and
	// r/aws_vpn_connection treats it as not configured, so skip those rounds.
	isEnabledRound := func(v awstypes.VpnAdditionalKeyExchange) bool {
		return len(v.KeyExchangeMethods) > 0
	}

	diags.Append(flex.Flatten(ctx, tfslices.Filter(apiObject.Phase1AdditionalKeyExchanges, isEnabledRound), &m.Phase1AdditionalKeyExchange)...)
	if diags.HasError() {
		return diags
	}

	diags.Append(flex.Flatten(ctx, tfslices.Filter(apiObject.Phase2AdditionalKeyExchanges, isEnabledRound), &m.Phase2AdditionalKeyExchange)...)
	if diags.HasError() {
		return diags
	}

	return diags
}

type vpnTunnelLogOptionsModel struct {
	CloudWatchLogOptions fwtypes.ListNestedObjectValueOf[cloudWatchLogOptionsModel] `tfsdk:"cloudwatch_log_options"`
}

type cloudWatchLogOptionsModel struct {
	BGPLogEnabled      types.Bool   `tfsdk:"bgp_log_enabled"`
	BGPLogGroupARN     types.String `tfsdk:"bgp_log_group_arn"`
	BGPLogOutputFormat types.String `tfsdk:"bgp_log_output_format"`
	LogEnabled         types.Bool   `tfsdk:"log_enabled"`
	LogGroupARN        types.String `tfsdk:"log_group_arn"`
	LogOutputFormat    types.String `tfsdk:"log_output_format"`
}

type vpnAdditionalKeyExchangeModel struct {
	KeyExchangeMethods fwtypes.ListOfInt64                                           `tfsdk:"key_exchange_methods"`
	Requirement        fwtypes.StringEnum[awstypes.AdditionalKeyExchangeRequirement] `tfsdk:"requirement"`
	Round              types.Int64                                                   `tfsdk:"round"`
}

var _ flex.Flattener = &vpnAdditionalKeyExchangeModel{}

// Flatten unwraps the SDK's single-field list element structs, as for vpnTunnelOptionModel.
func (m *vpnAdditionalKeyExchangeModel) Flatten(ctx context.Context, v any) diag.Diagnostics {
	var diags diag.Diagnostics

	apiObject, ok := v.(awstypes.VpnAdditionalKeyExchange)
	if !ok {
		diags.AddError("Unexpected Type", fmt.Sprintf("additional key exchange flatten: unexpected type %T", v))
		return diags
	}

	diags.Append(flex.Flatten(ctx, tfslices.ApplyToAll(apiObject.KeyExchangeMethods, func(v awstypes.AdditionalKeyExchangeMethodsListValue) int32 {
		return aws.ToInt32(v.Value)
	}), &m.KeyExchangeMethods)...)
	if diags.HasError() {
		return diags
	}

	m.Requirement = fwtypes.StringEnumValue(apiObject.Requirement)
	m.Round = flex.Int32ToFrameworkInt64(ctx, apiObject.AdditionalKeyExchangeRound)

	return diags
}

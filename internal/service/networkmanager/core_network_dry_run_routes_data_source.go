// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package networkmanager

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/networkmanager"
	awstypes "github.com/aws/aws-sdk-go-v2/service/networkmanager/types"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/datasourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/int32validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
)

// @FrameworkDataSource("aws_networkmanager_core_network_dry_run_routes", name="Core Network Dry Run Routes")
func newCoreNetworkDryRunRoutesDataSource(context.Context) (datasource.DataSourceWithConfigure, error) {
	return &coreNetworkDryRunRoutesDataSource{}, nil
}

type coreNetworkDryRunRoutesDataSource struct {
	framework.DataSourceWithModel[coreNetworkDryRunRoutesDataSourceModel]
}

func (d *coreNetworkDryRunRoutesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	// The API accepts up to 10 values for each match filter.
	matchValidators := []validator.Set{
		setvalidator.SizeAtMost(10),
	}

	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"change_set_state": schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.ChangeSetState](),
				Computed:   true,
			},
			"core_network_id": schema.StringAttribute{
				Required: true,
			},
			"destination_filters": schema.MapAttribute{
				CustomType: fwtypes.MapOfListOfStringType,
				Optional:   true,
				Validators: []validator.Map{
					mapvalidator.SizeAtMost(20),
				},
			},
			"dry_run_change_states": schema.SetAttribute{
				CustomType: fwtypes.SetOfStringEnumType[awstypes.DryRunChangeState](),
				Optional:   true,
			},
			"dry_run_state": schema.StringAttribute{
				// Not an enum type: the API returns RUNNING, which the SDK's DryRunState enum lacks.
				Computed: true,
			},
			"dry_run_updated_at": schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true,
			},
			"edge_location": schema.StringAttribute{
				Required: true,
			},
			"exact_cidr_matches": schema.SetAttribute{
				CustomType: fwtypes.SetOfStringType,
				Optional:   true,
				Validators: matchValidators,
			},
			"is_overlapping_route": schema.BoolAttribute{
				Optional: true,
			},
			"longest_prefix_matches": schema.SetAttribute{
				CustomType: fwtypes.SetOfStringType,
				Optional:   true,
				Validators: matchValidators,
			},
			"network_function_group_name": schema.StringAttribute{
				Optional: true,
			},
			"network_routes": framework.DataSourceComputedListOfObjectAttribute[networkRouteModel](ctx),
			"policy_version_id": schema.Int32Attribute{
				Required: true,
				Validators: []validator.Int32{
					int32validator.AtLeast(minimumValidPolicyVersionID),
				},
			},
			"prefix_list_ids": schema.SetAttribute{
				CustomType: fwtypes.SetOfStringType,
				Optional:   true,
				Validators: matchValidators,
			},
			"segment_name": schema.StringAttribute{
				Optional: true,
			},
			"states": schema.SetAttribute{
				CustomType: fwtypes.SetOfStringEnumType[awstypes.RouteState](),
				Optional:   true,
			},
			"subnet_of_matches": schema.SetAttribute{
				CustomType: fwtypes.SetOfStringType,
				Optional:   true,
				Validators: matchValidators,
			},
			"supernet_of_matches": schema.SetAttribute{
				CustomType: fwtypes.SetOfStringType,
				Optional:   true,
				Validators: matchValidators,
			},
			"types": schema.SetAttribute{
				CustomType: fwtypes.SetOfStringEnumType[awstypes.RouteType](),
				Optional:   true,
			},
		},
	}
}

func (d *coreNetworkDryRunRoutesDataSource) ConfigValidators(context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.ExactlyOneOf(
			path.MatchRoot("network_function_group_name"),
			path.MatchRoot("segment_name"),
		),
	}
}

func (d *coreNetworkDryRunRoutesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data coreNetworkDryRunRoutesDataSourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Config.Get(ctx, &data))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := d.Meta().NetworkManagerClient(ctx)
	coreNetworkID := data.CoreNetworkID.ValueString()
	policyVersionID := data.PolicyVersionID.ValueInt32()

	policy, err := findCoreNetworkPolicyByTwoPartKey(ctx, conn, coreNetworkID, policyVersionID)
	if retry.NotFound(err) {
		smerr.AddError(ctx, &resp.Diagnostics, fmt.Errorf("policy version %d not found on core network %s", policyVersionID, coreNetworkID), smerr.ID, coreNetworkID)
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, coreNetworkID)
		return
	}

	// The API answers "Dry-run state for policy is invalid" for every state without results, so name the state instead.
	switch policy.DryRunState {
	case awstypes.DryRunStateAvailable, awstypes.DryRunStateStale:
	case awstypes.DryRunStateFailed:
		smerr.AddError(ctx, &resp.Diagnostics, fmt.Errorf("the dry run of policy version %d on core network %s failed: %s", policyVersionID, coreNetworkID, aws.ToString(policy.DryRunFailureReason)), smerr.ID, coreNetworkID)
		return
	default:
		state := string(policy.DryRunState)
		if state == "" {
			state = "none"
		}
		smerr.AddError(ctx, &resp.Diagnostics, fmt.Errorf("policy version %d of core network %s has no dry run results (dry run state %s): run the aws_networkmanager_start_core_network_policy_dry_run action first", policyVersionID, coreNetworkID, state), smerr.ID, coreNetworkID)
		return
	}

	var input networkmanager.ListCoreNetworkDryRunRoutesInput
	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Expand(ctx, data, &input))
	if resp.Diagnostics.HasError() {
		return
	}

	routes, err := findCoreNetworkDryRunRoutes(ctx, conn, &input)
	if retry.NotFound(err) {
		smerr.AddError(ctx, &resp.Diagnostics, fmt.Errorf("edge location %s or %s not found on core network %s", data.EdgeLocation.ValueString(), routeTableName(data), coreNetworkID), smerr.ID, coreNetworkID)
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, coreNetworkID)
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Flatten(ctx, routes, &data.NetworkRoutes))
	if resp.Diagnostics.HasError() {
		return
	}

	data.ChangeSetState = fwtypes.StringEnumValue(policy.ChangeSetState)
	data.DryRunState = types.StringValue(string(policy.DryRunState))
	data.DryRunUpdatedAt = timetypes.NewRFC3339TimePointerValue(policy.DryRunUpdatedAt)

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &data), smerr.ID, coreNetworkID)
}

func routeTableName(data coreNetworkDryRunRoutesDataSourceModel) string {
	if !data.SegmentName.IsNull() {
		return "segment " + data.SegmentName.ValueString()
	}

	return "network function group " + data.NetworkFunctionGroupName.ValueString()
}

func findCoreNetworkDryRunRoutes(ctx context.Context, conn *networkmanager.Client, input *networkmanager.ListCoreNetworkDryRunRoutesInput) ([]awstypes.NetworkRoute, error) {
	var output []awstypes.NetworkRoute

	pages := networkmanager.NewListCoreNetworkDryRunRoutesPaginator(conn, input)
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)

		if errs.IsA[*awstypes.ResourceNotFoundException](err) {
			return nil, &retry.NotFoundError{
				LastError: err,
			}
		}

		if err != nil {
			return nil, err
		}

		output = append(output, page.NetworkRoutes...)
	}

	return output, nil
}

type coreNetworkDryRunRoutesDataSourceModel struct {
	ChangeSetState           fwtypes.StringEnum[awstypes.ChangeSetState]         `tfsdk:"change_set_state"`
	CoreNetworkID            types.String                                        `tfsdk:"core_network_id"`
	DestinationFilters       fwtypes.MapOfListOfString                           `tfsdk:"destination_filters"`
	DryRunChangeStates       fwtypes.SetOfStringEnum[awstypes.DryRunChangeState] `tfsdk:"dry_run_change_states"`
	DryRunState              types.String                                        `tfsdk:"dry_run_state"`
	DryRunUpdatedAt          timetypes.RFC3339                                   `tfsdk:"dry_run_updated_at"`
	EdgeLocation             types.String                                        `tfsdk:"edge_location"`
	ExactCIDRMatches         fwtypes.SetOfString                                 `tfsdk:"exact_cidr_matches"`
	IsOverlappingRoute       types.Bool                                          `tfsdk:"is_overlapping_route"`
	LongestPrefixMatches     fwtypes.SetOfString                                 `tfsdk:"longest_prefix_matches"`
	NetworkFunctionGroupName types.String                                        `tfsdk:"network_function_group_name"`
	NetworkRoutes            fwtypes.ListNestedObjectValueOf[networkRouteModel]  `tfsdk:"network_routes" autoflex:"-"`
	PolicyVersionID          types.Int32                                         `tfsdk:"policy_version_id"`
	PrefixListIDs            fwtypes.SetOfString                                 `tfsdk:"prefix_list_ids"`
	SegmentName              types.String                                        `tfsdk:"segment_name"`
	States                   fwtypes.SetOfStringEnum[awstypes.RouteState]        `tfsdk:"states"`
	SubnetOfMatches          fwtypes.SetOfString                                 `tfsdk:"subnet_of_matches"`
	SupernetOfMatches        fwtypes.SetOfString                                 `tfsdk:"supernet_of_matches"`
	Types                    fwtypes.SetOfStringEnum[awstypes.RouteType]         `tfsdk:"types"`
}

type networkRouteModel struct {
	DestinationCIDRBlock types.String                                                  `tfsdk:"destination_cidr_block"`
	Destinations         fwtypes.ListNestedObjectValueOf[networkRouteDestinationModel] `tfsdk:"destinations"`
	DryRunChangeState    fwtypes.StringEnum[awstypes.DryRunChangeState]                `tfsdk:"dry_run_change_state"`
	IsOverlappingRoute   types.Bool                                                    `tfsdk:"is_overlapping_route"`
	PrefixListID         types.String                                                  `tfsdk:"prefix_list_id"`
	State                fwtypes.StringEnum[awstypes.RouteState]                       `tfsdk:"state"`
	Type                 fwtypes.StringEnum[awstypes.RouteType]                        `tfsdk:"type"`
}

type networkRouteDestinationModel struct {
	CoreNetworkAttachmentID    types.String `tfsdk:"core_network_attachment_id"`
	EdgeLocation               types.String `tfsdk:"edge_location"`
	NetworkFunctionGroupName   types.String `tfsdk:"network_function_group_name"`
	ResourceID                 types.String `tfsdk:"resource_id"`
	ResourceType               types.String `tfsdk:"resource_type"`
	SegmentName                types.String `tfsdk:"segment_name"`
	TransitGatewayAttachmentID types.String `tfsdk:"transit_gateway_attachment_id"`
}

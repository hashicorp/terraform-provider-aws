// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package route53resolver

import (
	"context"

	"github.com/YakDriver/smarterr"
	"github.com/aws/aws-sdk-go-v2/service/route53resolver"
	awstypes "github.com/aws/aws-sdk-go-v2/service/route53resolver/types"
	"github.com/hashicorp/terraform-plugin-framework-validators/datasourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
)

// @FrameworkDataSource("aws_route53_resolver_firewall_rule_domains", name="Firewall Rule Domains")
func newFirewallRuleDomainsDataSource(context.Context) (datasource.DataSourceWithConfigure, error) {
	return &firewallRuleDomainsDataSource{}, nil
}

type firewallRuleDomainsDataSource struct {
	framework.DataSourceWithModel[firewallRuleDomainsDataSourceModel]
}

func (d *firewallRuleDomainsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	// The API rejects query options with a domain list ID (RSLVR-02214).
	queryOptionValidators := []validator.String{
		stringvalidator.ConflictsWith(path.MatchRoot("firewall_domain_list_id")),
	}

	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"domain_name_filter": schema.StringAttribute{
				Optional:   true,
				Validators: queryOptionValidators,
			},
			"domain_status": schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.FirewallDomainStatusFilter](),
				Optional:   true,
				Validators: queryOptionValidators,
			},
			"domains": framework.DataSourceComputedListOfObjectAttribute[firewallRuleDomainModel](ctx),
			"firewall_domain_list_id": schema.StringAttribute{
				Optional: true,
			},
			"firewall_rule_group_id": schema.StringAttribute{
				Required: true,
			},
			"firewall_threat_protection_id": schema.StringAttribute{
				Optional: true,
			},
			"sort_by": schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.FirewallRuleDomainSortBy](),
				Optional:   true,
				Validators: queryOptionValidators,
			},
			"sort_order": schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.FirewallRuleDomainSortOrder](),
				Optional:   true,
				Validators: queryOptionValidators,
			},
		},
	}
}

func (d *firewallRuleDomainsDataSource) ConfigValidators(context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.ExactlyOneOf(
			path.MatchRoot("firewall_domain_list_id"),
			path.MatchRoot("firewall_threat_protection_id"),
		),
	}
}

func (d *firewallRuleDomainsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	conn := d.Meta().Route53ResolverClient(ctx)

	var data firewallRuleDomainsDataSourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Config.Get(ctx, &data))
	if resp.Diagnostics.HasError() {
		return
	}

	ruleGroupID := data.FirewallRuleGroupID.ValueString()

	var input route53resolver.ListFirewallRuleDomainsInput
	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Expand(ctx, data, &input), smerr.ID, ruleGroupID)
	if resp.Diagnostics.HasError() {
		return
	}

	if !data.DomainNameFilter.IsNull() || !data.DomainStatus.IsNull() || !data.SortBy.IsNull() || !data.SortOrder.IsNull() {
		var queryOptions awstypes.ListFirewallRuleDomainsQueryOptions
		smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Expand(ctx, data, &queryOptions), smerr.ID, ruleGroupID)
		if resp.Diagnostics.HasError() {
			return
		}
		input.QueryOptions = &queryOptions
	}

	domains, err := findFirewallRuleDomains(ctx, conn, &input)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, ruleGroupID)
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Flatten(ctx, struct {
		Domains []awstypes.FirewallRuleDomain
	}{
		Domains: domains,
	}, &data), smerr.ID, ruleGroupID)
	if resp.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &data), smerr.ID, ruleGroupID)
}

func findFirewallRuleDomains(ctx context.Context, conn *route53resolver.Client, input *route53resolver.ListFirewallRuleDomainsInput) ([]awstypes.FirewallRuleDomain, error) {
	var output []awstypes.FirewallRuleDomain

	pages := route53resolver.NewListFirewallRuleDomainsPaginator(conn, input)
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return nil, smarterr.NewError(err)
		}

		output = append(output, page.Domains...)
	}

	return output, nil
}

type firewallRuleDomainsDataSourceModel struct {
	framework.WithRegionModel
	DomainNameFilter           types.String                                             `tfsdk:"domain_name_filter"`
	DomainStatus               fwtypes.StringEnum[awstypes.FirewallDomainStatusFilter]  `tfsdk:"domain_status"`
	Domains                    fwtypes.ListNestedObjectValueOf[firewallRuleDomainModel] `tfsdk:"domains"`
	FirewallDomainListID       types.String                                             `tfsdk:"firewall_domain_list_id"`
	FirewallRuleGroupID        types.String                                             `tfsdk:"firewall_rule_group_id"`
	FirewallThreatProtectionID types.String                                             `tfsdk:"firewall_threat_protection_id"`
	SortBy                     fwtypes.StringEnum[awstypes.FirewallRuleDomainSortBy]    `tfsdk:"sort_by"`
	SortOrder                  fwtypes.StringEnum[awstypes.FirewallRuleDomainSortOrder] `tfsdk:"sort_order"`
}

type firewallRuleDomainModel struct {
	AddedTime          types.String                                      `tfsdk:"added_time"`
	DomainName         types.String                                      `tfsdk:"domain_name"`
	DomainStatus       fwtypes.StringEnum[awstypes.FirewallDomainStatus] `tfsdk:"domain_status"`
	Last24HourRequests types.Int64                                       `tfsdk:"last_24_hour_requests"`
	TotalRequests      types.Int64                                       `tfsdk:"total_requests"`
}

// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package route53globalresolver

import (
	"context"
	"fmt"

	"github.com/YakDriver/smarterr"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/route53globalresolver"
	awstypes "github.com/aws/aws-sdk-go-v2/service/route53globalresolver/types"
	"github.com/hashicorp/terraform-plugin-framework-validators/datasourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	"github.com/hashicorp/terraform-provider-aws/internal/framework/datasourceattribute"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkDataSource("aws_route53globalresolver_managed_firewall_domain_list", name="Managed Firewall Domain List")
func newManagedFirewallDomainListDataSource(context.Context) (datasource.DataSourceWithConfigure, error) {
	return &managedFirewallDomainListDataSource{}, nil
}

type managedFirewallDomainListDataSource struct {
	framework.DataSourceWithModel[managedFirewallDomainListDataSourceModel]
}

func (d *managedFirewallDomainListDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			names.AttrDescription: schema.StringAttribute{
				Computed: true,
			},
			names.AttrID: datasourceattribute.IDAttribute(),
			"managed_firewall_domain_list_id": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Validators: []validator.String{
					stringvalidator.ConflictsWith(path.MatchRoot("managed_list_type")),
				},
			},
			"managed_list_type": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Validators: []validator.String{
					stringvalidator.OneOf("CONTENT", "THREAT"),
					stringvalidator.ConflictsWith(path.MatchRoot("managed_firewall_domain_list_id")),
				},
			},
			names.AttrName: schema.StringAttribute{
				Optional: true,
				Computed: true,
				Validators: []validator.String{
					stringvalidator.AlsoRequires(path.MatchRoot("managed_list_type")),
					stringvalidator.ConflictsWith(path.MatchRoot("managed_firewall_domain_list_id")),
				},
			},
		},
	}
}

func (d *managedFirewallDomainListDataSource) ConfigValidators(context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.ExactlyOneOf(
			path.MatchRoot("managed_firewall_domain_list_id"),
			path.MatchRoot("managed_list_type"),
		),
	}
}

func (d *managedFirewallDomainListDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	conn := d.Meta().Route53GlobalResolverClient(ctx)

	var data managedFirewallDomainListDataSourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Config.Get(ctx, &data))
	if resp.Diagnostics.HasError() {
		return
	}

	id := data.ManagedFirewallDomainListID.ValueString()
	if id == "" {
		managedListType := data.ManagedListType.ValueString()
		items, err := findManagedFirewallDomainListsByType(ctx, conn, managedListType)
		if err != nil {
			smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, managedListType)
			return
		}

		name := data.Name.ValueString()
		matches := make([]awstypes.ManagedFirewallDomainListsItem, 0, len(items))
		for _, item := range items {
			if name != "" && aws.ToString(item.Name) != name {
				continue
			}
			matches = append(matches, item)
		}

		switch len(matches) {
		case 0:
			resp.Diagnostics.AddError(
				"No matching managed firewall domain list",
				fmt.Sprintf("No managed firewall domain list found for type %q and name %q.", managedListType, name),
			)
			return
		case 1:
			id = aws.ToString(matches[0].Id)
		default:
			resp.Diagnostics.AddError(
				"Multiple matching managed firewall domain lists",
				fmt.Sprintf("Found %d managed firewall domain lists for type %q. Specify name or managed_firewall_domain_list_id.", len(matches), managedListType),
			)
			return
		}
	}

	out, err := findManagedFirewallDomainListByID(ctx, conn, id)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Flatten(ctx, out, &data))
	if resp.Diagnostics.HasError() {
		return
	}

	data.ID = types.StringValue(id)
	data.ManagedFirewallDomainListID = types.StringValue(id)
	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &data))
}

type managedFirewallDomainListDataSourceModel struct {
	Description                 types.String `tfsdk:"description"`
	ID                          types.String `tfsdk:"id"`
	ManagedFirewallDomainListID types.String `tfsdk:"managed_firewall_domain_list_id"`
	ManagedListType             types.String `tfsdk:"managed_list_type"`
	Name                        types.String `tfsdk:"name"`
}

func findManagedFirewallDomainListByID(ctx context.Context, conn *route53globalresolver.Client, id string) (*route53globalresolver.GetManagedFirewallDomainListOutput, error) {
	input := route53globalresolver.GetManagedFirewallDomainListInput{
		ManagedFirewallDomainListId: aws.String(id),
	}

	out, err := conn.GetManagedFirewallDomainList(ctx, &input)
	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return nil, smarterr.NewError(&retry.NotFoundError{LastError: err})
	}
	if err != nil {
		return nil, err
	}

	return out, nil
}

func findManagedFirewallDomainListsByType(ctx context.Context, conn *route53globalresolver.Client, managedListType string) ([]awstypes.ManagedFirewallDomainListsItem, error) {
	input := route53globalresolver.ListManagedFirewallDomainListsInput{
		ManagedFirewallDomainListType: aws.String(managedListType),
	}

	var items []awstypes.ManagedFirewallDomainListsItem
	pages := route53globalresolver.NewListManagedFirewallDomainListsPaginator(conn, &input)
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("listing Route 53 Global Resolver managed firewall domain lists: %w", err)
		}
		items = append(items, page.ManagedFirewallDomainLists...)
	}

	return items, nil
}

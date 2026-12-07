// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package elbproxy

import (
	"context"

	"github.com/YakDriver/smarterr"
	"github.com/aws/aws-sdk-go-v2/service/elbproxy"
	awstypes "github.com/aws/aws-sdk-go-v2/service/elbproxy/types"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkDataSource("aws_elbproxy_proxy_versions", name="Proxy Versions")
func newProxyVersionsDataSource(context.Context) (datasource.DataSourceWithConfigure, error) {
	return &proxyVersionsDataSource{}, nil
}

type proxyVersionsDataSource struct {
	framework.DataSourceWithModel[proxyVersionsDataSourceModel]
}

func (d *proxyVersionsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"proxy_versions": framework.DataSourceComputedListOfObjectAttribute[proxyVersionSummaryModel](ctx),
			names.AttrType: schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.ProxyType](),
				Required:   true,
			},
		},
	}
}

func (d *proxyVersionsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	conn := d.Meta().ELBProxyClient(ctx)

	var data proxyVersionsDataSourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Config.Get(ctx, &data))
	if resp.Diagnostics.HasError() {
		return
	}

	var input elbproxy.ListProxyVersionsInput
	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Expand(ctx, data, &input))
	if resp.Diagnostics.HasError() {
		return
	}

	out, err := findProxyVersions(ctx, conn, &input)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, data.Type.ValueString())
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Flatten(ctx, out, &data.ProxyVersions))
	if resp.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &data))
}

func findProxyVersions(ctx context.Context, conn *elbproxy.Client, input *elbproxy.ListProxyVersionsInput) ([]awstypes.ProxyVersionSummary, error) {
	var output []awstypes.ProxyVersionSummary

	pages := elbproxy.NewListProxyVersionsPaginator(conn, input)
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return nil, smarterr.NewError(err)
		}

		output = append(output, page.Items...)
	}

	return output, nil
}

type proxyVersionsDataSourceModel struct {
	framework.WithRegionModel
	ProxyVersions fwtypes.ListNestedObjectValueOf[proxyVersionSummaryModel] `tfsdk:"proxy_versions"`
	Type          fwtypes.StringEnum[awstypes.ProxyType]                    `tfsdk:"type"`
}

type proxyVersionSummaryModel struct {
	Type    fwtypes.StringEnum[awstypes.ProxyType] `tfsdk:"type"`
	Version types.String                           `tfsdk:"version"`
}

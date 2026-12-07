// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package elbproxy

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	inttypes "github.com/hashicorp/terraform-provider-aws/internal/types"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkDataSource("aws_elbproxy_proxy_configuration", name="Proxy Configuration")
// @Testing(preCheck="testAccPreCheck")
func newProxyConfigurationDataSource(context.Context) (datasource.DataSourceWithConfigure, error) {
	return &proxyConfigurationDataSource{}, nil
}

type proxyConfigurationDataSource struct {
	framework.DataSourceWithModel[proxyConfigurationDataSourceModel]
}

func (d *proxyConfigurationDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"archive_base64": schema.StringAttribute{
				Computed:  true,
				Sensitive: true,
			},
			names.AttrARN: schema.StringAttribute{
				CustomType: fwtypes.ARNType,
				Required:   true,
			},
			"file": schema.StringAttribute{
				Computed:  true,
				Sensitive: true,
			},
			"include_archive": schema.BoolAttribute{
				Optional: true,
			},
		},
	}
}

func (d *proxyConfigurationDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	conn := d.Meta().ELBProxyClient(ctx)

	var data proxyConfigurationDataSourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Config.Get(ctx, &data))
	if resp.Diagnostics.HasError() {
		return
	}

	arn := fwflex.StringValueFromFramework(ctx, data.ARN)
	// The archive can be up to 50 MiB, so it is only fetched (and stored in state) when asked for.
	out, err := findProxyConfigurationContents(ctx, conn, arn, true, data.IncludeArchive.ValueBool())
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, arn)
		return
	}

	data.File = types.StringValue(string(out.ConfigurationFileContents))
	data.ArchiveBase64 = types.StringNull()
	if len(out.ConfigurationArchiveContents) > 0 {
		data.ArchiveBase64 = types.StringValue(inttypes.Base64Encode(out.ConfigurationArchiveContents))
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &data))
}

type proxyConfigurationDataSourceModel struct {
	framework.WithRegionModel
	ARN            fwtypes.ARN  `tfsdk:"arn"`
	ArchiveBase64  types.String `tfsdk:"archive_base64"`
	File           types.String `tfsdk:"file"`
	IncludeArchive types.Bool   `tfsdk:"include_archive"`
}

// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package elbproxy

import (
	"context"
	"strconv"

	"github.com/YakDriver/smarterr"
	awstypes "github.com/aws/aws-sdk-go-v2/service/elbproxy/types"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkDataSource("aws_elbproxy_proxy", name="Proxy")
// @Tags(identifierAttribute="arn")
// @Testing(preCheck="testAccPreCheck")
func newProxyDataSource(context.Context) (datasource.DataSourceWithConfigure, error) {
	return &proxyDataSource{}, nil
}

type proxyDataSource struct {
	framework.DataSourceWithModel[proxyDataSourceModel]
}

func (d *proxyDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			names.AttrARN: schema.StringAttribute{
				CustomType: fwtypes.ARNType,
				Required:   true,
			},
			"certificate_arns": schema.SetAttribute{
				CustomType: fwtypes.SetOfARNType,
				Computed:   true,
			},
			"configuration_metadata": framework.DataSourceComputedListOfObjectAttribute[configurationMetadataModel](ctx),
			names.AttrCreatedAt: schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true,
			},
			"customer_kms_key_arn": schema.StringAttribute{
				CustomType: fwtypes.ARNType,
				Computed:   true,
			},
			"ddos_protection_syn_cookie_mode": schema.StringAttribute{
				Computed: true,
			},
			"deletion_protection_enabled": schema.BoolAttribute{
				Computed: true,
			},
			names.AttrDNSName: schema.StringAttribute{
				Computed: true,
			},
			"envoy_component_log_level": schema.StringAttribute{
				Computed: true,
			},
			"envoy_log_level": schema.StringAttribute{
				Computed: true,
			},
			names.AttrName: schema.StringAttribute{
				Computed: true,
			},
			names.AttrNetworkConfiguration: framework.DataSourceComputedListOfObjectAttribute[networkConfigurationModel](ctx),
			"proxy_version": schema.StringAttribute{
				Computed: true,
			},
			names.AttrRoleARN: schema.StringAttribute{
				CustomType: fwtypes.ARNType,
				Computed:   true,
			},
			names.AttrStatus: schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.ProxyStatusCode](),
				Computed:   true,
			},
			names.AttrTags: tftags.TagsAttributeComputedOnly(),
			names.AttrType: schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.ProxyType](),
				Computed:   true,
			},
			"waf_fail_open_enabled": schema.BoolAttribute{
				Computed: true,
			},
		},
	}
}

func (d *proxyDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	conn := d.Meta().ELBProxyClient(ctx)

	var data proxyDataSourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Config.Get(ctx, &data))
	if resp.Diagnostics.HasError() {
		return
	}

	arn := fwflex.StringValueFromFramework(ctx, data.ARN)
	out, err := findProxyByARN(ctx, conn, arn)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, arn)
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Flatten(ctx, out, &data))
	if resp.Diagnostics.HasError() {
		return
	}

	if out.Status != nil {
		data.Status = fwtypes.StringEnumValue(out.Status.Code)
	}

	data.NetworkConfiguration = fwtypes.NewListNestedObjectValueOfNull[networkConfigurationModel](ctx)
	if networkConfiguration := flattenProxyNetworkConfiguration(ctx, out.NetworkConfiguration); networkConfiguration != nil {
		data.NetworkConfiguration = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, networkConfiguration)
	}

	attributes, err := findProxyAttributesByARN(ctx, conn, arn)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, arn)
		return
	}
	if err := data.setAttributeValues(attributes); err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, arn)
		return
	}

	certificateARNs, err := findCertificateARNsByProxyARN(ctx, conn, arn)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, arn)
		return
	}
	data.CertificateARNs = fwtypes.NewSetValueOfEmpty[fwtypes.ARN](ctx)
	if len(certificateARNs) > 0 {
		smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Flatten(ctx, certificateARNs, &data.CertificateARNs))
		if resp.Diagnostics.HasError() {
			return
		}
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &data))
}

type proxyDataSourceModel struct {
	framework.WithRegionModel
	ARN                         fwtypes.ARN                                                 `tfsdk:"arn"`
	CertificateARNs             fwtypes.SetOfARN                                            `tfsdk:"certificate_arns" autoflex:"-"`
	ConfigurationMetadata       fwtypes.ListNestedObjectValueOf[configurationMetadataModel] `tfsdk:"configuration_metadata"`
	CreatedAt                   timetypes.RFC3339                                           `tfsdk:"created_at"`
	CustomerKMSKeyARN           fwtypes.ARN                                                 `tfsdk:"customer_kms_key_arn"`
	DDoSProtectionSynCookieMode types.String                                                `tfsdk:"ddos_protection_syn_cookie_mode" autoflex:"-"`
	DeletionProtectionEnabled   types.Bool                                                  `tfsdk:"deletion_protection_enabled" autoflex:"-"`
	DNSName                     types.String                                                `tfsdk:"dns_name"`
	EnvoyComponentLogLevel      types.String                                                `tfsdk:"envoy_component_log_level" autoflex:"-"`
	EnvoyLogLevel               types.String                                                `tfsdk:"envoy_log_level" autoflex:"-"`
	Name                        types.String                                                `tfsdk:"name"`
	NetworkConfiguration        fwtypes.ListNestedObjectValueOf[networkConfigurationModel]  `tfsdk:"network_configuration" autoflex:"-"`
	ProxyVersion                types.String                                                `tfsdk:"proxy_version"`
	RoleARN                     fwtypes.ARN                                                 `tfsdk:"role_arn"`
	Status                      fwtypes.StringEnum[awstypes.ProxyStatusCode]                `tfsdk:"status" autoflex:"-"`
	Tags                        tftags.Map                                                  `tfsdk:"tags"`
	Type                        fwtypes.StringEnum[awstypes.ProxyType]                      `tfsdk:"type"`
	WAFFailOpenEnabled          types.Bool                                                  `tfsdk:"waf_fail_open_enabled" autoflex:"-"`
}

func (m *proxyDataSourceModel) setAttributeValues(attributes map[string]string) error {
	deletionProtectionEnabled, err := strconv.ParseBool(attributes[attributeKeyDeletionProtectionEnabled])
	if err != nil {
		return smarterr.NewError(err)
	}
	wafFailOpenEnabled, err := strconv.ParseBool(attributes[attributeKeyWAFFailOpenEnabled])
	if err != nil {
		return smarterr.NewError(err)
	}

	m.DDoSProtectionSynCookieMode = types.StringValue(attributes[attributeKeyDDoSProtectionSynCookieMode])
	m.DeletionProtectionEnabled = types.BoolValue(deletionProtectionEnabled)
	m.EnvoyComponentLogLevel = types.StringNull()
	if v := attributes[attributeKeyEnvoyComponentLogLevel]; v != "" {
		m.EnvoyComponentLogLevel = types.StringValue(v)
	}
	m.EnvoyLogLevel = types.StringValue(attributes[attributeKeyEnvoyLogLevel])
	m.WAFFailOpenEnabled = types.BoolValue(wafFailOpenEnabled)

	return nil
}

type configurationMetadataModel struct {
	ConfigArchiveHash          types.String      `tfsdk:"config_archive_hash"`
	ConfigArchiveLastUpdatedAt timetypes.RFC3339 `tfsdk:"config_archive_last_updated_at"`
	ConfigFileHash             types.String      `tfsdk:"config_file_hash"`
	ConfigFileLastUpdatedAt    timetypes.RFC3339 `tfsdk:"config_file_last_updated_at"`
}

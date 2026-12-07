// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package elbproxy

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"time"

	"github.com/YakDriver/smarterr"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/elbproxy"
	awstypes "github.com/aws/aws-sdk-go-v2/service/elbproxy/types"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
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
	inttypes "github.com/hashicorp/terraform-provider-aws/internal/types"
	"github.com/hashicorp/terraform-provider-aws/names"
)

const resNameProxy = "Proxy"

// Proxy attribute keys, as accepted by UpdateProxyAttributes.
// waf.web_acl_arn is deliberately not exposed: after creation it can only be changed through AWS WAF (aws_wafv2_web_acl_association).
const (
	attributeKeyDDoSProtectionSynCookieMode = "ddos_protection.syn_cookie.mode"
	attributeKeyDeletionProtectionEnabled   = "deletion_protection.enabled"
	attributeKeyEnvoyComponentLogLevel      = "envoy.component_log_level"
	attributeKeyEnvoyLogLevel               = "envoy.log_level"
	attributeKeyWAFFailOpenEnabled          = "waf.fail_open.enabled"
)

// @FrameworkResource("aws_elbproxy_proxy", name="Proxy")
// @Tags(identifierAttribute="arn")
// @ArnIdentity
// @Testing(existsType="github.com/aws/aws-sdk-go-v2/service/elbproxy;elbproxy.GetProxyOutput")
// @Testing(preCheck="testAccPreCheck")
// @Testing(hasNoPreExistingResource=true)
func newProxyResource(_ context.Context) (resource.ResourceWithConfigure, error) {
	r := &proxyResource{}

	r.SetDefaultCreateTimeout(20 * time.Minute)
	r.SetDefaultUpdateTimeout(20 * time.Minute)
	r.SetDefaultDeleteTimeout(10 * time.Minute)

	return r, nil
}

type proxyResource struct {
	framework.ResourceWithModel[proxyResourceModel]
	framework.WithTimeouts
	framework.WithImportByIdentity
}

func (r *proxyResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			names.AttrARN: framework.ARNAttributeComputedOnly(),
			// Not Computed: when null, certificate associations are not managed by this resource.
			"certificate_arns": schema.SetAttribute{
				CustomType: fwtypes.SetOfARNType,
				Optional:   true,
			},
			names.AttrCreatedAt: schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"customer_kms_key_arn": schema.StringAttribute{
				CustomType: fwtypes.ARNType,
				Optional:   true,
			},
			"ddos_protection_syn_cookie_mode": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Default:  stringdefault.StaticString("reactive"),
				Validators: []validator.String{
					stringvalidator.OneOf("continuous", "off", "reactive"),
				},
			},
			"deletion_protection_enabled": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				Default:  booldefault.StaticBool(false),
			},
			names.AttrDNSName: schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			// Not Computed: the service default is an empty value, so null means the default.
			"envoy_component_log_level": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"envoy_log_level": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Default:  stringdefault.StaticString("warn"),
				Validators: []validator.String{
					stringvalidator.OneOf("critical", "debug", "error", "info", "off", "trace", "warn", "warning"),
				},
			},
			names.AttrName: schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 32),
					lazystringvalidator.RegexMatches(`^[0-9A-Za-z]([0-9A-Za-z-]*[0-9A-Za-z])?$`, "must contain only alphanumeric characters and hyphens, and must not begin or end with a hyphen"),
				},
			},
			"proxy_version": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					lazystringvalidator.RegexMatches(`^\d+\.\d+$`, "must be in major.minor format"),
				},
			},
			names.AttrRoleARN: schema.StringAttribute{
				CustomType: fwtypes.ARNType,
				Required:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			names.AttrStatus: schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.ProxyStatusCode](),
				Computed:   true,
			},
			names.AttrTags:    tftags.TagsAttribute(),
			names.AttrTagsAll: tftags.TagsAttributeComputedOnly(),
			names.AttrType: schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.ProxyType](),
				Required:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"waf_fail_open_enabled": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				Default:  booldefault.StaticBool(false),
			},
		},
		Blocks: map[string]schema.Block{
			names.AttrConfiguration: schema.ListNestedBlock{
				CustomType: fwtypes.NewListNestedObjectTypeOf[configurationModel](ctx),
				Validators: []validator.List{
					listvalidator.IsRequired(),
					listvalidator.SizeAtMost(1),
				},
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"archive_base64": schema.StringAttribute{
							Optional: true,
							Validators: []validator.String{
								stringvalidator.LengthAtLeast(1),
							},
						},
						"file": schema.StringAttribute{
							Required: true,
							Validators: []validator.String{
								stringvalidator.LengthAtLeast(1),
							},
						},
					},
				},
			},
			names.AttrNetworkConfiguration: schema.ListNestedBlock{
				CustomType: fwtypes.NewListNestedObjectTypeOf[networkConfigurationModel](ctx),
				Validators: []validator.List{
					listvalidator.IsRequired(),
					listvalidator.SizeAtMost(1),
				},
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"ipv4_addressability": schema.StringAttribute{
							CustomType: fwtypes.StringEnumType[awstypes.ProxyIpv4Addressability](),
							Required:   true,
							PlanModifiers: []planmodifier.String{
								stringplanmodifier.RequiresReplace(),
							},
						},
						"ipv6_addressability": schema.StringAttribute{
							CustomType: fwtypes.StringEnumType[awstypes.ProxyIpv6Addressability](),
							Required:   true,
							PlanModifiers: []planmodifier.String{
								stringplanmodifier.RequiresReplace(),
							},
						},
						names.AttrSecurityGroupIDs: schema.SetAttribute{
							CustomType: fwtypes.SetOfStringType,
							Required:   true,
							Validators: []validator.Set{
								setvalidator.SizeAtLeast(1),
							},
						},
						names.AttrSubnetIDs: schema.SetAttribute{
							CustomType: fwtypes.SetOfStringType,
							Required:   true,
							Validators: []validator.Set{
								setvalidator.SizeAtLeast(2),
							},
						},
						names.AttrVPCID: schema.StringAttribute{
							Computed: true,
							PlanModifiers: []planmodifier.String{
								stringplanmodifier.UseStateForUnknown(),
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

func (r *proxyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	conn := r.Meta().ELBProxyClient(ctx)

	var plan proxyResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	name := fwflex.StringValueFromFramework(ctx, plan.Name)
	var input elbproxy.CreateProxyInput
	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Expand(ctx, plan, &input))
	if resp.Diagnostics.HasError() {
		return
	}

	configuration, err := expandProxyConfiguration(ctx, plan.Configuration)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, name)
		return
	}

	networkConfiguration, d := expandProxyNetworkUserConfiguration(ctx, plan.NetworkConfiguration)
	smerr.AddEnrich(ctx, &resp.Diagnostics, d)
	if resp.Diagnostics.HasError() {
		return
	}

	attributes := plan.attributeValues()
	for _, k := range slices.Sorted(maps.Keys(attributes)) {
		// An empty value means the service default, so it is not sent.
		if v := attributes[k]; v != "" {
			input.Attributes = append(input.Attributes, awstypes.Attribute{Key: aws.String(k), Value: aws.String(v)})
		}
	}
	input.ClientToken = aws.String(create.UniqueId(ctx))
	input.Configuration = configuration
	input.NetworkConfiguration = networkConfiguration
	input.Tags = getTagsIn(ctx)

	// A newly created IAM role fails until it propagates: first iam:PassRole is denied (an AccessDeniedException with no message),
	// then the service can't yet assume the role.
	out, err := tfresource.RetryWhen(ctx, propagationTimeout, func(ctx context.Context) (*elbproxy.CreateProxyOutput, error) {
		return conn.CreateProxy(ctx, &input)
	}, func(err error) (bool, error) {
		if errs.IsA[*awstypes.AccessDeniedException](err) || errs.IsAErrorMessageContains[*awstypes.ValidationException](err, "Unable to assume role") {
			return true, err
		}
		return false, err
	})
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, name)
		return
	}

	arn := aws.ToString(out.Arn)
	// Set the ARN now so that a failure from here on taints the resource rather than orphaning the proxy.
	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.SetAttribute(ctx, path.Root(names.AttrARN), arn))
	if resp.Diagnostics.HasError() {
		return
	}

	createTimeout := r.CreateTimeout(ctx, plan.Timeouts)

	// A configuration that references a certificate is only accepted once the certificate is associated.
	// Associating while the proxy is still being created avoids the proxy going to action-required.
	for _, certificateARN := range fwflex.ExpandFrameworkStringValueSet(ctx, plan.CertificateARNs) {
		if err := associateCertificate(ctx, conn, arn, certificateARN, createTimeout); err != nil {
			smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, arn)
			return
		}
	}

	output, err := waitProxyCreated(ctx, conn, arn, createTimeout)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, arn)
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, flattenProxy(ctx, output, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, plan))
}

func (r *proxyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	conn := r.Meta().ELBProxyClient(ctx)

	var state proxyResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	arn := fwflex.StringValueFromFramework(ctx, state.ARN)
	out, err := findProxyByARN(ctx, conn, arn)
	if retry.NotFound(err) {
		resp.Diagnostics.Append(fwdiag.NewResourceNotFoundWarningDiagnostic(err))
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, arn)
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, r.flatten(ctx, conn, out, &state), smerr.ID, arn)
	if resp.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &state))
}

// flatten also reads the configuration, attributes and certificate associations, which GetProxy does not return.
// Certificate associations are read only when data already manages them.
func (r *proxyResource) flatten(ctx context.Context, conn *elbproxy.Client, out *elbproxy.GetProxyOutput, data *proxyResourceModel) diag.Diagnostics {
	var diags diag.Diagnostics
	arn := aws.ToString(out.Arn)

	smerr.AddEnrich(ctx, &diags, flattenProxy(ctx, out, data))
	if diags.HasError() {
		return diags
	}

	configuration, err := readProxyConfiguration(ctx, conn, arn, out.ConfigurationMetadata, data.Configuration)
	if err != nil {
		smerr.AddError(ctx, &diags, err)
		return diags
	}
	data.Configuration = configuration

	attributes, err := findProxyAttributesByARN(ctx, conn, arn)
	if err != nil {
		smerr.AddError(ctx, &diags, err)
		return diags
	}
	if err := data.setAttributeValues(attributes); err != nil {
		smerr.AddError(ctx, &diags, err)
		return diags
	}

	if !data.CertificateARNs.IsNull() {
		certificateARNs, err := findCertificateARNsByProxyARN(ctx, conn, arn)
		if err != nil {
			smerr.AddError(ctx, &diags, err)
			return diags
		}
		smerr.AddEnrich(ctx, &diags, fwflex.Flatten(ctx, certificateARNs, &data.CertificateARNs))
		if diags.HasError() {
			return diags
		}
	}

	return diags
}

func (r *proxyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	conn := r.Meta().ELBProxyClient(ctx)

	var plan, state proxyResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	diff, d := fwflex.Diff(ctx, plan, state)
	smerr.AddEnrich(ctx, &resp.Diagnostics, d)
	if resp.Diagnostics.HasError() {
		return
	}

	if !diff.HasChanges() {
		plan.Status = state.Status
		smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &plan))
		return
	}

	arn := fwflex.StringValueFromFramework(ctx, plan.ARN)
	updateTimeout := r.UpdateTimeout(ctx, plan.Timeouts)

	// Certificates are added first and removed last, so that the configuration never references a certificate that is not associated.
	// A null plan value stops managing certificate associations without changing them.
	var addCertificateARNs, removeCertificateARNs []string
	if !plan.CertificateARNs.IsNull() && !plan.CertificateARNs.Equal(state.CertificateARNs) {
		newARNs := fwflex.ExpandFrameworkStringValueSet(ctx, plan.CertificateARNs)
		oldARNs := fwflex.ExpandFrameworkStringValueSet(ctx, state.CertificateARNs)
		addCertificateARNs, removeCertificateARNs = newARNs.Difference(oldARNs), oldARNs.Difference(newARNs)
	}

	for _, certificateARN := range addCertificateARNs {
		if err := associateCertificate(ctx, conn, arn, certificateARN, updateTimeout); err != nil {
			smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, arn)
			return
		}
	}

	if !plan.NetworkConfiguration.Equal(state.NetworkConfiguration) {
		networkConfiguration, d := expandProxyNetworkUserConfiguration(ctx, plan.NetworkConfiguration)
		smerr.AddEnrich(ctx, &resp.Diagnostics, d)
		if resp.Diagnostics.HasError() {
			return
		}

		input := elbproxy.UpdateProxyNetworkConfigurationInput{
			ProxyIdentifier: aws.String(arn),
			VpcConfiguration: &awstypes.UpdateProxyVpcConfiguration{
				SecurityGroups: networkConfiguration.VpcConfiguration.SecurityGroups,
				Subnets:        networkConfiguration.VpcConfiguration.Subnets,
			},
		}
		if _, err := conn.UpdateProxyNetworkConfiguration(ctx, &input); err != nil {
			smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, arn)
			return
		}

		if _, err := waitProxyUpdated(ctx, conn, arn, updateTimeout); err != nil {
			smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, arn)
			return
		}
	}

	newAttributes, oldAttributes := plan.attributeValues(), state.attributeValues()
	var attributes []awstypes.Attribute
	for _, k := range slices.Sorted(maps.Keys(newAttributes)) {
		if newAttributes[k] != oldAttributes[k] {
			attributes = append(attributes, awstypes.Attribute{Key: aws.String(k), Value: aws.String(newAttributes[k])})
		}
	}
	if len(attributes) > 0 {
		input := elbproxy.UpdateProxyAttributesInput{
			Attributes:      attributes,
			ProxyIdentifier: aws.String(arn),
		}
		if _, err := conn.UpdateProxyAttributes(ctx, &input); err != nil {
			smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, arn)
			return
		}
	}

	input, err := proxyConfigurationUpdateInput(ctx, arn, plan, state)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, arn)
		return
	}
	if input != nil {
		out, err := conn.UpdateProxyConfiguration(ctx, input)
		if err != nil {
			smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, arn)
			return
		}

		if updateID := aws.ToString(out.UpdateId); updateID != "" {
			if _, err := waitProxyUpdateCompleted(ctx, conn, arn, updateID, updateTimeout); err != nil {
				smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, arn)
				return
			}
		}
	}

	for _, certificateARN := range removeCertificateARNs {
		if err := disassociateCertificate(ctx, conn, arn, certificateARN, updateTimeout); err != nil {
			smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, arn)
			return
		}
	}

	output, err := waitProxyUpdated(ctx, conn, arn, updateTimeout)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, arn)
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, flattenProxy(ctx, output, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &plan))
}

func (r *proxyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	conn := r.Meta().ELBProxyClient(ctx)

	var state proxyResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	arn := fwflex.StringValueFromFramework(ctx, state.ARN)
	// Certificate associations are removed with the proxy.
	input := elbproxy.DeleteProxyInput{
		ProxyIdentifier: aws.String(arn),
	}

	_, err := conn.DeleteProxy(ctx, &input)
	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, arn)
		return
	}

	if _, err := waitProxyDeleted(ctx, conn, arn, r.DeleteTimeout(ctx, state.Timeouts)); err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, arn)
		return
	}
}

func flattenProxy(ctx context.Context, out *elbproxy.GetProxyOutput, data *proxyResourceModel) diag.Diagnostics { // nosemgrep:ci.semgrep.framework.manual-flattener-functions
	var diags diag.Diagnostics

	smerr.AddEnrich(ctx, &diags, fwflex.Flatten(ctx, out, data))
	if diags.HasError() {
		return diags
	}

	if out.Status != nil {
		data.Status = fwtypes.StringEnumValue(out.Status.Code)
	}

	if v := out.NetworkConfiguration; v != nil && v.IpConfiguration != nil && v.IpConfiguration.IpAddressingConfiguration != nil && v.VpcConfiguration != nil {
		networkConfiguration := networkConfigurationModel{
			IPv4Addressability: fwtypes.StringEnumValue(v.IpConfiguration.IpAddressingConfiguration.Ipv4Addressability),
			IPv6Addressability: fwtypes.StringEnumValue(v.IpConfiguration.IpAddressingConfiguration.Ipv6Addressability),
			VPCID:              fwflex.StringToFramework(ctx, v.VpcConfiguration.VpcId),
		}

		// The service returns the subnet of each Availability Zone rather than the configured subnet list.
		var subnetIDs, securityGroupIDs []string
		for _, az := range v.VpcConfiguration.AvailabilityZones {
			subnetIDs = append(subnetIDs, aws.ToString(az.SubnetId))
		}
		for _, sg := range v.VpcConfiguration.SecurityGroups {
			securityGroupIDs = append(securityGroupIDs, aws.ToString(sg.SecurityGroupId))
		}
		networkConfiguration.SecurityGroupIDs = fwflex.FlattenFrameworkStringValueSetOfString(ctx, securityGroupIDs)
		networkConfiguration.SubnetIDs = fwflex.FlattenFrameworkStringValueSetOfString(ctx, subnetIDs)

		data.NetworkConfiguration = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &networkConfiguration)
	}

	return diags
}

func expandProxyConfiguration(ctx context.Context, v fwtypes.ListNestedObjectValueOf[configurationModel]) (*awstypes.ProxyConfiguration, error) { // nosemgrep:ci.semgrep.framework.manual-expander-functions
	m, diags := v.ToPtr(ctx)
	if err := fwdiag.DiagnosticsError(diags); err != nil {
		return nil, err
	}
	if m == nil {
		return nil, nil
	}

	out := &awstypes.ProxyConfiguration{
		ConfigurationFile: &awstypes.ConfigurationFile{
			ConfigurationBytes: []byte(m.File.ValueString()),
		},
	}

	if !m.ArchiveBase64.IsNull() {
		archive, err := inttypes.Base64Decode(m.ArchiveBase64.ValueString())
		if err != nil {
			return nil, smarterr.NewError(err)
		}
		out.ConfigurationArchive = &awstypes.ConfigurationArchive{
			ConfigurationBytes: archive,
		}
	}

	return out, nil
}

// proxyConfigurationUpdateInput returns nil when neither the configuration nor the KMS key changed.
// Unchanged file content is never resent, because every UpdateProxyConfiguration that includes a file restarts Envoy.
func proxyConfigurationUpdateInput(ctx context.Context, arn string, plan, state proxyResourceModel) (*elbproxy.UpdateProxyConfigurationInput, error) {
	newConfiguration, err := expandProxyConfiguration(ctx, plan.Configuration)
	if err != nil {
		return nil, err
	}
	oldConfiguration, err := expandProxyConfiguration(ctx, state.Configuration)
	if err != nil {
		return nil, err
	}

	input := &elbproxy.UpdateProxyConfigurationInput{
		ProxyIdentifier: aws.String(arn),
	}
	var changed bool

	if !slices.Equal(newConfiguration.ConfigurationFile.ConfigurationBytes, configurationFileBytes(oldConfiguration)) {
		input.ConfigurationFile = newConfiguration.ConfigurationFile
		changed = true
	}

	switch newArchive, oldArchive := newConfiguration.ConfigurationArchive, configurationArchiveBytes(oldConfiguration); {
	case newArchive == nil && oldArchive != nil:
		input.ResetConfigurationArchive = aws.Bool(true)
		changed = true
	case newArchive != nil && !slices.Equal(newArchive.ConfigurationBytes, oldArchive):
		input.ConfigurationArchive = newArchive
		changed = true
	}

	if !plan.CustomerKMSKeyARN.Equal(state.CustomerKMSKeyARN) {
		if plan.CustomerKMSKeyARN.IsNull() {
			input.ResetCustomerKmsKeyArn = aws.Bool(true)
		} else {
			input.CustomerKmsKeyArn = fwflex.StringFromFramework(ctx, plan.CustomerKMSKeyARN)
		}
		changed = true
	}

	if !changed {
		return nil, nil
	}

	return input, nil
}

func configurationFileBytes(v *awstypes.ProxyConfiguration) []byte {
	if v == nil || v.ConfigurationFile == nil {
		return nil
	}
	return v.ConfigurationFile.ConfigurationBytes
}

func configurationArchiveBytes(v *awstypes.ProxyConfiguration) []byte {
	if v == nil || v.ConfigurationArchive == nil {
		return nil
	}
	return v.ConfigurationArchive.ConfigurationBytes
}

// readProxyConfiguration returns the configuration to store in state.
// GetProxy returns only SHA-256 hashes of the configuration file and archive, so the prior value is kept while its hash matches.
// The content is fetched only on a mismatch (drift) or when there is no prior value (import).
func readProxyConfiguration(ctx context.Context, conn *elbproxy.Client, arn string, metadata *awstypes.ConfigurationMetadata, prior fwtypes.ListNestedObjectValueOf[configurationModel]) (fwtypes.ListNestedObjectValueOf[configurationModel], error) {
	priorConfiguration, err := expandProxyConfiguration(ctx, prior)
	if err != nil {
		return prior, err
	}

	var fileHash, archiveHash string
	if metadata != nil {
		fileHash, archiveHash = aws.ToString(metadata.ConfigFileHash), aws.ToString(metadata.ConfigArchiveHash)
	}

	file, archive := configurationFileBytes(priorConfiguration), configurationArchiveBytes(priorConfiguration)
	includeFile := file == nil || sha256Hex(file) != fileHash
	includeArchive := archiveHash != "" && (archive == nil || sha256Hex(archive) != archiveHash)

	if archiveHash == "" {
		archive = nil
	}

	if includeFile || includeArchive {
		out, err := findProxyConfigurationContents(ctx, conn, arn, includeFile, includeArchive)
		if err != nil {
			return prior, err
		}

		if includeFile {
			file = out.ConfigurationFileContents
		}
		if includeArchive {
			archive = out.ConfigurationArchiveContents
		}
	}

	configuration := configurationModel{
		ArchiveBase64: types.StringNull(),
		File:          types.StringValue(string(file)),
	}
	if archive != nil {
		configuration.ArchiveBase64 = types.StringValue(inttypes.Base64Encode(archive))
	}

	return fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &configuration), nil
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func expandProxyNetworkUserConfiguration(ctx context.Context, v fwtypes.ListNestedObjectValueOf[networkConfigurationModel]) (*awstypes.ProxyNetworkUserConfiguration, diag.Diagnostics) { // nosemgrep:ci.semgrep.framework.manual-expander-functions
	m, diags := v.ToPtr(ctx)
	if diags.HasError() || m == nil {
		return nil, diags
	}

	out := &awstypes.ProxyNetworkUserConfiguration{
		IpConfiguration: &awstypes.ProxyIpConfiguration{
			IpAddressingConfiguration: &awstypes.ProxyIpAddressingConfiguration{
				Ipv4Addressability: m.IPv4Addressability.ValueEnum(),
				Ipv6Addressability: m.IPv6Addressability.ValueEnum(),
			},
		},
		VpcConfiguration: &awstypes.ProxyVpcUserConfiguration{},
	}

	for _, id := range fwflex.ExpandFrameworkStringValueSet(ctx, m.SecurityGroupIDs) {
		out.VpcConfiguration.SecurityGroups = append(out.VpcConfiguration.SecurityGroups, awstypes.SecurityGroupDetails{SecurityGroupId: aws.String(id)})
	}
	for _, id := range fwflex.ExpandFrameworkStringValueSet(ctx, m.SubnetIDs) {
		out.VpcConfiguration.Subnets = append(out.VpcConfiguration.Subnets, awstypes.SubnetDetails{SubnetId: aws.String(id)})
	}

	return out, diags
}

func associateCertificate(ctx context.Context, conn *elbproxy.Client, proxyARN, certificateARN string, timeout time.Duration) error {
	input := elbproxy.AssociateCertificateInput{
		CertificateIdentifier: aws.String(certificateARN),
		ProxyIdentifier:       aws.String(proxyARN),
	}

	// Associating a certificate that is already associated returns the existing association.
	if _, err := conn.AssociateCertificate(ctx, &input); err != nil {
		return smarterr.NewError(err)
	}

	if _, err := waitCertificateAssociationActive(ctx, conn, proxyARN, certificateARN, timeout); err != nil {
		return smarterr.NewError(err)
	}

	return nil
}

func disassociateCertificate(ctx context.Context, conn *elbproxy.Client, proxyARN, certificateARN string, timeout time.Duration) error {
	input := elbproxy.DisassociateCertificateInput{
		CertificateIdentifier: aws.String(certificateARN),
		ProxyIdentifier:       aws.String(proxyARN),
	}

	_, err := conn.DisassociateCertificate(ctx, &input)
	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return nil
	}
	if err != nil {
		return smarterr.NewError(err)
	}

	if _, err := waitCertificateAssociationDeleted(ctx, conn, proxyARN, certificateARN, timeout); err != nil {
		return smarterr.NewError(err)
	}

	return nil
}

func waitProxyCreated(ctx context.Context, conn *elbproxy.Client, arn string, timeout time.Duration) (*elbproxy.GetProxyOutput, error) {
	stateConf := &retry.StateChangeConf{
		Pending: enum.Slice(awstypes.ProxyStatusCodeCreateInProgress),
		Target:  enum.Slice(awstypes.ProxyStatusCodeActive),
		Refresh: statusProxy(conn, arn),
		Timeout: timeout,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)
	if out, ok := outputRaw.(*elbproxy.GetProxyOutput); ok {
		retry.SetLastError(err, proxyStatusError(out.Status))
		return out, smarterr.NewError(err)
	}

	return nil, smarterr.NewError(err)
}

func waitProxyUpdated(ctx context.Context, conn *elbproxy.Client, arn string, timeout time.Duration) (*elbproxy.GetProxyOutput, error) {
	stateConf := &retry.StateChangeConf{
		Pending: enum.Slice(awstypes.ProxyStatusCodeUpdateInProgress),
		Target:  enum.Slice(awstypes.ProxyStatusCodeActive),
		Refresh: statusProxy(conn, arn),
		Timeout: timeout,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)
	if out, ok := outputRaw.(*elbproxy.GetProxyOutput); ok {
		retry.SetLastError(err, proxyStatusError(out.Status))
		return out, smarterr.NewError(err)
	}

	return nil, smarterr.NewError(err)
}

func waitProxyDeleted(ctx context.Context, conn *elbproxy.Client, arn string, timeout time.Duration) (*elbproxy.GetProxyOutput, error) {
	stateConf := &retry.StateChangeConf{
		Pending: enum.Slice(awstypes.ProxyStatusCodeActionRequired, awstypes.ProxyStatusCodeActive, awstypes.ProxyStatusCodeDeleteInProgress),
		Target:  []string{},
		Refresh: statusProxy(conn, arn),
		Timeout: timeout,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)
	if out, ok := outputRaw.(*elbproxy.GetProxyOutput); ok {
		retry.SetLastError(err, proxyStatusError(out.Status))
		return out, smarterr.NewError(err)
	}

	return nil, smarterr.NewError(err)
}

func waitProxyUpdateCompleted(ctx context.Context, conn *elbproxy.Client, proxyARN, updateID string, timeout time.Duration) (*elbproxy.GetProxyUpdateOutput, error) {
	stateConf := &retry.StateChangeConf{
		Pending: enum.Slice(awstypes.ProxyUpdatePropagationStatusInProgress),
		Target:  enum.Slice(awstypes.ProxyUpdatePropagationStatusComplete),
		Refresh: statusProxyUpdate(conn, proxyARN, updateID),
		Timeout: timeout,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)
	if out, ok := outputRaw.(*elbproxy.GetProxyUpdateOutput); ok {
		if err != nil {
			retry.SetLastError(err, proxyUpdateStateError(out.State))
			return out, smarterr.NewError(err)
		}

		// An update that propagated must still have passed validation.
		if out.State.ValidationStatus == awstypes.ProxyUpdateValidationStatusInvalid {
			return out, smarterr.NewError(fmt.Errorf("proxy update (%s) is %s: %w", updateID, out.State.ValidationStatus, proxyUpdateStateError(out.State)))
		}

		return out, nil
	}

	return nil, smarterr.NewError(err)
}

func waitCertificateAssociationActive(ctx context.Context, conn *elbproxy.Client, proxyARN, certificateARN string, timeout time.Duration) (*awstypes.CertificateAssociation, error) {
	stateConf := &retry.StateChangeConf{
		Pending: enum.Slice(awstypes.CertificateAssociationStatusCodeAssociateInProgress),
		Target:  enum.Slice(awstypes.CertificateAssociationStatusCodeActive),
		Refresh: statusCertificateAssociation(conn, proxyARN, certificateARN),
		Timeout: timeout,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)
	if out, ok := outputRaw.(*awstypes.CertificateAssociation); ok {
		retry.SetLastError(err, certificateAssociationStatusError(out.Status))
		return out, smarterr.NewError(err)
	}

	return nil, smarterr.NewError(err)
}

func waitCertificateAssociationDeleted(ctx context.Context, conn *elbproxy.Client, proxyARN, certificateARN string, timeout time.Duration) (*awstypes.CertificateAssociation, error) {
	stateConf := &retry.StateChangeConf{
		Pending: enum.Slice(awstypes.CertificateAssociationStatusCodeActive, awstypes.CertificateAssociationStatusCodeDisassociateInProgress),
		Target:  []string{},
		Refresh: statusCertificateAssociation(conn, proxyARN, certificateARN),
		Timeout: timeout,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)
	if out, ok := outputRaw.(*awstypes.CertificateAssociation); ok {
		retry.SetLastError(err, certificateAssociationStatusError(out.Status))
		return out, smarterr.NewError(err)
	}

	return nil, smarterr.NewError(err)
}

func proxyUpdateStateError(state *awstypes.ProxyUpdateState) error {
	if state == nil {
		return nil
	}

	reasons := make([]error, 0, len(state.Reasons))
	for _, reason := range state.Reasons {
		reasons = append(reasons, errors.New(reason))
	}

	return errors.Join(reasons...)
}

func proxyStatusError(status *awstypes.ProxyStatus) error {
	if status == nil {
		return nil
	}

	reasons := make([]error, 0, len(status.Reasons))
	for _, reason := range status.Reasons {
		reasons = append(reasons, fmt.Errorf("%s: %s (%s)", aws.ToString(reason.Code), aws.ToString(reason.Message), aws.ToString(reason.Target)))
	}

	return errors.Join(reasons...)
}

func certificateAssociationStatusError(status *awstypes.CertificateAssociationStatus) error {
	if status == nil {
		return nil
	}

	reasons := make([]error, 0, len(status.Reasons))
	for _, reason := range status.Reasons {
		reasons = append(reasons, fmt.Errorf("%s: %s", aws.ToString(reason.Code), aws.ToString(reason.Message)))
	}

	return errors.Join(reasons...)
}

func statusProxy(conn *elbproxy.Client, arn string) retry.StateRefreshFunc {
	return func(ctx context.Context) (any, string, error) {
		out, err := findProxyByARN(ctx, conn, arn)
		if retry.NotFound(err) {
			return nil, "", nil
		}
		if err != nil {
			return nil, "", smarterr.NewError(err)
		}

		return out, string(out.Status.Code), nil
	}
}

func statusProxyUpdate(conn *elbproxy.Client, proxyARN, updateID string) retry.StateRefreshFunc {
	return func(ctx context.Context) (any, string, error) {
		out, err := findProxyUpdateByTwoPartKey(ctx, conn, proxyARN, updateID)
		if retry.NotFound(err) {
			return nil, "", nil
		}
		if err != nil {
			return nil, "", smarterr.NewError(err)
		}

		return out, string(out.State.PropagationStatus), nil
	}
}

func statusCertificateAssociation(conn *elbproxy.Client, proxyARN, certificateARN string) retry.StateRefreshFunc {
	return func(ctx context.Context) (any, string, error) {
		out, err := findCertificateAssociationByTwoPartKey(ctx, conn, proxyARN, certificateARN)
		if retry.NotFound(err) {
			return nil, "", nil
		}
		if err != nil {
			return nil, "", smarterr.NewError(err)
		}

		return out, string(out.Status.Code), nil
	}
}

func findProxyByARN(ctx context.Context, conn *elbproxy.Client, arn string) (*elbproxy.GetProxyOutput, error) {
	input := elbproxy.GetProxyInput{
		ProxyIdentifier: aws.String(arn),
	}

	out, err := conn.GetProxy(ctx, &input)
	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return nil, smarterr.NewError(&retry.NotFoundError{
			LastError: err,
		})
	}
	if err != nil {
		return nil, smarterr.NewError(err)
	}

	if out == nil || out.Status == nil {
		return nil, smarterr.NewError(tfresource.NewEmptyResultError())
	}

	if out.Status.Code == awstypes.ProxyStatusCodeDeleted {
		return nil, smarterr.NewError(&retry.NotFoundError{
			Message: string(out.Status.Code),
		})
	}

	return out, nil
}

func findProxyAttributesByARN(ctx context.Context, conn *elbproxy.Client, arn string) (map[string]string, error) {
	input := elbproxy.GetProxyAttributesInput{
		ProxyIdentifier: aws.String(arn),
	}

	out, err := conn.GetProxyAttributes(ctx, &input)
	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return nil, smarterr.NewError(&retry.NotFoundError{
			LastError: err,
		})
	}
	if err != nil {
		return nil, smarterr.NewError(err)
	}

	if out == nil {
		return nil, smarterr.NewError(tfresource.NewEmptyResultError())
	}

	attributes := make(map[string]string, len(out.Attributes))
	for _, v := range out.Attributes {
		attributes[aws.ToString(v.Key)] = aws.ToString(v.Value)
	}

	return attributes, nil
}

func findProxyConfigurationContents(ctx context.Context, conn *elbproxy.Client, arn string, includeFile, includeArchive bool) (*elbproxy.GetProxyConfigurationContentsOutput, error) {
	input := elbproxy.GetProxyConfigurationContentsInput{
		IncludeConfigArchive: aws.Bool(includeArchive),
		IncludeConfigFile:    aws.Bool(includeFile),
		ProxyIdentifier:      aws.String(arn),
	}

	out, err := conn.GetProxyConfigurationContents(ctx, &input)
	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return nil, smarterr.NewError(&retry.NotFoundError{
			LastError: err,
		})
	}
	if err != nil {
		return nil, smarterr.NewError(err)
	}

	if out == nil {
		return nil, smarterr.NewError(tfresource.NewEmptyResultError())
	}

	return out, nil
}

func findProxyUpdateByTwoPartKey(ctx context.Context, conn *elbproxy.Client, proxyARN, updateID string) (*elbproxy.GetProxyUpdateOutput, error) {
	input := elbproxy.GetProxyUpdateInput{
		ProxyIdentifier:  aws.String(proxyARN),
		UpdateIdentifier: aws.String(updateID),
	}

	out, err := conn.GetProxyUpdate(ctx, &input)
	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return nil, smarterr.NewError(&retry.NotFoundError{
			LastError: err,
		})
	}
	if err != nil {
		return nil, smarterr.NewError(err)
	}

	if out == nil || out.State == nil {
		return nil, smarterr.NewError(tfresource.NewEmptyResultError())
	}

	return out, nil
}

// findCertificateARNsByProxyARN returns the certificates that are associated, or being associated, with a proxy.
func findCertificateARNsByProxyARN(ctx context.Context, conn *elbproxy.Client, proxyARN string) ([]string, error) {
	associations, err := findCertificateAssociationsByProxyARN(ctx, conn, proxyARN)
	if err != nil {
		return nil, err
	}

	var arns []string
	for _, v := range associations {
		switch v.Status.Code {
		case awstypes.CertificateAssociationStatusCodeActive, awstypes.CertificateAssociationStatusCodeAssociateInProgress:
			arns = append(arns, aws.ToString(v.CertificateArn))
		}
	}

	return arns, nil
}

func findCertificateAssociationByTwoPartKey(ctx context.Context, conn *elbproxy.Client, proxyARN, certificateARN string) (*awstypes.CertificateAssociation, error) {
	associations, err := findCertificateAssociationsByProxyARN(ctx, conn, proxyARN)
	if err != nil {
		return nil, err
	}

	for _, v := range associations {
		if aws.ToString(v.CertificateArn) != certificateARN {
			continue
		}

		if v.Status.Code == awstypes.CertificateAssociationStatusCodeDisassociated {
			return nil, smarterr.NewError(&retry.NotFoundError{
				Message: string(v.Status.Code),
			})
		}

		return &v, nil
	}

	return nil, smarterr.NewError(&retry.NotFoundError{})
}

func findCertificateAssociationsByProxyARN(ctx context.Context, conn *elbproxy.Client, proxyARN string) ([]awstypes.CertificateAssociation, error) {
	input := elbproxy.ListCertificateAssociationsInput{
		ProxyIdentifier: aws.String(proxyARN),
	}
	var associations []awstypes.CertificateAssociation

	pages := elbproxy.NewListCertificateAssociationsPaginator(conn, &input)
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if errs.IsA[*awstypes.ResourceNotFoundException](err) {
			return nil, smarterr.NewError(&retry.NotFoundError{
				LastError: err,
			})
		}
		if err != nil {
			return nil, smarterr.NewError(err)
		}

		for _, v := range page.Items {
			if v.Status != nil {
				associations = append(associations, v)
			}
		}
	}

	return associations, nil
}

type proxyResourceModel struct {
	framework.WithRegionModel
	ARN                         types.String                                               `tfsdk:"arn"`
	CertificateARNs             fwtypes.SetOfARN                                           `tfsdk:"certificate_arns" autoflex:"-"`
	Configuration               fwtypes.ListNestedObjectValueOf[configurationModel]        `tfsdk:"configuration" autoflex:"-"`
	CreatedAt                   timetypes.RFC3339                                          `tfsdk:"created_at"`
	CustomerKMSKeyARN           fwtypes.ARN                                                `tfsdk:"customer_kms_key_arn"`
	DDoSProtectionSynCookieMode types.String                                               `tfsdk:"ddos_protection_syn_cookie_mode" autoflex:"-"`
	DeletionProtectionEnabled   types.Bool                                                 `tfsdk:"deletion_protection_enabled" autoflex:"-"`
	DNSName                     types.String                                               `tfsdk:"dns_name"`
	EnvoyComponentLogLevel      types.String                                               `tfsdk:"envoy_component_log_level" autoflex:"-"`
	EnvoyLogLevel               types.String                                               `tfsdk:"envoy_log_level" autoflex:"-"`
	Name                        types.String                                               `tfsdk:"name"`
	NetworkConfiguration        fwtypes.ListNestedObjectValueOf[networkConfigurationModel] `tfsdk:"network_configuration" autoflex:"-"`
	ProxyVersion                types.String                                               `tfsdk:"proxy_version"`
	RoleARN                     fwtypes.ARN                                                `tfsdk:"role_arn"`
	Status                      fwtypes.StringEnum[awstypes.ProxyStatusCode]               `tfsdk:"status" autoflex:"-"`
	Tags                        tftags.Map                                                 `tfsdk:"tags"`
	TagsAll                     tftags.Map                                                 `tfsdk:"tags_all"`
	Timeouts                    timeouts.Value                                             `tfsdk:"timeouts"`
	Type                        fwtypes.StringEnum[awstypes.ProxyType]                     `tfsdk:"type"`
	WAFFailOpenEnabled          types.Bool                                                 `tfsdk:"waf_fail_open_enabled" autoflex:"-"`
}

// attributeValues returns the proxy attributes in the form UpdateProxyAttributes accepts.
// A null envoy_component_log_level maps to the empty service default.
func (m proxyResourceModel) attributeValues() map[string]string {
	return map[string]string{
		attributeKeyDDoSProtectionSynCookieMode: m.DDoSProtectionSynCookieMode.ValueString(),
		attributeKeyDeletionProtectionEnabled:   strconv.FormatBool(m.DeletionProtectionEnabled.ValueBool()),
		attributeKeyEnvoyComponentLogLevel:      m.EnvoyComponentLogLevel.ValueString(),
		attributeKeyEnvoyLogLevel:               m.EnvoyLogLevel.ValueString(),
		attributeKeyWAFFailOpenEnabled:          strconv.FormatBool(m.WAFFailOpenEnabled.ValueBool()),
	}
}

func (m *proxyResourceModel) setAttributeValues(attributes map[string]string) error {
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

type configurationModel struct {
	ArchiveBase64 types.String `tfsdk:"archive_base64"`
	File          types.String `tfsdk:"file"`
}

type networkConfigurationModel struct {
	IPv4Addressability fwtypes.StringEnum[awstypes.ProxyIpv4Addressability] `tfsdk:"ipv4_addressability"`
	IPv6Addressability fwtypes.StringEnum[awstypes.ProxyIpv6Addressability] `tfsdk:"ipv6_addressability"`
	SecurityGroupIDs   fwtypes.SetOfString                                  `tfsdk:"security_group_ids"`
	SubnetIDs          fwtypes.SetOfString                                  `tfsdk:"subnet_ids"`
	VPCID              types.String                                         `tfsdk:"vpc_id"`
}

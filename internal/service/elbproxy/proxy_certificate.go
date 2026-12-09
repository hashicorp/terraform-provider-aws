// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package elbproxy

import (
	"context"
	"time"

	awstypes "github.com/aws/aws-sdk-go-v2/service/elbproxy/types"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/fwdiag"
	intflex "github.com/hashicorp/terraform-provider-aws/internal/flex"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	inttypes "github.com/hashicorp/terraform-provider-aws/internal/types"
	"github.com/hashicorp/terraform-provider-aws/names"
)

const resNameProxyCertificate = "Proxy Certificate"

// @FrameworkResource("aws_elbproxy_proxy_certificate", name="Proxy Certificate")
// @IdentityAttribute("proxy_arn")
// @IdentityAttribute("certificate_arn")
// @ImportIDHandler("proxyCertificateImportID")
// @Testing(existsType="github.com/aws/aws-sdk-go-v2/service/elbproxy/types;awstypes;awstypes.CertificateAssociation")
// @Testing(preCheck="testAccPreCheck")
// @Testing(hasNoPreExistingResource=true)
// @Testing(tlsKey=true)
// @Testing(importStateIdFunc="testAccProxyCertificateImportStateIDFunc")
// @Testing(importStateIdAttribute="certificate_arn")
func newProxyCertificateResource(_ context.Context) (resource.ResourceWithConfigure, error) {
	r := &proxyCertificateResource{}

	r.SetDefaultCreateTimeout(10 * time.Minute)
	r.SetDefaultDeleteTimeout(10 * time.Minute)

	return r, nil
}

type proxyCertificateResource struct {
	framework.ResourceWithModel[proxyCertificateResourceModel]
	framework.WithNoUpdate
	framework.WithTimeouts
	framework.WithImportByIdentity
}

func (r *proxyCertificateResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			names.AttrCertificateARN: schema.StringAttribute{
				CustomType: fwtypes.ARNType,
				Required:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			names.AttrCreatedAt: schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true,
			},
			"proxy_arn": schema.StringAttribute{
				CustomType: fwtypes.ARNType,
				Required:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			names.AttrStatus: schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.CertificateAssociationStatusCode](),
				Computed:   true,
			},
		},
		Blocks: map[string]schema.Block{
			names.AttrTimeouts: timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Delete: true,
			}),
		},
	}
}

func (r *proxyCertificateResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	conn := r.Meta().ELBProxyClient(ctx)

	var plan proxyCertificateResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	proxyARN, certificateARN := fwflex.StringValueFromFramework(ctx, plan.ProxyARN), fwflex.StringValueFromFramework(ctx, plan.CertificateARN)
	id := proxyCertificateCreateResourceID(proxyARN, certificateARN)
	if err := associateCertificate(ctx, conn, proxyARN, certificateARN, r.CreateTimeout(ctx, plan.Timeouts)); err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}

	association, err := findCertificateAssociationByTwoPartKey(ctx, conn, proxyARN, certificateARN)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, flattenCertificateAssociation(ctx, association, &plan), smerr.ID, id)
	if resp.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, plan), smerr.ID, id)
}

func (r *proxyCertificateResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	conn := r.Meta().ELBProxyClient(ctx)

	var state proxyCertificateResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	proxyARN, certificateARN := fwflex.StringValueFromFramework(ctx, state.ProxyARN), fwflex.StringValueFromFramework(ctx, state.CertificateARN)
	id := proxyCertificateCreateResourceID(proxyARN, certificateARN)
	association, err := findCertificateAssociationByTwoPartKey(ctx, conn, proxyARN, certificateARN)
	if retry.NotFound(err) {
		resp.Diagnostics.Append(fwdiag.NewResourceNotFoundWarningDiagnostic(err))
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, flattenCertificateAssociation(ctx, association, &state), smerr.ID, id)
	if resp.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &state), smerr.ID, id)
}

func (r *proxyCertificateResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	conn := r.Meta().ELBProxyClient(ctx)

	var state proxyCertificateResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	// disassociateCertificate treats ResourceNotFoundException (proxy or association already gone) as success.
	proxyARN, certificateARN := fwflex.StringValueFromFramework(ctx, state.ProxyARN), fwflex.StringValueFromFramework(ctx, state.CertificateARN)
	if err := disassociateCertificate(ctx, conn, proxyARN, certificateARN, r.DeleteTimeout(ctx, state.Timeouts)); err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, proxyCertificateCreateResourceID(proxyARN, certificateARN))
		return
	}
}

func flattenCertificateAssociation(ctx context.Context, association *awstypes.CertificateAssociation, data *proxyCertificateResourceModel) diag.Diagnostics { // nosemgrep:ci.semgrep.framework.manual-flattener-functions
	diags := fwflex.Flatten(ctx, association, data)
	if diags.HasError() {
		return diags
	}

	if association.Status != nil {
		data.Status = fwtypes.StringEnumValue(association.Status.Code)
	}

	return diags
}

const proxyCertificateResourceIDPartCount = 2

func proxyCertificateCreateResourceID(proxyARN, certificateARN string) string {
	id, _ := intflex.FlattenResourceId([]string{proxyARN, certificateARN}, proxyCertificateResourceIDPartCount, false)
	return id
}

var _ inttypes.ImportIDParser = proxyCertificateImportID{}

type proxyCertificateImportID struct{}

func (proxyCertificateImportID) Parse(id string) (string, map[string]any, error) {
	parts, err := intflex.ExpandResourceId(id, proxyCertificateResourceIDPartCount, false)
	if err != nil {
		return "", nil, err
	}

	result := map[string]any{
		"proxy_arn":              parts[0],
		names.AttrCertificateARN: parts[1],
	}

	return id, result, nil
}

type proxyCertificateResourceModel struct {
	framework.WithRegionModel
	CertificateARN fwtypes.ARN                                                   `tfsdk:"certificate_arn"`
	CreatedAt      timetypes.RFC3339                                             `tfsdk:"created_at"`
	ProxyARN       fwtypes.ARN                                                   `tfsdk:"proxy_arn"`
	Status         fwtypes.StringEnum[awstypes.CertificateAssociationStatusCode] `tfsdk:"status" autoflex:"-"`
	Timeouts       timeouts.Value                                                `tfsdk:"timeouts"`
}

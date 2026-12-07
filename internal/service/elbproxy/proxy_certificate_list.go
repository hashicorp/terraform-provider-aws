// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package elbproxy

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	awstypes "github.com/aws/aws-sdk-go-v2/service/elbproxy/types"
	"github.com/hashicorp/terraform-plugin-framework/list"
	listschema "github.com/hashicorp/terraform-plugin-framework/list/schema"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/logging"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkListResource("aws_elbproxy_proxy_certificate")
func newProxyCertificateResourceAsListResource() list.ListResourceWithConfigure {
	return &proxyCertificateListResource{}
}

var _ list.ListResource = &proxyCertificateListResource{}

type proxyCertificateListResource struct {
	proxyCertificateResource
	framework.WithList
}

type proxyCertificateListModel struct {
	framework.WithRegionModel
	ProxyARN fwtypes.ARN `tfsdk:"proxy_arn"`
}

func (l *proxyCertificateListResource) ListResourceConfigSchema(ctx context.Context, request list.ListResourceSchemaRequest, response *list.ListResourceSchemaResponse) {
	response.Schema = listschema.Schema{
		Attributes: map[string]listschema.Attribute{
			"proxy_arn": listschema.StringAttribute{
				CustomType:  fwtypes.ARNType,
				Required:    true,
				Description: "ARN of the proxy whose certificate associations are listed.",
			},
		},
	}
}

func (l *proxyCertificateListResource) List(ctx context.Context, request list.ListRequest, stream *list.ListResultsStream) {
	var query proxyCertificateListModel
	if diags := request.Config.Get(ctx, &query); diags.HasError() {
		stream.Results = list.ListResultsStreamDiagnostics(diags)
		return
	}

	conn := l.Meta().ELBProxyClient(ctx)
	proxyARN := fwflex.StringValueFromFramework(ctx, query.ProxyARN)
	ctx = tflog.SetField(ctx, logging.ResourceAttributeKey("proxy_arn"), proxyARN)

	stream.Results = func(yield func(list.ListResult) bool) {
		associations, err := findCertificateAssociationsByProxyARN(ctx, conn, proxyARN)
		if err != nil {
			yield(smerr.NewListResultError(ctx, err, smerr.ID, proxyARN))
			return
		}

		for _, item := range associations {
			if item.Status.Code == awstypes.CertificateAssociationStatusCodeDisassociated {
				continue
			}

			certificateARN := aws.ToString(item.CertificateArn)
			ctx := tflog.SetField(ctx, logging.ResourceAttributeKey(names.AttrCertificateARN), certificateARN)

			result := request.NewListResult(ctx)

			var data proxyCertificateResourceModel
			l.SetResult(ctx, l.Meta(), request.IncludeResource, &data, &result, func() {
				smerr.AddEnrich(ctx, &result.Diagnostics, flattenCertificateAssociation(ctx, &item, &data), smerr.ID, proxyCertificateCreateResourceID(proxyARN, certificateARN))
				if result.Diagnostics.HasError() {
					return
				}
				data.ProxyARN = query.ProxyARN

				result.DisplayName = certificateARN
			})

			if result.Diagnostics.HasError() {
				yield(list.ListResult{Diagnostics: result.Diagnostics})
				return
			}

			if !yield(result) {
				return
			}
		}
	}
}

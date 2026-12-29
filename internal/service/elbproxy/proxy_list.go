// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package elbproxy

import (
	"context"
	"iter"

	"github.com/YakDriver/smarterr"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/elbproxy"
	awstypes "github.com/aws/aws-sdk-go-v2/service/elbproxy/types"
	"github.com/hashicorp/terraform-plugin-framework/list"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	tfiter "github.com/hashicorp/terraform-provider-aws/internal/iter"
	"github.com/hashicorp/terraform-provider-aws/internal/logging"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkListResource("aws_elbproxy_proxy")
func newProxyResourceAsListResource() list.ListResourceWithConfigure {
	return &proxyListResource{}
}

var _ list.ListResource = &proxyListResource{}

type proxyListResource struct {
	proxyResource
	framework.WithList
}

func (l *proxyListResource) List(ctx context.Context, request list.ListRequest, stream *list.ListResultsStream) {
	conn := l.Meta().ELBProxyClient(ctx)

	stream.Results = func(yield func(list.ListResult) bool) {
		var input elbproxy.ListProxiesInput
		for item, err := range listProxies(ctx, conn, &input) {
			if err != nil {
				yield(smerr.NewListResultError(ctx, err))
				return
			}

			if item.Status != nil && item.Status.Code == awstypes.ProxyStatusCodeDeleted {
				continue
			}

			arn := aws.ToString(item.Arn)
			ctx := tflog.SetField(ctx, logging.ResourceAttributeKey(names.AttrARN), arn)

			var proxy *elbproxy.GetProxyOutput
			if request.IncludeResource {
				var err error
				proxy, err = findProxyByARN(ctx, conn, arn)
				if retry.NotFound(err) {
					continue
				}
				if err != nil {
					yield(smerr.NewListResultError(ctx, err, smerr.ID, arn))
					return
				}
			}

			result := request.NewListResult(ctx)

			var data proxyResourceModel
			l.SetResult(ctx, l.Meta(), request.IncludeResource, &data, &result, func() {
				data.ARN = fwflex.StringValueToFramework(ctx, arn)

				if request.IncludeResource {
					smerr.AddEnrich(ctx, &result.Diagnostics, l.flatten(ctx, conn, proxy, &data), smerr.ID, arn)
					if result.Diagnostics.HasError() {
						return
					}
				}

				result.DisplayName = aws.ToString(item.Name)
			})

			if result.Diagnostics.HasError() {
				// The proxy can be deleted after it is listed, which fails reading its configuration, attributes or tags.
				if request.IncludeResource {
					if _, err := findProxyByARN(ctx, conn, arn); retry.NotFound(err) {
						continue
					}
				}

				yield(list.ListResult{Diagnostics: result.Diagnostics})
				return
			}

			if !yield(result) {
				return
			}
		}
	}
}

func listProxies(ctx context.Context, conn *elbproxy.Client, input *elbproxy.ListProxiesInput) iter.Seq2[awstypes.ProxySummary, error] {
	return tfiter.ConcatValuesWithError(listProxyPages(ctx, conn, input))
}

func listProxyPages(ctx context.Context, conn *elbproxy.Client, input *elbproxy.ListProxiesInput) iter.Seq2[[]awstypes.ProxySummary, error] {
	return func(yield func([]awstypes.ProxySummary, error) bool) {
		pages := elbproxy.NewListProxiesPaginator(conn, input)
		for pages.HasMorePages() {
			page, err := pages.NextPage(ctx)
			if err != nil {
				yield(nil, smarterr.NewError(err))
				return
			}

			if !yield(page.Items, nil) {
				return
			}
		}
	}
}

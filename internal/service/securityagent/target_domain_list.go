// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package securityagent

import (
	"context"
	"iter"

	"github.com/YakDriver/smarterr"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/securityagent"
	awstypes "github.com/aws/aws-sdk-go-v2/service/securityagent/types"
	"github.com/hashicorp/terraform-plugin-framework/list"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	"github.com/hashicorp/terraform-provider-aws/internal/logging"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
)

// @FrameworkListResource("aws_securityagent_target_domain")
func newTargetDomainResourceAsListResource() list.ListResourceWithConfigure {
	return &targetDomainListResource{}
}

var _ list.ListResource = &targetDomainListResource{}

type targetDomainListResource struct {
	targetDomainResource
	framework.WithList
}

func (l *targetDomainListResource) List(ctx context.Context, request list.ListRequest, stream *list.ListResultsStream) {
	conn := l.Meta().SecurityAgentClient(ctx)

	stream.Results = func(yield func(list.ListResult) bool) {
		var input securityagent.ListTargetDomainsInput
		for item, err := range listTargetDomains(ctx, conn, &input) {
			if err != nil {
				yield(smerr.NewListResultError(ctx, err))
				return
			}
			id := aws.ToString(item.TargetDomainId)
			ctx := tflog.SetField(ctx, logging.ResourceAttributeKey("target_domain_id"), id)

			// The list call returns only a summary, so read the full resource when asked to include it.
			var output *awstypes.TargetDomain
			if request.IncludeResource {
				output, err = findTargetDomainByID(ctx, conn, id)
				if retry.NotFound(err) {
					continue
				}
				if err != nil {
					yield(smerr.NewListResultError(ctx, err))
					return
				}
			}

			result := request.NewListResult(ctx)
			var data targetDomainResourceModel

			l.SetResult(ctx, l.Meta(), request.IncludeResource, &data, &result, func() {
				data.TargetDomainID = types.StringValue(id)
				if request.IncludeResource {
					smerr.AddEnrich(ctx, &result.Diagnostics, l.flatten(ctx, output, output.VerificationDetails, &data), smerr.ID, id)
					if result.Diagnostics.HasError() {
						return
					}
				}

				result.DisplayName = aws.ToString(item.DomainName)
			})

			if !yield(result) {
				return
			}
		}
	}
}

func listTargetDomains(ctx context.Context, conn *securityagent.Client, input *securityagent.ListTargetDomainsInput) iter.Seq2[awstypes.TargetDomainSummary, error] {
	return func(yield func(awstypes.TargetDomainSummary, error) bool) {
		pages := securityagent.NewListTargetDomainsPaginator(conn, input)
		for pages.HasMorePages() {
			page, err := pages.NextPage(ctx)
			if err != nil {
				yield(awstypes.TargetDomainSummary{}, smarterr.NewError(err))
				return
			}

			for _, item := range page.TargetDomainSummaries {
				if !yield(item, nil) {
					return
				}
			}
		}
	}
}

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
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkListResource("aws_securityagent_application")
func newApplicationResourceAsListResource() list.ListResourceWithConfigure {
	return &applicationListResource{}
}

var _ list.ListResource = &applicationListResource{}

type applicationListResource struct {
	applicationResource
	framework.WithList
}

func (l *applicationListResource) List(ctx context.Context, request list.ListRequest, stream *list.ListResultsStream) {
	conn := l.Meta().SecurityAgentClient(ctx)

	stream.Results = func(yield func(list.ListResult) bool) {
		var input securityagent.ListApplicationsInput
		for item, err := range listApplications(ctx, conn, &input) {
			if err != nil {
				yield(smerr.NewListResultError(ctx, err))
				return
			}
			id := aws.ToString(item.ApplicationId)
			ctx := tflog.SetField(ctx, logging.ResourceAttributeKey(names.AttrApplicationID), id)

			// The list call returns only a summary, so read the full resource when asked to include it.
			var output *securityagent.GetApplicationOutput
			if request.IncludeResource {
				output, err = findApplicationByID(ctx, conn, id)
				if retry.NotFound(err) {
					continue
				}
				if err != nil {
					yield(smerr.NewListResultError(ctx, err))
					return
				}
			}

			result := request.NewListResult(ctx)
			var data applicationResourceModel

			l.SetResult(ctx, l.Meta(), request.IncludeResource, &data, &result, func() {
				data.ApplicationID = types.StringValue(id)
				if request.IncludeResource {
					smerr.AddEnrich(ctx, &result.Diagnostics, l.flatten(ctx, output, &data), smerr.ID, id)
					if result.Diagnostics.HasError() {
						return
					}
				}

				result.DisplayName = aws.ToString(item.ApplicationName)
			})

			if !yield(result) {
				return
			}
		}
	}
}

func listApplications(ctx context.Context, conn *securityagent.Client, input *securityagent.ListApplicationsInput) iter.Seq2[awstypes.ApplicationSummary, error] {
	return func(yield func(awstypes.ApplicationSummary, error) bool) {
		pages := securityagent.NewListApplicationsPaginator(conn, input)
		for pages.HasMorePages() {
			page, err := pages.NextPage(ctx)
			if err != nil {
				yield(awstypes.ApplicationSummary{}, smarterr.NewError(err))
				return
			}

			for _, item := range page.ApplicationSummaries {
				if !yield(item, nil) {
					return
				}
			}
		}
	}
}

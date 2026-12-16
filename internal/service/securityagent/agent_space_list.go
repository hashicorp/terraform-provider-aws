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

// @FrameworkListResource("aws_securityagent_agent_space")
func newAgentSpaceResourceAsListResource() list.ListResourceWithConfigure {
	return &agentSpaceListResource{}
}

var _ list.ListResource = &agentSpaceListResource{}

type agentSpaceListResource struct {
	agentSpaceResource
	framework.WithList
}

func (l *agentSpaceListResource) List(ctx context.Context, request list.ListRequest, stream *list.ListResultsStream) {
	conn := l.Meta().SecurityAgentClient(ctx)

	stream.Results = func(yield func(list.ListResult) bool) {
		var input securityagent.ListAgentSpacesInput
		for item, err := range listAgentSpaces(ctx, conn, &input) {
			if err != nil {
				yield(smerr.NewListResultError(ctx, err))
				return
			}
			id := aws.ToString(item.AgentSpaceId)
			ctx := tflog.SetField(ctx, logging.ResourceAttributeKey("agent_space_id"), id)

			// The list call returns only a summary, so read the full resource when asked to include it.
			var output *awstypes.AgentSpace
			if request.IncludeResource {
				output, err = findAgentSpaceByID(ctx, conn, id)
				if retry.NotFound(err) {
					continue
				}
				if err != nil {
					yield(smerr.NewListResultError(ctx, err))
					return
				}
			}

			result := request.NewListResult(ctx)
			var data agentSpaceResourceModel

			l.SetResult(ctx, l.Meta(), request.IncludeResource, &data, &result, func() {
				data.AgentSpaceID = types.StringValue(id)
				if request.IncludeResource {
					smerr.AddEnrich(ctx, &result.Diagnostics, l.flatten(ctx, output, &data), smerr.ID, id)
					if result.Diagnostics.HasError() {
						return
					}
				}

				result.DisplayName = aws.ToString(item.Name)
			})

			if !yield(result) {
				return
			}
		}
	}
}

func listAgentSpaces(ctx context.Context, conn *securityagent.Client, input *securityagent.ListAgentSpacesInput) iter.Seq2[awstypes.AgentSpaceSummary, error] {
	return func(yield func(awstypes.AgentSpaceSummary, error) bool) {
		pages := securityagent.NewListAgentSpacesPaginator(conn, input)
		for pages.HasMorePages() {
			page, err := pages.NextPage(ctx)
			if err != nil {
				yield(awstypes.AgentSpaceSummary{}, smarterr.NewError(err))
				return
			}

			for _, item := range page.AgentSpaceSummaries {
				if !yield(item, nil) {
					return
				}
			}
		}
	}
}

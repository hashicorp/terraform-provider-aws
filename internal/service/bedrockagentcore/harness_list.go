// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package bedrockagentcore

import (
	"context"
	"fmt"
	"iter"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/bedrockagentcorecontrol"
	awstypes "github.com/aws/aws-sdk-go-v2/service/bedrockagentcorecontrol/types"
	"github.com/hashicorp/terraform-plugin-framework/list"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/fwdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	tfiter "github.com/hashicorp/terraform-provider-aws/internal/iter"
	"github.com/hashicorp/terraform-provider-aws/internal/logging"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkListResource("aws_bedrockagentcore_harness")
func newHarnessResourceAsListResource() list.ListResourceWithConfigure {
	return &harnessListResource{}
}

var _ list.ListResource = &harnessListResource{}

type harnessListResource struct {
	harnessResource
	framework.WithList
}

func (l *harnessListResource) List(ctx context.Context, request list.ListRequest, stream *list.ListResultsStream) {
	conn := l.Meta().BedrockAgentCoreClient(ctx)

	stream.Results = func(yield func(list.ListResult) bool) {
		var input bedrockagentcorecontrol.ListHarnessesInput
		for item, err := range listHarnesses(ctx, conn, &input) {
			if err != nil {
				result := fwdiag.NewListResultErrorDiagnostic(err)
				yield(result)
				return
			}

			arn := aws.ToString(item.Arn)
			ctx := tflog.SetField(ctx, logging.ResourceAttributeKey(names.AttrARN), arn)

			harnessID := aws.ToString(item.HarnessId)
			var output *awstypes.Harness
			if request.IncludeResource {
				var err error
				output, err = findHarnessByID(ctx, conn, harnessID)
				if retry.NotFound(err) {
					continue
				}
				if err != nil {
					yield(fwdiag.NewListResultErrorDiagnostic(err))
					return
				}
			}

			result := request.NewListResult(ctx)

			var data harnessResourceModel
			l.SetResult(ctx, l.Meta(), request.IncludeResource, &data, &result, func() {
				if request.IncludeResource {
					smerr.AddEnrich(ctx, &result.Diagnostics, l.flatten(ctx, output, &data, true, true))
					if result.Diagnostics.HasError() {
						return
					}
				} else {
					data.HarnessID = fwflex.StringValueToFramework(ctx, harnessID)
				}

				result.DisplayName = aws.ToString(item.HarnessName)
			})

			if !yield(result) {
				return
			}
		}
	}
}

func listHarnesses(ctx context.Context, conn *bedrockagentcorecontrol.Client, input *bedrockagentcorecontrol.ListHarnessesInput) iter.Seq2[*awstypes.HarnessSummary, error] {
	return tfiter.ConcatValuePointersWithError(listHarnessPages(ctx, conn, input))
}

func listHarnessPages(ctx context.Context, conn *bedrockagentcorecontrol.Client, input *bedrockagentcorecontrol.ListHarnessesInput) iter.Seq2[[]awstypes.HarnessSummary, error] {
	return func(yield func([]awstypes.HarnessSummary, error) bool) {
		pages := bedrockagentcorecontrol.NewListHarnessesPaginator(conn, input)
		for pages.HasMorePages() {
			page, err := pages.NextPage(ctx)
			if err != nil {
				yield(nil, fmt.Errorf("listing Bedrock AgentCore Harnesses: %w", err))
				return
			}

			if !yield(page.Harnesses, nil) {
				return
			}
		}
	}
}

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

// Function annotations are used for list resource registration to the Provider. DO NOT EDIT.
// @FrameworkListResource("aws_bedrockagentcore_evaluator")
func newEvaluatorResourceAsListResource() list.ListResourceWithConfigure {
	return &evaluatorListResource{}
}

var _ list.ListResource = &evaluatorListResource{}

type evaluatorListResource struct {
	evaluatorResource
	framework.WithList
}

func (l *evaluatorListResource) List(ctx context.Context, request list.ListRequest, stream *list.ListResultsStream) {
	conn := l.Meta().BedrockAgentCoreClient(ctx)

	stream.Results = func(yield func(list.ListResult) bool) {
		var input bedrockagentcorecontrol.ListEvaluatorsInput

		for item, err := range listEvaluators(ctx, conn, &input) {
			if err != nil {
				result := fwdiag.NewListResultErrorDiagnostic(err)
				yield(result)
				return
			}

			if item.EvaluatorType == awstypes.EvaluatorTypeBuiltin || item.EvaluatorType == awstypes.EvaluatorTypeThirdParty {
				// Skip Built-in and third-party evaluators
				continue
			}

			arn := aws.ToString(item.EvaluatorArn)
			ctx := tflog.SetField(ctx, logging.ResourceAttributeKey(names.AttrARN), arn)

			var output *bedrockagentcorecontrol.GetEvaluatorOutput
			if request.IncludeResource {
				var err error
				output, err = findEvaluatorByID(ctx, conn, aws.ToString(item.EvaluatorId))
				if retry.NotFound(err) {
					continue
				}
				if err != nil {
					yield(fwdiag.NewListResultErrorDiagnostic(err))
					return
				}
			}

			result := request.NewListResult(ctx)

			var data evaluatorResourceModel
			l.SetResult(ctx, l.Meta(), request.IncludeResource, &data, &result, func() {
				if request.IncludeResource {
					smerr.AddEnrich(ctx, &result.Diagnostics, fwflex.Flatten(ctx, output, &data))
				} else {
					data.EvaluatorID = fwflex.StringToFramework(ctx, item.EvaluatorId)
				}
				if result.Diagnostics.HasError() {
					return
				}

				result.DisplayName = aws.ToString(item.EvaluatorName)
			})

			if !yield(result) {
				return
			}
		}
	}
}

func listEvaluators(ctx context.Context, conn *bedrockagentcorecontrol.Client, input *bedrockagentcorecontrol.ListEvaluatorsInput) iter.Seq2[*awstypes.EvaluatorSummary, error] {
	return tfiter.ConcatValuePointersWithError(listEvaluatorPages(ctx, conn, input))
}

func listEvaluatorPages(ctx context.Context, conn *bedrockagentcorecontrol.Client, input *bedrockagentcorecontrol.ListEvaluatorsInput) iter.Seq2[[]awstypes.EvaluatorSummary, error] {
	return func(yield func([]awstypes.EvaluatorSummary, error) bool) {
		pages := bedrockagentcorecontrol.NewListEvaluatorsPaginator(conn, input)
		for pages.HasMorePages() {
			page, err := pages.NextPage(ctx)
			if err != nil {
				yield(nil, fmt.Errorf("listing Bedrock AgentCore Evaluators: %w", err))
				return
			}

			if !yield(page.Evaluators, nil) {
				return
			}
		}
	}
}

// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package continuum

import (
	"context"
	"iter"

	"github.com/YakDriver/smarterr"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/continuum"
	awstypes "github.com/aws/aws-sdk-go-v2/service/continuum/types"
	"github.com/hashicorp/terraform-plugin-framework/list"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	tfiter "github.com/hashicorp/terraform-provider-aws/internal/iter"
	"github.com/hashicorp/terraform-provider-aws/internal/logging"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
)

// @FrameworkListResource("aws_continuum_collector")
func newCollectorResourceAsListResource() list.ListResourceWithConfigure {
	return &collectorListResource{}
}

var _ list.ListResource = &collectorListResource{}

type collectorListResource struct {
	collectorResource
	framework.WithList
}

func (l *collectorListResource) List(ctx context.Context, request list.ListRequest, stream *list.ListResultsStream) {
	conn := l.Meta().ContinuumClient(ctx)

	tflog.Info(ctx, "Listing Continuum Collectors")

	stream.Results = func(yield func(list.ListResult) bool) {
		var input continuum.ListCollectorsInput
		for item, err := range listCollectors(ctx, conn, &input) {
			if err != nil {
				yield(smerr.NewListResultError(ctx, err))
				return
			}

			id := aws.ToString(item.CollectorId)
			ctx := tflog.SetField(ctx, logging.ResourceAttributeKey("collector_id"), id)

			// The summary lacks the Config recorder ARN, update time and Kubernetes cluster role, so read the full collector.
			var output *continuum.GetCollectorOutput
			if request.IncludeResource {
				output, err = findCollectorByID(ctx, conn, id)
				if retry.NotFound(err) {
					continue
				}
				if err != nil {
					yield(smerr.NewListResultError(ctx, err))
					return
				}
			}

			result := request.NewListResult(ctx)

			var data collectorResourceModel
			l.SetResult(ctx, l.Meta(), request.IncludeResource, &data, &result, func() {
				data.CollectorID = fwflex.StringValueToFramework(ctx, id)

				if request.IncludeResource {
					smerr.AddEnrich(ctx, &result.Diagnostics, data.flatten(ctx, output, output.KubernetesClusterRoleArn), smerr.ID, id)
					if result.Diagnostics.HasError() {
						return
					}
				}

				result.DisplayName = id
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

// listCollectors iterates over the Region's collectors. ListCollectors is not paginated.
func listCollectors(ctx context.Context, conn *continuum.Client, input *continuum.ListCollectorsInput) iter.Seq2[*awstypes.CollectorSummary, error] {
	return tfiter.ConcatValuePointersWithError(listCollectorPages(ctx, conn, input))
}

func listCollectorPages(ctx context.Context, conn *continuum.Client, input *continuum.ListCollectorsInput) iter.Seq2[[]awstypes.CollectorSummary, error] {
	return func(yield func([]awstypes.CollectorSummary, error) bool) {
		output, err := conn.ListCollectors(ctx, input)
		if err != nil {
			yield(nil, smarterr.NewError(err))
			return
		}

		if !yield(output.Items, nil) {
			return
		}
	}
}

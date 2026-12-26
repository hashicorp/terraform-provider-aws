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
	listschema "github.com/hashicorp/terraform-plugin-framework/list/schema"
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

// @FrameworkListResource("aws_bedrockagentcore_registry")
func newRegistryResourceAsListResource() list.ListResourceWithConfigure {
	return &registryListResource{}
}

var _ list.ListResource = &registryListResource{}

type registryListResource struct {
	registryResource
	framework.WithList
}

func (l *registryListResource) ListResourceConfigSchema(ctx context.Context, request list.ListResourceSchemaRequest, response *list.ListResourceSchemaResponse) {
	response.Schema = listschema.Schema{
		DeprecationMessage: "This resource is deprecated and will continue to work until September 17, 2026.",
	}
}

func (l *registryListResource) List(ctx context.Context, request list.ListRequest, stream *list.ListResultsStream) {
	conn := l.Meta().BedrockAgentCoreClient(ctx)

	stream.Results = func(yield func(list.ListResult) bool) {
		var input bedrockagentcorecontrol.ListRegistriesInput
		for item, err := range listRegistries(ctx, conn, &input) {
			if err != nil {
				result := fwdiag.NewListResultErrorDiagnostic(err)
				yield(result)
				return
			}

			registryID := aws.ToString(item.RegistryId)
			ctx := tflog.SetField(ctx, logging.ResourceAttributeKey(names.AttrARN), aws.ToString(item.RegistryArn))

			var output *bedrockagentcorecontrol.GetRegistryOutput
			if request.IncludeResource {
				var err error
				output, err = findRegistryByID(ctx, conn, registryID)
				if retry.NotFound(err) {
					continue
				}
				if err != nil {
					yield(fwdiag.NewListResultErrorDiagnostic(err))
					return
				}
			}

			result := request.NewListResult(ctx)

			var data registryResourceModel
			l.SetResult(ctx, l.Meta(), request.IncludeResource, &data, &result, func() {
				if request.IncludeResource {
					smerr.AddEnrich(ctx, &result.Diagnostics, l.flatten(ctx, output, &data))
					if result.Diagnostics.HasError() {
						return
					}
				} else {
					data.RegistryID = fwflex.StringValueToFramework(ctx, registryID)
				}

				result.DisplayName = aws.ToString(item.Name)
			})

			if !yield(result) {
				return
			}
		}
	}
}

func listRegistries(ctx context.Context, conn *bedrockagentcorecontrol.Client, input *bedrockagentcorecontrol.ListRegistriesInput) iter.Seq2[*awstypes.RegistrySummary, error] {
	return tfiter.ConcatValuePointersWithError(listRegistryPages(ctx, conn, input))
}

func listRegistryPages(ctx context.Context, conn *bedrockagentcorecontrol.Client, input *bedrockagentcorecontrol.ListRegistriesInput) iter.Seq2[[]awstypes.RegistrySummary, error] {
	return func(yield func([]awstypes.RegistrySummary, error) bool) {
		pages := bedrockagentcorecontrol.NewListRegistriesPaginator(conn, input)
		for pages.HasMorePages() {
			page, err := pages.NextPage(ctx)
			if err != nil {
				yield(nil, fmt.Errorf("listing Bedrock AgentCore Registries: %w", err))
				return
			}

			if !yield(page.Registries, nil) {
				return
			}
		}
	}
}

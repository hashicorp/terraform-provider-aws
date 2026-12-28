// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package agentregistry

import (
	"context"
	"fmt"
	"iter"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/agentregistrycontrol"
	awstypes "github.com/aws/aws-sdk-go-v2/service/agentregistrycontrol/types"
	"github.com/hashicorp/terraform-plugin-framework/list"
	listschema "github.com/hashicorp/terraform-plugin-framework/list/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/fwdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	tfiter "github.com/hashicorp/terraform-provider-aws/internal/iter"
	"github.com/hashicorp/terraform-provider-aws/internal/logging"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
)

// @FrameworkListResource("aws_agentregistry_registry_record")
func newRegistryRecordResourceAsListResource() list.ListResourceWithConfigure {
	return &registryRecordListResource{}
}

var _ list.ListResource = &registryRecordListResource{}

type registryRecordListResource struct {
	registryRecordResource
	framework.WithList
}

func (l *registryRecordListResource) ListResourceConfigSchema(ctx context.Context, request list.ListResourceSchemaRequest, response *list.ListResourceSchemaResponse) {
	response.Schema = listschema.Schema{
		Attributes: map[string]listschema.Attribute{
			"registry_id": listschema.StringAttribute{
				Required: true,
			},
		},
	}
}

func (l *registryRecordListResource) List(ctx context.Context, request list.ListRequest, stream *list.ListResultsStream) {
	conn := l.Meta().AgentRegistryClient(ctx)

	var query listRegistryRecordModel
	if request.Config.Raw.IsKnown() && !request.Config.Raw.IsNull() {
		if diags := request.Config.Get(ctx, &query); diags.HasError() {
			stream.Results = list.ListResultsStreamDiagnostics(diags)
			return
		}
	}

	registryID := fwflex.StringValueFromFramework(ctx, query.RegistryID)

	tflog.Info(ctx, "Listing Resources", map[string]any{
		logging.ResourceAttributeKey("registry_id"): registryID,
	})

	stream.Results = func(yield func(list.ListResult) bool) {
		// No Filters: every record of the registry is listed. MaxResults is left to the service default.
		input := agentregistrycontrol.ListRegistryRecordsInput{
			RegistryId: aws.String(registryID),
		}
		for item, err := range listRegistryRecords(ctx, conn, &input) {
			if err != nil {
				yield(fwdiag.NewListResultErrorDiagnostic(err))
				return
			}

			recordARN := aws.ToString(item.RecordArn)
			ctx := tflog.SetField(ctx, logging.ResourceAttributeKey("record_arn"), recordARN)

			var output *agentregistrycontrol.GetRegistryRecordOutput
			if request.IncludeResource {
				var err error
				output, err = findRegistryRecordByARN(ctx, conn, recordARN)
				if retry.NotFound(err) {
					continue
				}
				if err != nil {
					yield(fwdiag.NewListResultErrorDiagnostic(err))
					return
				}
			}

			result := request.NewListResult(ctx)

			var data registryRecordResourceModel
			l.SetResult(ctx, l.Meta(), request.IncludeResource, &data, &result, func() {
				data.RecordARN = fwflex.StringValueToFramework(ctx, recordARN)
				data.RegistryID = fwflex.StringValueToFramework(ctx, registryID)

				if request.IncludeResource {
					smerr.AddEnrich(ctx, &result.Diagnostics, l.flatten(ctx, output, &data))
					if result.Diagnostics.HasError() {
						return
					}
				}

				result.DisplayName = aws.ToString(item.Name)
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

type listRegistryRecordModel struct {
	framework.WithRegionModel
	RegistryID types.String `tfsdk:"registry_id"`
}

func listRegistryRecords(ctx context.Context, conn *agentregistrycontrol.Client, input *agentregistrycontrol.ListRegistryRecordsInput) iter.Seq2[awstypes.RegistryRecordSummary, error] {
	return tfiter.ConcatValuesWithError(listRegistryRecordPages(ctx, conn, input))
}

func listRegistryRecordPages(ctx context.Context, conn *agentregistrycontrol.Client, input *agentregistrycontrol.ListRegistryRecordsInput) iter.Seq2[[]awstypes.RegistryRecordSummary, error] {
	return func(yield func([]awstypes.RegistryRecordSummary, error) bool) {
		pages := agentregistrycontrol.NewListRegistryRecordsPaginator(conn, input)
		for pages.HasMorePages() {
			page, err := pages.NextPage(ctx)
			if err != nil {
				yield(nil, fmt.Errorf("listing Agent Registry Registry Records: %w", err))
				return
			}

			if !yield(page.RegistryRecords, nil) {
				return
			}
		}
	}
}

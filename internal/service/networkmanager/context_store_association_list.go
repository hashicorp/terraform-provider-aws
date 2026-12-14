// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package networkmanager

import (
	"context"
	"fmt"
	"iter"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/networkmanager"
	awstypes "github.com/aws/aws-sdk-go-v2/service/networkmanager/types"
	"github.com/hashicorp/terraform-plugin-framework/list"
	listschema "github.com/hashicorp/terraform-plugin-framework/list/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	"github.com/hashicorp/terraform-provider-aws/internal/logging"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	inttypes "github.com/hashicorp/terraform-provider-aws/internal/types"
)

// @FrameworkListResource("aws_networkmanager_context_store_association")
func newContextStoreAssociationResourceAsListResource() list.ListResourceWithConfigure {
	return &contextStoreAssociationListResource{}
}

var _ list.ListResource = &contextStoreAssociationListResource{}

type contextStoreAssociationListResource struct {
	contextStoreAssociationResource
	framework.WithList
}

func (l *contextStoreAssociationListResource) ListResourceConfigSchema(ctx context.Context, request list.ListResourceSchemaRequest, response *list.ListResourceSchemaResponse) {
	response.Schema = listschema.Schema{
		Attributes: map[string]listschema.Attribute{
			"context_store_id": listschema.StringAttribute{
				Required:    true,
				Description: "ID of the context store whose transit gateway associations to list.",
			},
		},
	}
}

func (l *contextStoreAssociationListResource) List(ctx context.Context, request list.ListRequest, stream *list.ListResultsStream) {
	conn := l.Meta().NetworkManagerClient(ctx)

	var query listContextStoreAssociationModel
	if request.Config.Raw.IsKnown() && !request.Config.Raw.IsNull() {
		if diags := request.Config.Get(ctx, &query); diags.HasError() {
			stream.Results = smerr.ListStreamEnrich(ctx, diags)
			return
		}
	}

	contextStoreID := fwflex.StringValueFromFramework(ctx, query.ContextStoreID)
	input := networkmanager.ListContextStoreAssociationsInput{
		ContextStoreId: aws.String(contextStoreID),
	}

	ctx = tflog.SetField(ctx, logging.ResourceAttributeKey("context_store_id"), contextStoreID)

	tflog.Info(ctx, "Listing Resources")

	stream.Results = func(yield func(list.ListResult) bool) {
		for item, err := range listContextStoreAssociations(ctx, conn, &input) {
			if err != nil {
				yield(smerr.NewListResultError(ctx, err, smerr.ID, contextStoreID))
				return
			}

			// Read treats DISASSOCIATING as gone.
			if item.State == awstypes.ContextStoreAssociationStateDisassociating {
				continue
			}

			transitGatewayARN := aws.ToString(item.TransitGatewayArn)
			ctx := tflog.SetField(ctx, logging.ResourceAttributeKey("transit_gateway_arn"), transitGatewayARN)

			result := request.NewListResult(ctx)

			// ListContextStoreAssociations returns the full association, so no per-item Get is needed.
			var data contextStoreAssociationResourceModel
			l.SetResult(ctx, l.Meta(), request.IncludeResource, &data, &result, func() {
				smerr.AddEnrich(ctx, &result.Diagnostics, fwflex.Flatten(ctx, &item, &data), smerr.ID, transitGatewayARN)
				if result.Diagnostics.HasError() {
					return
				}

				result.DisplayName = transitGatewayARN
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

type listContextStoreAssociationModel struct {
	ContextStoreID types.String `tfsdk:"context_store_id"`
}

func listContextStoreAssociations(ctx context.Context, conn *networkmanager.Client, input *networkmanager.ListContextStoreAssociationsInput) iter.Seq2[awstypes.ContextStoreAssociation, error] {
	return func(yield func(awstypes.ContextStoreAssociation, error) bool) {
		pages := networkmanager.NewListContextStoreAssociationsPaginator(conn, input)
		for pages.HasMorePages() {
			page, err := pages.NextPage(ctx)
			if err != nil {
				yield(inttypes.Zero[awstypes.ContextStoreAssociation](), fmt.Errorf("listing Network Manager Context Store Associations: %w", err))
				return
			}

			for _, item := range page.ContextStoreAssociations {
				if !yield(item, nil) {
					return
				}
			}
		}
	}
}

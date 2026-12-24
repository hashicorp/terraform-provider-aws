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
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	inttypes "github.com/hashicorp/terraform-provider-aws/internal/types"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkListResource("aws_networkmanager_context_store")
func newContextStoreResourceAsListResource() list.ListResourceWithConfigure {
	return &contextStoreListResource{}
}

var _ list.ListResource = &contextStoreListResource{}

type contextStoreListResource struct {
	contextStoreResource
	framework.WithList
}

func (l *contextStoreListResource) ListResourceConfigSchema(ctx context.Context, request list.ListResourceSchemaRequest, response *list.ListResourceSchemaResponse) {
	response.Schema = listschema.Schema{
		Attributes: map[string]listschema.Attribute{
			"global_network_id": listschema.StringAttribute{
				Optional:    true,
				Description: "ID of the global network to list context stores from.",
			},
		},
	}
}

func (l *contextStoreListResource) List(ctx context.Context, request list.ListRequest, stream *list.ListResultsStream) {
	conn := l.Meta().NetworkManagerClient(ctx)

	var query listContextStoreModel
	if request.Config.Raw.IsKnown() && !request.Config.Raw.IsNull() {
		if diags := request.Config.Get(ctx, &query); diags.HasError() {
			stream.Results = smerr.ListStreamEnrich(ctx, diags)
			return
		}
	}

	var input networkmanager.ListContextStoresInput
	input.GlobalNetworkId = fwflex.StringFromFramework(ctx, query.GlobalNetworkID)

	tflog.Info(ctx, "Listing Resources", map[string]any{
		logging.ResourceAttributeKey("global_network_id"): aws.ToString(input.GlobalNetworkId),
	})

	stream.Results = func(yield func(list.ListResult) bool) {
		for item, err := range listContextStores(ctx, conn, &input) {
			if err != nil {
				yield(smerr.NewListResultError(ctx, err))
				return
			}

			// Skip stores being deleted; DELETED rows stay visible for several minutes.
			if state := item.State; state == awstypes.ContextStoreStateDeleted || state == awstypes.ContextStoreStateDeleting {
				continue
			}

			id := aws.ToString(item.ContextStoreId)
			ctx := tflog.SetField(ctx, logging.ResourceAttributeKey(names.AttrID), id)

			contextStore := &item
			if request.IncludeResource {
				// ListContextStores does not return tags.
				out, err := findContextStoreByID(ctx, conn, id)
				if retry.NotFound(err) {
					continue
				}
				if err != nil {
					yield(smerr.NewListResultError(ctx, err, smerr.ID, id))
					return
				}
				contextStore = out
			}

			result := request.NewListResult(ctx)

			var data contextStoreResourceModel
			l.SetResult(ctx, l.Meta(), request.IncludeResource, &data, &result, func() {
				smerr.AddEnrich(ctx, &result.Diagnostics, l.flatten(ctx, contextStore, &data), smerr.ID, id)
				if result.Diagnostics.HasError() {
					return
				}

				if request.IncludeResource {
					setTagsOut(ctx, contextStore.Tags)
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

type listContextStoreModel struct {
	GlobalNetworkID types.String `tfsdk:"global_network_id"`
}

func listContextStores(ctx context.Context, conn *networkmanager.Client, input *networkmanager.ListContextStoresInput) iter.Seq2[awstypes.ContextStore, error] {
	return func(yield func(awstypes.ContextStore, error) bool) {
		pages := networkmanager.NewListContextStoresPaginator(conn, input)
		for pages.HasMorePages() {
			page, err := pages.NextPage(ctx)
			if err != nil {
				yield(inttypes.Zero[awstypes.ContextStore](), fmt.Errorf("listing Network Manager Context Stores: %w", err))
				return
			}

			for _, item := range page.ContextStores {
				if !yield(item, nil) {
					return
				}
			}
		}
	}
}

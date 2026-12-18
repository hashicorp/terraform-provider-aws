// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package events

import (
	"context"
	"fmt"
	"iter"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/eventbridge"
	awstypes "github.com/aws/aws-sdk-go-v2/service/eventbridge/types"
	"github.com/hashicorp/terraform-plugin-framework/list"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/fwdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	"github.com/hashicorp/terraform-provider-aws/internal/logging"
	inttypes "github.com/hashicorp/terraform-provider-aws/internal/types"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @SDKListResource("aws_cloudwatch_event_rule")
func newRuleResourceAsListResource() inttypes.ListResourceForSDK {
	l := listResourceRule{}
	l.SetResourceSchema(resourceRule())
	return &l
}

var _ list.ListResource = &listResourceRule{}

type listResourceRule struct {
	framework.ListResourceWithSDKv2Resource
}

func (l *listResourceRule) List(ctx context.Context, request list.ListRequest, stream *list.ListResultsStream) {
	conn := l.Meta().EventsClient(ctx)

	tflog.Info(ctx, "Listing EventBridge Rules")
	stream.Results = func(yield func(list.ListResult) bool) {
		var input eventbridge.ListRulesInput
		for item, err := range listRules(ctx, conn, &input) {
			if err != nil {
				result := fwdiag.NewListResultErrorDiagnostic(err)
				yield(result)
				return
			}

			name := aws.ToString(item.Name)
			eventBusName := aws.ToString(item.EventBusName)

			ctx := tflog.SetField(ctx, logging.ResourceAttributeKey(names.AttrName), name)
			ctx = tflog.SetField(ctx, logging.ResourceAttributeKey("event_bus_name"), eventBusName)

			if item.ManagedBy != nil {
				tflog.Debug(ctx, "Skipping resource", map[string]any{
					"managed_by": aws.ToString(item.ManagedBy),
				})
				continue
			}

			result := request.NewListResult(ctx)
			rd := l.ResourceData()
			rd.SetId(ruleCreateResourceID(eventBusName, name))

			tflog.Info(ctx, "Reading EventBridge Rule")
			output, err := findRuleByTwoPartKey(ctx, conn, eventBusName, name)
			if err != nil {
				tflog.Error(ctx, "Reading EventBridge Rule", map[string]any{
					"error": err.Error(),
				})
				continue
			}

			diags := resourceRuleFlatten(ctx, eventBusName, rd, output)
			if diags.HasError() {
				result = fwdiag.NewListResultSDKDiagnostics(diags)
				yield(result)
				return
			}

			result.DisplayName = name

			l.SetResult(ctx, l.Meta(), request.IncludeResource, rd, &result)
			if result.Diagnostics.HasError() {
				yield(result)
				return
			}

			if !yield(result) {
				return
			}
		}
	}
}

func listRules(ctx context.Context, conn *eventbridge.Client, input *eventbridge.ListRulesInput) iter.Seq2[awstypes.Rule, error] {
	return func(yield func(awstypes.Rule, error) bool) {
		var stopped bool
		err := listRulesPages(ctx, conn, input, func(page *eventbridge.ListRulesOutput, lastPage bool) bool {
			if page == nil {
				return !lastPage
			}
			for _, item := range page.Rules {
				if !yield(item, nil) {
					stopped = true
					return false
				}
			}
			return !lastPage
		})
		if !stopped && err != nil {
			yield(inttypes.Zero[awstypes.Rule](), fmt.Errorf("listing EventBridge Rules: %w", err))
			return
		}
	}
}

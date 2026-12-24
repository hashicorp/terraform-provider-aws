// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ec2

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	awstypes "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/hashicorp/terraform-plugin-framework/list"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/fwdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	"github.com/hashicorp/terraform-provider-aws/internal/logging"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkListResource("aws_ec2_networking_flex_cost_allocation_policy")
func newNetworkingFlexCostAllocationPolicyResourceAsListResource() list.ListResourceWithConfigure {
	return &networkingFlexCostAllocationPolicyListResource{}
}

var _ list.ListResource = &networkingFlexCostAllocationPolicyListResource{}

type networkingFlexCostAllocationPolicyListResource struct {
	networkingFlexCostAllocationPolicyResource
	framework.WithList
}

func (l *networkingFlexCostAllocationPolicyListResource) List(ctx context.Context, request list.ListRequest, stream *list.ListResultsStream) {
	conn := l.Meta().EC2Client(ctx)

	stream.Results = func(yield func(list.ListResult) bool) {
		// Policies managed by a declarative policy can't be modified or deleted
		// from the member account.
		input := ec2.DescribeNetworkingFlexCostAllocationPoliciesInput{
			Filters: newAttributeFilterList(map[string]string{
				"managed-by": string(awstypes.ManagedByAccount),
			}),
		}
		for item, err := range listNetworkingFlexCostAllocationPolicies(ctx, conn, &input) {
			if err != nil {
				yield(fwdiag.NewListResultErrorDiagnostic(err))
				return
			}

			id := aws.ToString(item.FcaPolicyId)
			ctx := tflog.SetField(ctx, logging.ResourceAttributeKey(names.AttrID), id)

			result := request.NewListResult(ctx)

			tags := keyValueTags(ctx, item.Tags)
			if v, ok := tags["Name"]; ok {
				result.DisplayName = fmt.Sprintf("%s (%s)", v.ValueString(), id)
			} else {
				result.DisplayName = id
			}

			var data networkingFlexCostAllocationPolicyResourceModel

			l.SetResult(ctx, l.Meta(), request.IncludeResource, &data, &result, func() {
				data.ID = fwflex.StringValueToFramework(ctx, id)

				if request.IncludeResource {
					result.Diagnostics.Append(flattenNetworkingFlexCostAllocationPolicyResource(ctx, item, &data)...)
				}
			})

			if !yield(result) {
				return
			}
		}
	}
}

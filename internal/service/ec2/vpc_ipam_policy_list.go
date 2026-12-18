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
	"github.com/hashicorp/terraform-provider-aws/internal/logging"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkListResource("aws_vpc_ipam_policy")
func newIPAMPolicyResourceAsListResource() list.ListResourceWithConfigure {
	return &ipamPolicyListResource{}
}

var _ list.ListResource = &ipamPolicyListResource{}

type ipamPolicyListResource struct {
	ipamPolicyResource
	framework.WithList
}

func (l *ipamPolicyListResource) List(ctx context.Context, request list.ListRequest, stream *list.ListResultsStream) {
	conn := l.Meta().EC2Client(ctx)

	tflog.Info(ctx, "Listing IPAM Policies")

	stream.Results = func(yield func(list.ListResult) bool) {
		var input ec2.DescribeIpamPoliciesInput
		for item, err := range listIPAMPolicies(ctx, conn, &input) {
			if err != nil {
				yield(fwdiag.NewListResultErrorDiagnostic(err))
				return
			}

			if item.State == awstypes.IpamPolicyStateDeleteComplete {
				continue
			}

			id := aws.ToString(item.IpamPolicyId)
			ctx := tflog.SetField(ctx, logging.ResourceAttributeKey(names.AttrID), id)

			result := request.NewListResult(ctx)

			if v, ok := keyValueTags(ctx, item.Tags)["Name"]; ok {
				result.DisplayName = fmt.Sprintf("%s (%s)", v.ValueString(), id)
			} else {
				result.DisplayName = id
			}

			var data ipamPolicyResourceModel
			l.SetResult(ctx, l.Meta(), request.IncludeResource, &data, &result, func() {
				result.Diagnostics.Append(l.flatten(ctx, &item, &data)...)
			})

			if !yield(result) {
				return
			}
		}
	}
}

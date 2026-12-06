// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package route53globalresolver

import (
	"context"

	"github.com/YakDriver/smarterr"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/route53globalresolver"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/sweep"
	"github.com/hashicorp/terraform-provider-aws/internal/sweep/awsv2"
	"github.com/hashicorp/terraform-provider-aws/internal/sweep/framework"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func RegisterSweepers() {
	awsv2.Register("aws_route53globalresolver_dns_view", sweepDNSViews)
	awsv2.Register("aws_route53globalresolver_global_resolver", sweepGlobalResolvers, "aws_route53globalresolver_dns_view")
}

func sweepDNSViews(ctx context.Context, client *conns.AWSClient) ([]sweep.Sweepable, error) {
	conn := client.Route53GlobalResolverClient(ctx)
	var input route53globalresolver.ListGlobalResolversInput
	var sweepResources []sweep.Sweepable

	pages := route53globalresolver.NewListGlobalResolversPaginator(conn, &input)
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return nil, smarterr.NewError(err)
		}

		for _, gr := range page.GlobalResolvers {
			input := route53globalresolver.ListDNSViewsInput{
				GlobalResolverId: gr.Id,
			}

			viewPages := route53globalresolver.NewListDNSViewsPaginator(conn, &input)
			for viewPages.HasMorePages() {
				viewPage, err := viewPages.NextPage(ctx)
				if err != nil {
					return nil, smarterr.NewError(err)
				}

				for _, v := range viewPage.DnsViews {
					sweepResources = append(sweepResources, framework.NewSweepResource(newDNSViewResource, client,
						framework.NewAttribute(names.AttrID, aws.ToString(v.Id)),
					))
				}
			}
		}
	}

	return sweepResources, nil
}

func sweepGlobalResolvers(ctx context.Context, client *conns.AWSClient) ([]sweep.Sweepable, error) {
	conn := client.Route53GlobalResolverClient(ctx)
	var input route53globalresolver.ListGlobalResolversInput
	var sweepResources []sweep.Sweepable

	pages := route53globalresolver.NewListGlobalResolversPaginator(conn, &input)
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return nil, smarterr.NewError(err)
		}

		for _, v := range page.GlobalResolvers {
			sweepResources = append(sweepResources, framework.NewSweepResource(newGlobalResolverResource, client,
				framework.NewAttribute(names.AttrID, aws.ToString(v.Id)),
			))
		}
	}

	return sweepResources, nil
}

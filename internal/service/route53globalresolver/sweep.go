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
	awsv2.Register("aws_route53globalresolver_access_source", sweepAccessSources)
	awsv2.Register("aws_route53globalresolver_access_token", sweepAccessTokens)
	awsv2.Register("aws_route53globalresolver_core_network_endpoint", sweepCoreNetworkEndpoints, "aws_route53globalresolver_access_source", "aws_route53globalresolver_dns_view")
	awsv2.Register("aws_route53globalresolver_dns_view", sweepDNSViews, "aws_route53globalresolver_access_source", "aws_route53globalresolver_access_token", "aws_route53globalresolver_hosted_zone_association")
	awsv2.Register("aws_route53globalresolver_global_resolver", sweepGlobalResolvers, "aws_route53globalresolver_core_network_endpoint", "aws_route53globalresolver_dns_view")
	awsv2.Register("aws_route53globalresolver_hosted_zone_association", sweepHostedZoneAssociations)
}

func sweepAccessSources(ctx context.Context, client *conns.AWSClient) ([]sweep.Sweepable, error) {
	conn := client.Route53GlobalResolverClient(ctx)
	var input route53globalresolver.ListAccessSourcesInput
	var sweepResources []sweep.Sweepable

	pages := route53globalresolver.NewListAccessSourcesPaginator(conn, &input)
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return nil, smarterr.NewError(err)
		}

		for _, v := range page.AccessSources {
			sweepResources = append(sweepResources, framework.NewSweepResource(newAccessSourceResource, client,
				framework.NewAttribute(names.AttrID, aws.ToString(v.Id)),
			))
		}
	}

	return sweepResources, nil
}

func sweepAccessTokens(ctx context.Context, client *conns.AWSClient) ([]sweep.Sweepable, error) {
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

				for _, view := range viewPage.DnsViews {
					input := route53globalresolver.ListAccessTokensInput{
						DnsViewId: view.Id,
					}

					tokenPages := route53globalresolver.NewListAccessTokensPaginator(conn, &input)
					for tokenPages.HasMorePages() {
						tokenPage, err := tokenPages.NextPage(ctx)
						if err != nil {
							return nil, smarterr.NewError(err)
						}

						for _, v := range tokenPage.AccessTokens {
							sweepResources = append(sweepResources, framework.NewSweepResource(newAccessTokenResource, client,
								framework.NewAttribute(names.AttrID, aws.ToString(v.Id)),
							))
						}
					}
				}
			}
		}
	}

	return sweepResources, nil
}

func sweepCoreNetworkEndpoints(ctx context.Context, client *conns.AWSClient) ([]sweep.Sweepable, error) {
	conn := client.Route53GlobalResolverClient(ctx)
	var input route53globalresolver.ListCoreNetworkEndpointsInput
	var sweepResources []sweep.Sweepable

	pages := route53globalresolver.NewListCoreNetworkEndpointsPaginator(conn, &input)
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return nil, smarterr.NewError(err)
		}

		for _, v := range page.CoreNetworkEndpoints {
			sweepResources = append(sweepResources, framework.NewSweepResource(newCoreNetworkEndpointResource, client,
				framework.NewAttribute(names.AttrID, aws.ToString(v.Id)),
				framework.NewAttribute("core_network_arn", aws.ToString(v.CoreNetworkArn)),
			))
		}
	}

	return sweepResources, nil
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

func sweepHostedZoneAssociations(ctx context.Context, client *conns.AWSClient) ([]sweep.Sweepable, error) {
	conn := client.Route53GlobalResolverClient(ctx)
	var input route53globalresolver.ListHostedZoneAssociationsInput
	var sweepResources []sweep.Sweepable

	pages := route53globalresolver.NewListHostedZoneAssociationsPaginator(conn, &input)
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return nil, smarterr.NewError(err)
		}

		for _, v := range page.HostedZoneAssociations {
			sweepResources = append(sweepResources, framework.NewSweepResource(newHostedZoneAssociationResource, client,
				framework.NewAttribute(names.AttrID, aws.ToString(v.Id)),
				framework.NewAttribute(names.AttrHostedZoneID, aws.ToString(v.HostedZoneId)),
				framework.NewAttribute(names.AttrResourceARN, aws.ToString(v.ResourceArn)),
			))
		}
	}

	return sweepResources, nil
}

// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package elbproxy

import (
	"context"

	"github.com/YakDriver/smarterr"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/elbproxy"
	awstypes "github.com/aws/aws-sdk-go-v2/service/elbproxy/types"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/sweep"
	"github.com/hashicorp/terraform-provider-aws/internal/sweep/awsv2"
	"github.com/hashicorp/terraform-provider-aws/internal/sweep/framework"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func RegisterSweepers() {
	awsv2.Register("aws_elbproxy_proxy", sweepProxies)
}

func sweepProxies(ctx context.Context, client *conns.AWSClient) ([]sweep.Sweepable, error) {
	conn := client.ELBProxyClient(ctx)
	var input elbproxy.ListProxiesInput
	var sweepResources []sweep.Sweepable

	pages := elbproxy.NewListProxiesPaginator(conn, &input)
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return nil, smarterr.NewError(err)
		}

		for _, v := range page.Items {
			if v.Status != nil && v.Status.Code == awstypes.ProxyStatusCodeDeleteInProgress {
				continue
			}

			sweepResources = append(sweepResources, framework.NewSweepResource(newProxyResource, client,
				framework.NewAttribute(names.AttrARN, aws.ToString(v.Arn))),
			)
		}
	}

	return sweepResources, nil
}

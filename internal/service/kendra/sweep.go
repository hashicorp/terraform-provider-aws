// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package kendra

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/kendra"
	"github.com/hashicorp/aws-sdk-go-base/v2/tfawserr"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/sweep"
	"github.com/hashicorp/terraform-provider-aws/internal/sweep/awsv2"
)

func RegisterSweepers() {
	awsv2.Register("aws_kendra_index", sweepIndices)
}

func sweepIndices(ctx context.Context, client *conns.AWSClient) ([]sweep.Sweepable, error) {
	conn := client.KendraClient(ctx)
	var sweepResources []sweep.Sweepable

	pages := kendra.NewListIndicesPaginator(conn, &kendra.ListIndicesInput{})
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)

		// The Kendra API returns NotAuthorizedException in unsupported regions
		if tfawserr.ErrCodeEquals(err, "NotAuthorizedException") {
			tflog.Warn(ctx, "Skipping sweeper", map[string]any{
				"skip_reason": "Unsupported region",
				"error":       err.Error(),
			})
			return sweepResources, nil
		}
		if err != nil {
			return nil, err
		}

		for _, v := range page.IndexConfigurationSummaryItems {
			r := ResourceIndex()
			d := r.Data(nil)
			d.SetId(aws.ToString(v.Id))

			sweepResources = append(sweepResources, sweep.NewSweepResource(r, d, client))
		}
	}

	return sweepResources, nil
}

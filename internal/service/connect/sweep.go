// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package connect

import (
	"context"
	"errors"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/connect"
	awstypes "github.com/aws/aws-sdk-go-v2/service/connect/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/sweep"
	"github.com/hashicorp/terraform-provider-aws/internal/sweep/awsv2"
)

func RegisterSweepers() {
	awsv2.Register("aws_connect_instance", sweepInstances)
}

func sweepInstances(ctx context.Context, client *conns.AWSClient) ([]sweep.Sweepable, error) {
	conn := client.ConnectClient(ctx)
	input := connect.ListInstancesInput{
		MaxResults: aws.Int32(10),
	}
	var sweepResources []sweep.Sweepable

	pages := connect.NewListInstancesPaginator(conn, &input)
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)

		// The Connect API returns an InvalidRequestException with no message in unsupported regions
		if v, ok := errors.AsType[*awstypes.InvalidRequestException](err); ok && aws.ToString(v.Message) == "" {
			tflog.Warn(ctx, "Skipping sweeper", map[string]any{
				"skip_reason": "Unsupported region",
				"error":       err.Error(),
			})
			return sweepResources, nil
		}
		if err != nil {
			return nil, err
		}

		for _, v := range page.InstanceSummaryList {
			r := resourceInstance()
			d := r.Data(nil)
			d.SetId(aws.ToString(v.Id))

			sweepResources = append(sweepResources, sweep.NewSweepResource(r, d, client))
		}
	}

	return sweepResources, nil
}

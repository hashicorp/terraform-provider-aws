// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package chimesdkvoice

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/chimesdkvoice"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/sweep"
	"github.com/hashicorp/terraform-provider-aws/internal/sweep/awsv2"
	"github.com/hashicorp/terraform-provider-aws/internal/sweep/sdk"
)

func RegisterSweepers() {
	awsv2.Register("aws_chime_voice_connector", sweepVoiceConnectors)
}

func sweepVoiceConnectors(ctx context.Context, client *conns.AWSClient) ([]sweep.Sweepable, error) {
	conn := client.ChimeSDKVoiceClient(ctx)
	var input chimesdkvoice.ListVoiceConnectorsInput
	sweepResources := make([]sweep.Sweepable, 0)

	pages := chimesdkvoice.NewListVoiceConnectorsPaginator(conn, &input)
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, v := range page.VoiceConnectors {
			r := resourceVoiceConnector()
			d := r.Data(nil)
			d.SetId(aws.ToString(v.VoiceConnectorId))

			sweepResources = append(sweepResources, sdk.NewSweepResource(r, d, client))
		}
	}

	return sweepResources, nil
}

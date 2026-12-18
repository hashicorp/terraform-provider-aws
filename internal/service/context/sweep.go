// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package context

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	awscontext "github.com/aws/aws-sdk-go-v2/service/context"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/sweep"
	"github.com/hashicorp/terraform-provider-aws/internal/sweep/awsv2"
	"github.com/hashicorp/terraform-provider-aws/internal/sweep/framework"
)

func RegisterSweepers() {
	awsv2.Register("aws_context_ontology", sweepOntologies)
}

func sweepOntologies(ctx context.Context, client *conns.AWSClient) ([]sweep.Sweepable, error) {
	conn := client.ContextClient(ctx)
	var input awscontext.ListOntologiesInput
	sweepResources := make([]sweep.Sweepable, 0)

	pages := awscontext.NewListOntologiesPaginator(conn, &input)
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)

		if err != nil {
			return nil, err
		}

		for _, v := range page.Items {
			sweepResources = append(sweepResources, framework.NewSweepResource(newOntologyResource, client,
				framework.NewAttribute("ontology_id", aws.ToString(v.Id))))
		}
	}

	return sweepResources, nil
}

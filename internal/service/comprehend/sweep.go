// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package comprehend

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/comprehend"
	"github.com/hashicorp/aws-sdk-go-base/v2/tfawserr"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/sweep"
	"github.com/hashicorp/terraform-provider-aws/internal/sweep/awsv2"
)

func RegisterSweepers() {
	awsv2.Register("aws_comprehend_document_classifier", sweepDocumentClassifiers)
	awsv2.Register("aws_comprehend_entity_recognizer", sweepEntityRecognizers)
}

func sweepDocumentClassifiers(ctx context.Context, client *conns.AWSClient) ([]sweep.Sweepable, error) {
	var input comprehend.ListDocumentClassifiersInput
	conn := client.ComprehendClient(ctx)
	var sweepResources []sweep.Sweepable

	for v, err := range listDocumentClassifiers(ctx, conn, &input) {
		if err != nil {
			// The Comprehend API returns NotAuthorizedException in unsupported regions.
			if tfawserr.ErrCodeEquals(err, "NotAuthorizedException") {
				tflog.Warn(ctx, "Skipping sweeper", map[string]any{
					"skip_reason": "Unsupported region",
					"error":       err,
				})
				return sweepResources, nil
			}
			return nil, err
		}

		r := resourceDocumentClassifier()
		d := r.Data(nil)
		d.SetId(aws.ToString(v.DocumentClassifierArn))
		sweepResources = append(sweepResources, sweep.NewSweepResource(r, d, client))
	}

	return sweepResources, nil
}

func sweepEntityRecognizers(ctx context.Context, client *conns.AWSClient) ([]sweep.Sweepable, error) {
	var input comprehend.ListEntityRecognizersInput
	conn := client.ComprehendClient(ctx)
	var sweepResources []sweep.Sweepable

	for v, err := range listEntityRecognizers(ctx, conn, &input) {
		if err != nil {
			// The Comprehend API returns NotAuthorizedException in unsupported regions.
			if tfawserr.ErrCodeEquals(err, "NotAuthorizedException") {
				tflog.Warn(ctx, "Skipping sweeper", map[string]any{
					"skip_reason": "Unsupported region",
					"error":       err,
				})
				return sweepResources, nil
			}
			return nil, err
		}

		r := resourceEntityRecognizer()
		d := r.Data(nil)
		d.SetId(aws.ToString(v.EntityRecognizerArn))
		sweepResources = append(sweepResources, sweep.NewSweepResource(r, d, client))
	}

	return sweepResources, nil
}

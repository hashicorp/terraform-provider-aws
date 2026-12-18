// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mediaconvert

import (
	"context"

	"github.com/YakDriver/smarterr"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/mediaconvert"
	awstypes "github.com/aws/aws-sdk-go-v2/service/mediaconvert/types"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/sweep"
	"github.com/hashicorp/terraform-provider-aws/internal/sweep/awsv2"
	"github.com/hashicorp/terraform-provider-aws/internal/sweep/framework"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func RegisterSweepers() {
	awsv2.Register("aws_media_convert_job_template", sweepJobTemplates)
	awsv2.Register("aws_media_convert_preset", sweepPresets, "aws_media_convert_job_template")
}

func sweepJobTemplates(ctx context.Context, client *conns.AWSClient) ([]sweep.Sweepable, error) {
	conn := client.MediaConvertClient(ctx)
	var sweepResources []sweep.Sweepable

	paginator := mediaconvert.NewListJobTemplatesPaginator(conn, &mediaconvert.ListJobTemplatesInput{})
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, smarterr.NewError(err)
		}

		for _, template := range page.JobTemplates {
			if template.Type == awstypes.TypeSystem || aws.ToString(template.Name) == "" {
				continue
			}

			sweepResources = append(sweepResources, framework.NewSweepResource(newJobTemplateResource, client,
				framework.NewAttribute(names.AttrName, aws.ToString(template.Name))))
		}
	}

	return sweepResources, nil
}

func sweepPresets(ctx context.Context, client *conns.AWSClient) ([]sweep.Sweepable, error) {
	conn := client.MediaConvertClient(ctx)
	var sweepResources []sweep.Sweepable

	paginator := mediaconvert.NewListPresetsPaginator(conn, &mediaconvert.ListPresetsInput{})
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, smarterr.NewError(err)
		}

		for _, preset := range page.Presets {
			if preset.Type == awstypes.TypeSystem || aws.ToString(preset.Name) == "" {
				continue
			}

			sweepResources = append(sweepResources, framework.NewSweepResource(newPresetResource, client,
				framework.NewAttribute(names.AttrName, aws.ToString(preset.Name))))
		}
	}

	return sweepResources, nil
}

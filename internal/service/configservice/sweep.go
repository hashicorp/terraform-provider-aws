// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package configservice

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/configservice"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/logging"
	"github.com/hashicorp/terraform-provider-aws/internal/sweep"
	"github.com/hashicorp/terraform-provider-aws/internal/sweep/awsv2"
	"github.com/hashicorp/terraform-provider-aws/internal/sweep/sdk"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func RegisterSweepers() {
	awsv2.Register("aws_config_aggregate_authorization", sweepAggregateAuthorizations)
	awsv2.Register("aws_config_config_rule", sweepConfigRules, "aws_config_remediation_configuration")
	awsv2.Register("aws_config_configuration_aggregator", sweepConfigurationAggregators)
	awsv2.Register("aws_config_configuration_recorder", sweepConfigurationRecorders)
	awsv2.Register("aws_config_conformance_pack", sweepConformancePacks)
	awsv2.Register("aws_config_delivery_channel", sweepDeliveryChannels, "aws_config_configuration_recorder")
	awsv2.Register("aws_config_remediation_configuration", sweepRemediationConfigurations)
}

func sweepAggregateAuthorizations(ctx context.Context, client *conns.AWSClient) ([]sweep.Sweepable, error) {
	conn := client.ConfigServiceClient(ctx)
	var input configservice.DescribeAggregationAuthorizationsInput
	var sweepResources []sweep.Sweepable

	pages := configservice.NewDescribeAggregationAuthorizationsPaginator(conn, &input)
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, v := range page.AggregationAuthorizations {
			r := resourceAggregateAuthorization()
			d := r.Data(nil)
			d.SetId(aggregateAuthorizationCreateResourceID(aws.ToString(v.AuthorizedAccountId), aws.ToString(v.AuthorizedAwsRegion)))

			sweepResources = append(sweepResources, sweep.NewSweepResource(r, d, client))
		}
	}

	return sweepResources, nil
}

func sweepConfigRules(ctx context.Context, client *conns.AWSClient) ([]sweep.Sweepable, error) {
	conn := client.ConfigServiceClient(ctx)
	var input configservice.DescribeConfigRulesInput
	var sweepResources []sweep.Sweepable

	pages := configservice.NewDescribeConfigRulesPaginator(conn, &input)
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, v := range page.ConfigRules {
			name := aws.ToString(v.ConfigRuleName)
			ctx := tflog.SetField(ctx, logging.ResourceAttributeKey(names.AttrName), name)
			if createdBy := aws.ToString(v.CreatedBy); createdBy != "" {
				tflog.Info(ctx, "Skipping resource", map[string]any{
					"created_by": createdBy,
				})
				continue
			}

			r := resourceConfigRule()
			d := r.Data(nil)
			d.SetId(name)

			sweepResources = append(sweepResources, sweep.NewSweepResource(r, d, client))
		}
	}

	return sweepResources, nil
}

func sweepConfigurationAggregators(ctx context.Context, client *conns.AWSClient) ([]sweep.Sweepable, error) {
	conn := client.ConfigServiceClient(ctx)
	var input configservice.DescribeConfigurationAggregatorsInput
	var sweepResources []sweep.Sweepable

	pages := configservice.NewDescribeConfigurationAggregatorsPaginator(conn, &input)
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, v := range page.ConfigurationAggregators {
			name := aws.ToString(v.ConfigurationAggregatorName)
			ctx := tflog.SetField(ctx, logging.ResourceAttributeKey(names.AttrName), name)
			if createdBy := aws.ToString(v.CreatedBy); createdBy != "" {
				tflog.Info(ctx, "Skipping resource", map[string]any{
					"created_by": createdBy,
				})
				continue
			}

			r := resourceConfigurationAggregator()
			d := r.Data(nil)
			d.SetId(name)

			sweepResources = append(sweepResources, sweep.NewSweepResource(r, d, client))
		}
	}

	return sweepResources, nil
}

type configurationRecorderSweeper struct {
	client *conns.AWSClient
	name   string
}

func (s *configurationRecorderSweeper) Delete(ctx context.Context, optFns ...tfresource.OptionsFunc) error {
	r := resourceConfigurationRecorderStatus()
	d := r.Data(nil)
	d.SetId(s.name)

	if err := sdk.NewSweepResource(r, d, s.client).Delete(ctx, optFns...); err != nil {
		return err
	}

	r = resourceConfigurationRecorder()
	d = r.Data(nil)
	d.SetId(s.name)

	return sdk.NewSweepResource(r, d, s.client).Delete(ctx, optFns...)
}

func sweepConfigurationRecorders(ctx context.Context, client *conns.AWSClient) ([]sweep.Sweepable, error) {
	conn := client.ConfigServiceClient(ctx)
	var input configservice.DescribeConfigurationRecordersInput
	var sweepResources []sweep.Sweepable

	output, err := conn.DescribeConfigurationRecorders(ctx, &input)
	if err != nil {
		return nil, err
	}

	for _, v := range output.ConfigurationRecorders {
		sweepResources = append(sweepResources, &configurationRecorderSweeper{client: client, name: aws.ToString(v.Name)})
	}

	return sweepResources, nil
}

func sweepConformancePacks(ctx context.Context, client *conns.AWSClient) ([]sweep.Sweepable, error) {
	conn := client.ConfigServiceClient(ctx)
	var input configservice.DescribeConformancePacksInput
	var sweepResources []sweep.Sweepable

	pages := configservice.NewDescribeConformancePacksPaginator(conn, &input)
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, v := range page.ConformancePackDetails {
			r := resourceConformancePack()
			d := r.Data(nil)
			d.SetId(aws.ToString(v.ConformancePackName))

			sweepResources = append(sweepResources, sweep.NewSweepResource(r, d, client))
		}
	}

	return sweepResources, nil
}

func sweepDeliveryChannels(ctx context.Context, client *conns.AWSClient) ([]sweep.Sweepable, error) {
	conn := client.ConfigServiceClient(ctx)
	var input configservice.DescribeDeliveryChannelsInput
	var sweepResources []sweep.Sweepable

	output, err := conn.DescribeDeliveryChannels(ctx, &input)
	if err != nil {
		return nil, err
	}

	for _, v := range output.DeliveryChannels {
		r := resourceDeliveryChannel()
		d := r.Data(nil)
		d.SetId(aws.ToString(v.Name))

		sweepResources = append(sweepResources, sweep.NewSweepResource(r, d, client))
	}

	return sweepResources, nil
}

func sweepRemediationConfigurations(ctx context.Context, client *conns.AWSClient) ([]sweep.Sweepable, error) {
	conn := client.ConfigServiceClient(ctx)
	var input configservice.DescribeConfigRulesInput
	var sweepResources []sweep.Sweepable

	pages := configservice.NewDescribeConfigRulesPaginator(conn, &input)
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, v := range page.ConfigRules {
			name := aws.ToString(v.ConfigRuleName)
			ctx := tflog.SetField(ctx, logging.ResourceAttributeKey(names.AttrName), name)
			if createdBy := aws.ToString(v.CreatedBy); createdBy != "" {
				tflog.Info(ctx, "Skipping resource", map[string]any{
					"created_by": createdBy,
				})
				continue
			}

			input := configservice.DescribeRemediationConfigurationsInput{
				ConfigRuleNames: []string{name},
			}
			output, err := conn.DescribeRemediationConfigurations(ctx, &input)
			if err != nil {
				return nil, err
			}

			for _, v := range output.RemediationConfigurations {
				r := resourceRemediationConfiguration()
				d := r.Data(nil)
				d.SetId(aws.ToString(v.ConfigRuleName))

				sweepResources = append(sweepResources, sweep.NewSweepResource(r, d, client))
			}
		}
	}

	return sweepResources, nil
}

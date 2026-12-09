// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package dms

import (
	"context"
	"fmt"
	"log"

	"github.com/YakDriver/smarterr"
	"github.com/aws/aws-sdk-go-v2/aws"
	dms "github.com/aws/aws-sdk-go-v2/service/databasemigrationservice"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/sweep"
	"github.com/hashicorp/terraform-provider-aws/internal/sweep/awsv2"
	sweepfw "github.com/hashicorp/terraform-provider-aws/internal/sweep/framework"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func RegisterSweepers() {
	resource.AddTestSweepers("aws_dms_endpoint", &resource.Sweeper{
		Name: "aws_dms_endpoint",
		F:    sweepEndpoints,
		Dependencies: []string{
			"aws_dms_replication_config",
		},
	})

	resource.AddTestSweepers("aws_dms_replication_config", &resource.Sweeper{
		Name: "aws_dms_replication_config",
		F:    sweepReplicationConfigs,
	})

	resource.AddTestSweepers("aws_dms_replication_instance", &resource.Sweeper{
		Name: "aws_dms_replication_instance",
		F:    sweepReplicationInstances,
		Dependencies: []string{
			"aws_dms_replication_task",
		},
	})

	resource.AddTestSweepers("aws_dms_replication_subnet_group", &resource.Sweeper{
		Name: "aws_dms_replication_subnet_group",
		F:    sweepReplicationSubnetGroups,
		Dependencies: []string{
			"aws_dms_replication_instance",
		},
	})

	resource.AddTestSweepers("aws_dms_replication_task", &resource.Sweeper{
		Name: "aws_dms_replication_task",
		F:    sweepReplicationTasks,
	})

	awsv2.Register("aws_dms_data_provider", sweepDataProviders, "aws_dms_migration_project")
	awsv2.Register("aws_dms_instance_profile", sweepInstanceProfiles, "aws_dms_migration_project")
	awsv2.Register("aws_dms_migration_project", sweepMigrationProjects)
}

func sweepEndpoints(region string) error {
	ctx := sweep.Context(region)
	client, err := sweep.SharedRegionalSweepClient(ctx, region)
	if err != nil {
		return fmt.Errorf("getting client: %w", err)
	}
	conn := client.DMSClient(ctx)
	input := &dms.DescribeEndpointsInput{}
	sweepResources := make([]sweep.Sweepable, 0)

	pages := dms.NewDescribeEndpointsPaginator(conn, input)
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)

		if awsv2.SkipSweepError(err) {
			log.Printf("[WARN] Skipping DMS Endpoint sweep for %s: %s", region, err)
			return nil
		}

		if err != nil {
			return fmt.Errorf("error listing DMS Endpoints (%s): %w", region, err)
		}

		for i := range page.Endpoints {
			v := &page.Endpoints[i]
			r := resourceEndpoint()
			d := r.Data(nil)
			d.SetId(aws.ToString(v.EndpointIdentifier))
			d.Set("endpoint_arn", v.EndpointArn)

			sweepResources = append(sweepResources, sweep.NewSweepResource(r, d, client))
		}
	}

	err = sweep.SweepOrchestrator(ctx, sweepResources)

	if err != nil {
		return fmt.Errorf("error sweeping DMS Endpoints (%s): %w", region, err)
	}

	return nil
}

func sweepDataProviders(ctx context.Context, client *conns.AWSClient) ([]sweep.Sweepable, error) {
	var input dms.DescribeDataProvidersInput
	var sweepResources []sweep.Sweepable
	for item, err := range listDataProviders(ctx, client.DMSClient(ctx), &input) {
		if err != nil {
			return nil, smarterr.NewError(err)
		}
		sweepResources = append(sweepResources, sweepfw.NewSweepResource(newDataProviderResource, client,
			sweepfw.NewAttribute(names.AttrARN, aws.ToString(item.DataProviderArn))))
	}
	return sweepResources, nil
}

func sweepMigrationProjects(ctx context.Context, client *conns.AWSClient) ([]sweep.Sweepable, error) {
	var input dms.DescribeMigrationProjectsInput
	var sweepResources []sweep.Sweepable
	for item, err := range listMigrationProjects(ctx, client.DMSClient(ctx), &input) {
		if err != nil {
			return nil, smarterr.NewError(err)
		}
		sweepResources = append(sweepResources, sweepfw.NewSweepResource(newMigrationProjectResource, client,
			sweepfw.NewAttribute(names.AttrARN, aws.ToString(item.MigrationProjectArn))))
	}
	return sweepResources, nil
}

func sweepReplicationConfigs(region string) error {
	ctx := sweep.Context(region)
	client, err := sweep.SharedRegionalSweepClient(ctx, region)
	if err != nil {
		return fmt.Errorf("getting client: %w", err)
	}
	conn := client.DMSClient(ctx)
	input := &dms.DescribeReplicationConfigsInput{}
	sweepResources := make([]sweep.Sweepable, 0)

	pages := dms.NewDescribeReplicationConfigsPaginator(conn, input)
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)

		if awsv2.SkipSweepError(err) {
			log.Printf("[WARN] Skipping DMS Replication Config sweep for %s: %s", region, err)
			return nil
		}

		if err != nil {
			return fmt.Errorf("error listing DMS Replication Configs (%s): %w", region, err)
		}

		for _, v := range page.ReplicationConfigs {
			r := resourceReplicationConfig()
			d := r.Data(nil)
			d.SetId(aws.ToString(v.ReplicationConfigArn))

			sweepResources = append(sweepResources, sweep.NewSweepResource(r, d, client))
		}
	}

	err = sweep.SweepOrchestrator(ctx, sweepResources)

	if err != nil {
		return fmt.Errorf("error sweeping DMS Replication Configs (%s): %w", region, err)
	}

	return nil
}

func sweepReplicationInstances(region string) error {
	ctx := sweep.Context(region)
	client, err := sweep.SharedRegionalSweepClient(ctx, region)
	if err != nil {
		return fmt.Errorf("getting client: %w", err)
	}
	conn := client.DMSClient(ctx)
	input := &dms.DescribeReplicationInstancesInput{}
	sweepResources := make([]sweep.Sweepable, 0)

	pages := dms.NewDescribeReplicationInstancesPaginator(conn, input)
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)

		if awsv2.SkipSweepError(err) {
			log.Printf("[WARN] Skipping DMS Replication Instance sweep for %s: %s", region, err)
			return nil
		}

		if err != nil {
			return fmt.Errorf("error listing DMS Replication Instances (%s): %w", region, err)
		}

		for i := range page.ReplicationInstances {
			v := &page.ReplicationInstances[i]
			r := resourceReplicationInstance()
			d := r.Data(nil)
			d.SetId(aws.ToString(v.ReplicationInstanceIdentifier))
			d.Set("replication_instance_arn", v.ReplicationInstanceArn)

			sweepResources = append(sweepResources, sweep.NewSweepResource(r, d, client))
		}
	}

	err = sweep.SweepOrchestrator(ctx, sweepResources)

	if err != nil {
		return fmt.Errorf("error sweeping DMS Replication Instances (%s): %w", region, err)
	}

	return nil
}

func sweepReplicationSubnetGroups(region string) error {
	ctx := sweep.Context(region)
	client, err := sweep.SharedRegionalSweepClient(ctx, region)
	if err != nil {
		return fmt.Errorf("getting client: %w", err)
	}
	conn := client.DMSClient(ctx)
	input := &dms.DescribeReplicationSubnetGroupsInput{}
	sweepResources := make([]sweep.Sweepable, 0)

	pages := dms.NewDescribeReplicationSubnetGroupsPaginator(conn, input)
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)

		if awsv2.SkipSweepError(err) {
			log.Printf("[WARN] Skipping DMS Replication Subnet Group sweep for %s: %s", region, err)
			return nil
		}

		if err != nil {
			return fmt.Errorf("error listing DMS Replication Subnet Groups (%s): %w", region, err)
		}

		for _, v := range page.ReplicationSubnetGroups {
			r := resourceReplicationSubnetGroup()
			d := r.Data(nil)
			d.SetId(aws.ToString(v.ReplicationSubnetGroupIdentifier))

			sweepResources = append(sweepResources, sweep.NewSweepResource(r, d, client))
		}
	}

	err = sweep.SweepOrchestrator(ctx, sweepResources)

	if err != nil {
		return fmt.Errorf("error sweeping DMS Replication Subnet Groups (%s): %w", region, err)
	}

	return nil
}

func sweepReplicationTasks(region string) error {
	ctx := sweep.Context(region)
	client, err := sweep.SharedRegionalSweepClient(ctx, region)
	if err != nil {
		return fmt.Errorf("getting client: %w", err)
	}
	conn := client.DMSClient(ctx)
	input := &dms.DescribeReplicationTasksInput{
		WithoutSettings: aws.Bool(true),
	}
	sweepResources := make([]sweep.Sweepable, 0)

	pages := dms.NewDescribeReplicationTasksPaginator(conn, input)
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)

		if awsv2.SkipSweepError(err) {
			log.Printf("[WARN] Skipping DMS Replication Task sweep for %s: %s", region, err)
			return nil
		}

		if err != nil {
			return fmt.Errorf("error listing DMS Replication Tasks (%s): %w", region, err)
		}

		for i := range page.ReplicationTasks {
			v := &page.ReplicationTasks[i]
			r := resourceReplicationTask()
			d := r.Data(nil)
			d.SetId(aws.ToString(v.ReplicationTaskIdentifier))
			d.Set("replication_task_arn", v.ReplicationTaskArn)

			sweepResources = append(sweepResources, sweep.NewSweepResource(r, d, client))
		}
	}

	err = sweep.SweepOrchestrator(ctx, sweepResources)

	if err != nil {
		return fmt.Errorf("error sweeping DMS Replication Tasks (%s): %w", region, err)
	}

	return nil
}

func sweepInstanceProfiles(ctx context.Context, client *conns.AWSClient) ([]sweep.Sweepable, error) {
	conn := client.DMSClient(ctx)
	var input dms.DescribeInstanceProfilesInput
	var sweepResources []sweep.Sweepable

	pages := dms.NewDescribeInstanceProfilesPaginator(conn, &input)
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return nil, smarterr.NewError(err)
		}

		for _, v := range page.InstanceProfiles {
			sweepResources = append(sweepResources, sweepfw.NewSweepResource(newInstanceProfileResource, client,
				sweepfw.NewAttribute(names.AttrARN, aws.ToString(v.InstanceProfileArn))),
			)
		}
	}

	return sweepResources, nil
}

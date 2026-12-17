// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package athena

import (
	"context"
	"fmt"
	"log"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/athena"
	awstypes "github.com/aws/aws-sdk-go-v2/service/athena/types"
	"github.com/hashicorp/aws-sdk-go-base/v2/tfawserr"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/logging"
	"github.com/hashicorp/terraform-provider-aws/internal/sweep"
	"github.com/hashicorp/terraform-provider-aws/internal/sweep/awsv2"
	"github.com/hashicorp/terraform-provider-aws/internal/sweep/framework"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func RegisterSweepers() {
	awsv2.Register("aws_athena_data_catalog", sweepDataCatalogs,
		"aws_athena_database",
	)

	awsv2.Register("aws_athena_database", sweepDatabases)

	resource.AddTestSweepers("aws_athena_workgroup", &resource.Sweeper{
		Name: "aws_athena_workgroup",
		F:    sweepWorkGroups,
		Dependencies: []string{
			"aws_athena_data_catalog",
		},
	})

	awsv2.Register("aws_athena_capacity_reservation", sweepCapacityReservations)
}

func sweepCapacityReservations(ctx context.Context, client *conns.AWSClient) ([]sweep.Sweepable, error) {
	input := athena.ListCapacityReservationsInput{}
	conn := client.AthenaClient(ctx)
	var sweepResources []sweep.Sweepable

	pages := athena.NewListCapacityReservationsPaginator(conn, &input)
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)

		// The Athena API returns a ThrottlingException in unsupported regions
		if tfawserr.ErrCodeEquals(err, "ThrottlingException") {
			tflog.Warn(ctx, "Skipping sweeper", map[string]any{
				"skip_reason": "Unsupported region",
				"error":       err.Error(),
			})
			return sweepResources, nil
		}
		if err != nil {
			return nil, err
		}

		for _, v := range page.CapacityReservations {
			sweepResources = append(sweepResources, framework.NewSweepResource(newCapacityReservationResource, client,
				framework.NewAttribute(names.AttrName, aws.ToString(v.Name))),
			)
		}
	}

	return sweepResources, nil
}

func sweepDataCatalogs(ctx context.Context, client *conns.AWSClient) ([]sweep.Sweepable, error) {
	conn := client.AthenaClient(ctx)
	var sweepResources []sweep.Sweepable

	pages := athena.NewListDataCatalogsPaginator(conn, &athena.ListDataCatalogsInput{})
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, v := range page.DataCatalogsSummary {
			name := aws.ToString(v.CatalogName)
			ctx := tflog.SetField(ctx, logging.ResourceAttributeKey(names.AttrName), name)

			// AwsDataCatalog is the account's default Glue Data Catalog and can't be deleted
			if name == "AwsDataCatalog" {
				tflog.Info(ctx, "Skipping resource", map[string]any{
					"skip_reason": "Default data catalog",
				})
				continue
			}

			// A deleted FEDERATED data catalog is still listed, with status DELETE_COMPLETE, for some time after deletion
			if v.Status == awstypes.DataCatalogStatusDeleteComplete {
				tflog.Info(ctx, "Skipping resource", map[string]any{
					"skip_reason":    "Data catalog deleted",
					names.AttrStatus: v.Status,
				})
				continue
			}

			r := resourceDataCatalog()
			d := r.Data(nil)
			d.SetId(name)

			sweepResources = append(sweepResources, sweep.NewSweepResource(r, d, client))
		}
	}

	return sweepResources, nil
}

func sweepDatabases(ctx context.Context, client *conns.AWSClient) ([]sweep.Sweepable, error) {
	conn := client.AthenaClient(ctx)
	var sweepResources []sweep.Sweepable

	// aws_athena_database only manages databases in AwsDataCatalog, which are Glue databases swept by aws_glue_catalog_database.
	// Databases in other data catalogs can't be deleted correctly by the resource.
	pages := athena.NewListDataCatalogsPaginator(conn, &athena.ListDataCatalogsInput{})
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, v := range page.DataCatalogsSummary {
			catalogName := aws.ToString(v.CatalogName)
			ctx := tflog.SetField(ctx, "catalog_name", catalogName)

			// A deleted FEDERATED data catalog is still listed, with status DELETE_COMPLETE, for some time after deletion
			if v.Status == awstypes.DataCatalogStatusDeleteComplete {
				tflog.Info(ctx, "Skipping data catalog", map[string]any{
					"skip_reason":    "Data catalog deleted",
					names.AttrStatus: v.Status,
				})
				continue
			}

			var skipReason string
			switch v.Type {
			case awstypes.DataCatalogTypeGlue:
				skipReason = "Glue Data Catalog, swept by aws_glue_catalog_database"
			case awstypes.DataCatalogTypeHive:
				skipReason = "Hive metastore databases not supported by sweeper"
			case awstypes.DataCatalogTypeLambda, awstypes.DataCatalogTypeFederated:
				skipReason = "Federated data source, databases belong to the external source system"
			default:
				skipReason = "Unrecognized data catalog type"
			}

			input := athena.ListDatabasesInput{
				CatalogName: aws.String(catalogName),
			}
			pages := athena.NewListDatabasesPaginator(conn, &input)
			for pages.HasMorePages() {
				page, err := pages.NextPage(ctx)
				// Listing databases in a LAMBDA, HIVE, or FEDERATED data catalog invokes the catalog's connector Lambda function,
				// which fails if the function no longer exists or can't be invoked
				if v.Type != awstypes.DataCatalogTypeGlue && errs.IsA[*awstypes.MetadataException](err) {
					tflog.Warn(ctx, "Skipping data catalog", map[string]any{
						"skip_reason":  skipReason,
						"catalog_type": v.Type,
						"error":        err,
					})
					break
				}
				if err != nil {
					return nil, err
				}

				for _, db := range page.DatabaseList {
					ctx := tflog.SetField(ctx, logging.ResourceAttributeKey(names.AttrName), aws.ToString(db.Name))

					tflog.Info(ctx, "Skipping resource", map[string]any{
						"skip_reason":  skipReason,
						"catalog_type": v.Type,
					})
				}
			}
		}
	}

	return sweepResources, nil
}

func sweepWorkGroups(region string) error {
	ctx := sweep.Context(region)
	client, err := sweep.SharedRegionalSweepClient(ctx, region)
	if err != nil {
		return fmt.Errorf("getting client: %w", err)
	}
	conn := client.AthenaClient(ctx)
	input := &athena.ListWorkGroupsInput{}
	sweepResources := make([]sweep.Sweepable, 0)

	pages := athena.NewListWorkGroupsPaginator(conn, input)
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)

		if awsv2.SkipSweepError(err) {
			log.Printf("[WARN] Skipping Athena WorkGroup sweep for %s: %s", region, err)
			return nil
		}

		if err != nil {
			return fmt.Errorf("error listing Athena WorkGroups (%s): %w", region, err)
		}

		for _, v := range page.WorkGroups {
			name := aws.ToString(v.Name)

			if name == "primary" {
				log.Printf("[INFO] Skipping Athena WorkGroup %s", name)
				continue
			}

			r := resourceWorkGroup()
			d := r.Data(nil)
			d.SetId(name)
			d.Set(names.AttrForceDestroy, true)

			sweepResources = append(sweepResources, sweep.NewSweepResource(r, d, client))
		}
	}

	err = sweep.SweepOrchestrator(ctx, sweepResources)

	if err != nil {
		return fmt.Errorf("error sweeping Athena WorkGroups (%s): %w", region, err)
	}

	return nil
}

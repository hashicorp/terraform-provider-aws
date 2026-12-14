// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package redshiftserverless_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/redshiftserverless"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/internal/create"
	tfredshiftserverless "github.com/hashicorp/terraform-provider-aws/internal/service/redshiftserverless"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// express-default is a single per-account/region resource, so the tests must run
// serially to avoid fighting over the same underlying configuration.
func TestAccRedshiftServerlessExpressConfiguration_serial(t *testing.T) {
	t.Parallel()

	testCases := map[string]func(t *testing.T){
		acctest.CtBasic:     testAccExpressConfiguration_basic,
		"configParameters":  testAccExpressConfiguration_configParameters,
		"maxCapacity":       testAccExpressConfiguration_maxCapacity,
		"loggingCloudWatch": testAccExpressConfiguration_loggingCloudWatch,
		"loggingS3Tables":   testAccExpressConfiguration_loggingS3Tables,
		"Identity":          testAccRedshiftServerlessExpressConfiguration_identitySerial,
	}

	acctest.RunSerialTests1Level(t, testCases, 0)
}

// No disappears test: express-default is non-deletable (no delete API; the Delete
// handler resets it to defaults), so it cannot be made to "disappear".

func testAccExpressConfiguration_basic(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_redshiftserverless_express_configuration.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.RedshiftServerlessServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             acctest.CheckDestroyNoop,
		Steps: []resource.TestStep{
			{
				Config: testAccExpressConfigurationConfig_basic(),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckExpressConfigurationExists(ctx, t, resourceName),
					acctest.CheckResourceAttrRegionalARN(ctx, resourceName, names.AttrARN, "redshift-serverless", "workgroup/express/express-default"),
					resource.TestCheckResourceAttr(resourceName, "workgroup_name", "express-default"),
					resource.TestCheckResourceAttr(resourceName, "db_name", "dev"),
					resource.TestCheckResourceAttr(resourceName, "endpoint.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "endpoint.0.port", "5439"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccExpressConfiguration_configParameters(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_redshiftserverless_express_configuration.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.RedshiftServerlessServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             acctest.CheckDestroyNoop,
		Steps: []resource.TestStep{
			{
				Config: testAccExpressConfigurationConfig_configParameters("tftest", "3600"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckExpressConfigurationExists(ctx, t, resourceName),
					// Only the managed keys are reflected back; server defaults are filtered out.
					resource.TestCheckResourceAttr(resourceName, "config_parameter.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "config_parameter.*", map[string]string{
						"parameter_key":   "query_group",
						"parameter_value": "tftest",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "config_parameter.*", map[string]string{
						"parameter_key":   "max_query_execution_time",
						"parameter_value": "3600",
					}),
				),
				// The API returns ~25 params with server defaults; the drift filter must
				// keep them out of state so a refresh produces no diff (see flatten).
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				// Update one parameter's value.
				Config: testAccExpressConfigurationConfig_configParameters("tfupdated", "7200"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckExpressConfigurationExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "config_parameter.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "config_parameter.*", map[string]string{
						"parameter_key":   "query_group",
						"parameter_value": "tfupdated",
					}),
				),
			},
			{
				// Clear: no managed parameters remain in state.
				Config: testAccExpressConfigurationConfig_basic(),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckExpressConfigurationExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "config_parameter.#", "0"),
				),
			},
		},
	})
}

func testAccExpressConfiguration_maxCapacity(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_redshiftserverless_express_configuration.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.RedshiftServerlessServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             acctest.CheckDestroyNoop,
		Steps: []resource.TestStep{
			{
				Config: testAccExpressConfigurationConfig_maxCapacity(128),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckExpressConfigurationExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, names.AttrMaxCapacity, "128"),
				),
			},
			{
				Config: testAccExpressConfigurationConfig_maxCapacity(256),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckExpressConfigurationExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, names.AttrMaxCapacity, "256"),
				),
			},
		},
	})
}

func testAccExpressConfiguration_loggingCloudWatch(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_redshiftserverless_express_configuration.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.RedshiftServerlessServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             acctest.CheckDestroyNoop,
		Steps: []resource.TestStep{
			{
				Config: testAccExpressConfigurationConfig_logExports(`["useractivitylog", "connectionlog"]`),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckExpressConfigurationExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "logging_configuration.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "logging_configuration.0.log_exports.#", "2"),
				),
			},
			{
				// Log exports replace (not merge): the list becomes exactly what's sent.
				Config: testAccExpressConfigurationConfig_logExports(`["userlog"]`),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckExpressConfigurationExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "logging_configuration.0.log_exports.#", "1"),
					resource.TestCheckTypeSetElemAttr(resourceName, "logging_configuration.0.log_exports.*", "userlog"),
				),
			},
			{
				// Empty list turns all exports off.
				Config: testAccExpressConfigurationConfig_logExports(`[]`),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckExpressConfigurationExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "logging_configuration.0.log_exports.#", "0"),
				),
			},
		},
	})
}

func testAccExpressConfiguration_loggingS3Tables(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_redshiftserverless_express_configuration.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.RedshiftServerlessServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             acctest.CheckDestroyNoop,
		Steps: []resource.TestStep{
			{
				Config: testAccExpressConfigurationConfig_s3TablesEnable(),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckExpressConfigurationExists(ctx, t, resourceName),
					// Write-only inputs are preserved from config.
					resource.TestCheckResourceAttr(resourceName, "logging_configuration.0.s3_table_action", "Enable"),
					resource.TestCheckResourceAttr(resourceName, "logging_configuration.0.s3_table_granularity", "workgroup"),
					// Publishing status is computed/read-only.
					resource.TestCheckResourceAttr(resourceName, "logging_configuration.0.s3_table_publish_status.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "logging_configuration.0.s3_table_publish_status.0.s3_table_namespace", "express_default_sys"),
				),
				// A refresh re-reads the API, which doesn't return the write-only S3
				// inputs; flatten must restore them from state or the plan drifts.
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				// Add log_exports while the S3 Tables inputs stay identical. The update
				// sends a fresh log_exports call plus an unchanged S3 Tables call; this
				// step fails if re-sending the unchanged S3 values is rejected.
				Config: testAccExpressConfigurationConfig_s3TablesWithLogExports(),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckExpressConfigurationExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "logging_configuration.0.log_exports.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "logging_configuration.0.s3_table_action", "Enable"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				Config: testAccExpressConfigurationConfig_s3TablesDisable(),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckExpressConfigurationExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "logging_configuration.0.s3_table_action", "Disable"),
				),
			},
		},
	})
}

func testAccCheckExpressConfigurationExists(ctx context.Context, t *testing.T, n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		_, ok := s.RootModule().Resources[n]
		if !ok {
			return create.Error(names.RedshiftServerless, create.ErrActionCheckingExistence, tfredshiftserverless.ResNameExpressConfiguration, n, errors.New("not found in state"))
		}

		conn := acctest.ProviderMeta(ctx, t).RedshiftServerlessClient(ctx)

		if _, err := conn.GetExpressConfiguration(ctx, &redshiftserverless.GetExpressConfigurationInput{}); err != nil {
			return create.Error(names.RedshiftServerless, create.ErrActionCheckingExistence, tfredshiftserverless.ResNameExpressConfiguration, n, err)
		}

		return nil
	}
}

func testAccExpressConfigurationConfig_basic() string {
	return `
resource "aws_redshiftserverless_express_configuration" "test" {}
`
}

func testAccExpressConfigurationConfig_configParameters(queryGroup, maxQueryExecutionTime string) string {
	return fmt.Sprintf(`
resource "aws_redshiftserverless_express_configuration" "test" {
  config_parameter {
    parameter_key   = "query_group"
    parameter_value = %[1]q
  }

  config_parameter {
    parameter_key   = "max_query_execution_time"
    parameter_value = %[2]q
  }
}
`, queryGroup, maxQueryExecutionTime)
}

func testAccExpressConfigurationConfig_maxCapacity(maxCapacity int) string {
	return fmt.Sprintf(`
resource "aws_redshiftserverless_express_configuration" "test" {
  max_capacity = %[1]d
}
`, maxCapacity)
}

func testAccExpressConfigurationConfig_logExports(logExports string) string {
	return fmt.Sprintf(`
resource "aws_redshiftserverless_express_configuration" "test" {
  logging_configuration {
    log_exports = %[1]s
  }
}
`, logExports)
}

func testAccExpressConfigurationConfig_s3TablesEnable() string {
	return `
resource "aws_redshiftserverless_express_configuration" "test" {
  logging_configuration {
    log_destination_type = "s3table"
    s3_table_action      = "Enable"
    s3_table_names       = ["sys_query_history"]
    s3_table_granularity = "workgroup"
  }
}
`
}

func testAccExpressConfigurationConfig_s3TablesWithLogExports() string {
	return `
resource "aws_redshiftserverless_express_configuration" "test" {
  logging_configuration {
    log_exports          = ["userlog"]
    log_destination_type = "s3table"
    s3_table_action      = "Enable"
    s3_table_names       = ["sys_query_history"]
    s3_table_granularity = "workgroup"
  }
}
`
}

func testAccExpressConfigurationConfig_s3TablesDisable() string {
	return `
resource "aws_redshiftserverless_express_configuration" "test" {
  logging_configuration {
    log_destination_type = "s3table"
    s3_table_action      = "Disable"
  }
}
`
}

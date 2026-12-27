// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mwaa_test

import (
	"testing"

	"github.com/YakDriver/regexache"
	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccMWAAEnvironmentDataSource_basic(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_mwaa_environment.test"
	dataSourceName := "data.aws_mwaa_environment.test"

	stateChecks := []statecheck.StateCheck{
		statecheck.ExpectKnownValue(dataSourceName, tfjsonpath.New(names.AttrCreatedAt), knownvalue.NotNull()),
		statecheck.ExpectKnownValue(dataSourceName, tfjsonpath.New("last_updated"), knownvalue.NotNull()),
	}
	for _, attr := range []string{
		"airflow_configuration_options",
		"airflow_version",
		names.AttrARN,
		"dag_s3_path",
		"database_vpc_endpoint_service",
		"endpoint_management",
		"environment_class",
		names.AttrExecutionRoleARN,
		names.AttrKMSKey,
		names.AttrLoggingConfiguration,
		"max_webservers",
		"max_workers",
		"min_webservers",
		"min_workers",
		names.AttrName,
		names.AttrNetworkConfiguration,
		"plugins_s3_path",
		"requirements_s3_path",
		"schedulers",
		names.AttrServiceRoleARN,
		"source_bucket_arn",
		"startup_script_s3_path",
		names.AttrStatus,
		names.AttrTags,
		"webserver_access_mode",
		"webserver_url",
		"webserver_vpc_endpoint_service",
		"weekly_maintenance_window_start",
	} {
		stateChecks = append(stateChecks, statecheck.CompareValuePairs(dataSourceName, tfjsonpath.New(attr), resourceName, tfjsonpath.New(attr), compare.ValuesSame()))
	}

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.MWAAServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckEnvironmentDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config:            testAccEnvironmentDataSourceConfig_basic(rName),
				ConfigStateChecks: stateChecks,
			},
		},
	})
}

func TestAccMWAAEnvironmentDataSource_nonExistent(t *testing.T) {
	ctx := acctest.Context(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.MWAAServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccEnvironmentDataSourceConfig_nonExistent,
				ExpectError: regexache.MustCompile(`couldn't find resource`),
			},
		},
	})
}

func testAccEnvironmentDataSourceConfig_basic(rName string) string {
	return acctest.ConfigCompose(testAccEnvironmentConfig_full(rName), `
data "aws_mwaa_environment" "test" {
  name = aws_mwaa_environment.test.name
}
`)
}

const testAccEnvironmentDataSourceConfig_nonExistent = `
data "aws_mwaa_environment" "test" {
  name = "tf-acc-test-does-not-exist"
}
`

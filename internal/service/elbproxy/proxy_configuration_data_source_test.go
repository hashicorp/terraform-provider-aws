// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package elbproxy_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccELBProxyProxyConfigurationDataSource_basic(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	dataSourceName := "data.aws_elbproxy_proxy_configuration.test"
	resourceName := "aws_elbproxy_proxy.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ELBProxyServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckProxyDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccProxyConfigurationDataSourceConfig_basic(rName),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs(dataSourceName, tfjsonpath.New(names.AttrARN), resourceName, tfjsonpath.New(names.AttrARN), compare.ValuesSame()),
					statecheck.CompareValuePairs(dataSourceName, tfjsonpath.New("file"), resourceName, tfjsonpath.New(names.AttrConfiguration).AtSliceIndex(0).AtMapKey("file"), compare.ValuesSame()),
					statecheck.ExpectKnownValue(dataSourceName, tfjsonpath.New("archive_base64"), knownvalue.Null()),
				},
			},
		},
	})
}

func TestAccELBProxyProxyConfigurationDataSource_includeArchive(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	dataSourceName := "data.aws_elbproxy_proxy_configuration.test"
	resourceName := "aws_elbproxy_proxy.test"
	archive := testAccProxyArchiveBase64(t, "archive one")

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ELBProxyServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckProxyDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccProxyConfigurationDataSourceConfig_includeArchive(rName, archive, false),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs(dataSourceName, tfjsonpath.New("file"), resourceName, tfjsonpath.New(names.AttrConfiguration).AtSliceIndex(0).AtMapKey("file"), compare.ValuesSame()),
					statecheck.ExpectKnownValue(dataSourceName, tfjsonpath.New("archive_base64"), knownvalue.Null()),
				},
			},
			{
				Config: testAccProxyConfigurationDataSourceConfig_includeArchive(rName, archive, true),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs(dataSourceName, tfjsonpath.New("file"), resourceName, tfjsonpath.New(names.AttrConfiguration).AtSliceIndex(0).AtMapKey("file"), compare.ValuesSame()),
					statecheck.ExpectKnownValue(dataSourceName, tfjsonpath.New("archive_base64"), knownvalue.StringExact(archive)),
				},
			},
		},
	})
}

func testAccProxyConfigurationDataSourceConfig_basic(rName string) string {
	return acctest.ConfigCompose(testAccProxyConfig_basic(rName), `
data "aws_elbproxy_proxy_configuration" "test" {
  arn = aws_elbproxy_proxy.test.arn
}
`)
}

func testAccProxyConfigurationDataSourceConfig_includeArchive(rName, archive string, includeArchive bool) string {
	return acctest.ConfigCompose(testAccProxyConfig_configurationArchive(rName, archive), fmt.Sprintf(`
data "aws_elbproxy_proxy_configuration" "test" {
  arn             = aws_elbproxy_proxy.test.arn
  include_archive = %[1]t
}
`, includeArchive))
}

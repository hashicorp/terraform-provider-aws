// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package elbproxy_test

import (
	"testing"

	"github.com/YakDriver/regexache"
	awstypes "github.com/aws/aws-sdk-go-v2/service/elbproxy/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccELBProxyProxyVersionsDataSource_basic(t *testing.T) {
	ctx := acctest.Context(t)
	dataSourceName := "data.aws_elbproxy_proxy_versions.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ELBProxyServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccProxyVersionsDataSourceConfig_basic(),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(dataSourceName, tfjsonpath.New("proxy_versions"), knownvalue.ListPartial(map[int]knownvalue.Check{
						0: knownvalue.ObjectExact(map[string]knownvalue.Check{
							names.AttrType:    knownvalue.StringExact(string(awstypes.ProxyTypeEnvoy)),
							names.AttrVersion: knownvalue.StringRegexp(regexache.MustCompile(`^\d+\.\d+$`)),
						}),
					})),
					statecheck.ExpectKnownValue(dataSourceName, tfjsonpath.New(names.AttrType), knownvalue.StringExact(string(awstypes.ProxyTypeEnvoy))),
				},
			},
		},
	})
}

func testAccProxyVersionsDataSourceConfig_basic() string {
	return `
data "aws_elbproxy_proxy_versions" "test" {
  type = "envoy"
}
`
}

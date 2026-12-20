// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package networkmanager_test

import (
	"fmt"
	"testing"

	"github.com/YakDriver/regexache"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccNetworkManagerCoreNetworkDryRunRoutesDataSource_basic(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	dataSourceName := "data.aws_networkmanager_core_network_dry_run_routes.test"
	addedDataSourceName := "data.aws_networkmanager_core_network_dry_run_routes.added"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:     func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:   acctest.ErrorCheck(t, names.NetworkManagerServiceID),
		CheckDestroy: testAccCheckCoreNetworkDestroy(ctx, t),
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			// The dry run is started by an action.
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Version 2 adds a static default route to the VPC attachment and is put without being executed.
				Config: testAccCoreNetworkDryRunRoutesDataSourceConfig_base(rName),
				Check:  testAccPutCoreNetworkPolicyVersion(ctx, t, "aws_networkmanager_core_network.test", "data.aws_networkmanager_core_network_policy_document.routes", 2),
			},
			{
				Config:      testAccCoreNetworkDryRunRoutesDataSourceConfig_basic(rName, "prod"),
				ExpectError: regexache.MustCompile(`no\s+dry\s+run\s+results`),
			},
			{
				Config: testAccCoreNetworkDryRunRoutesDataSourceConfig_dryRun(rName),
			},
			{
				Config: acctest.ConfigCompose(testAccCoreNetworkDryRunRoutesDataSourceConfig_dryRun(rName), testAccCoreNetworkDryRunRoutesDataSourceConfig_dataSources("prod")),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceName, "change_set_state", "READY_TO_EXECUTE"),
					resource.TestCheckResourceAttr(dataSourceName, "dry_run_state", "AVAILABLE"),
					resource.TestCheckResourceAttrSet(dataSourceName, "dry_run_updated_at"),
					resource.TestCheckResourceAttr(dataSourceName, "network_routes.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(dataSourceName, "network_routes.*", map[string]string{
						"destination_cidr_block": "0.0.0.0/0",
						"dry_run_change_state":   "ADDED",
						names.AttrType:           "STATIC",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(dataSourceName, "network_routes.*", map[string]string{
						"destination_cidr_block": "10.0.0.0/16",
						"dry_run_change_state":   "NO_CHANGES",
					}),
					resource.TestCheckResourceAttr(addedDataSourceName, "network_routes.#", "1"),
					resource.TestCheckResourceAttr(addedDataSourceName, "network_routes.0.destination_cidr_block", "0.0.0.0/0"),
					resource.TestCheckResourceAttrPair(addedDataSourceName, "network_routes.0.destinations.0.core_network_attachment_id", "aws_networkmanager_vpc_attachment.test", names.AttrID),
				),
			},
			{
				Config:      acctest.ConfigCompose(testAccCoreNetworkDryRunRoutesDataSourceConfig_dryRun(rName), testAccCoreNetworkDryRunRoutesDataSourceConfig_dataSources("nope")),
				ExpectError: regexache.MustCompile(`segment\s+nope\s+not\s+found`),
			},
		},
	})
}

func testAccCoreNetworkDryRunRoutesDataSourceConfig_routes() string {
	return fmt.Sprintf(`
data "aws_networkmanager_core_network_policy_document" "routes" {
  core_network_configuration {
    asn_ranges = ["64512-65534"]

    edge_locations {
      location = %[1]q
    }
  }

  segments {
    name                          = "prod"
    require_attachment_acceptance = false
  }

  attachment_policies {
    rule_number     = 1
    condition_logic = "or"

    conditions {
      type = "any"
    }

    action {
      association_method = "constant"
      segment            = "prod"
    }
  }

  segment_actions {
    action                  = "create-route"
    segment                 = "prod"
    destination_cidr_blocks = ["0.0.0.0/0"]
    destinations            = [aws_networkmanager_vpc_attachment.test.id]
  }
}
`, acctest.Region())
}

func testAccCoreNetworkDryRunRoutesDataSourceConfig_base(rName string) string {
	return acctest.ConfigCompose(testAccCoreNetworkPolicyDryRunConfig_base(rName), testAccCoreNetworkDryRunRoutesDataSourceConfig_routes())
}

func testAccCoreNetworkDryRunRoutesDataSourceConfig_dryRun(rName string) string {
	return acctest.ConfigCompose(testAccStartCoreNetworkPolicyDryRunActionConfig_basic(rName, 2, "1"), testAccCoreNetworkDryRunRoutesDataSourceConfig_routes())
}

func testAccCoreNetworkDryRunRoutesDataSourceConfig_basic(rName, segmentName string) string {
	return acctest.ConfigCompose(testAccCoreNetworkDryRunRoutesDataSourceConfig_base(rName), testAccCoreNetworkDryRunRoutesDataSourceConfig_dataSources(segmentName))
}

func testAccCoreNetworkDryRunRoutesDataSourceConfig_dataSources(segmentName string) string {
	return fmt.Sprintf(`
data "aws_networkmanager_core_network_dry_run_routes" "test" {
  core_network_id   = aws_networkmanager_core_network.test.id
  policy_version_id = 2
  edge_location     = %[1]q
  segment_name      = %[2]q
}

data "aws_networkmanager_core_network_dry_run_routes" "added" {
  core_network_id       = aws_networkmanager_core_network.test.id
  policy_version_id     = 2
  edge_location         = %[1]q
  segment_name          = %[2]q
  dry_run_change_states = ["ADDED"]
}
`, acctest.Region(), segmentName)
}

// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ec2_test

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfec2 "github.com/hashicorp/terraform-provider-aws/internal/service/ec2"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// Secondary networks have a low default quota. Serialize at the resource test
// level so the total number of networks stays within the quota.
func TestAccEC2VirtualEdgeNetworkGateway_serial(t *testing.T) {
	t.Parallel()

	testCases := map[string]func(t *testing.T){
		acctest.CtBasic:      testAccEC2VirtualEdgeNetworkGateway_basic,
		acctest.CtDisappears: testAccEC2VirtualEdgeNetworkGateway_disappears,
		"Identity":           testAccEC2VirtualEdgeNetworkGateway_identitySerial,
	}

	acctest.RunSerialTests1Level(t, testCases, 0)
}

func testAccEC2VirtualEdgeNetworkGateway_basic(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_ec2_virtual_edge_network_gateway.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckSecondaryNetwork(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVirtualEdgeNetworkGatewayDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVirtualEdgeNetworkGatewayConfig_basic(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVirtualEdgeNetworkGatewayExists(ctx, t, resourceName),
					acctest.CheckResourceAttrRegionalARNFormat(ctx, resourceName, names.AttrARN, "ec2", "virtual-edge-network-gateway/{id}"),
					resource.TestCheckResourceAttrSet(resourceName, names.AttrOwnerID),
					resource.TestCheckResourceAttrSet(resourceName, names.AttrState),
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

func testAccEC2VirtualEdgeNetworkGateway_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_ec2_virtual_edge_network_gateway.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckSecondaryNetwork(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVirtualEdgeNetworkGatewayDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVirtualEdgeNetworkGatewayConfig_basic(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVirtualEdgeNetworkGatewayExists(ctx, t, resourceName),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfec2.ResourceVirtualEdgeNetworkGateway, resourceName),
				),
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
			},
		},
	})
}

func testAccCheckVirtualEdgeNetworkGatewayExists(ctx context.Context, t *testing.T, n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).EC2Client(ctx)

		_, err := tfec2.FindVirtualEdgeNetworkGatewayByID(ctx, conn, rs.Primary.ID)

		return err
	}
}

func testAccCheckVirtualEdgeNetworkGatewayDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).EC2Client(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_ec2_virtual_edge_network_gateway" {
				continue
			}

			_, err := tfec2.FindVirtualEdgeNetworkGatewayByID(ctx, conn, rs.Primary.ID)
			if retry.NotFound(err) {
				continue
			}
			if err != nil {
				return err
			}

			return fmt.Errorf("EC2 Virtual Edge Network Gateway %s still exists", rs.Primary.ID)
		}

		return nil
	}
}

func testAccVirtualEdgeNetworkGatewayConfig_basic() string {
	return acctest.ConfigCompose(
		testAccVirtualEdgeNetworkAZConfig(),
		`
resource "aws_ec2_virtual_edge_network_gateway" "test" {
  secondary_network_id = aws_ec2_secondary_network.test.id
}

resource "aws_ec2_secondary_network" "test" {
  network_type         = "virtual-edge"
  availability_zone_id = data.aws_availability_zones.available.zone_ids[0]
  vlan_mode            = "access"
  default_native_vlan  = 1
}
`)
}

// testAccVirtualEdgeNetworkAZConfig pins the availability zone used by the virtual edge
// network tests, because the service is only available in specific zones.
// Override the default with TF_ACC_SECONDARY_NETWORK_AZ_ID.
func testAccVirtualEdgeNetworkAZConfig() string {
	zoneID := os.Getenv("TF_ACC_SECONDARY_NETWORK_AZ_ID")
	if zoneID == "" {
		zoneID = "use1-az6"
	}

	return fmt.Sprintf(`
data "aws_availability_zones" "available" {
  state = "available"

  filter {
    name   = "zone-id"
    values = [%[1]q]
  }
}
`, zoneID)
}

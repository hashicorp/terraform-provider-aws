// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ec2_test

import (
	"context"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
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
func TestAccEC2VirtualEdgeNetworkGatewayRoute_serial(t *testing.T) {
	t.Parallel()

	testCases := map[string]func(t *testing.T){
		acctest.CtBasic:      testAccEC2VirtualEdgeNetworkGatewayRoute_basic,
		acctest.CtDisappears: testAccEC2VirtualEdgeNetworkGatewayRoute_disappears,
	}

	acctest.RunSerialTests1Level(t, testCases, 0)
}

func testAccEC2VirtualEdgeNetworkGatewayRoute_basic(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_ec2_virtual_edge_network_gateway_route.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckSecondaryNetwork(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVirtualEdgeNetworkGatewayRouteDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVirtualEdgeNetworkGatewayRouteConfig_basic(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVirtualEdgeNetworkGatewayRouteExists(ctx, t, resourceName),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    testAccVirtualEdgeNetworkGatewayRouteImportStateIDFunc(resourceName),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "virtual_edge_network_gateway_route_table_id",
			},
		},
	})
}

func testAccEC2VirtualEdgeNetworkGatewayRoute_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_ec2_virtual_edge_network_gateway_route.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckSecondaryNetwork(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVirtualEdgeNetworkGatewayRouteDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVirtualEdgeNetworkGatewayRouteConfig_basic(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVirtualEdgeNetworkGatewayRouteExists(ctx, t, resourceName),
					acctest.CheckFrameworkResourceDisappearsWithStateFunc(ctx, t, tfec2.ResourceVirtualEdgeNetworkGatewayRoute, resourceName, func(ctx context.Context, state *tfsdk.State, is *terraform.InstanceState) error {
						for _, k := range []string{"virtual_edge_network_gateway_route_table_id", "ipv4_destination_cidr_block"} {
							v, ok := is.Attributes[k]
							if !ok {
								return fmt.Errorf("identifying attribute %q not defined", k)
							}
							state.SetAttribute(ctx, path.Root(k), v)
						}

						return nil
					}),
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

func testAccCheckVirtualEdgeNetworkGatewayRouteExists(ctx context.Context, t *testing.T, n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).EC2Client(ctx)

		_, err := tfec2.FindVirtualEdgeNetworkGatewayRouteByTwoPartKey(ctx, conn, rs.Primary.Attributes["virtual_edge_network_gateway_route_table_id"], rs.Primary.Attributes["ipv4_destination_cidr_block"])

		return err
	}
}

func testAccCheckVirtualEdgeNetworkGatewayRouteDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).EC2Client(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_ec2_virtual_edge_network_gateway_route" {
				continue
			}

			_, err := tfec2.FindVirtualEdgeNetworkGatewayRouteByTwoPartKey(ctx, conn, rs.Primary.Attributes["virtual_edge_network_gateway_route_table_id"], rs.Primary.Attributes["ipv4_destination_cidr_block"])
			if retry.NotFound(err) {
				continue
			}
			if err != nil {
				return err
			}

			return fmt.Errorf("EC2 Virtual Edge Network Gateway Route %s still exists", rs.Primary.ID)
		}

		return nil
	}
}

func testAccVirtualEdgeNetworkGatewayRouteImportStateIDFunc(n string) resource.ImportStateIdFunc {
	return func(s *terraform.State) (string, error) {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return "", fmt.Errorf("Not found: %s", n)
		}

		return fmt.Sprintf("%s,%s", rs.Primary.Attributes["virtual_edge_network_gateway_route_table_id"], rs.Primary.Attributes["ipv4_destination_cidr_block"]), nil
	}
}

func testAccVirtualEdgeNetworkGatewayRouteConfig_basic() string {
	return acctest.ConfigCompose(
		testAccVirtualEdgeNetworkAZConfig(),
		`
resource "aws_ec2_virtual_edge_network_gateway_route" "test" {
  virtual_edge_network_gateway_route_table_id = aws_ec2_virtual_edge_network_gateway_route_table.test.id
  ipv4_destination_cidr_block                 = "192.0.2.0/24"
  target_type                                 = "subnet"

  target {
    secondary_subnet_id = aws_ec2_secondary_subnet.test.id
  }
}

resource "aws_ec2_virtual_edge_network_gateway_route_table" "test" {
  virtual_edge_network_gateway_id = aws_ec2_virtual_edge_network_gateway.test.id
  address_type                    = "ipv4"
}

resource "aws_ec2_virtual_edge_network_gateway" "test" {
  secondary_network_id = aws_ec2_secondary_network.test.id
}

resource "aws_ec2_secondary_subnet" "test" {
  secondary_network_id = aws_ec2_secondary_network.test.id
  ipv4_cidr_block      = "10.0.0.0/28"
  availability_zone_id = data.aws_availability_zones.available.zone_ids[0]
}

resource "aws_ec2_secondary_network" "test" {
  network_type         = "virtual-edge"
  availability_zone_id = data.aws_availability_zones.available.zone_ids[0]
  vlan_mode            = "access"
  default_native_vlan  = 1
}
`)
}

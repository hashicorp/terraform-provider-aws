// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ec2_test

import (
	"context"
	"fmt"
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
func TestAccEC2VirtualEdgeNetworkRouteServerPeer_serial(t *testing.T) {
	t.Parallel()

	testCases := map[string]func(t *testing.T){
		acctest.CtBasic:      testAccEC2VirtualEdgeNetworkRouteServerPeer_basic,
		acctest.CtDisappears: testAccEC2VirtualEdgeNetworkRouteServerPeer_disappears,
		"Identity":           testAccEC2VirtualEdgeNetworkRouteServerPeer_identitySerial,
	}

	acctest.RunSerialTests1Level(t, testCases, 0)
}

func testAccEC2VirtualEdgeNetworkRouteServerPeer_basic(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_ec2_virtual_edge_network_route_server_peer.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckSecondaryNetwork(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVirtualEdgeNetworkRouteServerPeerDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVirtualEdgeNetworkRouteServerPeerConfig_basic(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVirtualEdgeNetworkRouteServerPeerExists(ctx, t, resourceName),
					acctest.CheckResourceAttrRegionalARNFormat(ctx, resourceName, names.AttrARN, "ec2", "virtual-edge-network-route-server-peer/{id}"),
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

func testAccEC2VirtualEdgeNetworkRouteServerPeer_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_ec2_virtual_edge_network_route_server_peer.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckSecondaryNetwork(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVirtualEdgeNetworkRouteServerPeerDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVirtualEdgeNetworkRouteServerPeerConfig_basic(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVirtualEdgeNetworkRouteServerPeerExists(ctx, t, resourceName),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfec2.ResourceVirtualEdgeNetworkRouteServerPeer, resourceName),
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

func testAccCheckVirtualEdgeNetworkRouteServerPeerExists(ctx context.Context, t *testing.T, n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).EC2Client(ctx)

		_, err := tfec2.FindVirtualEdgeNetworkRouteServerPeerByID(ctx, conn, rs.Primary.ID)

		return err
	}
}

func testAccCheckVirtualEdgeNetworkRouteServerPeerDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).EC2Client(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_ec2_virtual_edge_network_route_server_peer" {
				continue
			}

			_, err := tfec2.FindVirtualEdgeNetworkRouteServerPeerByID(ctx, conn, rs.Primary.ID)
			if retry.NotFound(err) {
				continue
			}
			if err != nil {
				return err
			}

			return fmt.Errorf("EC2 Virtual Edge Network Route Server Peer %s still exists", rs.Primary.ID)
		}

		return nil
	}
}

func testAccVirtualEdgeNetworkRouteServerPeerConfig_basic() string {
	return acctest.ConfigCompose(
		testAccVirtualEdgeNetworkAZConfig(),
		`
resource "aws_ec2_virtual_edge_network_route_server_peer" "test" {
  secondary_subnet_id     = aws_ec2_secondary_subnet.test.id
  amazon_side_asn         = 64512
  ipv4_peer_address_range = "10.0.0.7/32"
  route_server_endpoint   = "endpoint-1"

  bgp_options {
    peer_asn = 64513
  }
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

// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ec2_test

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"testing"

	awstypes "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	intflex "github.com/hashicorp/terraform-provider-aws/internal/flex"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfec2 "github.com/hashicorp/terraform-provider-aws/internal/service/ec2"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// Secondary networks have a low default quota. Serialize at the resource test
// level so the total number of networks stays within the quota.
func TestAccEC2SecondaryNetworkACLEntry_serial(t *testing.T) {
	t.Parallel()

	testCases := map[string]func(t *testing.T){
		acctest.CtBasic:      testAccEC2SecondaryNetworkACLEntry_basic,
		acctest.CtDisappears: testAccEC2SecondaryNetworkACLEntry_disappears,
		"multiple":           testAccEC2SecondaryNetworkACLEntry_multiple,
	}

	acctest.RunSerialTests1Level(t, testCases, 0)
}

func testAccEC2SecondaryNetworkACLEntry_basic(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_ec2_secondary_network_acl_entry.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckSecondaryNetwork(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckSecondaryNetworkACLEntryDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccSecondaryNetworkACLEntryConfig_basic(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSecondaryNetworkACLEntryExists(ctx, t, resourceName),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    testAccSecondaryNetworkACLEntryImportStateIDFunc(resourceName),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "secondary_network_acl_id",
			},
		},
	})
}

// Creates several entries of one ACL in a single apply, including entries without ports (ICMP, all protocols).
// The ACL accepts one change at a time, and the API reports entries without ports with the range -1 to -1,
// which must not show up as a difference in the plan after apply.
func testAccEC2SecondaryNetworkACLEntry_multiple(t *testing.T) {
	ctx := acctest.Context(t)

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckSecondaryNetwork(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckSecondaryNetworkACLEntryDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccSecondaryNetworkACLEntryConfig_multiple(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSecondaryNetworkACLEntryExists(ctx, t, "aws_ec2_secondary_network_acl_entry.test_tcp"),
					testAccCheckSecondaryNetworkACLEntryExists(ctx, t, "aws_ec2_secondary_network_acl_entry.test_udp"),
					testAccCheckSecondaryNetworkACLEntryExists(ctx, t, "aws_ec2_secondary_network_acl_entry.test_icmp"),
					testAccCheckSecondaryNetworkACLEntryExists(ctx, t, "aws_ec2_secondary_network_acl_entry.test_all"),
				),
			},
		},
	})
}

func testAccEC2SecondaryNetworkACLEntry_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_ec2_secondary_network_acl_entry.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckSecondaryNetwork(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckSecondaryNetworkACLEntryDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccSecondaryNetworkACLEntryConfig_basic(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSecondaryNetworkACLEntryExists(ctx, t, resourceName),
					acctest.CheckFrameworkResourceDisappearsWithStateFunc(ctx, t, tfec2.ResourceSecondaryNetworkACLEntry, resourceName, func(ctx context.Context, state *tfsdk.State, is *terraform.InstanceState) error {
						for _, k := range []string{"secondary_network_acl_id", "direction"} {
							v, ok := is.Attributes[k]
							if !ok {
								return fmt.Errorf("identifying attribute %q not defined", k)
							}
							state.SetAttribute(ctx, path.Root(k), v)
						}
						v, ok := is.Attributes["rule_number"]
						if !ok {
							return errors.New(`identifying attribute "rule_number" not defined`)
						}
						state.SetAttribute(ctx, path.Root("rule_number"), intflex.StringValueToInt64Value(v))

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

func testAccCheckSecondaryNetworkACLEntryExists(ctx context.Context, t *testing.T, n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}
		ruleNumber, err := strconv.ParseInt(rs.Primary.Attributes["rule_number"], 10, 32)
		if err != nil {
			return err
		}

		conn := acctest.ProviderMeta(ctx, t).EC2Client(ctx)

		_, err = tfec2.FindSecondaryNetworkACLEntryByThreePartKey(ctx, conn, rs.Primary.Attributes["secondary_network_acl_id"], awstypes.SecondaryNetworkAclEntryDirection(rs.Primary.Attributes["direction"]), int32(ruleNumber))

		return err
	}
}

func testAccCheckSecondaryNetworkACLEntryDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).EC2Client(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_ec2_secondary_network_acl_entry" {
				continue
			}
			ruleNumber, err := strconv.ParseInt(rs.Primary.Attributes["rule_number"], 10, 32)
			if err != nil {
				return err
			}

			_, err = tfec2.FindSecondaryNetworkACLEntryByThreePartKey(ctx, conn, rs.Primary.Attributes["secondary_network_acl_id"], awstypes.SecondaryNetworkAclEntryDirection(rs.Primary.Attributes["direction"]), int32(ruleNumber))
			if retry.NotFound(err) {
				continue
			}
			if err != nil {
				return err
			}

			return fmt.Errorf("EC2 Secondary Network ACL Entry %s still exists", rs.Primary.ID)
		}

		return nil
	}
}

func testAccSecondaryNetworkACLEntryImportStateIDFunc(n string) resource.ImportStateIdFunc {
	return func(s *terraform.State) (string, error) {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return "", fmt.Errorf("Not found: %s", n)
		}

		return fmt.Sprintf("%s,%s,%s", rs.Primary.Attributes["secondary_network_acl_id"], rs.Primary.Attributes["direction"], rs.Primary.Attributes["rule_number"]), nil
	}
}

func testAccSecondaryNetworkACLEntryConfig_basic() string {
	return acctest.ConfigCompose(
		testAccVirtualEdgeNetworkAZConfig(),
		`
resource "aws_ec2_secondary_network_acl_entry" "test" {
  secondary_network_acl_id = aws_ec2_secondary_network_acl.test.id
  rule_number              = 100
  direction                = "ingress"
  action                   = "allow"
  protocol                 = 6
  ipv4_cidr_block          = "10.0.0.0/28"

  port_range {
    from = 443
    to   = 443
  }
}

resource "aws_ec2_secondary_network_acl" "test" {
  secondary_network_id = aws_ec2_secondary_network.test.id
  address_type         = "ipv4"
}

resource "aws_ec2_secondary_network" "test" {
  network_type         = "virtual-edge"
  availability_zone_id = data.aws_availability_zones.available.zone_ids[0]
  vlan_mode            = "access"
  default_native_vlan  = 1
}
`)
}

func testAccSecondaryNetworkACLEntryConfig_multiple() string {
	return acctest.ConfigCompose(
		testAccVirtualEdgeNetworkAZConfig(),
		`
resource "aws_ec2_secondary_network_acl_entry" "test_tcp" {
  secondary_network_acl_id = aws_ec2_secondary_network_acl.test.id
  rule_number              = 100
  direction                = "ingress"
  action                   = "allow"
  protocol                 = 6
  ipv4_cidr_block          = "10.0.0.0/28"

  port_range {
    from = 443
    to   = 443
  }
}

resource "aws_ec2_secondary_network_acl_entry" "test_udp" {
  secondary_network_acl_id = aws_ec2_secondary_network_acl.test.id
  rule_number              = 110
  direction                = "ingress"
  action                   = "allow"
  protocol                 = 17
  ipv4_cidr_block          = "10.0.0.0/28"

  port_range {
    from = 53
    to   = 53
  }
}

resource "aws_ec2_secondary_network_acl_entry" "test_icmp" {
  secondary_network_acl_id = aws_ec2_secondary_network_acl.test.id
  rule_number              = 120
  direction                = "ingress"
  action                   = "allow"
  protocol                 = 1
  ipv4_cidr_block          = "10.0.0.0/28"

  icmp_type_code {
    type = -1
    code = -1
  }
}

resource "aws_ec2_secondary_network_acl_entry" "test_all" {
  secondary_network_acl_id = aws_ec2_secondary_network_acl.test.id
  rule_number              = 100
  direction                = "egress"
  action                   = "allow"
  protocol                 = -1
  ipv4_cidr_block          = "10.0.0.0/28"
}

resource "aws_ec2_secondary_network_acl" "test" {
  secondary_network_id = aws_ec2_secondary_network.test.id
  address_type         = "ipv4"
}

resource "aws_ec2_secondary_network" "test" {
  network_type         = "virtual-edge"
  availability_zone_id = data.aws_availability_zones.available.zone_ids[0]
  vlan_mode            = "access"
  default_native_vlan  = 1
}
`)
}

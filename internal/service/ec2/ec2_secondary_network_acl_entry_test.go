// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ec2_test

import (
	"context"
	"errors"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	intflex "github.com/hashicorp/terraform-provider-aws/internal/flex"
	"strconv"
	"testing"

	awstypes "github.com/aws/aws-sdk-go-v2/service/ec2/types"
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
func TestAccEC2SecondaryNetworkAclEntry_serial(t *testing.T) {
	t.Parallel()

	testCases := map[string]func(t *testing.T){
		acctest.CtBasic:      testAccEC2SecondaryNetworkAclEntry_basic,
		acctest.CtDisappears: testAccEC2SecondaryNetworkAclEntry_disappears,
	}

	acctest.RunSerialTests1Level(t, testCases, 0)
}

func testAccEC2SecondaryNetworkAclEntry_basic(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_ec2_secondary_network_acl_entry.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckSecondaryNetwork(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckSecondaryNetworkAclEntryDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccSecondaryNetworkAclEntryConfig_basic(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSecondaryNetworkAclEntryExists(ctx, t, resourceName),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    testAccSecondaryNetworkAclEntryImportStateIDFunc(resourceName),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "secondary_network_acl_id",
			},
		},
	})
}

func testAccEC2SecondaryNetworkAclEntry_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_ec2_secondary_network_acl_entry.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckSecondaryNetwork(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckSecondaryNetworkAclEntryDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccSecondaryNetworkAclEntryConfig_basic(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSecondaryNetworkAclEntryExists(ctx, t, resourceName),
					acctest.CheckFrameworkResourceDisappearsWithStateFunc(ctx, t, tfec2.ResourceSecondaryNetworkAclEntry, resourceName, func(ctx context.Context, state *tfsdk.State, is *terraform.InstanceState) error {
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

func testAccCheckSecondaryNetworkAclEntryExists(ctx context.Context, t *testing.T, n string) resource.TestCheckFunc {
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

		_, err = tfec2.FindSecondaryNetworkAclEntryByThreePartKey(ctx, conn, rs.Primary.Attributes["secondary_network_acl_id"], awstypes.SecondaryNetworkAclEntryDirection(rs.Primary.Attributes["direction"]), int32(ruleNumber))

		return err
	}
}

func testAccCheckSecondaryNetworkAclEntryDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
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

			_, err = tfec2.FindSecondaryNetworkAclEntryByThreePartKey(ctx, conn, rs.Primary.Attributes["secondary_network_acl_id"], awstypes.SecondaryNetworkAclEntryDirection(rs.Primary.Attributes["direction"]), int32(ruleNumber))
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

func testAccSecondaryNetworkAclEntryImportStateIDFunc(n string) resource.ImportStateIdFunc {
	return func(s *terraform.State) (string, error) {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return "", fmt.Errorf("Not found: %s", n)
		}

		return fmt.Sprintf("%s,%s,%s", rs.Primary.Attributes["secondary_network_acl_id"], rs.Primary.Attributes["direction"], rs.Primary.Attributes["rule_number"]), nil
	}
}

func testAccSecondaryNetworkAclEntryConfig_basic() string {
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

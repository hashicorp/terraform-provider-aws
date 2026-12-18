// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ec2_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/YakDriver/regexache"
	awstypes "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	tfknownvalue "github.com/hashicorp/terraform-provider-aws/internal/acctest/knownvalue"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfec2 "github.com/hashicorp/terraform-provider-aws/internal/service/ec2"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccVPCIPAMPolicy_serial(t *testing.T) {
	t.Parallel()

	testCases := map[string]map[string]func(t *testing.T){
		"IPAMPolicy": {
			acctest.CtBasic:       testAccVPCIPAMPolicy_basic,
			acctest.CtDisappears:  testAccVPCIPAMPolicy_disappears,
			"tags":                testAccVPCIPAMPolicy_tags,
			"Identity":            testAccVPCIPAMPolicy_identitySerial,
			"ListBasic":           testAccVPCIPAMPolicy_List_basic,
			"ListIncludeResource": testAccVPCIPAMPolicy_List_includeResource,
			"ListRegionOverride":  testAccVPCIPAMPolicy_List_regionOverride,
		},
	}

	acctest.RunSerialTests2Levels(t, testCases, 0)
}

func testAccVPCIPAMPolicy_basic(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.IpamPolicy
	resourceName := "aws_vpc_ipam_policy.test"
	ipamResourceName := "aws_vpc_ipam.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckIPAMPolicyDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccIPAMPolicyConfig_basic(),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckIPAMPolicyExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttrPair(resourceName, "ipam_id", ipamResourceName, names.AttrID),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrARN), tfknownvalue.GlobalARNRegexp("ec2", regexache.MustCompile(`ipam-policy/ipam-policy-[0-9a-f]+`))),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrID), knownvalue.StringRegexp(regexache.MustCompile(`^ipam-policy-[0-9a-f]+$`))),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrOwnerID), tfknownvalue.AccountID()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrTags), knownvalue.Null()),
				},
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccVPCIPAMPolicy_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.IpamPolicy
	resourceName := "aws_vpc_ipam_policy.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckIPAMPolicyDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccIPAMPolicyConfig_basic(),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckIPAMPolicyExists(ctx, t, resourceName, &v),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfec2.ResourceIPAMPolicy, resourceName),
				),
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
			},
		},
	})
}

func testAccVPCIPAMPolicy_tags(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.IpamPolicy
	resourceName := "aws_vpc_ipam_policy.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckIPAMPolicyDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccIPAMPolicyConfig_tags1(acctest.CtKey1, acctest.CtValue1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckIPAMPolicyExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrTags), knownvalue.MapExact(map[string]knownvalue.Check{
						acctest.CtKey1: knownvalue.StringExact(acctest.CtValue1),
					})),
				},
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccIPAMPolicyConfig_tags2(acctest.CtKey1, acctest.CtValue1Updated, acctest.CtKey2, acctest.CtValue2),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckIPAMPolicyExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrTags), knownvalue.MapExact(map[string]knownvalue.Check{
						acctest.CtKey1: knownvalue.StringExact(acctest.CtValue1Updated),
						acctest.CtKey2: knownvalue.StringExact(acctest.CtValue2),
					})),
				},
			},
			{
				Config: testAccIPAMPolicyConfig_tags1(acctest.CtKey2, acctest.CtValue2),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckIPAMPolicyExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrTags), knownvalue.MapExact(map[string]knownvalue.Check{
						acctest.CtKey2: knownvalue.StringExact(acctest.CtValue2),
					})),
				},
			},
		},
	})
}

func testAccCheckIPAMPolicyExists(ctx context.Context, t *testing.T, n string, v *awstypes.IpamPolicy) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).EC2Client(ctx)

		output, err := tfec2.FindIPAMPolicyByID(ctx, conn, rs.Primary.Attributes[names.AttrID])

		if err != nil {
			return err
		}

		*v = *output

		return nil
	}
}

func testAccCheckIPAMPolicyDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).EC2Client(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_vpc_ipam_policy" {
				continue
			}

			_, err := tfec2.FindIPAMPolicyByID(ctx, conn, rs.Primary.Attributes[names.AttrID])

			if retry.NotFound(err) {
				continue
			}

			if err != nil {
				return err
			}

			return fmt.Errorf("IPAM Policy %s still exists", rs.Primary.Attributes[names.AttrID])
		}

		return nil
	}
}

const testAccIPAMPolicyConfig_base = `
data "aws_region" "current" {}

resource "aws_vpc_ipam" "test" {
  tier = "free"

  operating_regions {
    region_name = data.aws_region.current.region
  }

  cascade = true
}
`

func testAccIPAMPolicyConfig_basic() string {
	return acctest.ConfigCompose(testAccIPAMPolicyConfig_base, `
resource "aws_vpc_ipam_policy" "test" {
  ipam_id = aws_vpc_ipam.test.id
}
`)
}

func testAccIPAMPolicyConfig_tags1(tagKey1, tagValue1 string) string {
	return acctest.ConfigCompose(testAccIPAMPolicyConfig_base, fmt.Sprintf(`
resource "aws_vpc_ipam_policy" "test" {
  ipam_id = aws_vpc_ipam.test.id

  tags = {
    %[1]q = %[2]q
  }
}
`, tagKey1, tagValue1))
}

func testAccIPAMPolicyConfig_tags2(tagKey1, tagValue1, tagKey2, tagValue2 string) string {
	return acctest.ConfigCompose(testAccIPAMPolicyConfig_base, fmt.Sprintf(`
resource "aws_vpc_ipam_policy" "test" {
  ipam_id = aws_vpc_ipam.test.id

  tags = {
    %[1]q = %[2]q
    %[3]q = %[4]q
  }
}
`, tagKey1, tagValue1, tagKey2, tagValue2))
}

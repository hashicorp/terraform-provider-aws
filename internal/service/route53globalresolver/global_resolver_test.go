// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package route53globalresolver_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/YakDriver/regexache"
	"github.com/aws/aws-sdk-go-v2/service/route53globalresolver"
	awstypes "github.com/aws/aws-sdk-go-v2/service/route53globalresolver/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	tfknownvalue "github.com/hashicorp/terraform-provider-aws/internal/acctest/knownvalue"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfroute53globalresolver "github.com/hashicorp/terraform-provider-aws/internal/service/route53globalresolver"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func testAccGlobalResolver_basic(t *testing.T) {
	ctx := acctest.Context(t)
	var v route53globalresolver.GetGlobalResolverOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_route53globalresolver_global_resolver.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53GlobalResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckGlobalResolverDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccGlobalResolverConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckGlobalResolverExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrARN), tfknownvalue.GlobalARNRegexp("route53globalresolver", regexache.MustCompile(`global-resolver/gr-[0-9a-f]+$`))),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDNSName), knownvalue.StringRegexp(regexache.MustCompile(`\.route53globalresolver\.global\.on\.aws\.?$`))),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrID), knownvalue.StringRegexp(regexache.MustCompile(`^gr-[0-9a-f]+$`))),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrIPAddressType), tfknownvalue.StringExact(awstypes.GlobalResolverIpAddressTypeIpv4)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("ipv4_addresses"), knownvalue.ListSizeExact(2)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("ipv6_addresses"), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrName), knownvalue.StringExact(rName)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("observability_region"), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("public_ip_status"), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("regions"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.StringExact(acctest.Region()),
						knownvalue.StringExact(acctest.AlternateRegion()),
					})),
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

func testAccGlobalResolver_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	var v route53globalresolver.GetGlobalResolverOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_route53globalresolver_global_resolver.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53GlobalResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckGlobalResolverDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccGlobalResolverConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckGlobalResolverExists(ctx, t, resourceName, &v),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfroute53globalresolver.ResourceGlobalResolver, resourceName),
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

func testAccGlobalResolver_update(t *testing.T) {
	ctx := acctest.Context(t)
	var v route53globalresolver.GetGlobalResolverOutput
	rName1 := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	rName2 := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_route53globalresolver_global_resolver.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53GlobalResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckGlobalResolverDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccGlobalResolverConfig_description(rName1, "description 1"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckGlobalResolverExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.StringExact("description 1")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrName), knownvalue.StringExact(rName1)),
				},
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccGlobalResolverConfig_description(rName2, "description 2"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckGlobalResolverExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.StringExact("description 2")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrName), knownvalue.StringExact(rName2)),
				},
			},
			{
				Config: testAccGlobalResolverConfig_basic(rName2),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckGlobalResolverExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionReplace),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.Null()),
				},
			},
		},
	})
}

func testAccGlobalResolver_ipAddressType(t *testing.T) {
	ctx := acctest.Context(t)
	var v route53globalresolver.GetGlobalResolverOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_route53globalresolver_global_resolver.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53GlobalResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckGlobalResolverDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccGlobalResolverConfig_ipAddressType(rName, awstypes.GlobalResolverIpAddressTypeDualStack),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckGlobalResolverExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrIPAddressType), tfknownvalue.StringExact(awstypes.GlobalResolverIpAddressTypeDualStack)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("ipv4_addresses"), knownvalue.ListSizeExact(2)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("ipv6_addresses"), knownvalue.ListSizeExact(2)),
				},
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccGlobalResolverConfig_ipAddressType(rName, awstypes.GlobalResolverIpAddressTypeIpv4),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckGlobalResolverExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
						plancheck.ExpectUnknownValue(resourceName, tfjsonpath.New("ipv6_addresses")),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrIPAddressType), tfknownvalue.StringExact(awstypes.GlobalResolverIpAddressTypeIpv4)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("ipv6_addresses"), knownvalue.Null()),
				},
			},
		},
	})
}

func testAccGlobalResolver_publicIPStatus(t *testing.T) {
	ctx := acctest.Context(t)
	var v route53globalresolver.GetGlobalResolverOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_route53globalresolver_global_resolver.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53GlobalResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckGlobalResolverDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccGlobalResolverConfig_publicIPStatus(rName, awstypes.PublicIpStatusEnabledReserved),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckGlobalResolverExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("public_ip_status"), tfknownvalue.StringExact(awstypes.PublicIpStatusEnabledReserved)),
				},
			},
			{
				Config: testAccGlobalResolverConfig_publicIPStatus(rName, awstypes.PublicIpStatusDisabledReserved),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckGlobalResolverExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("public_ip_status"), tfknownvalue.StringExact(awstypes.PublicIpStatusDisabledReserved)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("ipv4_addresses"), knownvalue.ListSizeExact(2)),
				},
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccGlobalResolverConfig_publicIPStatus(rName, awstypes.PublicIpStatusDisabledReleased),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckGlobalResolverExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
						plancheck.ExpectUnknownValue(resourceName, tfjsonpath.New("ipv4_addresses")),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("public_ip_status"), tfknownvalue.StringExact(awstypes.PublicIpStatusDisabledReleased)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("ipv4_addresses"), knownvalue.ListSizeExact(0)),
				},
			},
			{
				Config:      testAccGlobalResolverConfig_publicIPStatus(rName, awstypes.PublicIpStatusDisabledReserved),
				ExpectError: regexache.MustCompile(`released public IP addresses cannot be reserved again`),
			},
			{
				Config: testAccGlobalResolverConfig_publicIPStatus(rName, awstypes.PublicIpStatusEnabledReserved),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckGlobalResolverExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("public_ip_status"), tfknownvalue.StringExact(awstypes.PublicIpStatusEnabledReserved)),
				},
			},
		},
	})
}

func testAccGlobalResolver_publicIPStatusDisabledReservedOnCreate(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53GlobalResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckGlobalResolverDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config:      testAccGlobalResolverConfig_publicIPStatus(rName, awstypes.PublicIpStatusDisabledReserved),
				ExpectError: regexache.MustCompile(`"DISABLED_RESERVED" cannot be set when creating`),
			},
		},
	})
}

func testAccGlobalResolver_observabilityRegion(t *testing.T) {
	ctx := acctest.Context(t)
	var v route53globalresolver.GetGlobalResolverOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_route53globalresolver_global_resolver.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53GlobalResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckGlobalResolverDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccGlobalResolverConfig_observabilityRegion(rName, acctest.Region()),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckGlobalResolverExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("observability_region"), knownvalue.StringExact(acctest.Region())),
				},
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccGlobalResolverConfig_observabilityRegion(rName, acctest.AlternateRegion()),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckGlobalResolverExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("observability_region"), knownvalue.StringExact(acctest.AlternateRegion())),
				},
			},
			{
				Config: testAccGlobalResolverConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckGlobalResolverExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("observability_region"), knownvalue.Null()),
				},
			},
		},
	})
}

func testAccGlobalResolver_regions(t *testing.T) {
	ctx := acctest.Context(t)
	var v route53globalresolver.GetGlobalResolverOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_route53globalresolver_global_resolver.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 3)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53GlobalResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckGlobalResolverDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccGlobalResolverConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckGlobalResolverExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("regions"), knownvalue.SetSizeExact(2)),
				},
			},
			{
				Config: testAccGlobalResolverConfig_threeRegions(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckGlobalResolverExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("regions"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.StringExact(acctest.Region()),
						knownvalue.StringExact(acctest.AlternateRegion()),
						knownvalue.StringExact(acctest.ThirdRegion()),
					})),
				},
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccGlobalResolverConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckGlobalResolverExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("regions"), knownvalue.SetSizeExact(2)),
				},
			},
		},
	})
}

func testAccCheckGlobalResolverDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).Route53GlobalResolverClient(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_route53globalresolver_global_resolver" {
				continue
			}

			_, err := tfroute53globalresolver.FindGlobalResolverByID(ctx, conn, rs.Primary.Attributes[names.AttrID])
			if retry.NotFound(err) {
				continue
			}
			if err != nil {
				return err
			}

			return fmt.Errorf("Route 53 Global Resolver Global Resolver %s still exists", rs.Primary.Attributes[names.AttrID])
		}

		return nil
	}
}

func testAccCheckGlobalResolverExists(ctx context.Context, t *testing.T, n string, v *route53globalresolver.GetGlobalResolverOutput) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).Route53GlobalResolverClient(ctx)

		output, err := tfroute53globalresolver.FindGlobalResolverByID(ctx, conn, rs.Primary.Attributes[names.AttrID])
		if err != nil {
			return err
		}

		*v = *output

		return nil
	}
}

func testAccGlobalResolverConfig_basic(rName string) string {
	return fmt.Sprintf(`
resource "aws_route53globalresolver_global_resolver" "test" {
  name    = %[1]q
  regions = [%[2]q, %[3]q]
}
`, rName, acctest.Region(), acctest.AlternateRegion())
}

func testAccGlobalResolverConfig_threeRegions(rName string) string {
	return fmt.Sprintf(`
resource "aws_route53globalresolver_global_resolver" "test" {
  name    = %[1]q
  regions = [%[2]q, %[3]q, %[4]q]
}
`, rName, acctest.Region(), acctest.AlternateRegion(), acctest.ThirdRegion())
}

func testAccGlobalResolverConfig_description(rName, description string) string {
	return fmt.Sprintf(`
resource "aws_route53globalresolver_global_resolver" "test" {
  name        = %[1]q
  description = %[4]q
  regions     = [%[2]q, %[3]q]
}
`, rName, acctest.Region(), acctest.AlternateRegion(), description)
}

func testAccGlobalResolverConfig_ipAddressType(rName string, ipAddressType awstypes.GlobalResolverIpAddressType) string {
	return fmt.Sprintf(`
resource "aws_route53globalresolver_global_resolver" "test" {
  name            = %[1]q
  ip_address_type = %[4]q
  regions         = [%[2]q, %[3]q]
}
`, rName, acctest.Region(), acctest.AlternateRegion(), ipAddressType)
}

func testAccGlobalResolverConfig_publicIPStatus(rName string, publicIPStatus awstypes.PublicIpStatus) string {
	return fmt.Sprintf(`
resource "aws_route53globalresolver_global_resolver" "test" {
  name             = %[1]q
  public_ip_status = %[4]q
  regions          = [%[2]q, %[3]q]
}
`, rName, acctest.Region(), acctest.AlternateRegion(), publicIPStatus)
}

func testAccGlobalResolverConfig_observabilityRegion(rName, observabilityRegion string) string {
	return fmt.Sprintf(`
resource "aws_route53globalresolver_global_resolver" "test" {
  name                 = %[1]q
  observability_region = %[4]q
  regions              = [%[2]q, %[3]q]
}
`, rName, acctest.Region(), acctest.AlternateRegion(), observabilityRegion)
}

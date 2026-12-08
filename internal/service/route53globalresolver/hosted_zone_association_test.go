// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package route53globalresolver_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/YakDriver/regexache"
	"github.com/aws/aws-sdk-go-v2/service/route53globalresolver"
	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfroute53globalresolver "github.com/hashicorp/terraform-provider-aws/internal/service/route53globalresolver"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func testAccHostedZoneAssociation_basic(t *testing.T) {
	ctx := acctest.Context(t)
	var v route53globalresolver.GetHostedZoneAssociationOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_route53globalresolver_hosted_zone_association.test"
	dnsViewResourceName := "aws_route53globalresolver_dns_view.test"
	zoneResourceName := "aws_route53_zone.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53GlobalResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckHostedZoneAssociationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccHostedZoneAssociationConfig_basic(rName, rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckHostedZoneAssociationExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New(names.AttrHostedZoneID), zoneResourceName, tfjsonpath.New("zone_id"), compare.ValuesSame()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("hosted_zone_name"), knownvalue.StringRegexp(regexache.MustCompile(`^`+rName+`\.internal\.?$`))),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrID), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrName), knownvalue.StringExact(rName)),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New(names.AttrResourceARN), dnsViewResourceName, tfjsonpath.New(names.AttrARN), compare.ValuesSame()),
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

func testAccHostedZoneAssociation_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	var v route53globalresolver.GetHostedZoneAssociationOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_route53globalresolver_hosted_zone_association.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53GlobalResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckHostedZoneAssociationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccHostedZoneAssociationConfig_basic(rName, rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckHostedZoneAssociationExists(ctx, t, resourceName, &v),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfroute53globalresolver.ResourceHostedZoneAssociation, resourceName),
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

// Configuration errors, caught before any API call.
func testAccHostedZoneAssociation_validation(t *testing.T) {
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
		CheckDestroy:             testAccCheckHostedZoneAssociationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config:      testAccHostedZoneAssociationConfig_basic(rName, "example.internal"),
				ExpectError: regexache.MustCompile(`must contain only alphanumeric characters`),
			},
			{
				Config:      testAccHostedZoneAssociationConfig_basic(rName, "12345"),
				ExpectError: regexache.MustCompile(`must not consist only of digits`),
			},
		},
	})
}

func testAccHostedZoneAssociation_name(t *testing.T) {
	ctx := acctest.Context(t)
	var v1, v2 route53globalresolver.GetHostedZoneAssociationOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_route53globalresolver_hosted_zone_association.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53GlobalResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckHostedZoneAssociationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccHostedZoneAssociationConfig_basic(rName, "first"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckHostedZoneAssociationExists(ctx, t, resourceName, &v1),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrName), knownvalue.StringExact("first")),
				},
			},
			{
				Config: testAccHostedZoneAssociationConfig_basic(rName, "second"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckHostedZoneAssociationExists(ctx, t, resourceName, &v2),
					testAccCheckHostedZoneAssociationNotRecreated(&v1, &v2),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrName), knownvalue.StringExact("second")),
				},
			},
		},
	})
}

func testAccHostedZoneAssociation_dnsViewForceNew(t *testing.T) {
	ctx := acctest.Context(t)
	var v1, v2 route53globalresolver.GetHostedZoneAssociationOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_route53globalresolver_hosted_zone_association.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53GlobalResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckHostedZoneAssociationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccHostedZoneAssociationConfig_dnsView(rName, "test"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckHostedZoneAssociationExists(ctx, t, resourceName, &v1),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New(names.AttrResourceARN), "aws_route53globalresolver_dns_view.test", tfjsonpath.New(names.AttrARN), compare.ValuesSame()),
				},
			},
			{
				// The API cannot move an association to another DNS view.
				Config: testAccHostedZoneAssociationConfig_dnsView(rName, "test2"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckHostedZoneAssociationExists(ctx, t, resourceName, &v2),
					testAccCheckHostedZoneAssociationRecreated(&v1, &v2),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionReplace),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New(names.AttrResourceARN), "aws_route53globalresolver_dns_view.test2", tfjsonpath.New(names.AttrARN), compare.ValuesSame()),
				},
			},
		},
	})
}

func testAccCheckHostedZoneAssociationDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).Route53GlobalResolverClient(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_route53globalresolver_hosted_zone_association" {
				continue
			}

			_, err := tfroute53globalresolver.FindHostedZoneAssociationByID(ctx, conn, rs.Primary.Attributes[names.AttrID])
			if retry.NotFound(err) {
				continue
			}
			if err != nil {
				return err
			}

			return fmt.Errorf("Route 53 Global Resolver Hosted Zone Association %s still exists", rs.Primary.Attributes[names.AttrID])
		}

		return nil
	}
}

func testAccCheckHostedZoneAssociationExists(ctx context.Context, t *testing.T, n string, v *route53globalresolver.GetHostedZoneAssociationOutput) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).Route53GlobalResolverClient(ctx)

		output, err := tfroute53globalresolver.FindHostedZoneAssociationByID(ctx, conn, rs.Primary.Attributes[names.AttrID])
		if err != nil {
			return err
		}

		*v = *output

		return nil
	}
}

func testAccCheckHostedZoneAssociationRecreated(before, after *route53globalresolver.GetHostedZoneAssociationOutput) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if before, after := *before.Id, *after.Id; before == after {
			return fmt.Errorf("Hosted Zone Association (%s) not recreated", before)
		}

		return nil
	}
}

func testAccCheckHostedZoneAssociationNotRecreated(before, after *route53globalresolver.GetHostedZoneAssociationOutput) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if before, after := *before.Id, *after.Id; before != after {
			return fmt.Errorf("Hosted Zone Association (%s) recreated as %s", before, after)
		}

		return nil
	}
}

func testAccHostedZoneAssociationConfig_base(rName string) string {
	return fmt.Sprintf(`
resource "aws_vpc" "test" {
  cidr_block = "10.0.0.0/16"

  tags = {
    Name = %[1]q
  }
}

resource "aws_route53_zone" "test" {
  name = "%[1]s.internal"

  vpc {
    vpc_id = aws_vpc.test.id
  }
}

resource "aws_route53globalresolver_global_resolver" "test" {
  name    = %[1]q
  regions = [%[2]q, %[3]q]
}

resource "aws_route53globalresolver_dns_view" "test" {
  global_resolver_id = aws_route53globalresolver_global_resolver.test.id
  name               = %[1]q
}
`, rName, acctest.Region(), acctest.AlternateRegion())
}

func testAccHostedZoneAssociationConfig_basic(rName, name string) string {
	return acctest.ConfigCompose(testAccHostedZoneAssociationConfig_base(rName), fmt.Sprintf(`
resource "aws_route53globalresolver_hosted_zone_association" "test" {
  hosted_zone_id = aws_route53_zone.test.zone_id
  resource_arn   = aws_route53globalresolver_dns_view.test.arn
  name           = %[1]q
}
`, name))
}

func testAccHostedZoneAssociationConfig_dnsView(rName, dnsView string) string {
	return acctest.ConfigCompose(testAccHostedZoneAssociationConfig_base(rName), fmt.Sprintf(`
resource "aws_route53globalresolver_dns_view" "test2" {
  global_resolver_id = aws_route53globalresolver_global_resolver.test.id
  name               = "%[1]s-2"
}

resource "aws_route53globalresolver_hosted_zone_association" "test" {
  hosted_zone_id = aws_route53_zone.test.zone_id
  resource_arn   = aws_route53globalresolver_dns_view.%[2]s.arn
  name           = %[1]q
}
`, rName, dnsView))
}

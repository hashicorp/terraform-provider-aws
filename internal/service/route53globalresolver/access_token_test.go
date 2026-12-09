// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package route53globalresolver_test

import (
	"context"
	"fmt"
	"testing"
	"time"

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
	tfknownvalue "github.com/hashicorp/terraform-provider-aws/internal/acctest/knownvalue"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfroute53globalresolver "github.com/hashicorp/terraform-provider-aws/internal/service/route53globalresolver"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func testAccAccessToken_basic(t *testing.T) {
	ctx := acctest.Context(t)
	var v route53globalresolver.GetAccessTokenOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_route53globalresolver_access_token.test"
	dnsViewResourceName := "aws_route53globalresolver_dns_view.test"
	globalResolverResourceName := "aws_route53globalresolver_global_resolver.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53GlobalResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckAccessTokenDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccAccessTokenConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckAccessTokenExists(ctx, t, resourceName, &v),
					testAccCheckAccessTokenExpiresOneYearAfterCreation(&v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrARN), tfknownvalue.GlobalARNRegexp("route53globalresolver", regexache.MustCompile(`access-token/at-[0-9a-f]+$`))),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrCreatedAt), knownvalue.NotNull()),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("dns_view_id"), dnsViewResourceName, tfjsonpath.New(names.AttrID), compare.ValuesSame()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("expires_at"), knownvalue.NotNull()),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("global_resolver_id"), globalResolverResourceName, tfjsonpath.New(names.AttrID), compare.ValuesSame()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrID), knownvalue.StringRegexp(regexache.MustCompile(`^at-[0-9a-f]+$`))),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrName), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrTags), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrValue), knownvalue.StringRegexp(regexache.MustCompile(`^.{64}$`))),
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

func testAccAccessToken_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	var v route53globalresolver.GetAccessTokenOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_route53globalresolver_access_token.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53GlobalResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckAccessTokenDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccAccessTokenConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckAccessTokenExists(ctx, t, resourceName, &v),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfroute53globalresolver.ResourceAccessToken, resourceName),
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

func testAccAccessToken_name(t *testing.T) {
	ctx := acctest.Context(t)
	var v1, v2, v3 route53globalresolver.GetAccessTokenOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_route53globalresolver_access_token.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53GlobalResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckAccessTokenDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccAccessTokenConfig_name(rName, "first"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckAccessTokenExists(ctx, t, resourceName, &v1),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrName), knownvalue.StringExact("first")),
				},
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAccessTokenConfig_name(rName, "second"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckAccessTokenExists(ctx, t, resourceName, &v2),
					testAccCheckAccessTokenNotRecreated(&v1, &v2),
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
			{
				// The API cannot clear a name.
				Config: testAccAccessTokenConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckAccessTokenExists(ctx, t, resourceName, &v3),
					testAccCheckAccessTokenRecreated(&v2, &v3),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionReplace),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrName), knownvalue.Null()),
				},
			},
		},
	})
}

func testAccAccessToken_expiresAt(t *testing.T) {
	ctx := acctest.Context(t)
	var v1, v2 route53globalresolver.GetAccessTokenOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_route53globalresolver_access_token.test"
	now := time.Now().UTC().Truncate(time.Second)
	expiresAt1 := now.AddDate(0, 0, 60).Format(time.RFC3339)
	expiresAt2 := now.AddDate(0, 0, 90).Format(time.RFC3339)

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53GlobalResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckAccessTokenDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccAccessTokenConfig_expiresAt(rName, expiresAt1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckAccessTokenExists(ctx, t, resourceName, &v1),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("expires_at"), knownvalue.StringExact(expiresAt1)),
				},
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// The API cannot change the expiry of a token.
				Config: testAccAccessTokenConfig_expiresAt(rName, expiresAt2),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckAccessTokenExists(ctx, t, resourceName, &v2),
					testAccCheckAccessTokenRecreated(&v1, &v2),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionReplace),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("expires_at"), knownvalue.StringExact(expiresAt2)),
				},
			},
		},
	})
}

func testAccAccessToken_dnsViewForceNew(t *testing.T) {
	ctx := acctest.Context(t)
	var v1, v2 route53globalresolver.GetAccessTokenOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_route53globalresolver_access_token.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53GlobalResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckAccessTokenDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccAccessTokenConfig_dnsView(rName, "test"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckAccessTokenExists(ctx, t, resourceName, &v1),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("dns_view_id"), "aws_route53globalresolver_dns_view.test", tfjsonpath.New(names.AttrID), compare.ValuesSame()),
				},
			},
			{
				// The API cannot move a token to another DNS view.
				Config: testAccAccessTokenConfig_dnsView(rName, "test2"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckAccessTokenExists(ctx, t, resourceName, &v2),
					testAccCheckAccessTokenRecreated(&v1, &v2),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionReplace),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("dns_view_id"), "aws_route53globalresolver_dns_view.test2", tfjsonpath.New(names.AttrID), compare.ValuesSame()),
				},
			},
		},
	})
}

// Configuration errors, caught before any API call.
func testAccAccessToken_validation(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	tooLate := time.Now().UTC().AddDate(0, 0, 400).Truncate(time.Second).Format(time.RFC3339)

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53GlobalResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckAccessTokenDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config:      testAccAccessTokenConfig_name(rName, "example.token"),
				ExpectError: regexache.MustCompile(`must contain only alphanumeric characters`),
			},
			{
				Config:      testAccAccessTokenConfig_name(rName, "12345"),
				ExpectError: regexache.MustCompile(`must not consist only of digits`),
			},
			{
				Config:      testAccAccessTokenConfig_name(rName, "a23456789012345678901234567890123"),
				ExpectError: regexache.MustCompile(`string length must be between 1 and 32`),
			},
			{
				Config:      testAccAccessTokenConfig_expiresAt(rName, tooLate),
				ExpectError: regexache.MustCompile(`expires_at must be no more than 1 year in the future`),
			},
			{
				Config:      testAccAccessTokenConfig_expiresAt(rName, "2027-01-01"),
				ExpectError: regexache.MustCompile(`Invalid RFC3339 String Value`),
			},
		},
	})
}

func testAccCheckAccessTokenDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).Route53GlobalResolverClient(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_route53globalresolver_access_token" {
				continue
			}

			_, err := tfroute53globalresolver.FindAccessTokenByID(ctx, conn, rs.Primary.Attributes[names.AttrID])
			if retry.NotFound(err) {
				continue
			}
			if err != nil {
				return err
			}

			return fmt.Errorf("Route 53 Global Resolver Access Token %s still exists", rs.Primary.Attributes[names.AttrID])
		}

		return nil
	}
}

func testAccCheckAccessTokenExists(ctx context.Context, t *testing.T, n string, v *route53globalresolver.GetAccessTokenOutput) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).Route53GlobalResolverClient(ctx)

		output, err := tfroute53globalresolver.FindAccessTokenByID(ctx, conn, rs.Primary.Attributes[names.AttrID])
		if err != nil {
			return err
		}

		*v = *output

		return nil
	}
}

// Without expires_at, the API sets the expiry to one year after creation.
func testAccCheckAccessTokenExpiresOneYearAfterCreation(v *route53globalresolver.GetAccessTokenOutput) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if want, got := v.CreatedAt.AddDate(1, 0, 0), *v.ExpiresAt; !got.Equal(want) {
			return fmt.Errorf("Access Token (%s) expires at %s, want %s", *v.Id, got, want)
		}

		return nil
	}
}

func testAccCheckAccessTokenRecreated(before, after *route53globalresolver.GetAccessTokenOutput) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if before, after := *before.Id, *after.Id; before == after {
			return fmt.Errorf("Access Token (%s) not recreated", before)
		}

		return nil
	}
}

func testAccCheckAccessTokenNotRecreated(before, after *route53globalresolver.GetAccessTokenOutput) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if before, after := *before.Id, *after.Id; before != after {
			return fmt.Errorf("Access Token (%s) recreated as %s", before, after)
		}

		return nil
	}
}

func testAccAccessTokenConfig_base(rName string) string {
	return fmt.Sprintf(`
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

func testAccAccessTokenConfig_basic(rName string) string {
	return acctest.ConfigCompose(testAccAccessTokenConfig_base(rName), `
resource "aws_route53globalresolver_access_token" "test" {
  dns_view_id = aws_route53globalresolver_dns_view.test.id
}
`)
}

func testAccAccessTokenConfig_name(rName, name string) string {
	return acctest.ConfigCompose(testAccAccessTokenConfig_base(rName), fmt.Sprintf(`
resource "aws_route53globalresolver_access_token" "test" {
  dns_view_id = aws_route53globalresolver_dns_view.test.id
  name        = %[1]q
}
`, name))
}

func testAccAccessTokenConfig_expiresAt(rName, expiresAt string) string {
	return acctest.ConfigCompose(testAccAccessTokenConfig_base(rName), fmt.Sprintf(`
resource "aws_route53globalresolver_access_token" "test" {
  dns_view_id = aws_route53globalresolver_dns_view.test.id
  expires_at  = %[1]q
}
`, expiresAt))
}

func testAccAccessTokenConfig_dnsView(rName, dnsView string) string {
	return acctest.ConfigCompose(testAccAccessTokenConfig_base(rName), fmt.Sprintf(`
resource "aws_route53globalresolver_dns_view" "test2" {
  global_resolver_id = aws_route53globalresolver_global_resolver.test.id
  name               = "%[1]s-2"
}

resource "aws_route53globalresolver_access_token" "test" {
  dns_view_id = aws_route53globalresolver_dns_view.%[2]s.id
}
`, rName, dnsView))
}

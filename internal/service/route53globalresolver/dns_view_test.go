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

func testAccDNSView_basic(t *testing.T) {
	ctx := acctest.Context(t)
	var v route53globalresolver.GetDNSViewOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_route53globalresolver_dns_view.test"
	globalResolverResourceName := "aws_route53globalresolver_global_resolver.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53GlobalResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckDNSViewDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccDNSViewConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckDNSViewExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrARN), tfknownvalue.GlobalARNRegexp("route53globalresolver", regexache.MustCompile(`dns-view/dnsv-[0-9a-f]+$`))),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("dnssec_validation"), tfknownvalue.StringExact(awstypes.DnsSecValidationTypeDisabled)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("edns_client_subnet"), tfknownvalue.StringExact(awstypes.EdnsClientSubnetTypeDisabled)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrEnabled), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("firewall_rules_fail_open"), tfknownvalue.StringExact(awstypes.FirewallRulesFailOpenTypeDisabled)),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("global_resolver_id"), globalResolverResourceName, tfjsonpath.New(names.AttrID), compare.ValuesSame()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrName), knownvalue.StringExact(rName)),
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

func testAccDNSView_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	var v route53globalresolver.GetDNSViewOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_route53globalresolver_dns_view.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53GlobalResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckDNSViewDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccDNSViewConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckDNSViewExists(ctx, t, resourceName, &v),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfroute53globalresolver.ResourceDNSView, resourceName),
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

func testAccDNSView_update(t *testing.T) {
	ctx := acctest.Context(t)
	var v route53globalresolver.GetDNSViewOutput
	rName1 := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	rName2 := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_route53globalresolver_dns_view.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53GlobalResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckDNSViewDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccDNSViewConfig_settings(rName1, "description 1", awstypes.DnsSecValidationTypeEnabled, awstypes.EdnsClientSubnetTypeEnabled, awstypes.FirewallRulesFailOpenTypeEnabled),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckDNSViewExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.StringExact("description 1")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("dnssec_validation"), tfknownvalue.StringExact(awstypes.DnsSecValidationTypeEnabled)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("edns_client_subnet"), tfknownvalue.StringExact(awstypes.EdnsClientSubnetTypeEnabled)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("firewall_rules_fail_open"), tfknownvalue.StringExact(awstypes.FirewallRulesFailOpenTypeEnabled)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrName), knownvalue.StringExact(rName1)),
				},
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccDNSViewConfig_settings(rName2, "description 2", awstypes.DnsSecValidationTypeDisabled, awstypes.EdnsClientSubnetTypeEnabled, awstypes.FirewallRulesFailOpenTypeDisabled),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckDNSViewExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.StringExact("description 2")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("dnssec_validation"), tfknownvalue.StringExact(awstypes.DnsSecValidationTypeDisabled)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("edns_client_subnet"), tfknownvalue.StringExact(awstypes.EdnsClientSubnetTypeEnabled)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("firewall_rules_fail_open"), tfknownvalue.StringExact(awstypes.FirewallRulesFailOpenTypeDisabled)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrName), knownvalue.StringExact(rName2)),
				},
			},
			{
				// Removing the settings reverts them to their defaults in place; removing the description replaces the DNS view.
				Config: testAccDNSViewConfig_basic(rName2),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckDNSViewExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionReplace),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("edns_client_subnet"), tfknownvalue.StringExact(awstypes.EdnsClientSubnetTypeDisabled)),
				},
			},
		},
	})
}

func testAccDNSView_enabled(t *testing.T) {
	ctx := acctest.Context(t)
	var v route53globalresolver.GetDNSViewOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_route53globalresolver_dns_view.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53GlobalResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckDNSViewDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccDNSViewConfig_enabled(rName, "description 1", true),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckDNSViewExists(ctx, t, resourceName, &v),
					testAccCheckDNSViewStatus(&v, awstypes.ProfileResourceStatusOperational),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrEnabled), knownvalue.Bool(true)),
				},
			},
			{
				// Disable and update in the same apply.
				Config: testAccDNSViewConfig_enabled(rName, "description 2", false),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckDNSViewExists(ctx, t, resourceName, &v),
					testAccCheckDNSViewStatus(&v, awstypes.ProfileResourceStatusDisabled),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.StringExact("description 2")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrEnabled), knownvalue.Bool(false)),
				},
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Update while disabled; the DNS view stays disabled.
				Config: testAccDNSViewConfig_enabled(rName, "description 2b", false),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckDNSViewExists(ctx, t, resourceName, &v),
					testAccCheckDNSViewStatus(&v, awstypes.ProfileResourceStatusDisabled),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.StringExact("description 2b")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrEnabled), knownvalue.Bool(false)),
				},
			},
			{
				// Enable and update in the same apply.
				Config: testAccDNSViewConfig_enabled(rName, "description 3", true),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckDNSViewExists(ctx, t, resourceName, &v),
					testAccCheckDNSViewStatus(&v, awstypes.ProfileResourceStatusOperational),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.StringExact("description 3")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrEnabled), knownvalue.Bool(true)),
				},
			},
		},
	})
}

func testAccDNSView_createDisabled(t *testing.T) {
	ctx := acctest.Context(t)
	var v route53globalresolver.GetDNSViewOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_route53globalresolver_dns_view.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53GlobalResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckDNSViewDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccDNSViewConfig_enabled(rName, "description 1", false),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckDNSViewExists(ctx, t, resourceName, &v),
					testAccCheckDNSViewStatus(&v, awstypes.ProfileResourceStatusDisabled),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrEnabled), knownvalue.Bool(false)),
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

func testAccCheckDNSViewDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).Route53GlobalResolverClient(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_route53globalresolver_dns_view" {
				continue
			}

			_, err := tfroute53globalresolver.FindDNSViewByID(ctx, conn, rs.Primary.Attributes[names.AttrID])
			if retry.NotFound(err) {
				continue
			}
			if err != nil {
				return err
			}

			return fmt.Errorf("Route 53 Global Resolver DNS View %s still exists", rs.Primary.Attributes[names.AttrID])
		}

		return nil
	}
}

func testAccCheckDNSViewExists(ctx context.Context, t *testing.T, n string, v *route53globalresolver.GetDNSViewOutput) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).Route53GlobalResolverClient(ctx)

		output, err := tfroute53globalresolver.FindDNSViewByID(ctx, conn, rs.Primary.Attributes[names.AttrID])
		if err != nil {
			return err
		}

		*v = *output

		return nil
	}
}

func testAccCheckDNSViewStatus(v *route53globalresolver.GetDNSViewOutput, want awstypes.ProfileResourceStatus) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if got := v.Status; got != want {
			return fmt.Errorf("DNS View status: got %s, want %s", got, want)
		}

		return nil
	}
}

func testAccDNSViewConfig_base(rName string) string {
	return fmt.Sprintf(`
resource "aws_route53globalresolver_global_resolver" "test" {
  name    = %[1]q
  regions = [%[2]q, %[3]q]
}
`, rName, acctest.Region(), acctest.AlternateRegion())
}

func testAccDNSViewConfig_basic(rName string) string {
	return acctest.ConfigCompose(testAccDNSViewConfig_base(rName), fmt.Sprintf(`
resource "aws_route53globalresolver_dns_view" "test" {
  global_resolver_id = aws_route53globalresolver_global_resolver.test.id
  name               = %[1]q
}
`, rName))
}

func testAccDNSViewConfig_settings(rName, description string, dnssecValidation awstypes.DnsSecValidationType, ednsClientSubnet awstypes.EdnsClientSubnetType, firewallRulesFailOpen awstypes.FirewallRulesFailOpenType) string {
	return acctest.ConfigCompose(testAccDNSViewConfig_base(rName), fmt.Sprintf(`
resource "aws_route53globalresolver_dns_view" "test" {
  global_resolver_id       = aws_route53globalresolver_global_resolver.test.id
  name                     = %[1]q
  description              = %[2]q
  dnssec_validation        = %[3]q
  edns_client_subnet       = %[4]q
  firewall_rules_fail_open = %[5]q
}
`, rName, description, dnssecValidation, ednsClientSubnet, firewallRulesFailOpen))
}

func testAccDNSViewConfig_enabled(rName, description string, enabled bool) string {
	return acctest.ConfigCompose(testAccDNSViewConfig_base(rName), fmt.Sprintf(`
resource "aws_route53globalresolver_dns_view" "test" {
  global_resolver_id = aws_route53globalresolver_global_resolver.test.id
  name               = %[1]q
  description        = %[2]q
  enabled            = %[3]t
}
`, rName, description, enabled))
}

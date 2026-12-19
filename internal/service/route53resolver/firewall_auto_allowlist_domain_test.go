// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package route53resolver_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/YakDriver/regexache"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfroute53resolver "github.com/hashicorp/terraform-provider-aws/internal/service/route53resolver"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccRoute53ResolverFirewallAutoAllowlistDomain_basic(t *testing.T) {
	ctx := acctest.Context(t)
	var v string
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_route53_resolver_firewall_auto_allowlist_domain.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53ResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckFirewallAutoAllowlistDomainDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccFirewallAutoAllowlistDomainConfig_basic(rName, "allowed.example.com"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckFirewallAutoAllowlistDomainExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, names.AttrDomain, "allowed.example.com"),
					resource.TestCheckResourceAttrPair(resourceName, "firewall_domain_list_id", "aws_route53_resolver_firewall_rule.test", "firewall_rule_type.0.auto_allowlist.0.auto_allowlist_firewall_domain_list_id"),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    testAccFirewallAutoAllowlistDomainImportStateIDFunc(resourceName),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: names.AttrDomain,
			},
		},
	})
}

func TestAccRoute53ResolverFirewallAutoAllowlistDomain_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	var v string
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_route53_resolver_firewall_auto_allowlist_domain.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53ResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckFirewallAutoAllowlistDomainDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccFirewallAutoAllowlistDomainConfig_basic(rName, "allowed.example.com"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckFirewallAutoAllowlistDomainExists(ctx, t, resourceName, &v),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfroute53resolver.ResourceFirewallAutoAllowlistDomain, resourceName),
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

func TestAccRoute53ResolverFirewallAutoAllowlistDomain_wildcard(t *testing.T) {
	ctx := acctest.Context(t)
	var v string
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_route53_resolver_firewall_auto_allowlist_domain.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53ResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckFirewallAutoAllowlistDomainDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccFirewallAutoAllowlistDomainConfig_basic(rName, "*.example.com"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckFirewallAutoAllowlistDomainExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, names.AttrDomain, "*.example.com"),
				),
			},
		},
	})
}

// The API stores domains in lowercase with a trailing dot; the configured form must not cause a diff.
func TestAccRoute53ResolverFirewallAutoAllowlistDomain_normalization(t *testing.T) {
	ctx := acctest.Context(t)
	var v string
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_route53_resolver_firewall_auto_allowlist_domain.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53ResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckFirewallAutoAllowlistDomainDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccFirewallAutoAllowlistDomainConfig_basic(rName, "API.example.com."),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckFirewallAutoAllowlistDomainExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, names.AttrDomain, "API.example.com."),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

func TestAccRoute53ResolverFirewallAutoAllowlistDomain_seedDomain(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53ResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckFirewallAutoAllowlistDomainDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config:      testAccFirewallAutoAllowlistDomainConfig_seedDomain(rName),
				ExpectError: regexache.MustCompile(`(?s)is already on firewall domain list\s+\S+;\s+import it instead`),
			},
		},
	})
}

func testAccCheckFirewallAutoAllowlistDomainDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).Route53ResolverClient(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_route53_resolver_firewall_auto_allowlist_domain" {
				continue
			}

			_, err := tfroute53resolver.FindFirewallAutoAllowlistDomainByTwoPartKey(ctx, conn, rs.Primary.Attributes["firewall_domain_list_id"], rs.Primary.Attributes[names.AttrDomain])

			if retry.NotFound(err) {
				continue
			}

			if err != nil {
				return err
			}

			return fmt.Errorf("Route53 Resolver Firewall Auto Allowlist Domain %s still exists", rs.Primary.Attributes[names.AttrDomain])
		}

		return nil
	}
}

func testAccCheckFirewallAutoAllowlistDomainExists(ctx context.Context, t *testing.T, n string, v *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).Route53ResolverClient(ctx)

		output, err := tfroute53resolver.FindFirewallAutoAllowlistDomainByTwoPartKey(ctx, conn, rs.Primary.Attributes["firewall_domain_list_id"], rs.Primary.Attributes[names.AttrDomain])

		if err != nil {
			return err
		}

		*v = *output

		return nil
	}
}

func testAccFirewallAutoAllowlistDomainImportStateIDFunc(n string) resource.ImportStateIdFunc {
	return func(s *terraform.State) (string, error) {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return "", fmt.Errorf("Not found: %s", n)
		}

		return rs.Primary.Attributes["firewall_domain_list_id"] + "," + rs.Primary.Attributes[names.AttrDomain], nil
	}
}

func testAccFirewallAutoAllowlistDomainConfig_basic(rName, domain string) string {
	return acctest.ConfigCompose(testAccFirewallRuleConfig_autoAllowlist(rName, 100), fmt.Sprintf(`
resource "aws_route53_resolver_firewall_auto_allowlist_domain" "test" {
  firewall_domain_list_id = aws_route53_resolver_firewall_rule.test.firewall_rule_type[0].auto_allowlist[0].auto_allowlist_firewall_domain_list_id
  domain                  = %[1]q
}
`, domain))
}

func testAccFirewallAutoAllowlistDomainConfig_seedDomain(rName string) string {
	return acctest.ConfigCompose(testAccFirewallRuleConfig_autoAllowlistImportFromFirewallDomainList(rName), `
resource "aws_route53_resolver_firewall_auto_allowlist_domain" "test" {
  firewall_domain_list_id = aws_route53_resolver_firewall_rule.test.firewall_rule_type[0].auto_allowlist[0].auto_allowlist_firewall_domain_list_id
  domain                  = "*.amazonaws.com"
}
`)
}

// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package route53resolver_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/YakDriver/regexache"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfroute53resolver "github.com/hashicorp/terraform-provider-aws/internal/service/route53resolver"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccRoute53ResolverUpdateFirewallDomainsAction_add(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:     func() { acctest.PreCheck(ctx, t); testAccPreCheck(ctx, t) },
		ErrorCheck:   acctest.ErrorCheck(t, names.Route53ResolverServiceID),
		CheckDestroy: testAccCheckFirewallRuleDestroy(ctx, t),
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Two spellings of one domain are sent once: no RSLVR-02024 error.
				Config: testAccUpdateFirewallDomainsActionConfig_basic(rName, "ADD", "1", "one.example.com", "ONE.example.com.", "two.example.com"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckFirewallDomainOnAutoAllowlist(ctx, t, "one.example.com", true),
					testAccCheckFirewallDomainOnAutoAllowlist(ctx, t, "two.example.com", true),
				),
			},
		},
	})
}

func TestAccRoute53ResolverUpdateFirewallDomainsAction_remove(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:     func() { acctest.PreCheck(ctx, t); testAccPreCheck(ctx, t) },
		ErrorCheck:   acctest.ErrorCheck(t, names.Route53ResolverServiceID),
		CheckDestroy: testAccCheckFirewallRuleDestroy(ctx, t),
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccUpdateFirewallDomainsActionConfig_basic(rName, "ADD", "1", "one.example.com", "two.example.com"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckFirewallDomainOnAutoAllowlist(ctx, t, "one.example.com", true),
					testAccCheckFirewallDomainOnAutoAllowlist(ctx, t, "two.example.com", true),
				),
			},
			{
				Config: testAccUpdateFirewallDomainsActionConfig_basic(rName, "REMOVE", "2", "one.example.com"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckFirewallDomainOnAutoAllowlist(ctx, t, "one.example.com", false),
					testAccCheckFirewallDomainOnAutoAllowlist(ctx, t, "two.example.com", true),
				),
			},
		},
	})
}

func TestAccRoute53ResolverUpdateFirewallDomainsAction_deny(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:     func() { acctest.PreCheck(ctx, t); testAccPreCheck(ctx, t) },
		ErrorCheck:   acctest.ErrorCheck(t, names.Route53ResolverServiceID),
		CheckDestroy: testAccCheckFirewallRuleDestroy(ctx, t),
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccUpdateFirewallDomainsActionConfig_basic(rName, "ADD", "1", "denied.example.com"),
				Check:  testAccCheckFirewallDomainOnAutoAllowlist(ctx, t, "denied.example.com", true),
			},
			{
				Config: testAccUpdateFirewallDomainsActionConfig_basic(rName, "DENY", "2", "denied.example.com"),
				Check:  testAccCheckFirewallDomainOnAutoAllowlist(ctx, t, "denied.example.com", false),
			},
		},
	})
}

func TestAccRoute53ResolverUpdateFirewallDomainsAction_idempotent(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:     func() { acctest.PreCheck(ctx, t); testAccPreCheck(ctx, t) },
		ErrorCheck:   acctest.ErrorCheck(t, names.Route53ResolverServiceID),
		CheckDestroy: testAccCheckFirewallRuleDestroy(ctx, t),
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccUpdateFirewallDomainsActionConfig_basic(rName, "ADD", "1", "again.example.com"),
				Check:  testAccCheckFirewallDomainOnAutoAllowlist(ctx, t, "again.example.com", true),
			},
			{
				// Triggers the same ADD again, with the domain in a different case: no RSLVR-02024 error.
				Config: testAccUpdateFirewallDomainsActionConfig_basic(rName, "ADD", "2", "AGAIN.example.com."),
				Check:  testAccCheckFirewallDomainOnAutoAllowlist(ctx, t, "again.example.com", true),
			},
			{
				// REMOVE twice: the second run finds nothing to remove and makes no API call.
				Config: testAccUpdateFirewallDomainsActionConfig_basic(rName, "REMOVE", "3", "again.example.com"),
				Check:  testAccCheckFirewallDomainOnAutoAllowlist(ctx, t, "again.example.com", false),
			},
			{
				Config: testAccUpdateFirewallDomainsActionConfig_basic(rName, "REMOVE", "4", "again.example.com"),
				Check:  testAccCheckFirewallDomainOnAutoAllowlist(ctx, t, "again.example.com", false),
			},
		},
	})
}

func TestAccRoute53ResolverUpdateFirewallDomainsAction_denyWildcard(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:     func() { acctest.PreCheck(ctx, t); testAccPreCheck(ctx, t) },
		ErrorCheck:   acctest.ErrorCheck(t, names.Route53ResolverServiceID),
		CheckDestroy: testAccCheckFirewallRuleDestroy(ctx, t),
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccUpdateFirewallDomainsActionConfig_basic(rName, "DENY", "1", "*.example.com"),
				ExpectError: regexache.MustCompile(`DENY doesn't accept\s+wildcard domains`),
			},
		},
	})
}

func testAccCheckFirewallDomainOnAutoAllowlist(ctx context.Context, t *testing.T, domain string, want bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources["aws_route53_resolver_firewall_rule.test"]
		if !ok {
			return fmt.Errorf("Not found: %s", "aws_route53_resolver_firewall_rule.test")
		}

		domainListID := rs.Primary.Attributes["firewall_rule_type.0.auto_allowlist.0.auto_allowlist_firewall_domain_list_id"]
		conn := acctest.ProviderMeta(ctx, t).Route53ResolverClient(ctx)

		_, err := tfroute53resolver.FindFirewallAutoAllowlistDomainByTwoPartKey(ctx, conn, domainListID, domain)

		switch {
		case retry.NotFound(err):
			if want {
				return fmt.Errorf("domain %s not on firewall domain list %s", domain, domainListID)
			}
			return nil
		case err != nil:
			return err
		case !want:
			return fmt.Errorf("domain %s still on firewall domain list %s", domain, domainListID)
		}

		return nil
	}
}

func testAccUpdateFirewallDomainsActionConfig_basic(rName, operation, trigger string, domains ...string) string {
	return acctest.ConfigCompose(testAccFirewallRuleConfig_autoAllowlist(rName, 100), fmt.Sprintf(`
action "aws_route53_resolver_update_firewall_domains" "test" {
  config {
    firewall_domain_list_id = aws_route53_resolver_firewall_rule.test.firewall_rule_type[0].auto_allowlist[0].auto_allowlist_firewall_domain_list_id
    operation               = %[1]q
    domains                 = ["%[3]s"]
  }
}

resource "terraform_data" "test" {
  input = %[2]q

  lifecycle {
    action_trigger {
      events  = [after_create, after_update]
      actions = [action.aws_route53_resolver_update_firewall_domains.test]
    }
  }

  depends_on = [aws_route53_resolver_firewall_rule.test]
}
`, operation, trigger, strings.Join(domains, `", "`)))
}

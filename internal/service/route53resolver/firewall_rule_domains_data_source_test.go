// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package route53resolver_test

import (
	"fmt"
	"testing"

	"github.com/YakDriver/regexache"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccRoute53ResolverFirewallRuleDomainsDataSource_basic(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	enforcedDataSourceName := "data.aws_route53_resolver_firewall_rule_domains.enforced"
	observedDataSourceName := "data.aws_route53_resolver_firewall_rule_domains.observed"
	resourceName := "aws_route53_resolver_firewall_rule.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53ResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckFirewallRuleDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccFirewallRuleDomainsDataSourceConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair(enforcedDataSourceName, "firewall_rule_group_id", resourceName, "firewall_rule_group_id"),
					resource.TestCheckResourceAttrPair(enforcedDataSourceName, "firewall_domain_list_id", resourceName, "firewall_rule_type.0.auto_allowlist.0.auto_allowlist_firewall_domain_list_id"),
					resource.TestCheckResourceAttr(enforcedDataSourceName, "domains.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(enforcedDataSourceName, "domains.*", map[string]string{
						names.AttrDomainName: "alpha.example.com.",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(enforcedDataSourceName, "domains.*", map[string]string{
						names.AttrDomainName: "beta.example.org.",
					}),
					resource.TestCheckResourceAttrPair(observedDataSourceName, "firewall_threat_protection_id", resourceName, "firewall_threat_protection_id"),
					resource.TestCheckResourceAttr(observedDataSourceName, "domains.#", "0"),
				),
			},
		},
	})
}

func TestAccRoute53ResolverFirewallRuleDomainsDataSource_invalidConfig(t *testing.T) {
	ctx := acctest.Context(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53ResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccFirewallRuleDomainsDataSourceConfig_ids(`firewall_rule_group_id = "rslvr-frg-0000000000000000"`),
				ExpectError: regexache.MustCompile(`Missing Attribute Configuration`),
			},
			{
				Config: testAccFirewallRuleDomainsDataSourceConfig_ids(`
  firewall_rule_group_id        = "rslvr-frg-0000000000000000"
  firewall_domain_list_id       = "rslvr-fdl-0000000000000000"
  firewall_threat_protection_id = "rslvr-ftp-0000000000000000"
`),
				ExpectError: regexache.MustCompile(`Invalid Attribute Combination`),
			},
			{
				Config: testAccFirewallRuleDomainsDataSourceConfig_ids(`
  firewall_rule_group_id  = "rslvr-frg-0000000000000000"
  firewall_domain_list_id = "rslvr-fdl-0000000000000000"
  domain_name_filter      = "example"
`),
				ExpectError: regexache.MustCompile(`Invalid Attribute Combination`),
			},
		},
	})
}

func testAccFirewallRuleDomainsDataSourceConfig_basic(rName string) string {
	return fmt.Sprintf(`
resource "aws_route53_resolver_firewall_rule_group" "test" {
  name = %[1]q
}

resource "aws_route53_resolver_firewall_domain_list" "test" {
  name    = %[1]q
  domains = ["alpha.example.com.", "beta.example.org."]
}

resource "aws_route53_resolver_firewall_rule" "test" {
  name                   = %[1]q
  action                 = "ALLOW"
  firewall_rule_group_id = aws_route53_resolver_firewall_rule_group.test.id
  priority               = 100

  firewall_rule_type {
    auto_allowlist {
      initial_data_timeframe_hours        = 1
      import_from_firewall_domain_list_id = aws_route53_resolver_firewall_domain_list.test.id
    }
  }
}

data "aws_route53_resolver_firewall_rule_domains" "enforced" {
  firewall_rule_group_id  = aws_route53_resolver_firewall_rule.test.firewall_rule_group_id
  firewall_domain_list_id = aws_route53_resolver_firewall_rule.test.firewall_rule_type[0].auto_allowlist[0].auto_allowlist_firewall_domain_list_id
}

data "aws_route53_resolver_firewall_rule_domains" "observed" {
  firewall_rule_group_id        = aws_route53_resolver_firewall_rule.test.firewall_rule_group_id
  firewall_threat_protection_id = aws_route53_resolver_firewall_rule.test.firewall_threat_protection_id
  domain_name_filter            = "example"
  domain_status                 = "OBSERVED"
  sort_by                       = "TOTAL_REQUESTS"
  sort_order                    = "DESC"
}
`, rName)
}

func testAccFirewallRuleDomainsDataSourceConfig_ids(arguments string) string {
	return fmt.Sprintf(`
data "aws_route53_resolver_firewall_rule_domains" "test" {
  %[1]s
}
`, arguments)
}

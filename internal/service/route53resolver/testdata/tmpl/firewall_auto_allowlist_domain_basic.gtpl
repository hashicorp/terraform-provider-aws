resource "aws_route53_resolver_firewall_auto_allowlist_domain" "test" {
{{- template "region" }}
  firewall_domain_list_id = aws_route53_resolver_firewall_rule.test.firewall_rule_type[0].auto_allowlist[0].auto_allowlist_firewall_domain_list_id
  domain                  = "allowed.example.com"
}

resource "aws_route53_resolver_firewall_rule_group" "test" {
{{- template "region" }}
  name = var.rName
}

resource "aws_route53_resolver_firewall_rule" "test" {
{{- template "region" }}
  name                   = var.rName
  action                 = "ALLOW"
  firewall_rule_group_id = aws_route53_resolver_firewall_rule_group.test.id
  priority               = 100

  firewall_rule_type {
    auto_allowlist {
      initial_data_timeframe_hours = 1
    }
  }
}

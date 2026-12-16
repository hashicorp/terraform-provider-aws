resource "aws_securityagent_target_domain" "test" {
{{- template "region" }}
  domain_name         = var.rName
  verification_method = "DNS_TXT"
{{- template "tags" . }}
}

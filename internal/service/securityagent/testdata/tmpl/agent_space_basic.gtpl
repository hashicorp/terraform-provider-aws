resource "aws_securityagent_agent_space" "test" {
{{- template "region" }}
  name = var.rName
{{- template "tags" . }}
}

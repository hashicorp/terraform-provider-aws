resource "aws_route53globalresolver_global_resolver" "test" {
  name    = var.rName
  regions = [data.aws_region.current.region, var.secondary_region]
{{- template "tags" . }}
}

data "aws_region" "current" {}

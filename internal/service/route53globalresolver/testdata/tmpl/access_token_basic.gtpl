resource "aws_route53globalresolver_access_token" "test" {
  dns_view_id = aws_route53globalresolver_dns_view.test.id
  name        = var.rName
{{- template "tags" . }}
}

resource "aws_route53globalresolver_dns_view" "test" {
  global_resolver_id = aws_route53globalresolver_global_resolver.test.id
  name               = var.rName
}

resource "aws_route53globalresolver_global_resolver" "test" {
  name    = var.rName
  regions = [data.aws_region.current.region, var.secondary_region]
}

data "aws_region" "current" {}

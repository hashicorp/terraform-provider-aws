# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_route53globalresolver_hosted_zone_association" "test" {
  hosted_zone_id = aws_route53_zone.test.zone_id
  resource_arn   = aws_route53globalresolver_dns_view.test.arn
  name           = var.rName
}

resource "aws_vpc" "test" {
  cidr_block = "10.0.0.0/16"
}

resource "aws_route53_zone" "test" {
  name = "${var.rName}.internal"

  vpc {
    vpc_id = aws_vpc.test.id
  }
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

variable "rName" {
  description = "Name for resource"
  type        = string
  nullable    = false
}

variable "secondary_region" {
  description = "Secondary region"
  type        = string
  nullable    = false
}

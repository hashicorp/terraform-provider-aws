# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

provider "null" {}

resource "aws_route53globalresolver_access_source" "test" {
  dns_view_id = aws_route53globalresolver_dns_view.test.id
  cidr        = "198.51.100.0/24"
  protocol    = "DO53"

  tags = {
    (var.unknownTagKey) = null_resource.test.id
    (var.knownTagKey)   = var.knownTagValue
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

resource "null_resource" "test" {}

variable "rName" {
  description = "Name for resource"
  type        = string
  nullable    = false
}

variable "unknownTagKey" {
  type     = string
  nullable = false
}

variable "knownTagKey" {
  type     = string
  nullable = false
}

variable "knownTagValue" {
  type     = string
  nullable = false
}

variable "secondary_region" {
  description = "Secondary region"
  type        = string
  nullable    = false
}

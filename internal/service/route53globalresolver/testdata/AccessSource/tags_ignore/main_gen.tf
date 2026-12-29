# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

provider "aws" {
  default_tags {
    tags = var.provider_tags
  }
  ignore_tags {
    keys = var.ignore_tag_keys
  }
}

resource "aws_route53globalresolver_access_source" "test" {
  dns_view_id = aws_route53globalresolver_dns_view.test.id
  cidr        = "198.51.100.0/24"
  protocol    = "DO53"

  tags = var.resource_tags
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

variable "resource_tags" {
  description = "Tags to set on resource. To specify no tags, set to `null`"
  # Not setting a default, so that this must explicitly be set to `null` to specify no tags
  type     = map(string)
  nullable = true
}

variable "provider_tags" {
  type     = map(string)
  nullable = true
  default  = null
}

variable "ignore_tag_keys" {
  type     = set(string)
  nullable = false
}

variable "secondary_region" {
  description = "Secondary region"
  type        = string
  nullable    = false
}

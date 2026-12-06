# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

provider "null" {}

resource "aws_route53globalresolver_global_resolver" "test" {
  name    = var.rName
  regions = [data.aws_region.current.region, var.secondary_region]

  tags = {
    (var.unknownTagKey) = null_resource.test.id
  }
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

variable "secondary_region" {
  description = "Secondary region"
  type        = string
  nullable    = false
}

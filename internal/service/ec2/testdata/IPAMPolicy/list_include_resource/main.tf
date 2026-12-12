# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_vpc_ipam_policy" "test" {
  count = var.resource_count

  ipam_id = aws_vpc_ipam.test.id

  tags = var.resource_tags
}

resource "aws_vpc_ipam" "test" {
  tier = "free"

  operating_regions {
    region_name = data.aws_region.current.region
  }

  cascade = true
}

data "aws_region" "current" {}

variable "resource_count" {
  description = "Number of resources to create"
  type        = number
  nullable    = false
}

variable "resource_tags" {
  description = "Tags to set on resource"
  type        = map(string)
  nullable    = false
}

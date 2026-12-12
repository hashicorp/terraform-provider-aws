# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_vpc_ipam_policy" "test" {
  count  = var.resource_count
  region = var.region

  ipam_id = aws_vpc_ipam.test.id
}

resource "aws_vpc_ipam" "test" {
  region = var.region

  tier = "free"

  operating_regions {
    region_name = var.region
  }

  cascade = true
}

variable "resource_count" {
  description = "Number of resources to create"
  type        = number
  nullable    = false
}

variable "region" {
  description = "Region to deploy resource in"
  type        = string
  nullable    = false
}

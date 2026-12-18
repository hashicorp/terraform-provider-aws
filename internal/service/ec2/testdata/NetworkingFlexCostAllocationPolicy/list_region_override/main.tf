# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_ec2_networking_flex_cost_allocation_policy" "test" {
  count  = var.resource_count
  region = var.region

  network_resource_type = "natgw"

  nat_policy_document {
    dimensions            = ["data-transfer"]
    reporting_granularity = ["vpc"]
  }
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

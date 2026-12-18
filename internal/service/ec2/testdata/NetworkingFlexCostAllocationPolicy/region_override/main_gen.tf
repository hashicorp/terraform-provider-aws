# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_ec2_networking_flex_cost_allocation_policy" "test" {
  region = var.region

  network_resource_type = "natgw"

  nat_policy_document {
    dimensions            = ["data-transfer"]
    reporting_granularity = ["vpc"]
  }
}


variable "region" {
  description = "Region to deploy resource in"
  type        = string
  nullable    = false
}

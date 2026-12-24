# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_ec2_networking_flex_cost_allocation_policy_association" "test" {
  region = var.region

  policy_id                   = aws_ec2_networking_flex_cost_allocation_policy.test.id
  network_resource_id         = aws_vpc.test.id
  network_resource_scope_type = "vpc"
}

resource "aws_ec2_networking_flex_cost_allocation_policy" "test" {
  region = var.region

  network_resource_type = "natgw"

  nat_policy_document {
    dimensions            = ["data-transfer"]
    reporting_granularity = ["vpc"]
  }
}

resource "aws_vpc" "test" {
  region = var.region

  cidr_block = "10.0.0.0/16"
}


variable "region" {
  description = "Region to deploy resource in"
  type        = string
  nullable    = false
}

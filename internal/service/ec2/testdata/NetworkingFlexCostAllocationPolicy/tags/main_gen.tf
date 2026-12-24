# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_ec2_networking_flex_cost_allocation_policy" "test" {
  network_resource_type = "natgw"

  nat_policy_document {
    dimensions            = ["data-transfer"]
    reporting_granularity = ["vpc"]
  }

  tags = var.resource_tags
}

variable "resource_tags" {
  description = "Tags to set on resource. To specify no tags, set to `null`"
  # Not setting a default, so that this must explicitly be set to `null` to specify no tags
  type     = map(string)
  nullable = true
}

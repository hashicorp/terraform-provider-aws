# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_vpc_ipam_policy_target" "test" {
  ipam_policy_id = aws_vpc_ipam_policy.test.id
}

resource "aws_vpc_ipam_policy" "test" {
  ipam_id = aws_vpc_ipam.test.id
}

resource "aws_vpc_ipam" "test" {
  tier = "advanced"

  operating_regions {
    region_name = data.aws_region.current.region
  }

  cascade = true
}

data "aws_region" "current" {
}


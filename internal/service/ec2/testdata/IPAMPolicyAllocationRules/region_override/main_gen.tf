# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_vpc_ipam_policy_allocation_rules" "test" {
  region = var.region

  ipam_policy_id = aws_vpc_ipam_policy.test.id
  locale         = data.aws_region.current.region
  resource_type  = "eip"

  allocation_rule {
    source_ipam_pool_id = aws_vpc_ipam_pool.test.id
  }
}

resource "aws_vpc_ipam_pool" "test" {
  region = var.region

  address_family   = "ipv4"
  ipam_scope_id    = aws_vpc_ipam.test.public_default_scope_id
  locale           = data.aws_region.current.region
  aws_service      = "ec2"
  public_ip_source = "amazon"
}

resource "aws_vpc_ipam_policy" "test" {
  region = var.region

  ipam_id = aws_vpc_ipam.test.id
}

resource "aws_vpc_ipam" "test" {
  region = var.region

  tier = "free"

  operating_regions {
    region_name = data.aws_region.current.region
  }

  cascade = true
}

data "aws_region" "current" {
  region = var.region

}


variable "region" {
  description = "Region to deploy resource in"
  type        = string
  nullable    = false
}

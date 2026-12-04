# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_ec2_virtual_edge_network_route_server_peer" "test" {
  region = var.region

  secondary_subnet_id     = aws_ec2_secondary_subnet.test.id
  amazon_side_asn         = 64512
  ipv4_peer_address_range = "10.0.0.7/32"
  route_server_endpoint   = "endpoint-1"

  bgp_options {
    peer_asn = 64513
  }
}

resource "aws_ec2_secondary_subnet" "test" {
  region = var.region

  secondary_network_id = aws_ec2_secondary_network.test.id
  ipv4_cidr_block      = "10.0.0.0/28"
  availability_zone_id = data.aws_availability_zones.available.zone_ids[0]
}

resource "aws_ec2_secondary_network" "test" {
  region = var.region

  network_type         = "virtual-edge"
  availability_zone_id = data.aws_availability_zones.available.zone_ids[0]
  vlan_mode            = "access"
  default_native_vlan  = 1
}

# acctest.ConfigAvailableAZsNoOptInDefaultExclude

data "aws_availability_zones" "available" {
  region = var.region

  exclude_zone_ids = local.default_exclude_zone_ids
  state            = "available"

  filter {
    name   = "opt-in-status"
    values = ["opt-in-not-required"]
  }
}

locals {
  default_exclude_zone_ids = ["usw2-az4", "usgw1-az2"]
}


variable "region" {
  description = "Region to deploy resource in"
  type        = string
  nullable    = false
}

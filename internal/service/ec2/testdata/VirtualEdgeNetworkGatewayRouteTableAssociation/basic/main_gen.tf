# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_ec2_virtual_edge_network_gateway_route_table_association" "test" {
  virtual_edge_network_gateway_route_table_id = aws_ec2_virtual_edge_network_gateway_route_table.test.id
  secondary_subnet_id                         = aws_ec2_secondary_subnet.test.id
}

resource "aws_ec2_virtual_edge_network_gateway_route_table" "test" {
  virtual_edge_network_gateway_id = aws_ec2_virtual_edge_network_gateway.test.id
  address_type                    = "ipv4"
}

resource "aws_ec2_virtual_edge_network_gateway" "test" {
  secondary_network_id = aws_ec2_secondary_network.test.id
}

resource "aws_ec2_secondary_subnet" "test" {
  secondary_network_id = aws_ec2_secondary_network.test.id
  ipv4_cidr_block      = "10.0.0.0/28"
  availability_zone_id = data.aws_availability_zones.available.zone_ids[0]
}

resource "aws_ec2_secondary_network" "test" {
  network_type         = "virtual-edge"
  availability_zone_id = data.aws_availability_zones.available.zone_ids[0]
  vlan_mode            = "access"
  default_native_vlan  = 1
}

# acctest.ConfigAvailableAZsNoOptInDefaultExclude

data "aws_availability_zones" "available" {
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


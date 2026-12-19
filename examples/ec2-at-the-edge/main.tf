# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

terraform {
  required_version = ">= 1.5"
}

provider "aws" {
  region = var.aws_region
}

# ---------------------------------------------------------------------------
# VPC side: the instance's primary interface lives here.
# ---------------------------------------------------------------------------

resource "aws_vpc" "main" {
  cidr_block = "10.1.0.0/16"

  tags = {
    Name = "virtual-edge-example"
  }
}

resource "aws_subnet" "vpc" {
  vpc_id               = aws_vpc.main.id
  cidr_block           = "10.1.1.0/24"
  availability_zone_id = var.availability_zone_id

  tags = {
    Name = "virtual-edge-example"
  }
}

# ---------------------------------------------------------------------------
# Virtual edge network: 1 network, 1 public secondary subnet, 1 gateway.
# ---------------------------------------------------------------------------

resource "aws_ec2_secondary_network" "edge" {
  network_type         = "virtual-edge"
  availability_zone_id = var.availability_zone_id
  vlan_mode            = "access"
  default_native_vlan  = 1

  tags = {
    Name = "virtual-edge-example"
  }
}

resource "aws_ec2_secondary_subnet" "public" {
  secondary_network_id = aws_ec2_secondary_network.edge.id
  ipv4_cidr_block      = "10.0.0.0/28"
  availability_zone_id = var.availability_zone_id

  tags = {
    Name = "virtual-edge-example-public"
  }
}

resource "aws_ec2_virtual_edge_network_gateway" "main" {
  secondary_network_id = aws_ec2_secondary_network.edge.id
}

resource "aws_ec2_virtual_edge_network_gateway_route_table" "main" {
  virtual_edge_network_gateway_id = aws_ec2_virtual_edge_network_gateway.main.id
  address_type                    = "ipv4"
}

resource "aws_ec2_virtual_edge_network_gateway_route_table_association" "public" {
  virtual_edge_network_gateway_route_table_id = aws_ec2_virtual_edge_network_gateway_route_table.main.id
  secondary_subnet_id                         = aws_ec2_secondary_subnet.public.id
}

# Making the subnet "public": send traffic to the internet. The route is created
# after the association, because routes added before an association can be
# withdrawn when the association lands.
resource "aws_ec2_virtual_edge_network_gateway_route" "default" {
  virtual_edge_network_gateway_route_table_id = aws_ec2_virtual_edge_network_gateway_route_table.main.id
  ipv4_destination_cidr_block                 = "0.0.0.0/0"
  target_type                                 = "internet"

  depends_on = [
    aws_ec2_virtual_edge_network_gateway_route_table_association.public,
    aws_ec2_secondary_network_acl_association.public,
  ]
}

# ---------------------------------------------------------------------------
# Network ACL for the secondary subnet. Anything not allowed is denied:
# HTTPS from anywhere, BGP and BFD from the secondary subnet, return traffic
# (TCP) for connections the instance opens, and all outbound traffic.
# ---------------------------------------------------------------------------

resource "aws_ec2_secondary_network_acl" "edge" {
  secondary_network_id = aws_ec2_secondary_network.edge.id
  address_type         = "ipv4"

  tags = {
    Name = "virtual-edge-example"
  }
}

locals {
  secondary_acl_entries = {
    https_in  = { rule_number = 100, direction = "ingress", protocol = 6, from = 443, to = 443, cidr = "0.0.0.0/0" }
    bgp_in    = { rule_number = 110, direction = "ingress", protocol = 6, from = 179, to = 179, cidr = aws_ec2_secondary_subnet.public.ipv4_cidr_block }
    bfd_in    = { rule_number = 120, direction = "ingress", protocol = 17, from = 3784, to = 3785, cidr = aws_ec2_secondary_subnet.public.ipv4_cidr_block }
    return_in = { rule_number = 130, direction = "ingress", protocol = 6, from = 1024, to = 65535, cidr = "0.0.0.0/0" }
    all_out   = { rule_number = 100, direction = "egress", protocol = -1, from = null, to = null, cidr = "0.0.0.0/0" }
  }
}

resource "aws_ec2_secondary_network_acl_entry" "this" {
  for_each = local.secondary_acl_entries

  secondary_network_acl_id = aws_ec2_secondary_network_acl.edge.id
  rule_number              = each.value.rule_number
  direction                = each.value.direction
  protocol                 = each.value.protocol
  action                   = "allow"
  ipv4_cidr_block          = each.value.cidr

  dynamic "port_range" {
    for_each = each.value.from == null ? [] : [each.value]
    content {
      from = port_range.value.from
      to   = port_range.value.to
    }
  }
}

resource "aws_ec2_secondary_network_acl_association" "public" {
  secondary_network_acl_id = aws_ec2_secondary_network_acl.edge.id
  secondary_subnet_id      = aws_ec2_secondary_subnet.public.id

  depends_on = [aws_ec2_secondary_network_acl_entry.this]
}

# ---------------------------------------------------------------------------
# Double-homed instance: primary interface in the VPC subnet, secondary
# interface in the virtual edge network's public subnet.
# ---------------------------------------------------------------------------

data "aws_ssm_parameter" "al2023" {
  name = "/aws/service/ami-amazon-linux-latest/al2023-ami-kernel-default-x86_64"
}

resource "aws_instance" "double_homed" {
  ami           = data.aws_ssm_parameter.al2023.value
  instance_type = var.instance_type
  subnet_id     = aws_subnet.vpc.id

  secondary_network_interface {
    secondary_subnet_id = aws_ec2_secondary_subnet.public.id
    network_card_index  = var.secondary_network_card_index
    vlan_mode           = "access" # must match the network's VLAN mode
  }

  tags = {
    Name = "virtual-edge-example"
  }

  depends_on = [
    aws_ec2_virtual_edge_network_gateway_route_table_association.public,
    aws_ec2_secondary_network_acl_association.public,
  ]
}

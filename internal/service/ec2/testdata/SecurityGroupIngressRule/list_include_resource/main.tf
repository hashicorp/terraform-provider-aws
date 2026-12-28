# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_vpc_security_group_ingress_rule" "tcp" {
  security_group_id = aws_security_group.test.id
  cidr_ipv4         = "10.0.0.0/24"
  description       = var.rName
  from_port         = 80
  to_port           = 80
  ip_protocol       = "tcp"

  tags = {
    Name = "${var.rName}-tcp"
  }
}

resource "aws_vpc_security_group_ingress_rule" "all_protocols" {
  security_group_id = aws_security_group.test.id
  cidr_ipv4         = "10.0.1.0/24"
  ip_protocol       = "-1"

  tags = {
    Name = "${var.rName}-all_protocols"
  }
}

resource "aws_vpc_security_group_ingress_rule" "ipv6" {
  security_group_id = aws_security_group.test.id
  cidr_ipv6         = "2001:db8::/64"
  from_port         = 443
  to_port           = 443
  ip_protocol       = "tcp"

  tags = {
    Name = "${var.rName}-ipv6"
  }
}

resource "aws_vpc_security_group_ingress_rule" "referenced_sg" {
  security_group_id            = aws_security_group.test.id
  referenced_security_group_id = aws_security_group.referenced.id
  from_port                    = 22
  to_port                      = 22
  ip_protocol                  = "tcp"

  tags = {
    Name = "${var.rName}-referenced_sg"
  }
}

resource "aws_vpc_security_group_ingress_rule" "prefix_list" {
  security_group_id = aws_security_group.test.id
  prefix_list_id    = aws_ec2_managed_prefix_list.test.id
  from_port         = 8080
  to_port           = 8080
  ip_protocol       = "tcp"

  tags = {
    Name = "${var.rName}-prefix_list"
  }
}

resource "aws_security_group" "test" {
  name   = var.rName
  vpc_id = aws_vpc.test.id
}

resource "aws_security_group" "referenced" {
  name   = "${var.rName}-referenced"
  vpc_id = aws_vpc.test.id
}

resource "aws_ec2_managed_prefix_list" "test" {
  name           = var.rName
  address_family = "IPv4"
  max_entries    = 1
}

resource "aws_vpc" "test" {
  cidr_block = "10.0.0.0/16"
}

variable "rName" {
  description = "Name for resource"
  type        = string
  nullable    = false
}

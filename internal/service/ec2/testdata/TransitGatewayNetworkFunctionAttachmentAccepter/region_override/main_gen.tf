# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_ec2_transit_gateway_network_function_attachment_accepter" "test" {
  region = var.region

  transit_gateway_attachment_id = aws_ec2_transit_gateway_network_function_attachment.test.id
  vpc_endpoint_service_id       = aws_vpc_endpoint_service.test.id
}

resource "aws_ec2_transit_gateway_network_function_attachment" "test" {
  region = var.region

  availability_zone_ids = aws_subnet.test[*].availability_zone_id
  service_name          = aws_vpc_endpoint_service.test.service_name
  transit_gateway_id    = aws_ec2_transit_gateway.test.id
}

resource "aws_ec2_transit_gateway" "test" {
  region = var.region

  tags = {
    Name = var.rName
  }
}

resource "aws_vpc_endpoint_service" "test" {
  region = var.region

  acceptance_required                           = true
  allowed_transit_gateway_attachment_principals = ["arn:${data.aws_partition.current.partition}:iam::${data.aws_caller_identity.current.account_id}:root"]
  gateway_load_balancer_arns                    = [aws_lb.test.arn]

  tags = {
    Name = var.rName
  }
}

resource "aws_lb" "test" {
  region = var.region

  load_balancer_type = "gateway"
  name               = var.rName
  subnets            = aws_subnet.test[*].id
}

data "aws_caller_identity" "current" {}

data "aws_partition" "current" {}

# acctest.ConfigVPCWithSubnets(rName, 2)

resource "aws_vpc" "test" {
  region = var.region

  cidr_block = "10.0.0.0/16"
}

# acctest.ConfigSubnets(rName, 2)

resource "aws_subnet" "test" {
  region = var.region

  count = 2

  vpc_id            = aws_vpc.test.id
  availability_zone = data.aws_availability_zones.available.names[count.index]
  cidr_block        = cidrsubnet(aws_vpc.test.cidr_block, 8, count.index)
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

variable "rName" {
  description = "Name for resource"
  type        = string
  nullable    = false
}

variable "region" {
  description = "Region to deploy resource in"
  type        = string
  nullable    = false
}

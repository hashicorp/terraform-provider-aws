# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_networkmanager_context_store_association" "test" {
  context_store_id    = aws_networkmanager_context_store.test.id
  transit_gateway_arn = aws_networkmanager_transit_gateway_registration.test.transit_gateway_arn
}

resource "aws_networkmanager_global_network" "test" {}

resource "aws_ec2_transit_gateway" "test" {}

resource "aws_networkmanager_transit_gateway_registration" "test" {
  global_network_id   = aws_networkmanager_global_network.test.id
  transit_gateway_arn = aws_ec2_transit_gateway.test.arn
}

resource "aws_networkmanager_context_store" "test" {
  global_network_id = aws_networkmanager_global_network.test.id
}

variable "rName" {
  description = "Name for resource"
  type        = string
  nullable    = false
}

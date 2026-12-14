# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_networkmanager_context_store_association" "test" {
  count = var.resource_count

  context_store_id    = aws_networkmanager_context_store.test.id
  transit_gateway_arn = aws_networkmanager_transit_gateway_registration.test[count.index].transit_gateway_arn
}

resource "aws_networkmanager_global_network" "test" {}

resource "aws_ec2_transit_gateway" "test" {
  count = var.resource_count
}

resource "aws_networkmanager_transit_gateway_registration" "test" {
  count = var.resource_count

  global_network_id   = aws_networkmanager_global_network.test.id
  transit_gateway_arn = aws_ec2_transit_gateway.test[count.index].arn
}

resource "aws_networkmanager_context_store" "test" {
  global_network_id = aws_networkmanager_global_network.test.id
}

variable "resource_count" {
  description = "Number of resources to create"
  type        = number
  nullable    = false
}

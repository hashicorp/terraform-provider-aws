# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_networkmanager_context_store" "test" {
  count = var.resource_count

  global_network_id = aws_networkmanager_global_network.test[count.index].id
}

resource "aws_networkmanager_global_network" "test" {
  count = var.resource_count
}

variable "resource_count" {
  description = "Number of resources to create"
  type        = number
  nullable    = false
}

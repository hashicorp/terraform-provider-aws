# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_networkmanager_context_store" "test" {
  global_network_id = aws_networkmanager_global_network.test.id
}

resource "aws_networkmanager_global_network" "test" {}

variable "rName" {
  description = "Name for resource"
  type        = string
  nullable    = false
}

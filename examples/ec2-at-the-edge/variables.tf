# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

variable "aws_region" {
  description = "AWS region to deploy to."
  type        = string
}

variable "availability_zone_id" {
  description = "ID of the Availability Zone for all resources."
  type        = string
}

variable "instance_type" {
  description = "Instance type. Must support secondary network interfaces."
  type        = string
}

variable "secondary_network_card_index" {
  description = "Network card index used for the secondary interface. Each network card supports one secondary interface."
  type        = number
  default     = 1
}

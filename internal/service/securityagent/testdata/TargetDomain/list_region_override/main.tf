# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_securityagent_target_domain" "test" {
  count  = var.resource_count
  region = var.region

  domain_name         = "${count.index}.${var.rName}"
  verification_method = "DNS_TXT"
}

variable "rName" {
  description = "Domain name for resources"
  type        = string
  nullable    = false
}

variable "resource_count" {
  description = "Number of resources to create"
  type        = number
  nullable    = false
}

variable "region" {
  description = "Region to deploy resource in"
  type        = string
  nullable    = false
}

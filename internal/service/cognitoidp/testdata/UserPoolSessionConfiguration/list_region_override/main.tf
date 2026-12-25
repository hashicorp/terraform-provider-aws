# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_cognito_user_pool_session_configuration" "test" {
  count  = var.resource_count
  region = var.region

  user_pool_id          = aws_cognito_user_pool.test[count.index].id
  user_session_tracking = "ENABLED"

  token_session {
    max_per_user = 20
  }
}

resource "aws_cognito_user_pool" "test" {
  count  = var.resource_count
  region = var.region

  name           = "${var.rName}-${count.index}"
  user_pool_tier = "ESSENTIALS"
}

variable "rName" {
  description = "Name for resource"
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

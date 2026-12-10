# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_cognito_user_pool_session_configuration" "test" {
  count = var.resource_count

  user_pool_id          = aws_cognito_user_pool.test[count.index].id
  user_session_tracking = "ENABLED"

  token_session {
    max_per_user = 20
  }
}

resource "aws_cognito_user_pool" "test" {
  count = var.resource_count

  name           = "${var.rName}-${count.index}"
  user_pool_tier = "ESSENTIALS"
}

# The session configuration of a user pool on the Lite feature plan can't be changed - should not appear in list results
resource "aws_cognito_user_pool" "lite" {
  name           = "${var.rName}-lite"
  user_pool_tier = "LITE"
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

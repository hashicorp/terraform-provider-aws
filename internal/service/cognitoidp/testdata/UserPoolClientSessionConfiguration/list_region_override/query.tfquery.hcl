# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

list "aws_cognito_user_pool_client_session_configuration" "test" {
  provider = aws

  config {
    region = var.region
  }
}

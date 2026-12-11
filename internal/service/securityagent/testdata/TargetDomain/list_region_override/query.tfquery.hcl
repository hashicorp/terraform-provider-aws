# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

list "aws_securityagent_target_domain" "test" {
  provider = aws

  config {
    region = var.region
  }
}

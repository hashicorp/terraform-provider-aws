# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_resiliencehubv2_scoring_configuration" "test" {
  scope  = "ACCOUNT"
  status = "DISABLED"
}

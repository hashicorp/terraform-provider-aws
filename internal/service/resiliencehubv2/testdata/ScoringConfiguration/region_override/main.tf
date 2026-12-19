# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_resiliencehubv2_scoring_configuration" "test" {
  region = var.region

  scope  = "ACCOUNT"
  status = "ENABLED"

  score_thresholds {
    fair = 60
    good = 80
  }

  signals {
    failure_mode_assessment {
      failure_mode_finding_severity {
        status = "ENABLED"
        weight = 100
      }
    }
  }
}

variable "region" {
  description = "Region to deploy resource in"
  type        = string
  nullable    = false
}

# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_resiliencehubv2_scoring_configuration" "test" {
  scope  = "ACCOUNT"
  status = "ENABLED"

  score_thresholds {
    fair = var.fair
    good = var.good
  }

  signals {
    failure_mode_assessment {
      failure_mode_finding_severity {
        status = "ENABLED"
        weight = var.failure_mode_finding_severity_weight
      }
    }

    resilience_testing {
      test_run_success_rate {
        status = var.test_run_success_rate_status
        weight = var.test_run_success_rate_weight
      }
    }
  }
}

variable "fair" {
  type     = number
  nullable = false
}

variable "good" {
  type     = number
  nullable = false
}

variable "failure_mode_finding_severity_weight" {
  type     = number
  nullable = false
}

variable "test_run_success_rate_status" {
  type     = string
  nullable = false
}

variable "test_run_success_rate_weight" {
  type     = number
  nullable = false
}

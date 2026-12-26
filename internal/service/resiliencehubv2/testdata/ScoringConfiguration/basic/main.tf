# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_resiliencehubv2_scoring_configuration" "test" {
  scope  = "ACCOUNT"
  status = "ENABLED"

  score_thresholds {
    fair = 60
    good = 80
  }

  signals {
    failure_mode_assessment {
      failure_mode_assessment_recency {
        staleness_threshold_days = 30
        status                   = "ENABLED"
        weight                   = 10
      }

      failure_mode_finding_resolution_rate {
        resolution_target_days = 30
        status                 = "ENABLED"
        weight                 = 20
      }

      failure_mode_finding_severity {
        status = "ENABLED"
        weight = 30
      }

      policy_achievability {
        status = "ENABLED"
        weight = 20
      }
    }

    resilience_testing {
      test_run_success_rate {
        status = "ENABLED"
        weight = 20
      }
    }
  }
}

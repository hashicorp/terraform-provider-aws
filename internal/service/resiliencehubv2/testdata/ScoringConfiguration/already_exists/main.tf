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
    resilience_testing {
      test_run_success_rate {
        status = "ENABLED"
        weight = 100
      }
    }
  }
}

resource "aws_resiliencehubv2_scoring_configuration" "test2" {
  scope  = "ACCOUNT"
  status = "ENABLED"

  score_thresholds {
    fair = 60
    good = 80
  }

  signals {
    resilience_testing {
      test_run_success_rate {
        status = "ENABLED"
        weight = 100
      }
    }
  }

  depends_on = [aws_resiliencehubv2_scoring_configuration.test]
}

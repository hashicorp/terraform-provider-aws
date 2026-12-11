# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_cloudwatchomni_slo" "test" {
  space_id    = aws_cloudwatchomni_space.test.space_id
  name        = "${var.rName}-updated"
  description = "checkout latency"

  objective {
    target                        = 99.5
    warning_budget_consumed_ratio = 0.5

    time_window {
      calendar {
        unit           = "WEEK"
        time_zone      = "Europe/London"
        week_start_day = "SUNDAY"
      }
    }
  }

  service_attributes {
    service_name                = "checkout"
    service_namespace           = "shop"
    deployment_environment_name = "prod"
    cloud_provider              = "aws"
    cloud_region                = data.aws_region.current.region
    cloud_account_id            = data.aws_caller_identity.current.account_id
  }

  sli {
    periods {
      period_minutes = 5

      query {
        expression = "histogram_quantile(0.99, sum(rate(http_request_duration_seconds_bucket[$__interval])) by (le))"
        language   = "PROMQL"
      }

      good {
        comparator = "LTE"
        threshold  = 0.5
      }
    }
  }
}

data "aws_region" "current" {}

resource "aws_cloudwatchomni_space" "test" {
  name                 = var.rName
  domain_id            = aws_cloudwatchomni_domain.test.domain_id
  data_access_role_arn = aws_iam_role.test.arn

  depends_on = [aws_iam_role_policy_attachment.test]
}

resource "aws_cloudwatchomni_domain" "test" {
  name               = var.rName
  identity_providers = ["IAM"]
}

resource "aws_iam_role" "test" {
  name = var.rName

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Action    = "sts:AssumeRole"
      Effect    = "Allow"
      Principal = { Service = "cloudwatch.${data.aws_partition.current.dns_suffix}" }
      Condition = { StringEquals = { "aws:SourceAccount" = data.aws_caller_identity.current.account_id } }
    }]
  })
}

resource "aws_iam_role_policy_attachment" "test" {
  role       = aws_iam_role.test.name
  policy_arn = "arn:${data.aws_partition.current.partition}:iam::aws:policy/CloudWatchOmniSpaceAccessPolicy"
}

data "aws_caller_identity" "current" {}

data "aws_partition" "current" {}

variable "rName" {
  description = "Name for resource"
  type        = string
  nullable    = false
}

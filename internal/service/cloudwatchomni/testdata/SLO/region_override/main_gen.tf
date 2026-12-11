# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_cloudwatchomni_slo" "test" {
  region = var.region

  space_id = aws_cloudwatchomni_space.test.space_id
  name     = var.rName

  objective {
    target = 99.9

    time_window {
      rolling {
        days = 30
      }
    }
  }

  service_attributes {
    service_name = "checkout"
  }

  sli {
    events {
      total {
        expression = "sum(increase(http_requests_total[$__interval]))"
        language   = "PROMQL"
      }

      good {
        expression = "sum(increase(http_requests_total{code=\"200\"}[$__interval]))"
        language   = "PROMQL"
      }
    }
  }
}

resource "aws_cloudwatchomni_space" "test" {
  region = var.region

  name                 = var.rName
  domain_id            = aws_cloudwatchomni_domain.test.domain_id
  data_access_role_arn = aws_iam_role.test.arn

  depends_on = [aws_iam_role_policy_attachment.test]
}

resource "aws_cloudwatchomni_domain" "test" {
  region = var.region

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

variable "region" {
  description = "Region to deploy resource in"
  type        = string
  nullable    = false
}

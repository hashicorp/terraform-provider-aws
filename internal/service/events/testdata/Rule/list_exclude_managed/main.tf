# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_cloudwatch_event_rule" "test" {
  count = var.resource_count

  name                = "${var.rName}-${count.index}"
  schedule_expression = "rate(5 minutes)"
}

# Step Functions creates the managed rule "StepFunctionsGetEventsForECSTaskRule"
# for state machines that use the Amazon ECS ".sync" integration.
resource "aws_sfn_state_machine" "test" {
  name     = var.rName
  role_arn = aws_iam_role.test.arn

  definition = jsonencode({
    StartAt = "RunTask"
    States = {
      RunTask = {
        Type     = "Task"
        Resource = "arn:${data.aws_partition.current.partition}:states:::ecs:runTask.sync"
        Parameters = {
          Cluster        = var.rName
          TaskDefinition = var.rName
        }
        End = true
      }
    }
  })

  depends_on = [aws_iam_role_policy.test]
}

resource "aws_iam_role" "test" {
  name               = var.rName
  assume_role_policy = data.aws_iam_policy_document.assume_role.json
}

resource "aws_iam_role_policy" "test" {
  name   = var.rName
  role   = aws_iam_role.test.id
  policy = data.aws_iam_policy_document.test.json
}

data "aws_iam_policy_document" "assume_role" {
  statement {
    actions = ["sts:AssumeRole"]

    principals {
      type        = "Service"
      identifiers = ["states.amazonaws.com"]
    }
  }
}

data "aws_iam_policy_document" "test" {
  statement {
    actions = [
      "ecs:DescribeTasks",
      "ecs:RunTask",
      "ecs:StopTask",
    ]
    resources = ["*"]
  }

  statement {
    actions = [
      "events:DescribeRule",
      "events:PutRule",
      "events:PutTargets",
    ]
    resources = ["arn:${data.aws_partition.current.partition}:events:${data.aws_region.current.region}:${data.aws_caller_identity.current.account_id}:rule/StepFunctionsGetEventsForECSTaskRule"]
  }
}

data "aws_caller_identity" "current" {}

data "aws_partition" "current" {}

data "aws_region" "current" {}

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

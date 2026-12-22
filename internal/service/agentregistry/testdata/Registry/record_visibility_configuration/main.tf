# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_agentregistry_registry" "test" {
  name = var.rName

  record_visibility_configuration = jsonencode({
    version = "1"
    statements = [{
      sid       = "visible"
      effect    = "Allow"
      principal = "*"
      resource = {
        recordType = {
          StringEquals = var.record_type
        }
      }
    }]
  })

  discovery_configuration {
    authorizer_type = "AWS_IAM"
  }
}

variable "rName" {
  description = "Name for resource"
  type        = string
  nullable    = false
}

variable "record_type" {
  type     = string
  nullable = false
}

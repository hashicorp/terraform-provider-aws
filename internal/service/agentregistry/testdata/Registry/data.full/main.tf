# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

# tflint-ignore: terraform_unused_declarations
data "aws_agentregistry_registry" "test" {
  registry_id = aws_agentregistry_registry.test.registry_id
}

resource "aws_agentregistry_registry" "test" {
  name = var.rName

  custom_metadata_schema_configuration {
    default_schema = jsonencode({
      type       = "object"
      properties = { team = { type = "string" } }
    })

    record_type_schema_override {
      record_type = "MCP"
      schema = jsonencode({
        type       = "object"
        properties = { transport = { type = "string" } }
      })
    }
  }

  record_visibility_configuration = jsonencode({
    version = "1"
    statements = [{
      sid       = "visible"
      effect    = "Allow"
      principal = "*"
      resource = {
        recordType = {
          StringEquals = "MCP"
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

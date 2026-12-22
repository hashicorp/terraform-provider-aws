# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_agentregistry_registry" "test" {
  name = var.rName

  custom_metadata_schema_configuration {
    record_type_schema_override {
      record_type = "MCP"
      schema = jsonencode({
        type       = "object"
        properties = { team = { type = "string" } }
      })
    }

    record_type_schema_override {
      record_type = "MCP"
      schema = jsonencode({
        type       = "object"
        properties = { owner = { type = "string" } }
      })
    }
  }

  discovery_configuration {
    authorizer_type = "AWS_IAM"
  }
}

variable "rName" {
  description = "Name for resource"
  type        = string
  nullable    = false
}

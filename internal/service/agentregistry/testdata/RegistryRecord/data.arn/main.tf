# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

data "aws_agentregistry_registry_record" "test" {
  registry_id = aws_agentregistry_registry_record.test.registry_arn
  record_id   = aws_agentregistry_registry_record.test.record_arn
}

resource "aws_agentregistry_registry" "test" {
  name = var.rName

  discovery_configuration {
    authorizer_type = "AWS_IAM"
  }
}

resource "aws_agentregistry_registry_record" "test" {
  registry_id  = aws_agentregistry_registry.test.registry_id
  name         = var.rName
  record_type  = "MCP"
  display_name = "Acceptance test record"

  descriptors {
    mcp_server {
      data = jsonencode({
        "$schema"   = "https://static.modelcontextprotocol.io/schemas/2025-12-11/server.schema.json"
        name        = "io.example/${var.rName}"
        description = "Acceptance test MCP server"
        version     = "1.0.0"
      })
    }
  }
}

variable "rName" {
  description = "Name for resource"
  type        = string
  nullable    = false
}

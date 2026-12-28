# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_agentregistry_registry" "test" {
  name = var.rName

  discovery_configuration {
    authorizer_type = "AWS_IAM"
  }
}

resource "aws_agentregistry_registry_record" "test" {
  registry_id = aws_agentregistry_registry.test.registry_id
  name        = var.rName
  record_type = "MCP"

  descriptors {
    mcp_server {
      data = jsonencode({
        "$schema"   = "https://static.modelcontextprotocol.io/schemas/2025-12-11/server.schema.json"
        name        = "io.example/${var.rName}"
        description = "Acceptance test MCP server"
        version     = "1.0.0"
      })

      additional_data {
        tools {
          data = jsonencode({
            tools = [{
              name        = "echo"
              description = "Echoes the input"
              inputSchema = {
                type       = "object"
                properties = { text = { type = "string" } }
                required   = ["text"]
              }
            }]
          })
        }
      }
    }
  }
}

variable "rName" {
  description = "Name for resource"
  type        = string
  nullable    = false
}

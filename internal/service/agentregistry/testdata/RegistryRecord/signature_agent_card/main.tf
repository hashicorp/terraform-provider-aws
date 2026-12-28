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
  record_type = "WEB_BOT"

  descriptors {
    signature_agent_card {
      data = jsonencode({
        client_name = var.rName
        jwks_uri    = "https://example.com/.well-known/jwks.json"
      })

      additional_data {
        category = var.category
      }
    }
  }
}

variable "rName" {
  description = "Name for resource"
  type        = string
  nullable    = false
}

variable "category" {
  type     = string
  nullable = false
}

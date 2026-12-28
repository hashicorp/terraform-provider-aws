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
  record_type = "AGENT"

  descriptors {
    a2a_agent_card {
      # example.com is reserved for documentation and serves no agent card.
      source {
        from_url {
          url = "https://example.com/.well-known/agent-card.json"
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

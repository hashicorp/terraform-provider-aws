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
      data = jsonencode({
        name               = var.rName
        description        = var.description
        version            = "1.0.0"
        url                = "https://example.com/a2a"
        protocolVersion    = "0.3.0"
        capabilities       = {}
        defaultInputModes  = ["text/plain"]
        defaultOutputModes = ["text/plain"]
        skills = [{
          id          = "echo"
          name        = "Echo"
          description = "Echoes the input"
          tags        = ["echo"]
        }]
      })
    }
  }
}

variable "rName" {
  description = "Name for resource"
  type        = string
  nullable    = false
}

variable "description" {
  type     = string
  nullable = false
}

# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_devopsagent_association" "test" {
  agent_space_id = var.DEVOPSAGENT_CONSTELLATION_AGENT_SPACE_ID
  service_id     = var.DEVOPSAGENT_CONSTELLATION_SERVICE_ID

  configuration {
    agentspace {
      target_agent_space_arn = var.DEVOPSAGENT_CONSTELLATION_TARGET_AGENT_SPACE_ARN
      relationship_type      = "lead"
    }
  }
}

variable "rName" {
  description = "Name for resource"
  type        = string
  nullable    = false
}

variable "DEVOPSAGENT_CONSTELLATION_AGENT_SPACE_ID" {
  type     = string
  nullable = false
}

variable "DEVOPSAGENT_CONSTELLATION_SERVICE_ID" {
  type     = string
  nullable = false
}

variable "DEVOPSAGENT_CONSTELLATION_TARGET_AGENT_SPACE_ARN" {
  type     = string
  nullable = false
}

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
  record_type = "SKILL"

  descriptors {
    agent_skills_definition {
      data = jsonencode({ websiteUrl = "https://example.com/docs" })

      additional_data {
        skill_md {
          data = <<-EOT
            ---
            name: ${var.rName}
            description: ${var.description}
            ---

            # Acceptance test skill

            Says hello.
          EOT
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

variable "description" {
  type     = string
  nullable = false
}

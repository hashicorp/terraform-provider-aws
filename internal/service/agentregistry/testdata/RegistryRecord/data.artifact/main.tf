# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

data "aws_agentregistry_registry_record" "test" {
  registry_id = aws_agentregistry_registry_record.test.registry_id
  record_id   = aws_agentregistry_registry_record.test.record_id
}

resource "aws_agentregistry_registry" "test" {
  name = var.rName

  discovery_configuration {
    authorizer_type = "AWS_IAM"
  }
}

resource "aws_agentregistry_registry_record" "test" {
  registry_id = aws_agentregistry_registry.test.registry_id
  # Must equal the name in the package's SKILL.md.
  name        = "tf-acc-test-skill"
  record_type = "SKILL"

  descriptors {
    agent_skills_definition {}
  }

  artifact {
    filename    = var.package
    source_hash = filesha256(var.package)
  }
}

variable "rName" {
  description = "Name for resource"
  type        = string
  nullable    = false
}

variable "package" {
  description = "Absolute path of the skill package"
  type        = string
  nullable    = false
}

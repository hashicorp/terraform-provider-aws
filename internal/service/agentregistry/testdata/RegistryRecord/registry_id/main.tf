# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_agentregistry_registry" "test" {
  name = var.rName

  discovery_configuration {
    authorizer_type = "AWS_IAM"
  }
}

resource "aws_agentregistry_registry" "other" {
  name = "${var.rName}-other"

  discovery_configuration {
    authorizer_type = "AWS_IAM"
  }
}

locals {
  registry_ids = {
    id    = aws_agentregistry_registry.test.registry_id
    arn   = aws_agentregistry_registry.test.registry_arn
    other = aws_agentregistry_registry.other.registry_id
  }
}

resource "aws_agentregistry_registry_record" "test" {
  registry_id = local.registry_ids[var.registry]
  name        = var.rName
  record_type = "CUSTOM"

  descriptors {
    custom {
      data = jsonencode({ key = "value" })
    }
  }
}

variable "rName" {
  description = "Name for resource"
  type        = string
  nullable    = false
}

variable "registry" {
  description = "Registry identifier to use: id, arn or other"
  type        = string
  nullable    = false
}

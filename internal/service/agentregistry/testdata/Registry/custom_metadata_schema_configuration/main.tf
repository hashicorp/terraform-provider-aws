# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_agentregistry_registry" "test" {
  name = var.rName

  custom_metadata_schema_configuration {
    default_schema = jsonencode({
      type = "object"
      properties = {
        for name in var.default_fields : name => { type = "string" }
      }
    })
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

variable "default_fields" {
  type     = list(string)
  nullable = false
}

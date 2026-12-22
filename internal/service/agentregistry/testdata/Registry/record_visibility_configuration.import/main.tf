# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

removed {
  from = aws_agentregistry_registry.test

  lifecycle {
    destroy = false
  }
}

import {
  to = aws_agentregistry_registry.imported
  id = var.import_id
}

resource "aws_agentregistry_registry" "imported" {
  name = var.rName

  # The document in force, formatted differently and with the keys in another order.
  record_visibility_configuration = <<-EOT
    {
      "version": "1",
      "statements": [
        {
          "sid": "visible",
          "effect": "Allow",
          "principal": "*",
          "resource": {
            "recordType": {
              "StringEquals": "MCP"
            }
          }
        }
      ]
    }
  EOT

  discovery_configuration {
    authorizer_type = "AWS_IAM"
  }
}

variable "rName" {
  description = "Name for resource"
  type        = string
  nullable    = false
}

variable "import_id" {
  type     = string
  nullable = false
}

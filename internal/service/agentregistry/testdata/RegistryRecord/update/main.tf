# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_agentregistry_registry" "test" {
  name = var.rName

  discovery_configuration {
    authorizer_type = "AWS_IAM"
  }
}

resource "aws_agentregistry_registry_record" "test" {
  registry_id    = aws_agentregistry_registry.test.registry_id
  name           = var.record_name
  record_type    = var.record_type
  description    = var.description
  display_name   = var.display_name
  record_version = var.record_version

  descriptors {
    custom {
      data = jsonencode({ key = var.data })
    }
  }
}

variable "rName" {
  description = "Name for resource"
  type        = string
  nullable    = false
}

variable "record_name" {
  type     = string
  nullable = false
}

variable "description" {
  type     = string
  nullable = false
}

variable "display_name" {
  description = "Display name of the record"
  type        = string
  default     = null
}

variable "record_type" {
  description = "Type of the record"
  type        = string
  default     = "CUSTOM"
  nullable    = false
}

variable "record_version" {
  type     = string
  nullable = false
}

variable "data" {
  type     = string
  nullable = false
}

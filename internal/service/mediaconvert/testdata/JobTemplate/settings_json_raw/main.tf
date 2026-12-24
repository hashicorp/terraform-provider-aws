# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_media_convert_job_template" "test" {
  name          = var.rName
  settings_json = var.settings_json
}

variable "rName" {
  type = string
}

variable "settings_json" {
  type = string
}

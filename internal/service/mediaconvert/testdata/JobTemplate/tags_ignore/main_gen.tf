# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

provider "aws" {
  default_tags {
    tags = var.provider_tags
  }
  ignore_tags {
    keys = var.ignore_tag_keys
  }
}

resource "aws_media_convert_job_template" "test" {
  name = var.rName

  settings_json = <<EOT
{
  "OutputGroups": [{
    "Name": "File Group",
    "OutputGroupSettings": {
      "Type": "FILE_GROUP_SETTINGS",
      "FileGroupSettings": {}
    },
    "Outputs": [{
      "ContainerSettings": {
        "Container": "MP4"
      },
      "VideoDescription": {
        "CodecSettings": {
          "Codec": "H_264",
          "H264Settings": {
            "MaxBitrate": 5000000,
            "RateControlMode": "QVBR"
          }
        }
      }
    }]
  }]
}
EOT

  tags = var.resource_tags
}

variable "rName" {
  description = "Name for resource"
  type        = string
  nullable    = false
}

variable "resource_tags" {
  description = "Tags to set on resource. To specify no tags, set to `null`"
  # Not setting a default, so that this must explicitly be set to `null` to specify no tags
  type     = map(string)
  nullable = true
}

variable "provider_tags" {
  type     = map(string)
  nullable = true
  default  = null
}

variable "ignore_tag_keys" {
  type     = set(string)
  nullable = false
}

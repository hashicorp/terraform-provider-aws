# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_media_convert_job_template" "test" {
  region = var.region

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
}

variable "rName" {
  description = "Name for resource"
  type        = string
  nullable    = false
}

variable "region" {
  description = "Region to deploy resource in"
  type        = string
  nullable    = false
}

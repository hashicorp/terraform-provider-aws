# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

provider "null" {}

resource "aws_media_convert_preset" "test" {
  name = var.rName

  settings_json = <<EOT
{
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
}
EOT

  tags = {
    (var.unknownTagKey) = null_resource.test.id
    (var.knownTagKey)   = var.knownTagValue
  }
}

resource "null_resource" "test" {}

variable "rName" {
  description = "Name for resource"
  type        = string
  nullable    = false
}

variable "unknownTagKey" {
  type     = string
  nullable = false
}

variable "knownTagKey" {
  type     = string
  nullable = false
}

variable "knownTagValue" {
  type     = string
  nullable = false
}

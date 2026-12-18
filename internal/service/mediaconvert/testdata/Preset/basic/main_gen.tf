# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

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
}

variable "rName" {
  description = "Name for resource"
  type        = string
  nullable    = false
}

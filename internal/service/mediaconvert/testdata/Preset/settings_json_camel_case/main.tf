# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_media_convert_preset" "test" {
  name = var.rName

  settings_json = <<EOT
{
  "videoDescription": {
    "codecSettings": {
      "h264Settings": {"rateControlMode": "QVBR", "maxBitrate": 5000000},
      "codec": "H_264"
    }
  },
  "containerSettings": {"container": "MP4"}
}
EOT
}

variable "rName" {
  type = string
}

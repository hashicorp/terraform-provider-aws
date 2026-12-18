# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_media_convert_job_template" "test" {
  name = var.rName

  settings_json = <<EOT
{
  "outputGroups": [
    {
      "outputs": [
        {
          "videoDescription": {
            "codecSettings": {
              "h264Settings": {"rateControlMode": "QVBR", "maxBitrate": 5000000},
              "codec": "H_264"
            }
          },
          "containerSettings": {"container": "MP4"}
        }
      ],
      "outputGroupSettings": {"fileGroupSettings": {}, "type": "FILE_GROUP_SETTINGS"},
      "name": "File Group"
    }
  ]
}
EOT
}

variable "rName" {
  type = string
}

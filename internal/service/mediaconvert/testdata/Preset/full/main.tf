# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_media_convert_preset" "test" {
  name          = var.rName
  category      = "example"
  description   = var.rName
  settings_json = <<EOT
{
  "ContainerSettings": {
    "Container": "M3U8",
    "M3u8Settings": {}
  },
  "VideoDescription": {
    "Width": 1280,
    "Height": 720,
    "CodecSettings": {
      "Codec": "H_264",
      "H264Settings": {
        "MaxBitrate": 3000000,
        "RateControlMode": "QVBR",
        "QvbrSettings": {
          "QvbrQualityLevel": 7
        }
      }
    }
  },
  "AudioDescriptions": [{
    "CodecSettings": {
      "Codec": "AAC",
      "AacSettings": {
        "Bitrate": 96000,
        "CodingMode": "CODING_MODE_2_0",
        "SampleRate": 48000
      }
    }
  }]
}
EOT
}

variable "rName" {
  type = string
}

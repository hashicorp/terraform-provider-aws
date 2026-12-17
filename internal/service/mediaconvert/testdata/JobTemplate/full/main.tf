# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

data "aws_partition" "current" {}
data "aws_region" "current" {}
data "aws_caller_identity" "current" {}

resource "aws_media_convert_job_template" "test" {
  name                   = var.rName
  category               = "example"
  description            = var.rName
  priority               = 10
  queue                  = "arn:${data.aws_partition.current.partition}:mediaconvert:${data.aws_region.current.region}:${data.aws_caller_identity.current.account_id}:queues/Default"
  status_update_interval = "SECONDS_10"
  settings_json          = <<EOT
{
  "TimecodeConfig": {
    "Source": "ZEROBASED"
  },
  "Inputs": [{
    "AudioSelectors": {
      "Audio Selector 1": {
        "DefaultSelection": "DEFAULT"
      }
    },
    "VideoSelector": {},
    "TimecodeSource": "ZEROBASED"
  }],
  "OutputGroups": [{
    "Name": "Apple HLS",
    "OutputGroupSettings": {
      "Type": "HLS_GROUP_SETTINGS",
      "HlsGroupSettings": {
        "SegmentLength": 6,
        "MinSegmentLength": 0
      }
    },
    "Outputs": [{
      "NameModifier": "_720p",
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
        "AudioSourceName": "Audio Selector 1",
        "CodecSettings": {
          "Codec": "AAC",
          "AacSettings": {
            "Bitrate": 96000,
            "CodingMode": "CODING_MODE_2_0",
            "SampleRate": 48000
          }
        }
      }]
    }]
  }]
}
EOT
}

variable "rName" {
  type = string
}

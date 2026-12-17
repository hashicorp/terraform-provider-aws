resource "aws_media_convert_job_template" "test" {
{{- template "region" }}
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
{{- template "tags" . }}
}

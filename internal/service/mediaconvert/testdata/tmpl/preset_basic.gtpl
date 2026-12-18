resource "aws_media_convert_preset" "test" {
{{- template "region" }}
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
{{- template "tags" . }}
}

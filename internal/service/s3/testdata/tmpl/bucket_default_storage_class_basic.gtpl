resource "aws_s3_bucket_default_storage_class" "test" {
{{- template "region" }}
  bucket                = aws_s3_bucket.test.bucket
  default_storage_class = "INTELLIGENT_TIERING"
}

resource "aws_s3_bucket" "test" {
{{- template "region" }}
  bucket = var.rName
}

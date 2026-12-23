# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_s3_bucket_default_storage_class" "test" {
  bucket                = aws_s3_bucket.test.bucket
  default_storage_class = "INTELLIGENT_TIERING"
}

resource "aws_s3_bucket" "test" {
  bucket = var.rName
}

variable "rName" {
  description = "Name for resource"
  type        = string
  nullable    = false
}

# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

list "aws_elbproxy_proxy_certificate" "test" {
  provider = aws

  config {
    proxy_arn = aws_elbproxy_proxy.test.arn
    region    = var.region
  }
}

# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

list "aws_networkmanager_context_store_association" "test" {
  provider = aws

  include_resource = true

  config {
    context_store_id = aws_networkmanager_context_store.test.id
  }
}

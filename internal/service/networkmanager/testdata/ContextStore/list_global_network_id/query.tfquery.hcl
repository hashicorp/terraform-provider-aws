# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

list "aws_networkmanager_context_store" "test" {
  provider = aws

  config {
    global_network_id = aws_networkmanager_global_network.test[1].id
  }
}

# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

list "aws_agentregistry_registry_record" "test" {
  provider         = aws
  include_resource = true

  config {
    registry_id = aws_agentregistry_registry.test.registry_id
  }
}

# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_route53globalresolver_core_network_endpoint" "test" {
  global_resolver_id = aws_route53globalresolver_global_resolver.test.id
  core_network_arn   = aws_networkmanager_core_network.test.arn

  ip_address {
    ipv4_address = "10.255.0.53"
    dns_label    = "dns1"
    region_scope = "ALL"
  }

  depends_on = [aws_networkmanager_core_network_policy_attachment.test]
}

resource "aws_route53globalresolver_global_resolver" "test" {
  name             = var.rName
  regions          = [data.aws_region.current.region, var.secondary_region]
  public_ip_status = "DISABLED_RELEASED"
}

resource "aws_networkmanager_global_network" "test" {}

data "aws_networkmanager_core_network_policy_document" "test" {
  version = "2025.11"

  core_network_configuration {
    asn_ranges = ["64512-65534"]

    edge_locations {
      location = data.aws_region.current.region
    }

    edge_locations {
      location = var.secondary_region
    }
  }

  segments {
    name = "test"
  }
}

resource "aws_networkmanager_core_network" "test" {
  global_network_id = aws_networkmanager_global_network.test.id
}

resource "aws_networkmanager_core_network_policy_attachment" "test" {
  core_network_id = aws_networkmanager_core_network.test.id
  policy_document = data.aws_networkmanager_core_network_policy_document.test.json
}

data "aws_region" "current" {}

variable "rName" {
  description = "Name for resource"
  type        = string
  nullable    = false
}

variable "secondary_region" {
  description = "Secondary region"
  type        = string
  nullable    = false
}

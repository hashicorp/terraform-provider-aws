# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_elbproxy_proxy_certificate" "test" {
  count  = length(var.certificate_pems)
  region = var.region

  proxy_arn       = aws_elbproxy_proxy.test.arn
  certificate_arn = aws_acm_certificate.test[count.index].arn
}

resource "aws_acm_certificate" "test" {
  count  = length(var.certificate_pems)
  region = var.region

  certificate_body = var.certificate_pems[count.index]
  private_key      = var.private_key_pems[count.index]
}

resource "aws_elbproxy_proxy" "test" {
  region = var.region

  name          = var.rName
  type          = "envoy"
  proxy_version = "1.40"
  role_arn      = aws_iam_role.test.arn

  configuration {
    file = <<-YAML
      admin:
        address:
          socket_address:
            address: 127.0.0.1
            port_value: 9901
      static_resources:
        listeners:
          - name: listener_0
            address:
              socket_address:
                address: 0.0.0.0
                port_value: 80
            filter_chains:
              - filters:
                  - name: envoy.filters.network.http_connection_manager
                    typed_config:
                      "@type": type.googleapis.com/envoy.extensions.filters.network.http_connection_manager.v3.HttpConnectionManager
                      stat_prefix: ingress_http
                      route_config:
                        name: local_route
                        virtual_hosts:
                          - name: local_service
                            domains: ["*"]
                            routes:
                              - match:
                                  prefix: "/"
                                direct_response:
                                  status: 200
                                  body:
                                    inline_string: "Your proxy is running\n"
                      http_filters:
                        - name: envoy.filters.http.router
                          typed_config:
                            "@type": type.googleapis.com/envoy.extensions.filters.http.router.v3.Router
    YAML
  }

  network_configuration {
    ipv4_addressability = "internal"
    ipv6_addressability = "off"
    security_group_ids  = [aws_security_group.test.id]
    subnet_ids          = aws_subnet.test[*].id
  }

  depends_on = [aws_iam_role_policy.test]
}

# testAccProxyConfig_base

data "aws_partition" "current" {}

resource "aws_iam_role" "test" {
  name = var.rName

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect    = "Allow"
      Principal = { Service = "elasticloadbalancing.amazonaws.com" }
      Action    = "sts:AssumeRole"
    }]
  })
}

resource "aws_iam_role_policy" "test" {
  name = var.rName
  role = aws_iam_role.test.id

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect = "Allow"
      Action = [
        "logs:CreateLogGroup",
        "logs:CreateLogStream",
        "logs:PutLogEvents",
      ]
      Resource = [
        "arn:${data.aws_partition.current.partition}:logs:*:*:log-group:/aws/elb-proxy/*",
        "arn:${data.aws_partition.current.partition}:logs:*:*:log-group:/aws/elb-proxy/*:log-stream:*",
      ]
    }]
  })
}

resource "aws_security_group" "test" {
  region = var.region

  name   = var.rName
  vpc_id = aws_vpc.test.id
}

# acctest.ConfigVPCWithSubnets(rName, 2)

resource "aws_vpc" "test" {
  region = var.region

  cidr_block = "10.0.0.0/16"
}

# acctest.ConfigSubnets(rName, 2)

resource "aws_subnet" "test" {
  count  = 2
  region = var.region

  vpc_id            = aws_vpc.test.id
  availability_zone = data.aws_availability_zones.available.names[count.index]
  cidr_block        = cidrsubnet(aws_vpc.test.cidr_block, 8, count.index)
}

# acctest.ConfigAvailableAZsNoOptInDefaultExclude

data "aws_availability_zones" "available" {
  region = var.region

  exclude_zone_ids = local.default_exclude_zone_ids
  state            = "available"

  filter {
    name   = "opt-in-status"
    values = ["opt-in-not-required"]
  }
}

locals {
  default_exclude_zone_ids = ["usw2-az4", "usgw1-az2"]
}

variable "rName" {
  description = "Name for resource"
  type        = string
  nullable    = false
}

variable "certificate_pems" {
  description = "Certificate bodies, one per certificate"
  type        = list(string)
  nullable    = false
}

variable "private_key_pems" {
  description = "Private keys, one per certificate"
  type        = list(string)
  nullable    = false
}

variable "region" {
  description = "Region to deploy resource in"
  type        = string
  nullable    = false
}

resource "aws_elbproxy_proxy_certificate" "test" {
{{- template "region" }}
  proxy_arn       = aws_elbproxy_proxy.test.arn
  certificate_arn = aws_acm_certificate.test.arn
}

resource "aws_acm_certificate" "test" {
{{- template "region" }}
  certificate_body = var.certificate_pem
  private_key      = var.private_key_pem
}

resource "aws_elbproxy_proxy" "test" {
{{- template "region" }}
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
{{- template "region" }}
  name   = var.rName
  vpc_id = aws_vpc.test.id
}

{{ template "acctest.ConfigVPCWithSubnets" 2 }}

---
subcategory: "ELB for Envoy"
layout: "aws"
page_title: "AWS: aws_elbproxy_proxy"
description: |-
  Manages an AWS ELB for Envoy proxy.
---

# Resource: aws_elbproxy_proxy

Manages an AWS ELB for Envoy proxy. A proxy runs managed Envoy in your VPC with the Envoy bootstrap configuration that you supply. For more information, see the [ELB for Envoy User Guide](https://docs.aws.amazon.com/elasticloadbalancing/latest/elbproxy/).

## Example Usage

### Basic Usage

```terraform
resource "aws_iam_role" "example" {
  name = "example"

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect    = "Allow"
      Principal = { Service = "elasticloadbalancing.amazonaws.com" }
      Action    = "sts:AssumeRole"
    }]
  })
}

resource "aws_elbproxy_proxy" "example" {
  name          = "example"
  type          = "envoy"
  proxy_version = "1.40"
  role_arn      = aws_iam_role.example.arn

  configuration {
    file = file("${path.module}/envoy.yaml")
  }

  network_configuration {
    ipv4_addressability = "internal"
    ipv6_addressability = "off"
    security_group_ids  = [aws_security_group.example.id]
    subnet_ids          = [aws_subnet.example[0].id, aws_subnet.example[1].id]
  }
}
```

### TLS Termination with an ACM Certificate

Certificates in `certificate_arns` are associated with the proxy before the configuration that references them is applied.

```terraform
resource "aws_elbproxy_proxy" "example" {
  name             = "example"
  type             = "envoy"
  proxy_version    = "1.40"
  role_arn         = aws_iam_role.example.arn
  certificate_arns = [aws_acm_certificate.example.arn]

  configuration {
    file = templatefile("${path.module}/envoy-tls.yaml.tftpl", {
      certificate_arn = aws_acm_certificate.example.arn
    })
  }

  network_configuration {
    ipv4_addressability = "internal"
    ipv6_addressability = "off"
    security_group_ids  = [aws_security_group.example.id]
    subnet_ids          = [aws_subnet.example[0].id, aws_subnet.example[1].id]
  }
}
```

The listener names the certificate by its ARN:

```yaml
transport_socket:
  name: envoy.transport_sockets.tls
  typed_config:
    "@type": type.googleapis.com/envoy.extensions.transport_sockets.tls.v3.DownstreamTlsContext
    common_tls_context:
      tls_certificate_sds_secret_configs:
        - name: "${certificate_arn}"
```

### Encryption with a Customer Managed Key

The key policy must allow ELB for Envoy to decrypt the proxy configuration.

```terraform
data "aws_caller_identity" "current" {}

data "aws_partition" "current" {}

data "aws_region" "current" {}

locals {
  proxy_arn_pattern = "arn:${data.aws_partition.current.partition}:elasticloadbalancing:${data.aws_region.current.region}:${data.aws_caller_identity.current.account_id}:proxy/*"
}

resource "aws_kms_key" "example" {
  description             = "example"
  deletion_window_in_days = 7
  enable_key_rotation     = true

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Sid       = "EnableRootAccess"
        Effect    = "Allow"
        Principal = { AWS = "arn:${data.aws_partition.current.partition}:iam::${data.aws_caller_identity.current.account_id}:root" }
        Action    = "kms:*"
        Resource  = "*"
      },
      {
        Sid       = "AllowELBForEnvoy"
        Effect    = "Allow"
        Principal = { Service = "elasticloadbalancing.amazonaws.com" }
        Action    = "kms:Decrypt"
        Resource  = "*"
        Condition = {
          StringEquals = { "aws:SourceAccount" = data.aws_caller_identity.current.account_id }
          ArnLike      = { "aws:SourceArn" = local.proxy_arn_pattern }
          StringLike   = { "kms:EncryptionContext:aws:elasticloadbalancing:proxy-arn" = local.proxy_arn_pattern }
        }
      },
    ]
  })
}

resource "aws_elbproxy_proxy" "example" {
  name                 = "example"
  type                 = "envoy"
  proxy_version        = "1.40"
  role_arn             = aws_iam_role.example.arn
  customer_kms_key_arn = aws_kms_key.example.arn

  configuration {
    file = file("${path.module}/envoy.yaml")
  }

  network_configuration {
    ipv4_addressability = "internal"
    ipv6_addressability = "off"
    security_group_ids  = [aws_security_group.example.id]
    subnet_ids          = [aws_subnet.example[0].id, aws_subnet.example[1].id]
  }
}
```

## Argument Reference

The following arguments are required:

* `configuration` - (Required) Envoy configuration for the proxy. See [`configuration` Block](#configuration-block) below.
* `name` - (Required) Name of the proxy. Up to 32 alphanumeric characters and hyphens; must not begin or end with a hyphen. Changing this value creates a new resource.
* `network_configuration` - (Required) Network configuration for the proxy. See [`network_configuration` Block](#network_configuration-block) below.
* `proxy_version` - (Required) Envoy version that the proxy runs, in `major.minor` format, for example `1.40`. Changing this value creates a new resource.
* `role_arn` - (Required) ARN of the IAM role that ELB for Envoy assumes for the proxy, for example to write logs. The role must trust `elasticloadbalancing.amazonaws.com`. Changing this value creates a new resource.
* `type` - (Required) Type of proxy. Valid values: `envoy`. Changing this value creates a new resource.

The following arguments are optional:

* `certificate_arns` - (Optional) Set of ARNs of ACM certificates to associate with the proxy. Certificates are associated before the configuration is applied and disassociated after it, so the configuration can reference them by ARN. If omitted, this resource does not manage certificate associations; use [`aws_elbproxy_proxy_certificate`](elbproxy_proxy_certificate.html) instead. Don't use both for the same proxy.
* `customer_kms_key_arn` - (Optional) ARN of the symmetric AWS KMS customer managed key used to encrypt the proxy configuration. Removing it reverts the proxy to an AWS owned key. Multi-Region keys are not supported.
* `ddos_protection_syn_cookie_mode` - (Optional) SYN cookie mode for DDoS protection. Valid values: `continuous`, `off`, `reactive`. Defaults to `reactive`.
* `deletion_protection_enabled` - (Optional) Whether to enable deletion protection. While enabled, the proxy can't be destroyed. Defaults to `false`.
* `envoy_component_log_level` - (Optional) Log levels for individual Envoy components, in Envoy's `component:level` format, for example `upstream:debug,connection:trace`.
* `envoy_log_level` - (Optional) Envoy log level. Valid values: `critical`, `debug`, `error`, `info`, `off`, `trace`, `warn`, `warning`. Defaults to `warn`.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Map of tags assigned to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.
* `waf_fail_open_enabled` - (Optional) Whether to allow requests when the proxy can't reach AWS WAF. Defaults to `false`.

-> **Note:** To associate an AWS WAF web ACL with the proxy, use the [`aws_wafv2_web_acl_association`](wafv2_web_acl_association.html) resource.

### `configuration` Block

The `configuration` block supports the following:

* `archive_base64` - (Optional) Base64-encoded ZIP archive of additional files available to Envoy, for example `filebase64("bundle.zip")`. Changing it does not restart Envoy. An `envoy.yaml` file in the archive is ignored. Removing it removes the archive from the proxy.
* `file` - (Required) Envoy bootstrap configuration, in YAML or JSON.

~> **Note:** Changing `file` triggers an Envoy hot restart with a 60-second drain of existing connections. The provider sends the file only when its content changes.

-> **Note:** The configuration is stored in plan output and state in plain text. If it contains secrets, wrap the value in [`sensitive()`](https://developer.hashicorp.com/terraform/language/functions/sensitive).

-> **Note:** Terraform detects changes made outside Terraform by comparing the configuration hashes that the proxy reports. When they differ, and on import, it reads the configuration content, which requires the `elasticloadbalancing:GetProxyConfigurationContents` permission.

### `network_configuration` Block

The `network_configuration` block supports the following:

* `ipv4_addressability` - (Required) IPv4 addressing of the proxy. Valid values: `internal`, `internet-facing`, `off`. An internet-facing proxy requires an internet gateway attached to the VPC. Changing this value creates a new resource with a new DNS name.
* `ipv6_addressability` - (Required) IPv6 addressing of the proxy. Valid values: `internal`, `internet-facing`, `off`. IPv6 requires subnets with IPv6 CIDR blocks. Changing this value creates a new resource with a new DNS name.
* `security_group_ids` - (Required) Set of IDs of the security groups for the proxy.
* `subnet_ids` - (Required) Set of IDs of at least two subnets for the proxy, in different Availability Zones.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the proxy.
* `created_at` - Time the proxy was created, in RFC3339 format.
* `dns_name` - DNS name of the proxy.
* `network_configuration[0].vpc_id` - ID of the VPC of the proxy.
* `status` - Status of the proxy.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `20m`)
* `update` - (Default `20m`)
* `delete` - (Default `10m`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_elbproxy_proxy.example
  identity = {
    "arn" = "arn:aws:elasticloadbalancing:us-east-1:123456789012:proxy/example/0123456789abcdef"
  }
}

resource "aws_elbproxy_proxy" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

- `arn` (String) ARN of the proxy.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import ELB for Envoy proxies using the `arn`. For example:

```terraform
import {
  to = aws_elbproxy_proxy.example
  id = "arn:aws:elasticloadbalancing:us-east-1:123456789012:proxy/example/0123456789abcdef"
}
```

Using `terraform import`, import ELB for Envoy proxies using the `arn`. For example:

```console
% terraform import aws_elbproxy_proxy.example arn:aws:elasticloadbalancing:us-east-1:123456789012:proxy/example/0123456789abcdef
```

---
subcategory: "ELB for Envoy"
layout: "aws"
page_title: "AWS: aws_elbproxy_proxy_certificate"
description: |-
  Manages the association of an ACM certificate with an AWS ELB for Envoy proxy.
---

# Resource: aws_elbproxy_proxy_certificate

Manages the association of an ACM certificate with an AWS ELB for Envoy proxy. The proxy configuration references associated certificates by ARN, for example in a TLS listener. For more information, see [Use ACM certificates with ELB for Envoy](https://docs.aws.amazon.com/elasticloadbalancing/latest/elbproxy/tls-acm-certificate.html).

~> **NOTE:** Use either this resource or the `certificate_arns` argument of [`aws_elbproxy_proxy`](elbproxy_proxy.html), not both for the same proxy. Prefer `certificate_arns` for certificates that the proxy configuration references when the proxy is created: the proxy associates them before it applies the configuration. Use this resource to associate a certificate with an existing proxy, then reference it from the proxy configuration in a later apply. A proxy configuration that references a certificate that is not associated is rejected.

~> **NOTE:** The caller needs the `acm:CreateCertificateRelation` permission on the certificate.

~> **NOTE:** Changing `certificate_arn` replaces this resource, which by default disassociates the old certificate before it associates the new one. To rotate a certificate that the proxy configuration references, set `create_before_destroy = true` in a [`lifecycle`](https://developer.hashicorp.com/terraform/language/meta-arguments/lifecycle) block so the new certificate is associated before the old one is removed.

~> **NOTE:** Remove the certificate from the proxy configuration before you destroy this resource. The service accepts the disassociation of a certificate that the live configuration still references, but any later configuration update that references the certificate fails.

## Example Usage

### Basic Usage

```terraform
resource "aws_elbproxy_proxy_certificate" "example" {
  proxy_arn       = aws_elbproxy_proxy.example.arn
  certificate_arn = aws_acm_certificate.example.arn
}
```

## Argument Reference

This resource supports the following arguments:

* `certificate_arn` - (Required) ARN of the ACM certificate. The certificate must be in the same account and Region as the proxy.
* `proxy_arn` - (Required) ARN of the proxy.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `created_at` - Time the certificate was associated, in RFC3339 format.
* `status` - Status of the certificate association. Valid values: `active`, `associate-failed`, `associate-in-progress`, `disassociate-in-progress`.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `10m`)
* `delete` - (Default `10m`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_elbproxy_proxy_certificate.example
  identity = {
    proxy_arn       = "arn:aws:elasticloadbalancing:us-east-1:123456789012:proxy/example/0123456789abcdef"
    certificate_arn = "arn:aws:acm:us-east-1:123456789012:certificate/12345678-1234-1234-1234-123456789012"
  }
}

resource "aws_elbproxy_proxy_certificate" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `certificate_arn` (String) ARN of the ACM certificate.
* `proxy_arn` (String) ARN of the proxy.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import ELB for Envoy proxy certificates using the `proxy_arn` and `certificate_arn` separated by a comma (`,`). For example:

```terraform
import {
  to = aws_elbproxy_proxy_certificate.example
  id = "arn:aws:elasticloadbalancing:us-east-1:123456789012:proxy/example/0123456789abcdef,arn:aws:acm:us-east-1:123456789012:certificate/12345678-1234-1234-1234-123456789012"
}
```

Using `terraform import`, import ELB for Envoy proxy certificates using the `proxy_arn` and `certificate_arn` separated by a comma (`,`). For example:

```console
% terraform import aws_elbproxy_proxy_certificate.example arn:aws:elasticloadbalancing:us-east-1:123456789012:proxy/example/0123456789abcdef,arn:aws:acm:us-east-1:123456789012:certificate/12345678-1234-1234-1234-123456789012
```

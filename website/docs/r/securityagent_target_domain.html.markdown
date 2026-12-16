---
subcategory: "Security Agent"
layout: "aws"
page_title: "AWS: aws_securityagent_target_domain"
description: |-
  Manages an AWS Security Agent Target Domain.
---

# Resource: aws_securityagent_target_domain

Manages an AWS Security Agent Target Domain. A target domain is a web domain registered for penetration testing. The domain must be verified before it can be used in a penetration test.

This resource does not verify the domain. It exports the verification challenge so that you can create the DNS record or serve the HTTP route that proves ownership. Verification is then performed by AWS Security Agent, for example from the console or with the `VerifyTargetDomain` API.

## Example Usage

### Basic Usage

```terraform
resource "aws_securityagent_target_domain" "example" {
  domain_name         = "example.com"
  verification_method = "DNS_TXT"
}
```

### DNS TXT Verification with Route 53

```terraform
resource "aws_securityagent_target_domain" "example" {
  domain_name         = "example.com"
  verification_method = "DNS_TXT"
}

resource "aws_route53_zone" "example" {
  name = "example.com"
}

resource "aws_route53_record" "verification" {
  zone_id = aws_route53_zone.example.zone_id
  name    = aws_securityagent_target_domain.example.dns_txt_record_name
  type    = "TXT"
  ttl     = 300
  records = [aws_securityagent_target_domain.example.dns_txt_token]
}
```

## Argument Reference

This resource supports the following arguments:

* `domain_name` - (Required, Forces new resource) Domain name to register as a target domain.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Map of tags assigned to the resource. If configured with a provider [`default_tags` configuration block](/docs/providers/aws/index.html#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.
* `verification_method` - (Required) Method used to verify ownership of the domain. Valid values are `DNS_TXT`, `HTTP_ROUTE`, and `PRIVATE_VPC`. `PRIVATE_VPC` returns no verification details.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the target domain.
* `created_at` - Date and time the target domain was created, in RFC 3339 format.
* `dns_txt_record_name` - Name of the DNS TXT record to create. The record type is always `TXT`. Populated when `verification_method` is `DNS_TXT`, otherwise null.
* `dns_txt_token` - Verification token to use as the value of the DNS TXT record. Populated when `verification_method` is `DNS_TXT`, otherwise null. The token is a public ownership challenge, not a secret.
* `http_route_path` - Path at which the verification token must be served. Populated when `verification_method` is `HTTP_ROUTE`, otherwise null.
* `http_route_token` - Verification token to serve at `http_route_path`. Populated when `verification_method` is `HTTP_ROUTE`, otherwise null. The token is a public ownership challenge, not a secret.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).
* `target_domain_id` - Unique identifier of the target domain.
* `verification_status` - Current verification status of the target domain. Valid values are `PENDING`, `VERIFIED`, `FAILED`, and `UNREACHABLE`.
* `verification_status_reason` - Reason for the current verification status.
* `verified_at` - Date and time the target domain was verified, in RFC 3339 format.

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_securityagent_target_domain.example
  identity = {
    target_domain_id = "td-0123456789abcdef0"
  }
}

resource "aws_securityagent_target_domain" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `target_domain_id` (String) Unique identifier of the target domain.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Security Agent Target Domain using the `target_domain_id`. For example:

```terraform
import {
  to = aws_securityagent_target_domain.example
  id = "td-0123456789abcdef0"
}
```

Using `terraform import`, import Security Agent Target Domain using the `target_domain_id`. For example:

```console
% terraform import aws_securityagent_target_domain.example td-0123456789abcdef0
```

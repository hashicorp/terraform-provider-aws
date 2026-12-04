---
subcategory: "Security Agent"
layout: "aws"
page_title: "AWS: aws_securityagent_target_domain"
description: |-
  Manages an AWS Security Agent Target Domain.
---

# Resource: aws_securityagent_target_domain

Manages an AWS Security Agent Target Domain. A target domain is a web domain registered for penetration testing. The domain must be verified before it can be used in a penetration test.

This resource does not verify the domain. It exports the verification details so that you can create the DNS record or serve the HTTP route that proves ownership. Verification is then performed by AWS Security Agent, for example from the console or with the `VerifyTargetDomain` API.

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
  name    = aws_securityagent_target_domain.example.verification_details[0].dns_txt[0].dns_record_name
  type    = aws_securityagent_target_domain.example.verification_details[0].dns_txt[0].dns_record_type
  ttl     = 300
  records = [aws_securityagent_target_domain.example.verification_details[0].dns_txt[0].token]
}
```

## Argument Reference

The following arguments are required:

* `domain_name` - (Required) Domain name to register as a target domain. Forces new resource.
* `verification_method` - (Required) Method used to verify ownership of the domain. Valid values are `DNS_TXT`, `HTTP_ROUTE`, and `PRIVATE_VPC`. `PRIVATE_VPC` returns no verification details.

The following arguments are optional:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Map of tags assigned to the resource. If configured with a provider [`default_tags` configuration block](/docs/providers/aws/index.html#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the target domain.
* `created_at` - Date and time the target domain was created, in RFC 3339 format.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).
* `target_domain_id` - Unique identifier of the target domain.
* `verification_details` - Details needed to verify ownership of the domain. See [`verification_details`](#verification_details) below.
* `verification_status` - Current verification status of the target domain. Valid values are `PENDING`, `VERIFIED`, `FAILED`, and `UNREACHABLE`.
* `verification_status_reason` - Reason for the current verification status.
* `verified_at` - Date and time the target domain was verified, in RFC 3339 format.

### `verification_details`

* `dns_txt` - DNS TXT verification details. Populated when `verification_method` is `DNS_TXT`. See [`dns_txt`](#dns_txt) below.
* `http_route` - HTTP route verification details. Populated when `verification_method` is `HTTP_ROUTE`. See [`http_route`](#http_route) below.

### `dns_txt`

* `dns_record_name` - Name of the DNS record to create.
* `dns_record_type` - Type of the DNS record to create. Currently only `TXT` is supported.
* `token` - Verification token to use as the value of the DNS record.

### `http_route`

* `route_path` - Path at which the verification token must be served.
* `token` - Verification token to serve at `route_path`.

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

---
subcategory: "ACM (Certificate Manager)"
layout: "aws"
page_title: "AWS: aws_acm_certificate"
description: |-
  Requests and manages a certificate from Amazon Certificate Manager (ACM).
---

# Resource: aws_acm_certificate

The ACM certificate resource allows requesting and management of certificates
from the Amazon Certificate Manager.

ACM certificates can be created in three ways:
Amazon-issued, where AWS provides the certificate authority and automatically manages renewal;
imported certificates, issued by another certificate authority;
and private certificates, issued using an ACM Private Certificate Authority.

-> **Note:** Write-Only argument `private_key_wo` is available to use in place of `private_key`. Write-Only arguments are supported in HashiCorp Terraform 1.11.0 and later. [Learn more](https://developer.hashicorp.com/terraform/language/resources/ephemeral#write-only-arguments).

For Amazon-issued certificates, this resource deals with requesting certificates and managing their attributes and life-cycle. It does not wait for a certificate to be issued — use [`aws_acm_certificate_validation`](acm_certificate_validation.html) for that. Most commonly used together with [`aws_route53_record`](route53_record.html) and [`aws_acm_certificate_validation`](acm_certificate_validation.html) to request a DNS validated certificate, deploy the required validation records, and wait for validation to complete. It's recommended to specify `create_before_destroy = true` in a [lifecycle](https://www.terraform.io/docs/configuration/meta-arguments/lifecycle.html) block to replace a certificate which is currently in use (e.g., by [`aws_lb_listener`](lb_listener.html)).

Imported certificates can be used to make certificates created with an external certificate authority available for AWS services. As they are not managed by AWS, imported certificates are not eligible for automatic renewal. New certificate materials can be supplied to an existing imported certificate to update it in place.

Private certificates are issued by an ACM Private Certificate Authority, which can be created using [`aws_acmpca_certificate_authority`](acmpca_certificate_authority.html). Private certificates created using this resource are eligible for managed renewal if they have been exported or associated with another AWS service. See [managed renewal documentation](https://docs.aws.amazon.com/acm/latest/userguide/managed-renewal.html) for more information. By default, a certificate is valid for 395 days and the managed renewal process will start 60 days before expiration. To renew the certificate earlier than 60 days before expiration, configure `early_renewal_duration`.

## Example Usage

### Create Certificate

```terraform
resource "aws_acm_certificate" "cert" {
  domain_name       = "example.com"
  validation_method = "DNS"

  tags = {
    Environment = "test"
  }

  lifecycle {
    create_before_destroy = true
  }
}
```

### Custom Domain Validation Options

```terraform
resource "aws_acm_certificate" "cert" {
  domain_name       = "testing.example.com"
  validation_method = "EMAIL"

  validation_option {
    domain_name       = "testing.example.com"
    validation_domain = "example.com"
  }
}
```

### Switch From Email to DNS Validation

AWS is [discontinuing email validation](https://aws.amazon.com/blogs/security/aws-certificate-manager-will-discontinue-email-validation-to-prove-domain-validation-for-certificates/). To switch an issued certificate from email to DNS validation without replacing it, change `validation_method` from `EMAIL` to `DNS` and add the validation records, as in this example. The `aws_acm_certificate_validation` resource waits for the switch to finish.

```terraform
resource "aws_acm_certificate" "example" {
  domain_name       = "example.com"
  validation_method = "DNS" # Previously "EMAIL"
}

data "aws_route53_zone" "example" {
  name         = "example.com"
  private_zone = false
}

resource "aws_route53_record" "example" {
  for_each = {
    for dvo in aws_acm_certificate.example.domain_validation_options : dvo.domain_name => {
      name   = dvo.resource_record_name
      record = dvo.resource_record_value
      type   = dvo.resource_record_type
    }
  }

  allow_overwrite = true
  name            = each.value.name
  records         = [each.value.record]
  ttl             = 60
  type            = each.value.type
  zone_id         = data.aws_route53_zone.example.zone_id
}

resource "aws_acm_certificate_validation" "example" {
  certificate_arn         = aws_acm_certificate.example.arn
  validation_record_fqdns = [for record in aws_route53_record.example : record.fqdn]
}
```

`validation_option` blocks only have an effect on email validation, so all of them can be removed when switching.

A switch can't be canceled or reversed once requested. Changing `validation_method` back to `EMAIL` is not supported, and replaces the certificate once the switch finishes.

### Existing Certificate Body Import

```terraform
resource "tls_private_key" "example" {
  algorithm = "RSA"
}

resource "tls_self_signed_cert" "example" {
  key_algorithm   = "RSA"
  private_key_pem = tls_private_key.example.private_key_pem

  subject {
    common_name  = "example.com"
    organization = "ACME Examples, Inc"
  }

  validity_period_hours = 12

  allowed_uses = [
    "key_encipherment",
    "digital_signature",
    "server_auth",
  ]
}

resource "aws_acm_certificate" "cert" {
  private_key      = tls_private_key.example.private_key_pem
  certificate_body = tls_self_signed_cert.example.cert_pem
}
```

### Existing Certificate Body Import With Write-Only Private Key

```terraform
resource "tls_private_key" "example" {
  algorithm = "RSA"
}

resource "tls_self_signed_cert" "example" {
  key_algorithm   = "RSA"
  private_key_pem = tls_private_key.example.private_key_pem

  subject {
    common_name  = "example.com"
    organization = "ACME Examples, Inc"
  }

  validity_period_hours = 12

  allowed_uses = [
    "key_encipherment",
    "digital_signature",
    "server_auth",
  ]
}

resource "aws_acm_certificate" "cert" {
  private_key_wo         = tls_private_key.example.private_key_pem
  private_key_wo_version = 1
  certificate_body       = tls_self_signed_cert.example.cert_pem
}
```

### Referencing domain_validation_options With for_each Based Resources

See the [`aws_acm_certificate_validation` resource](acm_certificate_validation.html) for a full example of performing DNS validation.

```terraform
resource "aws_route53_record" "example" {
  for_each = {
    for dvo in aws_acm_certificate.example.domain_validation_options : dvo.domain_name => {
      name   = dvo.resource_record_name
      record = dvo.resource_record_value
      type   = dvo.resource_record_type
    }
  }

  allow_overwrite = true
  name            = each.value.name
  records         = [each.value.record]
  ttl             = 60
  type            = each.value.type
  zone_id         = aws_route53_zone.example.zone_id
}
```

## Argument Reference

This resource supports the following arguments:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* Creating an Amazon issued certificate
    * `domain_name` - (Required) Domain name for which the certificate should be issued
    * `subject_alternative_names` - (Optional) Set of domains that should be SANs in the issued certificate. To remove all elements of a previously configured list, set this value equal to an empty list (`[]`) or use the [`terraform taint` command](https://www.terraform.io/docs/commands/taint.html) to trigger recreation.
    * `validation_method` - (Optional) Which method to use for validation. `DNS` or `EMAIL` are valid. This parameter must not be set for certificates that were imported into ACM and then into Terraform. Changing from `EMAIL` to `DNS` on an issued certificate [switches the validation method](#switch-from-email-to-dns-validation) in place. Any other change replaces the certificate.
    * `key_algorithm` - (Optional) Specifies the algorithm of the public and private key pair that your Amazon issued certificate uses to encrypt data. See [ACM Certificate characteristics](https://docs.aws.amazon.com/acm/latest/userguide/acm-certificate.html#algorithms) for more details.
    * `options` - (Optional) Configuration block used to set certificate options. Detailed below.
    * `validation_option` - (Optional) Configuration block used to specify information about the initial validation of each domain name. Detailed below. Removing every block from a `DNS`-validated certificate updates it in place. Any other change replaces the certificate.
* Importing an existing certificate
    * `private_key` - (Optional) Certificate's PEM-formatted private key. Conflicts with `private_key_wo`.
    * `private_key_wo` - (Optional, Write-Only) Certificate's PEM-formatted private key. Conflicts with `private_key`. If set, requires `private_key_wo_version` to be set.
    * `private_key_wo_version` - (Optional) Required when `private_key_wo` is set. Changing this value triggers an update to `private_key_wo`.
    * `certificate_body` - (Required) Certificate's PEM-formatted public key
    * `certificate_chain` - (Optional) Certificate's PEM-formatted chain
* Creating a private CA issued certificate
    * `certificate_authority_arn` - (Required) ARN of an ACM PCA
    * `domain_name` - (Required) Domain name for which the certificate should be issued.
    * `early_renewal_duration` - (Optional) Amount of time to start automatic renewal process before expiration.
      Has no effect if less than 60 days.
      Represented by either
      a subset of [RFC 3339 duration](https://www.rfc-editor.org/rfc/rfc3339) supporting years, months, and days (e.g., `P90D`),
      or a string such as `2160h`.
    * `subject_alternative_names` - (Optional) Set of domains that should be SANs in the issued certificate.  To remove all elements of a previously configured list, set this value equal to an empty list (`[]`) or use the [`terraform taint` command](https://www.terraform.io/docs/commands/taint.html) to trigger recreation.
* `tags` - (Optional) Map of tags to assign to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

### options Configuration Block

Supported nested arguments for the `options` configuration block:

* `certificate_transparency_logging_preference` - (Optional) Whether certificate details should be added to a certificate transparency log. Valid values are `ENABLED` or `DISABLED`. See https://docs.aws.amazon.com/acm/latest/userguide/acm-concepts.html#concept-transparency for more details. This argument applies to Amazon-issued and private CA certificates. It **conflicts with** `private_key` / `private_key_wo`, so it cannot be set on [imported certificates](#existing-certificate-body-import). Imported certificates are not managed by ACM issuance, so ACM does not control their certificate transparency logging.
* `export` - (Optional) Whether the certificate can be exported. Valid values are `ENABLED` or `DISABLED` (default). **Note** Issuing an exportable certificate is subject to additional charges. See [AWS Certificate Manager pricing](https://aws.amazon.com/certificate-manager/pricing/) for more details.

### validation_option Configuration Block

Supported nested arguments for the `validation_option` configuration block:

* `domain_name` - (Required) Fully qualified domain name (FQDN) in the certificate.
* `validation_domain` - (Required) Domain name that you want ACM to use to send you validation emails. This domain name is the suffix of the email addresses that you want ACM to use. This must be the same as the `domain_name` value or a superdomain of the `domain_name` value. For example, if you request a certificate for `"testing.example.com"`, you can specify `"example.com"` for this value.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - ARN of the certificate
* `arn` - ARN of the certificate
* `domain_name` - Domain name for which the certificate is issued
* `domain_validation_options` - Set of domain validation objects which can be used to complete certificate validation.
  Can have more than one element, e.g., if SANs are defined.
  Only set if `DNS`-validation was used, or while switching to it.
* `not_after` - Expiration date and time of the certificate.
* `not_before` - Start of the validity period of the certificate.
* `pending_renewal` - `true` if a Private certificate eligible for managed renewal is within the `early_renewal_duration` period.
* `renewal_eligibility` - Whether the certificate is eligible for managed renewal.
* `renewal_summary` - Contains information about the status of ACM's [managed renewal](https://docs.aws.amazon.com/acm/latest/userguide/acm-renewal.html) for the certificate.
* `status` - Status of the certificate.
* `type` - Source of the certificate.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).
* `update_summary` - Information about the most recent switch of the validation method.
* `validation_emails` - List of addresses that received a validation email. Only set if `EMAIL` validation was used.

Domain validation objects export the following attributes:

* `domain_name` - Domain to be validated
* `resource_record_name` - The name of the DNS record to create to validate the certificate
* `resource_record_type` - The type of DNS record to create
* `resource_record_value` - The value the DNS record needs to have

Renewal summary objects export the following attributes:

* `renewal_status` - The status of ACM's managed renewal of the certificate
* `renewal_status_reason` - The reason that a renewal request was unsuccessful or is pending

Update summary objects export the following attributes:

* `domain_validation_method_update_summary` - Validation methods before and after the update.
    * `from` - Validation method before the update.
    * `to` - Validation method requested by the update.
* `status` - Status of the update. One of `PENDING_DOMAIN_VALIDATION`, `SUCCESS`, or `FAILED`.
* `updated_at` - Time at which the status last changed.

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_acm_certificate.example
  identity = {
    "arn" = "arn:aws:acm:eu-central-1:123456789012:certificate/7e7a28d2-163f-4b8f-b9cd-822f96c08d6a"
  }
}

resource "aws_acm_certificate" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

- `arn` (String) ARN of the certificate.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import certificates using their ARN. For example:

```terraform
import {
  to = aws_acm_certificate.example
  id = "arn:aws:acm:eu-central-1:123456789012:certificate/7e7a28d2-163f-4b8f-b9cd-822f96c08d6a"
}
```

Using `terraform import`, import certificates using their ARN. For example:

```console
% terraform import aws_acm_certificate.example arn:aws:acm:eu-central-1:123456789012:certificate/7e7a28d2-163f-4b8f-b9cd-822f96c08d6a
```

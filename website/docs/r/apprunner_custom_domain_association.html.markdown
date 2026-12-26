---
subcategory: "App Runner"
layout: "aws"
page_title: "AWS: aws_apprunner_custom_domain_association"
description: |-
  Manages an App Runner Custom Domain association.
---

# Resource: aws_apprunner_custom_domain_association

Manages an App Runner Custom Domain association.

~> **NOTE:** After creation, you must use the information in the `certificate_validation_records` attribute to add CNAME records to your DNS. For each mapped domain name, add a mapping to the target App Runner subdomain (found in the `dns_target` attribute) and one or more certificate validation records. App Runner then performs DNS validation to verify that you own or control the domain name you associated. App Runner tracks domain validity in a certificate stored in AWS Certificate Manager (ACM).

## Example Usage

The attribute `certificate_validation_records` has a fixed count of records, 3 when `enable_www_subdomain` is `true` (the default) or 2 otherwise. Due to a limitation in how the [`for_each`](https://developer.hashicorp.com/terraform/language/meta-arguments/for_each#expressions-in-for_each) and [`count`](https://developer.hashicorp.com/terraform/language/meta-arguments/count#expressions-in-count) meta-arguments are handled, they cannot directly use the value of `certificate_validation_records` when creating a new `aws_apprunner_custom_domain_association`, as the value is unknown. A workaround is shown below, using a fixed `count` based on the value of `enable_www_subdomain`.

```terraform
resource "aws_apprunner_custom_domain_association" "example" {
  domain_name = "example.com"
  service_arn = aws_apprunner_service.example.arn
}

locals {
  certificate_validation_records = tolist(aws_apprunner_custom_domain_association.example.certificate_validation_records)
}

resource "aws_route53_record" "validation" {
  count = aws_apprunner_custom_domain_association.example.enable_www_subdomain ? 3 : 2

  zone_id = data.aws_route53_zone.example.zone_id
  name    = local.certificate_validation_records[count.index].name
  type    = "CNAME"
  ttl     = 300

  records = [local.certificate_validation_records[count.index].value]
}
```

## Argument Reference

This resource supports the following arguments:

* `domain_name` - (Required) Custom domain endpoint to association. Specify a base domain e.g., `example.com` or a subdomain e.g., `subdomain.example.com`. Must not end with a trailing period. `enable_www_subdomain` must be set to `false` when using a wildcard domain.
* `enable_www_subdomain` - (Optional) Whether to associate the subdomain with the App Runner service in addition to the base domain. Defaults to `true`. Must be set to `false` when `domain_name` is a wildcard domain.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `service_arn` - (Required) ARN of the App Runner service.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `certificate_validation_records` - Set of certificate CNAME records used for this domain name. See [`certificate_validation_records` Block](#certificate_validation_records-block) below for more details.
* `dns_target` - App Runner subdomain of the App Runner service. The custom domain name is mapped to this target name.
* `status` - Current state of the certificate CNAME record validation.

### `certificate_validation_records` Block

The `certificate_validation_records` block exports the following attributes:

* `name` - Certificate `CNAME` record name.
* `status` - Current state of the certificate `CNAME` record validation. It should change to `SUCCESS` after App Runner completes validation with your DNS.
* `type` - Record type, always `CNAME`.
* `value` - Certificate `CNAME` record value.

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import App Runner Custom Domain Associations using the `domain_name` and `service_arn` separated by a comma (`,`). For example:

```terraform
import {
  to = aws_apprunner_custom_domain_association.example
  id = "example.com,arn:aws:apprunner:us-east-1:123456789012:service/example-app/8fe1e10304f84fd2b0df550fe98a71fa"
}
```

Using `terraform import`, import App Runner Custom Domain Associations using the `domain_name` and `service_arn` separated by a comma (`,`). For example:

```console
% terraform import aws_apprunner_custom_domain_association.example example.com,arn:aws:apprunner:us-east-1:123456789012:service/example-app/8fe1e10304f84fd2b0df550fe98a71fa
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `apprunner:DescribeCustomDomains`

### Write (`apply`)

- `apprunner:AssociateCustomDomain`
- `apprunner:DescribeCustomDomains`
- `apprunner:DisassociateCustomDomain`

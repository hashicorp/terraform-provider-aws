---
subcategory: "AppSync"
layout: "aws"
page_title: "AWS: aws_appsync_domain_name"
description: |-
  Provides an AppSync Domain Name.
---

# Resource: aws_appsync_domain_name

Provides an AppSync Domain Name.

## Example Usage

```terraform
resource "aws_appsync_domain_name" "example" {
  domain_name     = "api.example.com"
  certificate_arn = aws_acm_certificate.example.arn
}
```

## Argument Reference

This resource supports the following arguments:

* `certificate_arn` - (Required) ARN of the certificate. This can be an Certificate Manager (ACM) certificate or an Identity and Access Management (IAM) server certificate. The certifiacte must reside in us-east-1.
* `description` - (Optional) Description of the Domain Name.
* `domain_name` - (Required) Domain name.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `appsync_domain_name` - Domain name that AppSync provides.
* `hosted_zone_id` - ID of your Amazon Route 53 hosted zone.
* `id` - AppSync Domain Name.

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import `aws_appsync_domain_name` using the AppSync domain name. For example:

```terraform
import {
  to = aws_appsync_domain_name.example
  id = "example.com"
}
```

Using `terraform import`, import `aws_appsync_domain_name` using the AppSync domain name. For example:

```console
% terraform import aws_appsync_domain_name.example example.com
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `appsync:GetDomainName`

### Write (`apply`)

- `appsync:CreateDomainName`
- `appsync:DeleteDomainName`
- `appsync:GetDomainName`
- `appsync:TagResource`
- `appsync:UpdateDomainName`

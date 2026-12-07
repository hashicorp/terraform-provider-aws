---
subcategory: "SESv2 (Simple Email V2)"
layout: "aws"
page_title: "AWS: aws_sesv2_email_identity_policy"
description: |-
  Terraform resource for managing an AWS SESv2 (Simple Email V2) Email Identity Policy.
---
# Resource: aws_sesv2_email_identity_policy

Terraform resource for managing an AWS SESv2 (Simple Email V2) Email Identity Policy.

## Example Usage

### Basic Usage

```terraform
resource "aws_sesv2_email_identity" "example" {
  email_identity = "testing@example.com"
}

resource "aws_sesv2_email_identity_policy" "example" {
  email_identity = aws_sesv2_email_identity.example.email_identity
  policy_name    = "example"

  policy = <<EOF
{
  "Id":"ExampleAuthorizationPolicy",
  "Version":"2012-10-17",
  "Statement":[
    {
      "Sid":"AuthorizeIAMUser",
      "Effect":"Allow",
      "Resource":"${aws_sesv2_email_identity.example.arn}",
      "Principal":{
        "AWS":[
          "arn:aws:iam::123456789012:user/John",
          "arn:aws:iam::123456789012:user/Jane"
        ]
      },
      "Action":[
        "ses:DeleteEmailIdentity",
        "ses:PutEmailIdentityDkimSigningAttributes"
      ]
    }
  ]
}
EOF
}
```

## Argument Reference

This resource supports the following arguments:

* `email_identity` - (Required) Email identity.
* `policy` - (Required) - The text of the policy in JSON format.
* `policy_name` - (Required) - The name of the policy.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).

## Attribute Reference

This resource exports no additional attributes.

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import SESv2 (Simple Email V2) Email Identity Policy using the `email_identity` and `policy_name` separated by `|`. For example:

```terraform
import {
  to = aws_sesv2_email_identity_policy.example
  id = "example_email_identity|example_policy_name"
}
```

Using `terraform import`, import SESv2 (Simple Email V2) Email Identity Policy using the `email_identity` and `policy_name` separated by `|`. For example:

```console
% terraform import aws_sesv2_email_identity_policy.example example_email_identity|example_policy_name
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `ses:GetEmailIdentityPolicies`

### Write (`apply`)

- `ses:CreateEmailIdentityPolicy`
- `ses:DeleteEmailIdentityPolicy`
- `ses:GetEmailIdentityPolicies`
- `ses:UpdateEmailIdentityPolicy`

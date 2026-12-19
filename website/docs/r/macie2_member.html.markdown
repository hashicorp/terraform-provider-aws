---
subcategory: "Macie"
layout: "aws"
page_title: "AWS: aws_macie2_member"
description: |-
  Provides a resource to manage an Amazon Macie Member.
---

# Resource: aws_macie2_member

Provides a resource to manage an [Amazon Macie Member](https://docs.aws.amazon.com/macie/latest/APIReference/members-id.html).

## Example Usage

```terraform
resource "aws_macie2_account" "example" {}

resource "aws_macie2_member" "example" {
  account_id                            = "AWS ACCOUNT ID"
  email                                 = "EMAIL"
  invite                                = true
  invitation_message                    = "Message of the invitation"
  invitation_disable_email_notification = true
  depends_on                            = [aws_macie2_account.example]
}
```

## Argument Reference

This resource supports the following arguments:

* `account_id` - (Required) AWS account ID for the account.
* `email` - (Required) Email address for the account.
* `invitation_disable_email_notification` - (Optional) Whether to send an email notification to the root user of each account that the invitation will be sent to. This notification is in addition to an alert that the root user receives in AWS Personal Health Dashboard. To send an email notification to the root user of each account, set this value to `true`.
* `invitation_message` - (Optional) Custom message to include in the invitation. Amazon Macie adds this message to the standard content that it sends for an invitation.
* `invite` - (Optional) Whether to send an invitation to a member.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `status` - (Optional) Status for the account. To enable Amazon Macie and start all Macie activities for the account, set this value to `ENABLED`. Valid values are `ENABLED` or `PAUSED`.
* `tags` - (Optional) Map of tags to assign to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `administrator_account_id` - AWS account ID for the administrator account.
* `arn` - ARN of the account.
* `id` - Unique identifier (ID) of the Macie Member.
* `invited_at` - Date and time, in UTC and extended RFC 3339 format, when an Amazon Macie membership invitation was last sent to the account. This value is null if a Macie invitation hasn't been sent to the account.
* `master_account_id` - AWS account ID for the master account.
* `relationship_status` - Current status of the relationship between the account and the administrator account.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).
* `updated_at` - Date and time, in UTC and extended RFC 3339 format, of the most recent change to the status of the relationship between the account and the administrator account.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `4m`)
* `update` - (Default `4m`)

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import `aws_macie2_member` using the account ID of the member account. For example:

```terraform
import {
  to = aws_macie2_member.example
  id = "123456789012"
}
```

Using `terraform import`, import `aws_macie2_member` using the account ID of the member account. For example:

```console
% terraform import aws_macie2_member.example 123456789012
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `macie2:GetMember`
- `macie2:ListTagsForResource`

### Write (`apply`)

- `macie2:CreateInvitations`
- `macie2:CreateMember`
- `macie2:DeleteMember`
- `macie2:DisassociateMember`
- `macie2:GetMember`
- `macie2:ListMembers`
- `macie2:ListTagsForResource`
- `macie2:TagResource`
- `macie2:UntagResource`
- `macie2:UpdateMemberSession`

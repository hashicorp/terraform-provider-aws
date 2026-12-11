---
subcategory: "QuickSight"
layout: "aws"
page_title: "AWS: aws_quicksight_account_subscription"
description: |-
  Terraform resource for managing an AWS QuickSight Account Subscription.
---

# Resource: aws_quicksight_account_subscription

Terraform resource for managing an AWS QuickSight Account Subscription.

~> Due to the absence of the `admin_group`, `author_group`, `reader_group`, `admin_pro_group`, `author_pro_group`, and `reader_pro_group` fields in the [`DescribeAccountSettings`](https://docs.aws.amazon.com/quicksight/latest/APIReference/API_DescribeAccountSettings.html) API response, changes made to these groups post-subscription will not be detected by this resource.

## Example Usage

```terraform
resource "aws_quicksight_account_subscription" "subscription" {
  account_name          = "quicksight-terraform"
  authentication_method = "IAM_AND_QUICKSIGHT"
  edition               = "ENTERPRISE"
  notification_email    = "notification@email.com"
}
```

## Argument Reference

The following arguments are required:

* `account_name` - (Required) Name of your Amazon QuickSight account. This name is unique over all of AWS, and it appears only when users sign in.
* `authentication_method` - (Required) Method that you want to use to authenticate your Amazon QuickSight account. Currently, the valid values for this parameter are `IAM_AND_QUICKSIGHT`, `IAM_ONLY`, `IAM_IDENTITY_CENTER`, and `ACTIVE_DIRECTORY`.
* `edition` - (Required) Edition of Amazon QuickSight that you want your account to have. Currently, you can choose from `STANDARD`, `ENTERPRISE` or `ENTERPRISE_AND_Q`.
* `notification_email` - (Required) Email address that you want Amazon QuickSight to send notifications to regarding your Amazon QuickSight account or Amazon QuickSight subscription.

The following arguments are optional:

* `active_directory_name` - (Optional) Name of your Active Directory. This field is required if `ACTIVE_DIRECTORY` is the selected authentication method of the new Amazon QuickSight account.
* `admin_group` - (Optional) Admin group associated with your Active Directory or IAM Identity Center account. Either this field or `admin_pro_group` is required if `ACTIVE_DIRECTORY` or `IAM_IDENTITY_CENTER` is the selected authentication method of the new Amazon QuickSight account.
* `admin_pro_group` - (Optional) Admin PRO group associated with your Active Directory or IAM Identity Center account. Either this field or `admin_group` is required if `ACTIVE_DIRECTORY` or `IAM_IDENTITY_CENTER` is the selected authentication method of the new Amazon QuickSight account.
* `author_group` - (Optional) Author group associated with your Active Directory or IAM Identity Center account.
* `author_pro_group` - (Optional) Author PRO group associated with your Active Directory or IAM Identity Center account.
* `aws_account_id` - (Optional, Forces new resource) AWS account ID. Defaults to automatically determined account ID of the Terraform AWS provider.
* `contact_number` - (Optional) 10-digit phone number for the author of the Amazon QuickSight account to use for future communications. This field is required if `ENTERPRISE_AND_Q` is the selected edition of the new Amazon QuickSight account.
* `directory_id` - (Optional) Active Directory ID that is associated with your Amazon QuickSight account.
* `email_address` - (Optional) Email address of the author of the Amazon QuickSight account to use for future communications. This field is required if `ENTERPRISE_AND_Q` is the selected edition of the new Amazon QuickSight account.
* `first_name` - (Optional) First name of the author of the Amazon QuickSight account to use for future communications. This field is required if `ENTERPRISE_AND_Q` is the selected edition of the new Amazon QuickSight account.
* `iam_identity_center_instance_arn` - (Optional) ARN for the IAM Identity Center instance.
* `last_name` - (Optional) Last name of the author of the Amazon QuickSight account to use for future communications. This field is required if `ENTERPRISE_AND_Q` is the selected edition of the new Amazon QuickSight account.
* `reader_group` - (Optional) Reader group associated with your Active Directory or IAM Identity Center account.
* `reader_pro_group` - (Optional) Reader PRO group associated with your Active Directory or IAM Identity Center account.
* `realm` - (Optional) Realm of the Active Directory that is associated with your Amazon QuickSight account. This field is required if `ACTIVE_DIRECTORY` is the selected authentication method of the new Amazon QuickSight account.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `account_subscription_status` - Status of the Amazon QuickSight account's subscription.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `10m`)
* `read` - (Default `10m`)
* `delete` - (Default `10m`)

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import a QuickSight Account Subscription using `aws_account_id`. For example:

~> Due to the absence of required arguments in the [`DescribeAccountSettings`](https://docs.aws.amazon.com/quicksight/latest/APIReference/API_DescribeAccountSettings.html) API response, importing an existing account subscription will result in a planned replacement on the subsequent `apply` operation. Until the Describe API response in extended to include all configurable arguments, an [`ignore_changes` lifecycle argument](https://developer.hashicorp.com/terraform/language/meta-arguments/lifecycle#ignore_changes) can be used to suppress differences on arguments not read into state.

```terraform
import {
  to = aws_quicksight_account_subscription.example
  id = "012345678901"
}
```

Using `terraform import`, import a QuickSight Account Subscription using `aws_account_id`. For example:

```console
% terraform import aws_quicksight_account_subscription.example "012345678901"
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `quicksight:DescribeAccountSubscription`

### Write (`apply`)

- `quicksight:CreateAccountSubscription`
- `quicksight:DeleteAccountSubscription`
- `quicksight:DescribeAccountSubscription`
- `quicksight:Subscribe`
- `quicksight:TagResource`
- `quicksight:Unsubscribe`

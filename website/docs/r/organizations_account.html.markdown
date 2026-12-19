---
subcategory: "Organizations"
layout: "aws"
page_title: "AWS: aws_organizations_account"
description: |-
  Provides a resource to create a member account in the current AWS Organization.
---

# Resource: aws_organizations_account

Provides a resource to create a member account in the current organization.

~> **Note:** Account management must be done from the organization's root account.

~> **Note:** By default, deleting this Terraform resource will only remove an AWS account from an organization. You must set the `close_on_deletion` flag to true to close the account. It is worth noting that quotas are enforced when using the `close_on_deletion` argument, which can produce a [CLOSE_ACCOUNT_QUOTA_EXCEEDED](https://docs.aws.amazon.com/organizations/latest/APIReference/API_CloseAccount.html) error, and require you to close the account manually.

## Example Usage

```terraform
resource "aws_organizations_account" "account" {
  name  = "my_new_account"
  email = "john@doe.org"
}
```

## Argument Reference

The following arguments are required:

* `email` - (Required) Email address of the owner to assign to the new member account. This email address must not already be associated with another AWS account.
* `name` - (Required) Friendly name for the member account.

The following arguments are optional:

* `close_on_deletion` - (Optional) If true, a deletion event will close the account. Otherwise, it will only remove from the organization. This is not supported for GovCloud accounts.
* `create_govcloud` - (Optional) Whether to also create a GovCloud account. The GovCloud account is tied to the main (commercial) account this resource creates. If `true`, the GovCloud account ID is available in the `govcloud_id` attribute. The only way to manage the GovCloud account with Terraform is to subsequently import the account using this resource.
* `iam_user_access_to_billing` - (Optional) If set to `ALLOW`, the new account enables IAM users and roles to access account billing information if they have the required permissions. If set to `DENY`, then only the root user (and no roles) of the new account can access account billing information. If this is unset, the AWS API will default this to `ALLOW`. If the resource is created and this option is changed, it will try to recreate the account.
* `parent_id` - (Optional) Parent Organizational Unit ID or Root ID for the account. Defaults to the Organization default Root ID. A configuration must be present for this argument to perform drift detection.
* `role_name` - (Optional) Name of an IAM role that Organizations automatically preconfigures in the new member account. This role trusts the root account, allowing users in the root account to assume the role, as permitted by the root account administrator. The role has administrator permissions in the new member account. The Organizations API provides no method for reading this information after account creation, so Terraform cannot perform drift detection on its value and will always show a difference for a configured value after import unless [`ignore_changes`](https://www.terraform.io/docs/configuration/meta-arguments/lifecycle.html#ignore_changes) is used.
* `tags` - (Optional) Key-value map of resource tags. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN for this account.
* `govcloud_id` - ID for a GovCloud account created with the account.
* `id` - AWS account ID.
* `joined_method` - Method by which the account joined the organization.
* `joined_timestamp` - Date the account became a part of the organization.
* `state` - State of the account in the organization.
* `status` - (**Deprecated** use `state` instead) Status of the account in the organization.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

- `create` - (Default `10m`)
- `update` - (Default `10m`)
- `delete` - (Default `10m`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_organizations_account.example
  identity = {
    id = "111111111111"
  }
}

resource "aws_organizations_account" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `id` (String) ID of the AWS Organizations account.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import the AWS member account using the `account_id`. For example:

```terraform
import {
  to = aws_organizations_account.example
  id = "111111111111"
}
```

Using `terraform import`, import the AWS member account using the `account_id`. For example:

```console
% terraform import aws_organizations_account.example 111111111111
```

To import accounts that have set iam_user_access_to_billing, use the following:

```console
% terraform import aws_organizations_account.example 111111111111_ALLOW
```

Certain resource arguments, like `role_name`, do not have an Organizations API method for reading the information after account creation. If the argument is set in the Terraform configuration on an imported resource, Terraform will always show a difference. To workaround this behavior, either omit the argument from the Terraform configuration or use [`ignore_changes`](https://www.terraform.io/docs/configuration/meta-arguments/lifecycle.html#ignore_changes) to hide the difference. For example:

```terraform
resource "aws_organizations_account" "account" {
  name      = "my_new_account"
  email     = "john@doe.org"
  role_name = "myOrganizationRole"

  # There is no AWS Organizations API for reading role_name
  lifecycle {
    ignore_changes = [role_name]
  }
}
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `organizations:DescribeAccount`
- `organizations:ListParents`
- `organizations:ListTagsForResource`

### Write (`apply`)

- `account:PutAccountName`
- `iam:UpdateAccountName`
- `organizations:CloseAccount`
- `organizations:CreateAccount`
- `organizations:CreateGovCloudAccount`
- `organizations:DescribeAccount`
- `organizations:DescribeCreateAccountStatus`
- `organizations:ListParents`
- `organizations:ListTagsForResource`
- `organizations:MoveAccount`
- `organizations:RemoveAccountFromOrganization`
- `organizations:TagResource`
- `organizations:UntagResource`

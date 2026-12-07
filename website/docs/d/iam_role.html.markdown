---
subcategory: "IAM (Identity & Access Management)"
layout: "aws"
page_title: "AWS: aws_iam_role"
description: |-
  Get information on a Amazon IAM role
---

# Data Source: aws_iam_role

This data source can be used to fetch information about a specific
IAM role. By using this data source, you can reference IAM role
properties without having to hard code ARNs as input.

## Example Usage

```terraform
data "aws_iam_role" "example" {
  name = "an_example_role_name"
}
```

## Argument Reference

This data source supports the following arguments:

* `name` - (Required) Friendly IAM role name to match.

## Attribute Reference

This data source exports the following attributes in addition to the arguments above:

* `id` - Friendly IAM role name to match.
* `arn` - ARN of the role.
* `assume_role_policy` - Policy document associated with the role.
* `create_date` - Creation date of the role in RFC 3339 format.
* `description` - Description for the role.
* `max_session_duration` - Maximum session duration.
* `path` - Path to the role.
* `permissions_boundary` - The ARN of the policy that is used to set the permissions boundary for the role.
* `role_last_used` - Contains information about the last time that an IAM role was used. See [`role_last_used`](#role_last_used) for details.
* `unique_id` - Stable and unique string identifying the role.
* `tags` - Tags attached to the role.

### role_last_used

* `region` - The name of the AWS Region in which the role was last used.
* `last_used_date` - The date and time, in RFC 3339 format, that the role was last used.

## IAM Permissions

The following permissions are required to read this data source.

### Read (`plan`)

- `iam:GetRole`

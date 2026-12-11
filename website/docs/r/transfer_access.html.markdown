---
subcategory: "Transfer Family"
layout: "aws"
page_title: "AWS: aws_transfer_access"
description: |-
  Provides a AWS Transfer Access resource.
---

# Resource: aws_transfer_access

Provides a AWS Transfer Access resource.

~> **NOTE:** We suggest using [`jsonencode()`](https://developer.hashicorp.com/terraform/language/functions/jsonencode) or [`aws_iam_policy_document`](/docs/providers/aws/d/iam_policy_document.html) when assigning a value to `policy`. They seamlessly translate Terraform language into JSON, enabling you to maintain consistency within your configuration without the need for context switches. Also, you can sidestep potential complications arising from formatting discrepancies, whitespace inconsistencies, and other nuances inherent to JSON.

## Example Usage

### Basic S3

```terraform
resource "aws_transfer_access" "example" {
  external_id    = "S-1-1-12-1234567890-123456789-1234567890-1234"
  server_id      = aws_transfer_server.example.id
  role           = aws_iam_role.example.arn
  home_directory = "/${aws_s3_bucket.example.id}/"
}
```

### Basic EFS

```terraform
resource "aws_transfer_access" "test" {
  external_id    = "S-1-1-12-1234567890-123456789-1234567890-1234"
  server_id      = aws_transfer_server.test.id
  role           = aws_iam_role.test.arn
  home_directory = "/${aws_efs_file_system.test.id}/"
  posix_profile {
    gid = 1000
    uid = 1000
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `external_id` - (Required) SID of a group in the directory connected to the Transfer Server (e.g., `S-1-1-12-1234567890-123456789-1234567890-1234`)
* `home_directory` - (Optional) Landing directory (folder) for a user when they log in to the server using their SFTP client.  It should begin with a `/`.  The first item in the path is the name of the home bucket (accessible as `${Transfer:HomeBucket}` in the policy) and the rest is the home directory (accessible as `${Transfer:HomeDirectory}` in the policy). For example, `/example-bucket-1234/username` would set the home bucket to `example-bucket-1234` and the home directory to `username`.
* `home_directory_mappings` - (Optional) Logical directory mappings that specify what S3 paths and keys should be visible to your user and how you want to make them visible. See [`home_directory_mappings` Block](#home_directory_mappings-block) below.
* `home_directory_type` - (Optional) Type of landing directory (folder) you mapped for your users' home directory. Valid values are `PATH` and `LOGICAL`.
* `policy` - (Optional) IAM JSON policy document that scopes down user access to portions of their Amazon S3 bucket. IAM variables you can use inside this policy include `${Transfer:UserName}`, `${Transfer:HomeDirectory}`, and `${Transfer:HomeBucket}`. Since the IAM variable syntax matches Terraform's interpolation syntax, they must be escaped inside Terraform configuration strings (`$${Transfer:UserName}`).  These are evaluated on-the-fly when navigating the bucket.
* `posix_profile` - (Optional) Full POSIX identity, including user ID (Uid), group ID (Gid), and any secondary groups IDs (SecondaryGids), that controls your users' access to your Amazon EFS file systems. See [`posix_profile` Block](#posix_profile-block) below.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `role` - (Optional) ARN of an IAM role that allows the service to controls your user’s access to your Amazon S3 bucket.
* `server_id` - (Required) Server ID of the Transfer Server (e.g., `s-12345678`)

### `home_directory_mappings` Block

* `entry` - (Required) Logical directory entry that appears to your user.
* `target` - (Required) Map target that maps the entry to an actual S3 path.

### `posix_profile` Block

* `gid` - (Required) POSIX group ID used for all EFS operations by this user.
* `secondary_gids` - (Optional) Secondary POSIX group IDs used for all EFS operations by this user.
* `uid` - (Required) POSIX user ID used for all EFS operations by this user.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id`  - ID of the resource

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Transfer Accesses using the `server_id` and `external_id`. For example:

```terraform
import {
  to = aws_transfer_access.example
  id = "s-12345678/S-1-1-12-1234567890-123456789-1234567890-1234"
}
```

Using `terraform import`, import Transfer Accesses using the `server_id` and `external_id`. For example:

```console
% terraform import aws_transfer_access.example s-12345678/S-1-1-12-1234567890-123456789-1234567890-1234
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `transfer:DescribeAccess`

### Write (`apply`)

- `iam:PassRole`
- `transfer:CreateAccess`
- `transfer:DeleteAccess`
- `transfer:DescribeAccess`
- `transfer:UpdateAccess`

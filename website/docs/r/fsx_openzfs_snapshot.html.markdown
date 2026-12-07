---
subcategory: "FSx"
layout: "aws"
page_title: "AWS: aws_fsx_openzfs_snapshot"
description: |-
  Manages an Amazon FSx for OpenZFS snapshot.
---

# Resource: aws_fsx_openzfs_snapshot

Manages an Amazon FSx for OpenZFS volume.
See the [FSx OpenZFS User Guide](https://docs.aws.amazon.com/fsx/latest/OpenZFSGuide/what-is-fsx.html) for more information.

## Example Usage

### Root volume Example

```terraform
resource "aws_fsx_openzfs_snapshot" "example" {
  name      = "example"
  volume_id = aws_fsx_openzfs_file_system.example.root_volume_id
}

resource "aws_fsx_openzfs_file_system" "example" {
  storage_capacity    = 64
  subnet_ids          = [aws_subnet.example.id]
  deployment_type     = "SINGLE_AZ_1"
  throughput_capacity = 64
}
```

### Child volume Example

```terraform
resource "aws_fsx_openzfs_snapshot" "example" {
  name      = "example"
  volume_id = aws_fsx_openzfs_volume.example.id
}

resource "aws_fsx_openzfs_volume" "example" {
  name             = "example"
  parent_volume_id = aws_fsx_openzfs_file_system.example.root_volume_id
}

resource "aws_fsx_openzfs_file_system" "example" {
  storage_capacity    = 64
  subnet_ids          = [aws_subnet.example.id]
  deployment_type     = "SINGLE_AZ_1"
  throughput_capacity = 64
}
```

## Argument Reference

This resource supports the following arguments:

* `name` - (Required) Name of the Snapshot. You can use a maximum of 203 alphanumeric characters plus either _ or -  or : or . for the name.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Map of tags to assign to the file system. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level. If you have set `copy_tags_to_backups` to true, and you specify one or more tags, no existing file system tags are copied from the file system to the backup.
* `volume_id` - (Required) ID of the volume to snapshot. This can be the root volume or a child volume.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the snapshot.
* `creation_time` - Time that the snapshot was created.
* `id` - Identifier of the snapshot, e.g., `fsvolsnap-12345678`
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `30m`)
* `read` - (Default `30m`)
* `update` - (Default `30m`)
* `delete` - (Default `30m`)

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import FSx OpenZFS snapshot using the `id`. For example:

```terraform
import {
  to = aws_fsx_openzfs_snapshot.example
  id = "fs-543ab12b1ca672f33"
}
```

Using `terraform import`, import FSx OpenZFS snapshot using the `id`. For example:

```console
% terraform import aws_fsx_openzfs_snapshot.example fs-543ab12b1ca672f33
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `fsx:DescribeSnapshots`
- `fsx:ListTagsForResource`

### Write (`apply`)

- `fsx:CreateSnapshot`
- `fsx:DeleteSnapshot`
- `fsx:DescribeSnapshots`
- `fsx:ListTagsForResource`
- `fsx:TagResource`
- `fsx:UntagResource`
- `fsx:UpdateSnapshot`

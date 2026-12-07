---
subcategory: "FSx"
layout: "aws"
page_title: "AWS: aws_fsx_openzfs_volume"
description: |-
  Manages an Amazon FSx for OpenZFS volume.
---

# Resource: aws_fsx_openzfs_volume

Manages an Amazon FSx for OpenZFS volume.
See the [FSx OpenZFS User Guide](https://docs.aws.amazon.com/fsx/latest/OpenZFSGuide/what-is-fsx.html) for more information.

## Example Usage

```terraform
resource "aws_fsx_openzfs_volume" "test" {
  name             = "testvolume"
  parent_volume_id = aws_fsx_openzfs_file_system.test.root_volume_id
}
```

## Argument Reference

This resource supports the following arguments:

* `copy_tags_to_snapshots` - (Optional) Whether tags for the file system should be copied to snapshots. Default is false.
* `data_compression_type` - (Optional) Method used to compress the data on the volume. Valid values are `NONE`, `ZSTD`, or `LZ4`. Child volumes that don't specify compression option will inherit from parent volume. This option on file system applies to the root volume.
* `delete_volume_options` - (Optional) Whether to delete all child volumes and snapshots. Valid values: `DELETE_CHILD_VOLUMES_AND_SNAPSHOTS`. This configuration must be applied separately before attempting to delete the resource to have the desired behavior..
* `name` - (Required) Name of the volume. You can use a maximum of 203 alphanumeric characters, plus the underscore (_) special character.
* `nfs_exports` - (Optional) NFS export configuration for the root volume. Exactly 1 item. See [`nfs_exports` Block](#nfs_exports-block) Below for details.
* `origin_snapshot` - (Optional) Configuration to use when creating the OpenZFS volume. See [`origin_snapshot` Block](#origin_snapshot-block) below for details.
* `parent_volume_id` - (Required) Volume ID of the volume that will be the parent volume for the volume being created, this could be the root volume created from the `aws_fsx_openzfs_file_system` resource with the `root_volume_id` or the `id` property of another `aws_fsx_openzfs_volume`.
* `read_only` - (Optional) Whether the volume is read-only. Default is false.
* `record_size_kib` - (Optional) Record size of an OpenZFS volume, in kibibytes (KiB). Valid values are `4`, `8`, `16`, `32`, `64`, `128`, `256`, `512`, or `1024` KiB. Default is `128` KiB.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `storage_capacity_quota_gib`  - (Optional) Maximum amount of storage in gibibytes (GiB) that the volume can use from its parent.
* `storage_capacity_reservation_gib`  - (Optional) Amount of storage in gibibytes (GiB) to reserve from the parent volume.
* `tags` - (Optional) Map of tags to assign to the file system. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.
* `user_and_group_quotas` - (Optional) - Specify how much storage users or groups can use on the volume. Maximum number of items defined by [FSx for OpenZFS Resource quota](https://docs.aws.amazon.com/fsx/latest/OpenZFSGuide/limits.html#limits-openzfs-resources-file-system). See [`user_and_group_quotas` Block](#user_and_group_quotas-block) Below.
* `volume_type` - (Optional) Volume type. Default is `OPENZFS`.

### `nfs_exports` Block

The `nfs_exports` configuration block supports the following arguments:

* `client_configurations` - (Required) - A list of configuration objects that contain the client and options for mounting the OpenZFS file system. Maximum of 25 items. See [`client_configurations` Block](#client_configurations-block) below for details.

### `client_configurations` Block

The `client_configurations` configuration block supports the following arguments:

* `clients` - (Required) - A value that specifies who can mount the file system. You can provide a wildcard character (*), an IP address (0.0.0.0), or a CIDR address (192.0.2.0/24. By default, Amazon FSx uses the wildcard character when specifying the client.
* `options` - (Required) -  The options to use when mounting the file system. Maximum of 20 items. See the [Linux NFS exports man page](https://linux.die.net/man/5/exports) for more information. `crossmount` and `sync` are used by default.

### `origin_snapshot` Block

The `origin_snapshot` configuration block supports the following arguments:

- `copy_strategy` - (Required) - Specifies the strategy used when copying data from the snapshot to the new volume. Valid values are `CLONE`, `FULL_COPY`, `INCREMENTAL_COPY`.
- `snapshot_arn` - (Required) - The ARN of the origin snapshot.

### `user_and_group_quotas` Block

The `user_and_group_quotas` configuration block supports the following arguments:

* `id` - (Required) - The ID of the user or group. Valid values between `0` and `2147483647`
* `storage_capacity_quota_gib` - (Required) - The amount of storage that the user or group can use in gibibytes (GiB). Valid values between `0` and `2147483647`
* `type` - (Required) - A value that specifies whether the quota applies to a user or group. Valid values are `USER` or `GROUP`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the file system.
* `id` - Identifier of the file system, e.g., `fsvol-12345678`
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `30m`)
* `update` - (Default `30m`)
* `delete` - (Default `30m`)

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import FSx Volumes using the `id`. For example:

```terraform
import {
  to = aws_fsx_openzfs_volume.example
  id = "fsvol-543ab12b1ca672f33"
}
```

Using `terraform import`, import FSx Volumes using the `id`. For example:

```console
% terraform import aws_fsx_openzfs_volume.example fsvol-543ab12b1ca672f33
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `fsx:DescribeVolumes`
- `fsx:ListTagsForResource`

### Write (`apply`)

- `fsx:BypassSnaplockEnterpriseRetention`
- `fsx:CreateVolume`
- `fsx:DeleteVolume`
- `fsx:DescribeVolumes`
- `fsx:ListTagsForResource`
- `fsx:TagResource`
- `fsx:UntagResource`
- `fsx:UpdateVolume`

---
subcategory: "FSx"
layout: "aws"
page_title: "AWS: aws_fsx_ontap_file_system"
description: |-
  Retrieve information on FSx ONTAP File System.
---

# Data Source: aws_fsx_ontap_file_system

Retrieve information on FSx ONTAP File System.

## Example Usage

### Basic Usage

```terraform
data "aws_fsx_ontap_file_system" "example" {
  id = "fs-12345678"
}
```

## Argument Reference

This data source supports the following arguments:

* `account` - (Optional) AWS account ID where this data source will be read. Defaults to the account of the provider's credentials. See the [Per-Resource Account guide](https://registry.terraform.io/providers/hashicorp/aws/latest/docs/guides/per-resource-account).
* `id` - (Required) Identifier of the file system (e.g. `fs-12345678`).
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).

## Attribute Reference

This data source exports the following attributes in addition to the arguments above:

* `arn` - ARN of the file system.
* `automatic_backup_retention_days` - Number of days to retain automatic backups.
* `daily_automatic_backup_start_time` - Preferred time (in `HH:MM` format) to take daily automatic backups, in the UTC time zone.
* `deployment_type` - File system deployment type.
* `disk_iops_configuration` - SSD IOPS configuration for the Amazon FSx for NetApp ONTAP file system, specifying the number of provisioned IOPS and the provision mode. See [`disk_iops_configuration`](#disk_iops_configuration-block) below.
* `dns_name` - DNS name for the file system.

  **Note:** This attribute does not apply to FSx for ONTAP file systems and is consequently not set. You can access your FSx for ONTAP file system and volumes via a [Storage Virtual Machine (SVM)](fsx_ontap_storage_virtual_machine.html) using its DNS name or IP address.
* `endpoint_ip_address_range` - (Multi-AZ only) IP address range in which the endpoints to access your file system exist.
* `endpoints` - Management and Intercluster FileSystemEndpoints that are used to access data or to manage the file system using the NetApp ONTAP CLI, REST API, or NetApp SnapMirror. See [`endpoints`](#endpoints-block) below.
* `ha_pairs` - Number of HA pairs for the file system.
* `kms_key_id` - ARN for the KMS Key to encrypt the file system at rest.
* `network_interface_ids` - IDs of the elastic network interfaces from which a specific file system is accessible.
* `network_type` - Network type (`IPV4` or `DUAL`).
* `owner_id` - AWS account identifier that created the file system.
* `preferred_subnet_id` - Subnet in which you want the preferred file server to be located.
* `route_table_ids` - (Multi-AZ only) VPC route tables in which your file system's endpoints exist.
* `storage_capacity` - Storage capacity of the file system in gibibytes (GiB).
* `storage_type` - Type of storage the file system is using. If set to `SSD`, the file system uses solid state drive storage. If set to `HDD`, the file system uses hard disk drive storage.
* `subnet_ids` - IDs of the subnets that the file system is accessible from. For the MULTI_AZ_1 file system deployment type, there are two subnet IDs, one for the preferred file server and one for the standby file server. The preferred file server subnet identified in the `preferred_subnet_id` property.
* `tags` - Tags associated with the file system.
* `throughput_capacity` - Sustained throughput of an Amazon FSx file system in Megabytes per second (MBps). Not set for `SINGLE_AZ_2` and `SINGLE_AZ_3` file systems; use `throughput_capacity_per_ha_pair` instead.
* `throughput_capacity_per_ha_pair` - Sustained throughput of each HA pair for an Amazon FSx file system in Megabytes per second (MBps).
* `vpc_id` - ID of the primary VPC for the file system.
* `weekly_maintenance_start_time` - Preferred start time (in `D:HH:MM` format) to perform weekly maintenance, in the UTC time zone.

### `disk_iops_configuration` Block

* `iops` - Total number of SSD IOPS provisioned for the file system.
* `mode` - Whether the file system is using the `AUTOMATIC` setting of SSD IOPS of 3 IOPS per GB of storage capacity, or if it using a `USER_PROVISIONED` value.

### `endpoints` Block

* `intercluster` - FileSystemEndpoint for managing your file system by setting up NetApp SnapMirror with other ONTAP systems. See [`endpoints.intercluster`](#endpointsintercluster-block) below.
* `management` - FileSystemEndpoint for managing your file system using the NetApp ONTAP CLI and NetApp ONTAP API. See [`endpoints.management`](#endpointsmanagement-block) below.

#### `endpoints.intercluster` Block

* `dns_name` - File system's DNS name. You can mount your file system using its DNS name.
* `ip_addresses` - IP addresses of the file system endpoint.

#### `endpoints.management` Block

* `dns_name` - File system's DNS name. You can mount your file system using its DNS name.
* `ip_addresses` - IP addresses of the file system endpoint.

---
subcategory: "EC2 (Elastic Compute Cloud)"
layout: "aws"
page_title: "AWS: aws_launch_template"
description: |-
  Provides a Launch Template data source.
---

# Data Source: aws_launch_template

Provides information about a Launch Template.

## Example Usage

```terraform
data "aws_launch_template" "default" {
  name = "my-launch-template"
}
```

### Filter

```terraform
data "aws_launch_template" "test" {
  filter {
    name   = "launch-template-name"
    values = ["some-template"]
  }
}
```

## Argument Reference

This data source supports the following arguments:

* `account` - (Optional) AWS account ID where this data source will be read. Defaults to the account of the provider's credentials. See the [Per-Resource Account guide](https://registry.terraform.io/providers/hashicorp/aws/latest/docs/guides/per-resource-account).
* `filter` - (Optional) Configuration block(s) for filtering. Detailed below.
* `id` - (Optional) ID of the specific launch template to retrieve.
* `name` - (Optional) Name of the launch template.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Map of tags, each pair of which must exactly match a pair on the desired Launch Template.

### `filter` Block

The `filter` configuration block supports the following arguments:

* `name` - (Required) Name of the filter field. Valid values can be found in the [EC2 DescribeLaunchTemplates API Reference](https://docs.aws.amazon.com/AWSEC2/latest/APIReference/API_DescribeLaunchTemplates.html).
* `values` - (Required) Set of values that are accepted for the given filter field. Results will be selected if any given value matches.

## Attribute Reference

This data source exports the following attributes in addition to the arguments above:

* `arn` - ARN of the launch template.
* `block_device_mappings` - Volumes attached to the instance besides the volumes specified by the AMI. See [`block_device_mappings`](#block_device_mappings-block) below for details.
* `capacity_reservation_specification` - Targeting for EC2 capacity reservations. See [`capacity_reservation_specification`](#capacity_reservation_specification-block) below for details.
* `cpu_options` - CPU options for the instance. See [`cpu_options`](#cpu_options-block) below for details.
* `credit_specification` - Credit specification of the instance. See [`credit_specification`](#credit_specification-block) below for details.
* `default_version` - Default version of the launch template.
* `description` - Description of the launch template version.
* `disable_api_stop` - Whether EC2 Instance Stop Protection is enabled.
* `disable_api_termination` - Whether EC2 Instance Termination Protection is enabled.
* `ebs_optimized` - Whether the instance is EBS-optimized.
* `enclave_options` - Nitro Enclaves options for the instance. See [`enclave_options`](#enclave_options-block) below for details.
* `hibernation_options` - Hibernation options for the instance. See [`hibernation_options`](#hibernation_options-block) below for details.
* `iam_instance_profile` - IAM Instance Profile for the instance. See [`iam_instance_profile`](#iam_instance_profile-block) below for details.
* `image_id` - AMI from which the instance is launched.
* `instance_initiated_shutdown_behavior` - Shutdown behavior for the instance.
* `instance_market_options` - Market (purchasing) option for the instance. See [`instance_market_options`](#instance_market_options-block) below for details.
* `instance_requirements` - Attribute requirements for the type of instance. See [`instance_requirements`](#instance_requirements-block) below for details.
* `instance_type` - Type of the instance.
* `kernel_id` - Kernel ID.
* `key_name` - Key name used for the instance.
* `latest_version` - Latest version of the launch template.
* `license_specification` - License specifications associated with the instance. See [`license_specification`](#license_specification-block) below for details.
* `maintenance_options` - Maintenance options for the instance. See [`maintenance_options`](#maintenance_options-block) below for details.
* `metadata_options` - Metadata options for the instance. See [`metadata_options`](#metadata_options-block) below for details.
* `monitoring` - Monitoring option for the instance. See [`monitoring`](#monitoring-block) below for details.
* `network_interfaces` - Network interfaces attached at instance boot time. See [`network_interfaces`](#network_interfaces-block) below for details.
* `network_performance_options` - Network performance options for the instance. See [`network_performance_options`](#network_performance_options-block) below for details.
* `placement` - Placement of the instance. See [`placement`](#placement-block) below for details.
* `private_dns_name_options` - Options for the instance hostname. See [`private_dns_name_options`](#private_dns_name_options-block) below for details.
* `ram_disk_id` - ID of the RAM disk.
* `secondary_interfaces` - Secondary interfaces associated with instances launched from the template. See [`secondary_interfaces`](#secondary_interfaces-block) below for details.
* `security_group_names` - List of security group names to associate with.
* `tag_specifications` - Tags to apply to the resources during launch. See [`tag_specifications`](#tag_specifications-block) below for details.
* `user_data` - Base64-encoded user data provided when launching the instance.
* `vpc_security_group_ids` - List of security group IDs to associate with.

### `block_device_mappings` Block

* `device_name` - Name of the device to mount.
* `ebs` - EBS volume properties. See [`block_device_mappings.ebs`](#block_device_mappingsebs-block) below for details.
* `no_device` - Whether the specified device included in the AMI's block device mapping is suppressed.
* `virtual_name` - [Instance Store Device Name](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/InstanceStorage.html#InstanceStoreDeviceNames).

### `block_device_mappings.ebs` Block

* `delete_on_termination` - Whether the volume is destroyed on instance termination.
* `encrypted` - Whether the volume is EBS-encrypted.
* `iops` - Amount of provisioned IOPS.
* `kms_key_id` - Identifier of the customer managed KMS key used for EBS encryption.
* `snapshot_id` - Snapshot ID mounted to the volume.
* `throughput` - Throughput provisioned for a `gp3` volume in MiB/s.
* `volume_initialization_rate` - Volume initialization rate in MiB/s.
* `volume_size` - Size of the volume in gigabytes.
* `volume_type` - Volume type.

### `capacity_reservation_specification` Block

* `capacity_reservation_preference` - Instance's Capacity Reservation preferences.
* `capacity_reservation_target` - Capacity Reservation targeting. See [`capacity_reservation_specification.capacity_reservation_target`](#capacity_reservation_specificationcapacity_reservation_target-block) below for details.

### `capacity_reservation_specification.capacity_reservation_target` Block

* `capacity_reservation_id` - ID of the Capacity Reservation in which the instance runs.
* `capacity_reservation_resource_group_arn` - ARN of the Capacity Reservation resource group in which the instance runs.

### `cpu_options` Block

* `amd_sev_snp` - Whether the instance is enabled for AMD SEV-SNP.
* `core_count` - Number of CPU cores for the instance.
* `nested_virtualization` - Whether the instance is enabled for nested virtualization.
* `threads_per_core` - Number of threads per CPU core.

### `credit_specification` Block

* `cpu_credits` - Credit option for CPU usage.

### `enclave_options` Block

* `enabled` - Whether Nitro Enclaves are enabled on the instance.

### `hibernation_options` Block

* `configured` - Whether the instance is configured for hibernation.

### `iam_instance_profile` Block

* `arn` - ARN of the instance profile.
* `name` - Name of the instance profile.

### `instance_market_options` Block

* `market_type` - Market type.
* `spot_options` - Options for Spot Instances. See [`instance_market_options.spot_options`](#instance_market_optionsspot_options-block) below for details.

### `instance_market_options.spot_options` Block

* `block_duration_minutes` - Required duration in minutes.
* `instance_interruption_behavior` - Behavior when a Spot Instance is interrupted.
* `max_price` - Maximum hourly price paid for the Spot Instances.
* `spot_instance_type` - Spot Instance request type.
* `valid_until` - End date of the request.

### `instance_requirements` Block

* `accelerator_count` - Minimum and maximum number of accelerators (GPUs, FPGAs, or AWS Inferentia chips). See [`instance_requirements.accelerator_count`](#instance_requirementsaccelerator_count-block) below for details.
* `accelerator_manufacturers` - List of accelerator manufacturer names. Valid names: `amazon-web-services`, `amd`, `nvidia`, `xilinx`.
* `accelerator_names` - List of accelerator names. Valid names: `a100`, `v100`, `k80`, `t4`, `m60`, `radeon-pro-v520`, `vu9p`.
* `accelerator_total_memory_mib` - Minimum and maximum total memory of the accelerators. See [`instance_requirements.accelerator_total_memory_mib`](#instance_requirementsaccelerator_total_memory_mib-block) below for details.
* `accelerator_types` - List of accelerator types. Valid types: `fpga`, `gpu`, `inference`.
* `allowed_instance_types` - List of instance types to apply the specified attributes against.
* `bare_metal` - Whether bare metal instance types are `included`, `excluded`, or `required`.
* `baseline_ebs_bandwidth_mbps` - Minimum and maximum baseline EBS bandwidth, in Mbps. See [`instance_requirements.baseline_ebs_bandwidth_mbps`](#instance_requirementsbaseline_ebs_bandwidth_mbps-block) below for details.
* `burstable_performance` - Whether burstable performance instance types are `included`, `excluded`, or `required`.
* `cpu_manufacturers` - List of CPU manufacturer names. Valid names: `amazon-web-services`, `amd`, `intel`.
* `excluded_instance_types` - List of instance types to exclude.
* `instance_generations` - List of instance generation names. Valid names: `current`, `previous`.
* `local_storage` - Whether instance types with local storage volumes are `included`, `excluded`, or `required`.
* `local_storage_types` - List of local storage type names. Valid names: `hdd`, `ssd`.
* `max_spot_price_as_percentage_of_optimal_on_demand_price` - Price protection threshold for Spot Instances, expressed as a percentage higher than the cheapest M, C, or R instance type with the specified attributes.
* `memory_gib_per_vcpu` - Minimum and maximum amount of memory (GiB) per vCPU. See [`instance_requirements.memory_gib_per_vcpu`](#instance_requirementsmemory_gib_per_vcpu-block) below for details.
* `memory_mib` - Minimum and maximum amount of memory (MiB). See [`instance_requirements.memory_mib`](#instance_requirementsmemory_mib-block) below for details.
* `network_bandwidth_gbps` - Minimum and maximum amount of network bandwidth, in gigabits per second (Gbps). See [`instance_requirements.network_bandwidth_gbps`](#instance_requirementsnetwork_bandwidth_gbps-block) below for details.
* `network_interface_count` - Minimum and maximum number of network interfaces. See [`instance_requirements.network_interface_count`](#instance_requirementsnetwork_interface_count-block) below for details.
* `on_demand_max_price_percentage_over_lowest_price` - Price protection threshold for On-Demand Instances, expressed as a percentage higher than the cheapest M, C, or R instance type with the specified attributes.
* `require_hibernate_support` - Whether instance types must support On-Demand Instance Hibernation.
* `spot_max_price_percentage_over_lowest_price` - Price protection threshold for Spot Instances, expressed as a percentage higher than the cheapest M, C, or R instance type with the specified attributes.
* `total_local_storage_gb` - Minimum and maximum total local storage (GB). See [`instance_requirements.total_local_storage_gb`](#instance_requirementstotal_local_storage_gb-block) below for details.
* `vcpu_count` - Minimum and maximum number of vCPUs. See [`instance_requirements.vcpu_count`](#instance_requirementsvcpu_count-block) below for details.

### `instance_requirements.accelerator_count` Block

* `max` - Maximum.
* `min` - Minimum.

### `instance_requirements.accelerator_total_memory_mib` Block

* `max` - Maximum.
* `min` - Minimum.

### `instance_requirements.baseline_ebs_bandwidth_mbps` Block

* `max` - Maximum.
* `min` - Minimum.

### `instance_requirements.memory_gib_per_vcpu` Block

* `max` - Maximum. May be a decimal number, e.g. `0.5`.
* `min` - Minimum. May be a decimal number, e.g. `0.5`.

### `instance_requirements.memory_mib` Block

* `max` - Maximum.
* `min` - Minimum.

### `instance_requirements.network_bandwidth_gbps` Block

* `max` - Maximum.
* `min` - Minimum.

### `instance_requirements.network_interface_count` Block

* `max` - Maximum.
* `min` - Minimum.

### `instance_requirements.total_local_storage_gb` Block

* `max` - Maximum. May be a decimal number, e.g. `0.5`.
* `min` - Minimum. May be a decimal number, e.g. `0.5`.

### `instance_requirements.vcpu_count` Block

* `max` - Maximum.
* `min` - Minimum.

### `license_specification` Block

* `license_configuration_arn` - ARN of the license configuration.

### `maintenance_options` Block

* `auto_recovery` - Automatic recovery behavior of the instance.

### `metadata_options` Block

* `http_endpoint` - Whether the metadata service is available.
* `http_protocol_ipv6` - Whether the IPv6 endpoint for the instance metadata service is enabled.
* `http_put_response_hop_limit` - Desired HTTP PUT response hop limit for instance metadata requests.
* `http_tokens` - Whether the metadata service requires session tokens, also referred to as Instance Metadata Service Version 2 (IMDSv2).
* `instance_metadata_tags` - Whether access to instance tags from the instance metadata service is enabled.

### `monitoring` Block

* `enabled` - Whether the instance has detailed monitoring enabled.

### `network_interfaces` Block

* `associate_carrier_ip_address` - Whether a Carrier IP address is associated with `eth0` for the network interface.
* `associate_public_ip_address` - Whether a public IP address is associated with the network interface.
* `connection_tracking_specification` - Connection tracking configuration for the network interface. See [`network_interfaces.connection_tracking_specification`](#network_interfacesconnection_tracking_specification-block) below for details.
* `delete_on_termination` - Whether the network interface is destroyed on instance termination.
* `description` - Description of the network interface.
* `device_index` - Integer index of the network interface attachment.
* `ena_queue_count` - Number of ENA queues created with the instance.
* `interface_type` - Type of network interface.
* `ipv4_address_count` - Number of secondary private IPv4 addresses assigned to the network interface.
* `ipv4_addresses` - Private IPv4 addresses associated with the network interface.
* `ipv4_prefix_count` - Number of IPv4 prefixes assigned to the network interface.
* `ipv4_prefixes` - IPv4 prefixes assigned to the network interface.
* `ipv6_address_count` - Number of IPv6 addresses assigned to the network interface.
* `ipv6_addresses` - Specific IPv6 addresses from the IPv6 CIDR block range of the subnet.
* `ipv6_prefix_count` - Number of IPv6 prefixes assigned to the network interface.
* `ipv6_prefixes` - IPv6 prefixes assigned to the network interface.
* `network_card_index` - Index of the network card.
* `network_interface_id` - ID of the network interface.
* `primary_ipv6` - Whether the first IPv6 GUA is the primary IPv6 address.
* `private_ip_address` - Primary private IPv4 address.
* `security_groups` - List of security group IDs associated with the network interface.
* `subnet_id` - VPC Subnet ID associated with the network interface.

### `network_interfaces.connection_tracking_specification` Block

* `tcp_established_timeout` - Timeout (in seconds) for idle TCP connections in an established state.
* `udp_stream_timeout` - Timeout (in seconds) for idle UDP flows classified as streams which have seen more than one request-response transaction.
* `udp_timeout` - Timeout (in seconds) for idle UDP flows that have seen traffic only in a single direction or a single request-response transaction.

### `network_performance_options` Block

* `bandwidth_weighting` - Bandwidth weighting option that boosts the associated type of baseline bandwidth.

### `placement` Block

* `affinity` - Affinity setting for an instance on a Dedicated Host.
* `availability_zone` - Availability Zone for the instance.
* `group_id` - ID of the placement group for the instance.
* `group_name` - Name of the placement group for the instance.
* `host_id` - ID of the Dedicated Host for the instance.
* `host_resource_group_arn` - ARN of the Host Resource Group in which to launch instances.
* `partition_number` - Number of the partition the instance launches in.
* `spread_domain` - Reserved for future use.
* `tenancy` - Tenancy of the instance.

### `private_dns_name_options` Block

* `enable_resource_name_dns_a_record` - Whether to respond to DNS queries for instance hostnames with DNS A records.
* `enable_resource_name_dns_aaaa_record` - Whether to respond to DNS queries for instance hostnames with DNS AAAA records.
* `hostname_type` - Type of hostname for Amazon EC2 instances.

### `secondary_interfaces` Block

* `delete_on_termination` - Whether the secondary interface is deleted when the instance is terminated.
* `device_index` - Device index for the secondary interface attachment.
* `interface_type` - Type of secondary interface.
* `network_card_index` - Index of the network card.
* `private_ip_address_count` - Number of private IPv4 addresses assigned to the secondary interface.
* `private_ip_addresses` - Private IPv4 addresses assigned to the secondary interface.
* `secondary_subnet_id` - ID of the secondary subnet.

### `tag_specifications` Block

* `resource_type` - Type of resource to tag.
* `tags` - Map of tags to assign to the resource.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

- `read` - (Default `20m`)

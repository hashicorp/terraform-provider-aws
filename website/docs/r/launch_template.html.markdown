---
subcategory: "EC2 (Elastic Compute Cloud)"
layout: "aws"
page_title: "AWS: aws_launch_template"
description: |-
  Provides an EC2 launch template resource. Can be used to create instances or auto scaling groups.
---

# Resource: aws_launch_template

Provides an EC2 launch template resource. Can be used to create instances or Auto Scaling groups.

## Example Usage

```terraform
resource "aws_launch_template" "example" {
  name = "example"

  block_device_mappings {
    device_name = "/dev/sdf"

    ebs {
      volume_size = 20
    }
  }

  capacity_reservation_specification {
    capacity_reservation_preference = "open"
  }

  cpu_options {
    core_count       = 4
    threads_per_core = 2
  }

  credit_specification {
    cpu_credits = "standard"
  }

  disable_api_stop        = true
  disable_api_termination = true

  ebs_optimized = true

  iam_instance_profile {
    name = "test"
  }

  image_id = "ami-test"

  instance_initiated_shutdown_behavior = "terminate"

  instance_market_options {
    market_type = "spot"
  }

  instance_type = "t2.micro"

  kernel_id = "test"

  key_name = "test"

  license_specification {
    license_configuration_arn = "arn:aws:license-manager:eu-west-1:123456789012:license-configuration:lic-0123456789abcdef0123456789abcdef"
  }

  metadata_options {
    http_endpoint               = "enabled"
    http_tokens                 = "required"
    http_put_response_hop_limit = 1
    instance_metadata_tags      = "enabled"
  }

  monitoring {
    enabled = true
  }

  network_performance_options {
    bandwidth_weighting = "vpc-1"
  }

  network_interfaces {
    associate_public_ip_address = true
  }

  placement {
    availability_zone = "us-west-2a"
  }

  ram_disk_id = "test"

  vpc_security_group_ids = ["sg-12345678"]

  tag_specifications {
    resource_type = "instance"

    tags = {
      Name = "test"
    }
  }

  user_data = filebase64("${path.module}/example.sh")
}
```

## Argument Reference

This resource supports the following arguments:

* `block_device_mappings` - (Optional) Specify volumes to attach to the instance besides the volumes specified by the AMI. See [`block_device_mappings` Block](#block_device_mappings-block) below for details.
* `capacity_reservation_specification` - (Optional) Targeting for EC2 capacity reservations. See [`capacity_reservation_specification` Block](#capacity_reservation_specification-block) below for more details.
* `cpu_options` - (Optional) CPU options for the instance. See [`cpu_options` Block](#cpu_options-block) below for more details.
* `credit_specification` - (Optional) Customize the credit specification of the instance. See [`credit_specification` Block](#credit_specification-block) below for more details.
* `default_version` - (Optional) Default Version of the launch template.
* `description` - (Optional) Description of the launch template version (`VersionDescription` in the [EC2 API](https://docs.aws.amazon.com/AWSEC2/latest/APIReference/API_CreateLaunchTemplateVersion.html)). Launch templates in AWS do not have a template-level description; whenever a change to this resource creates a new version, the new version is created with this description. To give each version a distinct description, update this argument in the same apply as the other changes.
* `disable_api_stop` - (Optional) If true, enables [EC2 Instance Stop Protection](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-stop-protection.html).
* `disable_api_termination` - (Optional) If `true`, enables [EC2 Instance Termination Protection](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/Using_ChangingDisableAPITermination.html).
* `ebs_optimized` - (Optional) If `true`, the launched EC2 instance will be EBS-optimized.
* `enclave_options` - (Optional) Enable Nitro Enclaves on launched instances. See [`enclave_options` Block](#enclave_options-block) below for more details.
* `hibernation_options` - (Optional) Hibernation options for the instance. See [`hibernation_options` Block](#hibernation_options-block) below for more details.
* `iam_instance_profile` - (Optional) IAM Instance Profile to launch the instance with. See [`iam_instance_profile` Block](#iam_instance_profile-block) below for more details.
* `image_id` - (Optional) AMI from which to launch the instance or use a Systems Manager parameter convention e.g. `resolve:ssm:parameter-name`. See [docs](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/create-launch-template.html#use-an-ssm-parameter-instead-of-an-ami-id) for more details.
* `instance_initiated_shutdown_behavior` - (Optional) Shutdown behavior for the instance. Can be `stop` or `terminate`. (Default: `stop`).
* `instance_market_options` - (Optional) Market (purchasing) option for the instance. See [`instance_market_options` Block](#instance_market_options-block) below for details.
* `instance_requirements` - (Optional) Attribute requirements for the type of instance. If present then `instance_type` cannot be present. See [`instance_requirements` Block](#instance_requirements-block) below for more details.
* `instance_type` - (Optional) Type of the instance. If present then `instance_requirements` cannot be present.
* `kernel_id` - (Optional) Kernel ID.
* `key_name` - (Optional) Key name to use for the instance.
* `license_specification` - (Optional) List of license specifications to associate with. See [`license_specification` Block](#license_specification-block) below for more details.
* `maintenance_options` - (Optional) Maintenance options for the instance. See [`maintenance_options` Block](#maintenance_options-block) below for more details.
* `max_versions` - (Optional) Maximum number of versions to keep, between `3` and `10000`. On each update Terraform deletes the oldest versions beyond this number. The newest version, the version that was latest before the update and the default version are never deleted and count toward the limit. If unset, no version is deleted. Requires the `ec2:DeleteLaunchTemplateVersions` permission. A dependent that references a version by number must be updated in the same apply, for example by referencing `latest_version`; anything outside this configuration that pins an old version number, such as an Auto Scaling group, an EKS managed node group or an instance in another state, can no longer launch from it once that version is deleted. An `aws_instance` that pins a deleted version shows a diff on every plan. If a dependent fails to update, fix it before the next change to the template, which may delete the version it still references. A deleted version cannot be restored, so `default_version` cannot be set back to it. A failed deletion is reported as a warning and retried on the next apply; it does not block the new version.
* `metadata_options` - (Optional) Customize the metadata options for the instance. See [`metadata_options` Block](#metadata_options-block) below for more details.
* `monitoring` - (Optional) Monitoring option for the instance. See [`monitoring` Block](#monitoring-block) below for more details.
* `name` - (Optional) Name of the launch template. If you leave this blank, Terraform will auto-generate a unique name.
* `name_prefix` - (Optional) Creates a unique name beginning with the specified prefix. Conflicts with `name`.
* `network_interfaces` - (Optional) Customize network interfaces to be attached at instance boot time. See [`network_interfaces` Block](#network_interfaces-block) below for more details.
* `placement` - (Optional) Placement of the instance. See [`placement` Block](#placement-block) below for more details.
* `private_dns_name_options` - (Optional) Options for the instance hostname. The default values are inherited from the subnet. See [`private_dns_name_options` Block](#private_dns_name_options-block) below for more details.
* `ram_disk_id` - (Optional) ID of the RAM disk.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `secondary_interfaces` - (Optional) Secondary interfaces to associate with instances launched from the template. See [`secondary_interfaces` Block](#secondary_interfaces-block) below for more details.
* `security_group_names` - (Optional) List of security group names to associate with. If you are creating Instances in a VPC, use `vpc_security_group_ids` instead.
* `tag_specifications` - (Optional) Tags to apply to the resources during launch. See [`tag_specifications` Block](#tag_specifications-block) below for more details. Default tags [are currently not propagated to ASG created resources](https://github.com/hashicorp/terraform-provider-aws/issues/32328) so you may wish to inject your default tags into this variable against the relevant child resource types created.
* `tags` - (Optional) Map of tags to assign to the launch template. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.
* `update_default_version` - (Optional) Whether to update Default Version each update. Conflicts with `default_version`.
* `user_data` - (Optional) Base64-encoded user data to provide when launching the instance.
* `vpc_security_group_ids` - (Optional) List of security group IDs to associate with. Conflicts with `network_interfaces.security_groups`.

### `block_device_mappings` Block

Configure additional volumes of the instance besides specified by the AMI. It's a good idea to familiarize yourself with [AWS's Block Device Mapping docs](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/block-device-mapping-concepts.html) to understand the implications of using these attributes.

To find out more information for an existing AMI to override the configuration, such as `device_name`, you can use the [AWS CLI `ec2 describe-images` command](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-images.html).

* `device_name` - (Optional) Name of the device to mount.
* `ebs` - (Optional) Configure EBS volume properties. See [`ebs` Block](#ebs-block) below for details.
* `no_device` - (Optional) Suppresses the specified device included in the AMI's block device mapping.
* `virtual_name` - (Optional) [Instance Store Device Name](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/InstanceStorage.html#InstanceStoreDeviceNames) (e.g., `"ephemeral0"`).

### `ebs` Block

* `delete_on_termination` - (Optional) Whether the volume should be destroyed on instance termination. See [Preserving Amazon EBS Volumes on Instance Termination](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/preserving-volumes-on-termination.html) for more information.
* `encrypted` - (Optional) Enables [EBS encryption](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/EBSEncryption.html) on the volume. Cannot be used with `snapshot_id`.
* `iops` - (Optional) Amount of provisioned [IOPS](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ebs-io-characteristics.html). This must be set with a `volume_type` of `"io1/io2/gp3"`.
* `kms_key_id` - (Optional) Identifier (key ID, key alias, key ARN, or alias ARN) of the customer managed KMS key to use for EBS encryption. `encrypted` must be set to `true` when this is set.
* `snapshot_id` - (Optional) Snapshot ID to mount.
* `throughput` - (Optional) Throughput to provision for a `gp3` volume in MiB/s (specified as an integer, e.g., 500), with a maximum of 1,000 MiB/s.
* `volume_initialization_rate` - (Optional) Volume initialization rate in MiB/s (specified as an integer, e.g. 100), with a minimum of 100 MiB/s and maximum of 300 MiB/s.
* `volume_size` - (Optional) Size of the volume in gigabytes.
* `volume_type` - (Optional) Volume type. Can be one of `standard`, `gp2`, `gp3`, `io1`, `io2`, `sc1` or `st1`.

### `capacity_reservation_specification` Block

* `capacity_reservation_preference` - (Optional) Capacity Reservation preferences for the instance. Can be `capacity-reservations-only`, `open` or `none`. If `capacity_reservation_id` or `capacity_reservation_resource_group_arn` is specified in the `capacity_reservation_target` block, either omit `capacity_reservation_preference` or set it to `capacity-reservations-only`.
* `capacity_reservation_target` - (Optional) Target a specific Capacity Reservation. See [`capacity_reservation_target` Block](#capacity_reservation_target-block) below for details.

### `capacity_reservation_target` Block

* `capacity_reservation_id` - (Optional) ID of the Capacity Reservation in which to run the instance.
* `capacity_reservation_resource_group_arn` - (Optional) ARN of the Capacity Reservation resource group in which to run the instance.

### `cpu_options` Block

Both number of CPU cores and threads per core must be specified. Valid number of CPU cores and threads per core for the instance type can be found in the [CPU Options Documentation](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/instance-optimize-cpu.html?shortFooter=true#cpu-options-supported-instances-values).

* `amd_sev_snp` - (Optional) Whether to enable the instance for AMD SEV-SNP. AMD SEV-SNP is supported with M6a, R6a, and C6a instance types only. Valid values are `enabled` and `disabled`.
* `core_count` - (Optional) Number of CPU cores for the instance.
* `nested_virtualization` - (Optional) Whether to enable the instance for nested virtualization. Nested virtualization is supported on 8th generation Intel-based instance types (C8i, M8i, R8i, and their flex variants) only. When nested virtualization is enabled, Virtual Secure Mode (VSM) is automatically disabled for the instance. Valid values are `enabled` and `disabled`.
* `threads_per_core` - (Optional) Number of threads per CPU core. To disable Intel Hyper-Threading Technology for the instance, specify a value of 1. Otherwise, specify the default value of 2.

### `credit_specification` Block

Credit specification can be applied/modified to the EC2 Instance at any time.

* `cpu_credits` - (Optional) Credit option for CPU usage. Can be `standard` or `unlimited`. T3, T3a, T4g, T8i, and T9g instances are launched as `unlimited` by default. T2 instances are launched as `standard` by default.

### `enclave_options` Block

For more information, see the documentation on [Nitro Enclaves](https://docs.aws.amazon.com/enclaves/latest/user/nitro-enclave.html).

* `enabled` - (Optional) If set to `true`, Nitro Enclaves will be enabled on the instance.

### `hibernation_options` Block

* `configured` - (Required) If set to `true`, the launched EC2 instance will hibernation enabled.

### `iam_instance_profile` Block

The [IAM Instance Profile](https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles_use_switch-role-ec2_instance-profiles.html) to attach.

* `arn` - (Optional) ARN of the instance profile. Conflicts with `name`.
* `name` - (Optional) Name of the instance profile.

### `instance_requirements` Block

~> **NOTE:** Both `memory_mib.min` and `vcpu_count.min` must be specified.

* `accelerator_count` - (Optional) Block describing the minimum and maximum number of accelerators (GPUs, FPGAs, or AWS Inferentia chips). Default is no minimum or maximum. See [`accelerator_count` Block](#accelerator_count-block) below.
* `accelerator_manufacturers` - (Optional) List of accelerator manufacturer names. Default is any manufacturer. Valid names: `amazon-web-services`, `amd`, `nvidia`, `xilinx`.
* `accelerator_names` - (Optional) List of accelerator names. Default is any accelerator. Valid names: `a100` (NVIDIA A100 GPUs), `v100` (NVIDIA V100 GPUs), `k80` (NVIDIA K80 GPUs), `t4` (NVIDIA T4 GPUs), `m60` (NVIDIA M60 GPUs), `radeon-pro-v520` (AMD Radeon Pro V520 GPUs), `vu9p` (Xilinx VU9P FPGAs).
* `accelerator_total_memory_mib` - (Optional) Block describing the minimum and maximum total memory of the accelerators. Default is no minimum or maximum. See [`accelerator_total_memory_mib` Block](#accelerator_total_memory_mib-block) below.
* `accelerator_types` - (Optional) List of accelerator types. Default is any accelerator type. Valid types: `fpga`, `gpu`, `inference`.
* `allowed_instance_types` - (Optional) List of instance types to apply your specified attributes against. All other instance types are ignored, even if they match your specified attributes. You can use strings with one or more wild cards, represented by an asterisk (\*), to allow an instance type, size, or generation. The following are examples: `m5.8xlarge`, `c5*.*`, `m5a.*`, `r*`, `*3*`. For example, if you specify `c5*`, you are allowing the entire C5 instance family, which includes all C5a and C5n instance types. If you specify `m5a.*`, you are allowing all the M5a instance types, but not the M5n instance types. Maximum of 400 entries in the list; each entry is limited to 30 characters. Default is all instance types. If you specify `allowed_instance_types`, you can't specify `excluded_instance_types`.
* `bare_metal` - (Optional) Indicate whether bare metal instance types should be `included`, `excluded`, or `required`. Default is `excluded`.
* `baseline_ebs_bandwidth_mbps` - (Optional) Block describing the minimum and maximum baseline EBS bandwidth, in Mbps. Default is no minimum or maximum. See [`baseline_ebs_bandwidth_mbps` Block](#baseline_ebs_bandwidth_mbps-block) below.
* `burstable_performance` - (Optional) Indicate whether burstable performance instance types should be `included`, `excluded`, or `required`. Default is `excluded`.
* `cpu_manufacturers` - (Optional) List of CPU manufacturer names. Default is any manufacturer. Don't confuse the CPU hardware manufacturer with the CPU hardware architecture. Instances will be launched with a compatible CPU architecture based on the AMI that you specify in your launch template. Valid names: `amazon-web-services`, `amd`, `intel`.
* `excluded_instance_types` - (Optional) List of instance types to exclude. You can use strings with one or more wild cards, represented by an asterisk (\*), to exclude an instance type, size, or generation. The following are examples: `m5.8xlarge`, `c5*.*`, `m5a.*`, `r*`, `*3*`. For example, if you specify `c5*`, you are excluding the entire C5 instance family, which includes all C5a and C5n instance types. If you specify `m5a.*`, you are excluding all the M5a instance types, but not the M5n instance types. Maximum of 400 entries in the list; each entry is limited to 30 characters. Default is no excluded instance types. If you specify `excluded_instance_types`, you can't specify `allowed_instance_types`.
* `instance_generations` - (Optional) List of instance generation names. Default is any generation. Valid names: `current` (recommended for best performance), `previous` (for existing applications optimized for older instance types).
* `local_storage` - (Optional) Indicate whether instance types with local storage volumes are `included`, `excluded`, or `required`. Default is `included`.
* `local_storage_types` - (Optional) List of local storage type names. Default any storage type. Valid names: `hdd` (hard disk drive), `ssd` (solid state drive).
* `max_spot_price_as_percentage_of_optimal_on_demand_price` - (Optional) Price protection threshold for Spot Instances. This is the maximum you’ll pay for a Spot Instance, expressed as a percentage higher than the cheapest M, C, or R instance type with your specified attributes. When Amazon EC2 Auto Scaling selects instance types with your attributes, we will exclude instance types whose price is higher than your threshold. The parameter accepts an integer, which Amazon EC2 Auto Scaling interprets as a percentage. To turn off price protection, specify a high value, such as 999999. Conflicts with `spot_max_price_percentage_over_lowest_price`.
* `memory_gib_per_vcpu` - (Optional) Block describing the minimum and maximum amount of memory (GiB) per vCPU. Default is no minimum or maximum. See [`memory_gib_per_vcpu` Block](#memory_gib_per_vcpu-block) below.
* `memory_mib` - (Required) Block describing the minimum and maximum amount of memory (MiB). Default is no maximum. See [`memory_mib` Block](#memory_mib-block) below.
* `network_bandwidth_gbps` - (Optional) Block describing the minimum and maximum amount of network bandwidth, in gigabits per second (Gbps). Default is no minimum or maximum. See [`network_bandwidth_gbps` Block](#network_bandwidth_gbps-block) below.
* `network_interface_count` - (Optional) Block describing the minimum and maximum number of network interfaces. Default is no minimum or maximum. See [`network_interface_count` Block](#network_interface_count-block) below.
* `on_demand_max_price_percentage_over_lowest_price` - (Optional) Price protection threshold for On-Demand Instances. This is the maximum you’ll pay for an On-Demand Instance, expressed as a percentage higher than the cheapest M, C, or R instance type with your specified attributes. When Amazon EC2 Auto Scaling selects instance types with your attributes, we will exclude instance types whose price is higher than your threshold. The parameter accepts an integer, which Amazon EC2 Auto Scaling interprets as a percentage. To turn off price protection, specify a high value, such as 999999. Default is 20. If you set DesiredCapacityType to vcpu or memory-mib, the price protection threshold is applied based on the per vCPU or per memory price instead of the per instance price.
* `require_hibernate_support` - (Optional) Indicate whether instance types must support On-Demand Instance Hibernation, either `true` or `false`. Default is `false`.
* `spot_max_price_percentage_over_lowest_price` - (Optional) Price protection threshold for Spot Instances. This is the maximum you’ll pay for a Spot Instance, expressed as a percentage higher than the cheapest M, C, or R instance type with your specified attributes. When Amazon EC2 Auto Scaling selects instance types with your attributes, we will exclude instance types whose price is higher than your threshold. The parameter accepts an integer, which Amazon EC2 Auto Scaling interprets as a percentage. To turn off price protection, specify a high value, such as 999999. Default is 100. Conflicts with `max_spot_price_as_percentage_of_optimal_on_demand_price`. If you set DesiredCapacityType to vcpu or memory-mib, the price protection threshold is applied based on the per vCPU or per memory price instead of the per instance price.
* `total_local_storage_gb` - (Optional) Block describing the minimum and maximum total local storage (GB). Default is no minimum or maximum. See [`total_local_storage_gb` Block](#total_local_storage_gb-block) below.
* `vcpu_count` - (Required) Block describing the minimum and maximum number of vCPUs. Default is no maximum. See [`vcpu_count` Block](#vcpu_count-block) below.

### `accelerator_count` Block

* `max` - (Optional) Maximum. Set to `0` to exclude instance types with accelerators.
* `min` - (Optional) Minimum.

### `accelerator_total_memory_mib` Block

* `max` - (Optional) Maximum.
* `min` - (Optional) Minimum.

### `baseline_ebs_bandwidth_mbps` Block

* `max` - (Optional) Maximum.
* `min` - (Optional) Minimum.

### `memory_gib_per_vcpu` Block

* `max` - (Optional) Maximum. May be a decimal number, e.g. `0.5`.
* `min` - (Optional) Minimum. May be a decimal number, e.g. `0.5`.

### `memory_mib` Block

* `max` - (Optional) Maximum.
* `min` - (Required) Minimum.

### `network_bandwidth_gbps` Block

* `max` - (Optional) Maximum.
* `min` - (Optional) Minimum.

### `network_interface_count` Block

* `max` - (Optional) Maximum.
* `min` - (Optional) Minimum.

### `total_local_storage_gb` Block

* `max` - (Optional) Maximum. May be a decimal number, e.g. `0.5`.
* `min` - (Optional) Minimum. May be a decimal number, e.g. `0.5`.

### `vcpu_count` Block

* `max` - (Optional) Maximum.
* `min` - (Required) Minimum.

### `license_specification` Block

Associate one of more license configurations.

* `license_configuration_arn` - (Required) ARN of the license configuration.

### `maintenance_options` Block

* `auto_recovery` - (Optional) Disables the automatic recovery behavior of your instance or sets it to default. Can be `"default"` or `"disabled"`. See [Recover your instance](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-instance-recover.html) for more details.

### `instance_market_options` Block

Market (purchasing) option for the instances.

* `market_type` - (Optional) Market type. Can be `spot`.
* `spot_options` - (Optional) Options for [Spot Instance](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/using-spot-instances.html). See [`spot_options` Block](#spot_options-block) below for details.

### `spot_options` Block

* `block_duration_minutes` - (Optional) Required duration in minutes. This value must be a multiple of 60.
* `instance_interruption_behavior` - (Optional) Behavior when a Spot Instance is interrupted. Can be `hibernate`, `stop`, or `terminate`. (Default: `terminate`).
* `max_price` - (Optional) Maximum hourly price you're willing to pay for the Spot Instances.
* `spot_instance_type` - (Optional) Spot Instance request type. Can be `one-time`, or `persistent`.
* `valid_until` - (Optional) End date of the request.

### `metadata_options` Block

Metadata options for the instances. For more information, see the documentation on the [Instance Metadata Service](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-instance-metadata.html).

* `http_endpoint` - (Optional) Whether the metadata service is available. Can be `"enabled"` or `"disabled"`. (Default: `"enabled"`).
* `http_protocol_ipv6` - (Optional) Enables or disables the IPv6 endpoint for the instance metadata service. Can be `"enabled"` or `"disabled"`.
* `http_put_response_hop_limit` - (Optional) Desired HTTP PUT response hop limit for instance metadata requests. The larger the number, the further instance metadata requests can travel. Can be an integer from `1` to `64`. (Default: `1`).
* `http_tokens` - (Optional) Whether or not the metadata service requires session tokens, also referred to as _Instance Metadata Service Version 2 (IMDSv2)_. Can be `"optional"` or `"required"`. (Default: `"optional"`).
* `instance_metadata_tags` - (Optional) Enables or disables access to instance tags from the instance metadata service. Can be `"enabled"` or `"disabled"`.

### `monitoring` Block

* `enabled` - (Optional) If `true`, the launched EC2 instance will have detailed monitoring enabled.

### `network_performance_options` Block

* `bandwidth_weighting` - (Optional) Specify the bandwidth weighting option to boost the associated type of baseline bandwidth. Valid values: `default`, `vpc-1`, `ebs-1`. Default value is `default`. Setting `vpc-1` boosts networking baseline bandwidth and reduces EBS baseline bandwidth. Setting `ebs-1` boosts EBS baseline bandwidth and reduces networking baseline bandwidth. Only supported on select instance types. See [AWS Documentation](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/configure-bandwidth-weighting.html) for more information.

### `network_interfaces` Block

Attaches one or more [Network Interfaces](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/using-eni.html) to the instance.

Check limitations for Auto Scaling group in [Creating an Auto Scaling group Using a Launch Template Guide](https://docs.aws.amazon.com/autoscaling/ec2/userguide/create-asg-launch-template.html#limitations).

* `associate_carrier_ip_address` - (Optional) Associate a Carrier IP address with `eth0` for a new network interface. Use this option when you launch an instance in a Wavelength Zone and want to associate a Carrier IP address with the network interface. Boolean value, can be left unset.
* `associate_public_ip_address` - (Optional) Associate a public IP address with the network interface. Boolean value, can be left unset.
* `connection_tracking_specification` - (Optional) Connection Tracking Configuration for the network interface. See [Amazon EC2 security group connection tracking](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/security-group-connection-tracking.html#connection-tracking-timeouts). See [`connection_tracking_specification` Block](#connection_tracking_specification-block) below for details.
* `delete_on_termination` - (Optional) Whether the network interface should be destroyed on instance termination.
* `description` - (Optional) Description of the network interface.
* `device_index` - (Optional) Integer index of the network interface attachment.
* `ena_queue_count` - (Optional) Number of ENA queues to be created with the instance. Requires an instance type and operating system that support [ENA queue configuration](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ena-queues.html).
* `ena_srd_specification` - (Optional) Configuration for Elastic Network Adapter (ENA) Express settings. Applies to network interfaces that use the [ena Express](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/enhanced-networking-ena-express.html) feature. See [`ena_srd_specification` Block](#ena_srd_specification-block) below for details.
* `interface_type` - (Optional) Type of network interface. To create an Elastic Fabric Adapter (EFA), specify `efa`.
* `ipv4_address_count` - (Optional) Number of secondary private IPv4 addresses to assign to a network interface. Conflicts with `ipv4_addresses`.
* `ipv4_addresses` - (Optional) One or more private IPv4 addresses to associate. Conflicts with `ipv4_address_count`.
* `ipv4_prefix_count` - (Optional) Number of IPv4 prefixes to be automatically assigned to the network interface. Conflicts with `ipv4_prefixes`.
* `ipv4_prefixes` - (Optional) One or more IPv4 prefixes to be assigned to the network interface. Conflicts with `ipv4_prefix_count`.
* `ipv6_address_count` - (Optional) Number of IPv6 addresses to assign to a network interface. Conflicts with `ipv6_addresses`.
* `ipv6_addresses` - (Optional) One or more specific IPv6 addresses from the IPv6 CIDR block range of your subnet. Conflicts with `ipv6_address_count`.
* `ipv6_prefix_count` - (Optional) Number of IPv6 prefixes to be automatically assigned to the network interface. Conflicts with `ipv6_prefixes`.
* `ipv6_prefixes` - (Optional) One or more IPv6 prefixes to be assigned to the network interface. Conflicts with `ipv6_prefix_count`.
* `network_card_index` - (Optional) Index of the network card. Some instance types support multiple network cards. The primary network interface must be assigned to network card index 0. The default is network card index 0.
* `network_interface_id` - (Optional) ID of the network interface to attach.
* `primary_ipv6` - (Optional) Whether the first IPv6 GUA will be made the primary IPv6 address.
* `private_ip_address` - (Optional) Primary private IPv4 address.
* `security_groups` - (Optional) List of security group IDs to associate.
* `subnet_id` - (Optional) VPC Subnet ID to associate.

### `ena_srd_specification` Block

* `ena_srd_enabled` - (Optional) Whether to enable ENA Express. ENA Express uses AWS Scalable Reliable Datagram (SRD) technology to improve the performance of TCP traffic.
* `ena_srd_udp_specification` - (Optional) Configuration for ENA Express UDP optimization. See [`ena_srd_udp_specification` Block](#ena_srd_udp_specification-block) below for details.

### `ena_srd_udp_specification` Block

NOTE: ENA Express requires [specific instance types](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/enhanced-networking-ena-express.html#ena-express-requirements) and minimum bandwidth of 25 Gbps.

* `ena_srd_udp_enabled` - (Optional) Whether to enable UDP traffic optimization through ENA Express. Requires `ena_srd_enabled` to be `true`.

### `connection_tracking_specification` Block

* `tcp_established_timeout` - (Optional) Timeout (in seconds) for idle TCP connections in an established state. Min: 60 seconds. Max: 432000 seconds (5 days). Default: 432000 seconds. Recommended: Less than 432000 seconds.
* `udp_stream_timeout` - (Optional) Timeout (in seconds) for idle UDP flows classified as streams which have seen more than one request-response transaction. Min: 60 seconds. Max: 180 seconds (3 minutes). Default: 180 seconds.
* `udp_timeout` - (Optional) Timeout (in seconds) for idle UDP flows that have seen traffic only in a single direction or a single request-response transaction. Min: 30 seconds. Max: 60 seconds. Default: 30 seconds.

### `placement` Block

The [Placement Group](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/placement-groups.html) of the instance.

* `affinity` - (Optional) Affinity setting for an instance on a Dedicated Host.
* `availability_zone` - (Optional) Availability Zone for the instance.
* `group_id` - (Optional) ID of the placement group for the instance. Conflicts with `group_name`.
* `group_name` - (Optional) Name of the placement group for the instance. Conflicts with `group_id`.
* `host_id` - (Optional) ID of the Dedicated Host for the instance.
* `host_resource_group_arn` - (Optional) ARN of the Host Resource Group in which to launch instances.
* `partition_number` - (Optional) Number of the partition the instance should launch in. Valid only if the placement group strategy is set to partition.
* `spread_domain` - (Optional) Reserved for future use.
* `tenancy` - (Optional) Tenancy of the instance (if the instance is running in a VPC). Can be `default`, `dedicated`, or `host`.

### `private_dns_name_options` Block

* `enable_resource_name_dns_a_record` - (Optional) Whether to respond to DNS queries for instance hostnames with DNS A records.
* `enable_resource_name_dns_aaaa_record` - (Optional) Whether to respond to DNS queries for instance hostnames with DNS AAAA records.
* `hostname_type` - (Optional) Type of hostname for Amazon EC2 instances. For IPv4 only subnets, an instance DNS name must be based on the instance IPv4 address. For IPv6 native subnets, an instance DNS name must be based on the instance ID. For dual-stack subnets, you can specify whether DNS names use the instance IPv4 address or the instance ID. Valid values: `ip-name` and `resource-name`.

### `secondary_interfaces` Block

The [Secondary Interfaces](https://docs.aws.amazon.com/AWSEC2/latest/APIReference/API_LaunchTemplateInstanceSecondaryInterfaceSpecificationRequest.html) to associate with instances launched from the template.

* `delete_on_termination` - (Optional) Whether the secondary interface is deleted when the instance is terminated. The only supported value is `true`.
* `device_index` - (Optional) Device index for the secondary interface attachment.
* `interface_type` - (Optional) Type of secondary interface. The only supported value is: `secondary`.
* `network_card_index` - (Optional) Index of the network card.
* `private_ip_address_count` - (Optional) Number of private IPv4 addresses to assign to the secondary interface.
* `private_ip_addresses` - (Optional) Private IPv4 addresses to assign to the secondary interface.
* `secondary_subnet_id` - (Optional) ID of the secondary subnet.

### `tag_specifications` Block

Tags to apply to the resources during launch. You can tag instances, volumes, elastic GPUs and spot instance requests. More information can be found in the [EC2 API documentation](https://docs.aws.amazon.com/AWSEC2/latest/APIReference/API_LaunchTemplateTagSpecificationRequest.html).

* `resource_type` - (Optional) Type of resource to tag.
* `tags` - (Optional) Map of tags to assign to the resource.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the launch template.
* `id` - ID of the launch template.
* `latest_version` - Latest version of the launch template.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_launch_template.web
  identity = {
    id = "lt-12345678"
  }
}

resource "aws_launch_template" "web" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `id` (String) Launch Template ID.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Launch Templates using the `id`. For example:

```terraform
import {
  to = aws_launch_template.web
  id = "lt-12345678"
}
```

Using `terraform import`, import Launch Templates using the `id`. For example:

```console
% terraform import aws_launch_template.web lt-12345678
```

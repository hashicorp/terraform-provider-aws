---
subcategory: "VPC (Virtual Private Cloud)"
layout: "aws"
page_title: "AWS: aws_network_interface"
description: |-
  Provides an Elastic network interface (ENI) resource.
---

# Resource: aws_network_interface

Provides an Elastic network interface (ENI) resource.

## Example Usage

```terraform
resource "aws_network_interface" "test" {
  subnet_id       = aws_subnet.public_a.id
  private_ips     = ["10.0.0.50"]
  security_groups = [aws_security_group.web.id]

  attachment {
    instance     = aws_instance.test.id
    device_index = 1
  }
}
```

### Example of Managing Multiple IPs on a Network Interface

By default, private IPs are managed through the `private_ips` and `private_ips_count` arguments which manage IPs as a set of IPs that are configured without regard to order. For a new network interface, the same primary IP address is consistently selected from a given set of addresses, regardless of the order provided. However, modifications of the set of addresses of an existing interface will not alter the current primary IP address unless it has been removed from the set.

In order to manage the private IPs as a sequentially ordered list, configure `private_ip_list_enabled` to `true` and use `private_ip_list` to manage the IPs. This will disable the `private_ips` and `private_ips_count` settings, which must be removed from the config file but are still exported. Note that changing the first address of `private_ip_list`, which is the primary, always requires a new interface.

If you are managing a specific set or list of IPs, instead of just using `private_ips_count`, this is a potential workflow for also leveraging `private_ips_count` to have AWS automatically assign additional IP addresses:

1. Comment out `private_ips`, `private_ip_list`, `private_ip_list_enabled` in your configuration
2. Set the desired `private_ips_count` (count of the number of secondaries, the primary is not included)
3. Apply to assign the extra IPs
4. Remove `private_ips_count` and restore your settings from the first step
5. Add the new IPs to your current settings
6. Apply again to update the stored state

This process can also be used to remove IP addresses in addition to the option of manually removing them. Adding IP addresses in a manually is more difficult because it requires knowledge of which addresses are available.

## Argument Reference

The following arguments are required:

* `subnet_id` - (Required) Subnet ID to create the ENI in.

The following arguments are optional:

* `attachment` - (Optional) Configuration block to define the attachment of the ENI. See [`attachment` Block](#attachment-block) below for more details!
* `connection_tracking_specification` - (Optional) Configures the [connection tracking timeouts](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/security-group-connection-tracking.html#connection-tracking-timeouts) for the network interface. See [`connection_tracking_specification` Block](#connection_tracking_specification-block) below for more details.
* `description` - (Optional) Description for the network interface.
* `ena_srd_specification` - (Optional) Configures ENA Express for the network interface. The ENI must be attached to an instance to configure ENA Express. See [`ena_srd_specification` Block](#ena_srd_specification-block) below for more details.
* `enable_primary_ipv6` - (Optional) Enables assigning a primary IPv6 Global Unicast Address (GUA) to the network interface (ENI) in dual-stack or IPv6-only subnets. This ensures the instance attached to the ENI retains a consistent IPv6 address. Once enabled, the first IPv6 GUA becomes the primary IPv6 address and cannot be disabled. The primary IPv6 address remains assigned until the instance is terminated or the ENI is detached. Enabling and subsequent disabling forces recreation of the ENI.
* `interface_type` - (Optional) Type of network interface to create. Set to `efa` for Elastic Fabric Adapter. Changing `interface_type` will cause the resource to be destroyed and re-created.
* `ipv4_prefix_count` - (Optional) Number of IPv4 prefixes that AWS automatically assigns to the network interface.
* `ipv4_prefixes` - (Optional) One or more IPv4 prefixes assigned to the network interface.
* `ipv6_address_count` - (Optional) Number of IPv6 addresses to assign to a network interface. You can't use this option if specifying specific `ipv6_addresses`. If your subnet has the AssignIpv6AddressOnCreation attribute set to `true`, you can specify `0` to override this setting.
* `ipv6_address_list` - (Optional) List of private IPs to assign to the ENI in sequential order.
* `ipv6_address_list_enabled` - (Optional) Whether `ipv6_address_list` is allowed and controls the IPs to assign to the ENI and `ipv6_addresses` and `ipv6_address_count` become read-only. Default is `false`.
* `ipv6_addresses` - (Optional) One or more specific IPv6 addresses from the IPv6 CIDR block range of your subnet. Addresses are assigned without regard to order. You can't use this option if you're specifying `ipv6_address_count`.
* `ipv6_prefix_count` - (Optional) Number of IPv6 prefixes that AWS automatically assigns to the network interface.
* `ipv6_prefixes` - (Optional) One or more IPv6 prefixes assigned to the network interface.
* `private_ip` - (Optional) Primary private IP address of the network interface within the subnet.
* `private_ip_list` - (Optional) List of private IPs to assign to the ENI in sequential order. Requires setting `private_ip_list_enabled` to `true`.
* `private_ip_list_enabled` - (Optional) Whether `private_ip_list` is allowed and controls the IPs to assign to the ENI and `private_ips` and `private_ips_count` become read-only. Default is `false`.
* `private_ips` - (Optional) List of private IPs to assign to the ENI without regard to order.
* `private_ips_count` - (Optional) Number of secondary private IPs to assign to the ENI. The total number of private IPs will be 1 + `private_ips_count`, as a primary private IP will be assigned to an ENI by default.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `security_groups` - (Optional) List of security group IDs to assign to the ENI.
* `source_dest_check` - (Optional) Whether to enable source destination checking for the ENI. Default true.
* `tags` - (Optional) Map of tags to assign to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

### `attachment` Block

The `attachment` block supports the following:

* `device_index` - (Required) Integer to define the devices index.
* `instance` - (Required) ID of the instance to attach to.
* `network_card_index` - (Optional) Index of the network card. Specify a value greater than 0 when using multiple network cards, which are supported by [some instance types](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/using-eni.html#network-cards). The default is 0.

### `connection_tracking_specification` Block

Removing this block, or an argument within it, does not reset the corresponding timeout to its default value.

* `tcp_established_timeout` - (Optional) Timeout (in seconds) for idle TCP connections in an established state. Min: 60 seconds. Max: 432000 seconds (5 days). Recommended: Less than 432000 seconds.
* `udp_stream_timeout` - (Optional) Timeout (in seconds) for idle UDP flows classified as streams which have seen more than one request-response transaction. Min: 60 seconds. Max: 180 seconds (3 minutes). Default: 180 seconds.
* `udp_timeout` - (Optional) Timeout (in seconds) for idle UDP flows that have seen traffic only in a single direction or a single request-response transaction. Min: 30 seconds. Max: 60 seconds. Default: 30 seconds.

### `ena_srd_specification` Block

Configures [ENA Express](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ena-express.html) which uses AWS Scalable Reliable Datagram (SRD) technology to increase the maximum bandwidth used per stream and minimize tail latency of network traffic between EC2 instances. The ENI must be attached to an instance to configure ENA Express.

* `ena_srd_enabled` - (Optional) Whether ENA Express is enabled for the network interface.
* `ena_srd_udp_specification` - (Optional) Configures ENA Express for UDP network traffic. See [`ena_srd_udp_specification` Block](#ena_srd_udp_specification-block) below for more details.

### `ena_srd_udp_specification` Block

* `ena_srd_udp_enabled` - (Optional) Whether UDP traffic uses ENA Express. Requires `ena_srd_enabled` to be `true`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the network interface.
* `id` - ID of the network interface.
* `mac_address` - MAC address of the network interface.
* `outpost_arn` - ARN of the Outpost.
* `owner_id` - AWS account ID of the owner of the network interface.
* `private_dns_name` - Private DNS name of the network interface (IPv4).
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

### `attachment` Block

* `attachment_id` - ID of the network interface attachment.

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_network_interface.example
  identity = {
    id = "eni-e5aa89a3"
  }
}

resource "aws_network_interface" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `id` (String) ID of the network interface.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Network Interfaces using the `id`. For example:

```terraform
import {
  to = aws_network_interface.test
  id = "eni-e5aa89a3"
}
```

Using `terraform import`, import Network Interfaces using the `id`. For example:

```console
% terraform import aws_network_interface.test eni-e5aa89a3
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `ec2:DescribeNetworkInterfaces`
- `ec2:DescribeTags`

### Write (`apply`)

- `ec2:AssignIpv6Addresses`
- `ec2:AssignPrivateIpAddresses`
- `ec2:AttachNetworkInterface`
- `ec2:CreateNetworkInterface`
- `ec2:CreateTags`
- `ec2:DeleteNetworkInterface`
- `ec2:DeleteTags`
- `ec2:DescribeNetworkInterfaces`
- `ec2:DescribeTags`
- `ec2:DetachNetworkInterface`
- `ec2:ModifyNetworkInterfaceAttribute`
- `ec2:UnassignIpv6Addresses`
- `ec2:UnassignPrivateIpAddresses`

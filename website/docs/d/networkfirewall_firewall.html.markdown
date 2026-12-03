---
subcategory: "Network Firewall"
layout: "aws"
page_title: "AWS: aws_networkfirewall_firewall"
description: |-
  Retrieve information about an AWS Network Firewall Firewall resource.
---

# Data Source: aws_networkfirewall_firewall

Retrieve information about a firewall.

## Example Usage

### Find firewall policy by ARN

```terraform
data "aws_networkfirewall_firewall" "example" {
  arn = aws_networkfirewall_firewall.arn
}
```

### Find firewall policy by Name

```terraform
data "aws_networkfirewall_firewall" "example" {
  name = "Test"
}
```

### Find firewall policy by ARN and Name

```terraform
data "aws_networkfirewall_firewall" "example" {
  arn  = aws_networkfirewall_firewall.arn
  name = "Test"
}
```

### Find an internet gateway firewall by VPC

AWS Network Security Manager creates and manages internet gateway firewalls. Each one is named after the ID of the VPC it protects.

```terraform
data "aws_networkfirewall_firewall" "example" {
  name          = aws_vpc.example.id
  firewall_type = "IGW_FIREWALL"
}
```

## Argument Reference

This data source supports the following arguments:

* `arn` - (Optional) ARN of the firewall. One or more of `arn` and `name` is required.
* `firewall_type` - (Optional) Type of the firewall. Valid values: `FIREWALL`, `IGW_FIREWALL`. Set to `IGW_FIREWALL` to look up an internet gateway firewall by `name` or `arn`. When `arn` is supplied, the type must match its resource type. Defaults to `FIREWALL`.
* `name` - (Optional) Descriptive name of the firewall. One or more of `arn` and `name` is required.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).

## Attribute Reference

This data source exports the following attributes in addition to the arguments above:

* `availability_zone_change_protection` - Whether the firewall is protected against changes to its Availability Zone configuration.
* `availability_zone_mapping` - Set of Availability Zones where the firewall endpoints are created for a transit gateway-attached firewall.
    * `availability_zone_id` - ID of the Availability Zone where the firewall endpoint is located.
* `delete_protection` - Whether the firewall is protected against deletion.
* `description` - Description of the firewall.
* `enabled_analysis_types` - Set of types for which to collect analysis metrics.
* `encryption_configuration` - KMS encryption settings for the firewall.
    * `key_id` - ID of the KMS customer managed key.
    * `type` - Type of the KMS key used by the firewall.
* `firewall_policy_arn` - ARN of the VPC Firewall policy.
* `firewall_policy_change_protection` - Whether the firewall is protected against a change to the firewall policy association.
* `firewall_status` - Nested list of information about the current status of the firewall.
    * `capacity_usage_summary` - Aggregated count of all resources used by reference sets in a firewall.
        * `cidrs` - Capacity usage of CIDR blocks used by IP set references in a firewall.
            * `available_cidr_count` - Available number of CIDR blocks available for use by the IP set references in a firewall.
            * `ip_set_references` - List of IP set references used by a firewall.
                * `resolved_cidr_count` - Total number of CIDR blocks used by the IP set references in a firewall.
            * `utilized_cidr_count` - Number of CIDR blocks used by the IP set references in a firewall.
    * `configuration_sync_state_summary` - Summary of sync states for all availability zones in which the firewall is configured.
    * `status` - Current status of the firewall.
    * `sync_states` - Set of subnets configured for use by the firewall.
        * `attachment` - Nested list describing the attachment status of the firewall's association with a single VPC subnet.
            * `dns_name` - Proxy hostname of a NAT/Proxy firewall in the Availability Zone.
            * `endpoint_id` - Identifier of the firewall endpoint that AWS Network Firewall has instantiated in the subnet. You use this to identify the firewall endpoint in the VPC route tables, when you redirect the VPC traffic through the endpoint.
            * `status` - Current status of the firewall endpoint instantiation in the subnet.
            * `status_message` - Reason for the error or failure and how to resolve it. A FAILED status indicates a non-recoverable state, and an ERROR status indicates an issue that you can fix.
            * `subnet_id` - Unique identifier of the subnet that you've specified to be used for a firewall endpoint.
        * `availability_zone` - Availability Zone where the subnet is configured.
        * `nat_gateway_attachment` - Nested list of the NAT gateways that Network Firewall created for a NAT/Proxy firewall in the Availability Zone.
            * `nat_gateway_id` - ID of the NAT gateway.
            * `status` - Status of the NAT gateway attachment.
            * `status_message` - Reason that Network Firewall couldn't create or attach the NAT gateway, if it couldn't.
    * `transit_gateway_attachment_sync_states` - Set of transit gateway configured for use by the firewall.
        * `attachment_id` - Unique identifier of the transit gateway attachment.
        * `status_message` - Message providing additional information about the current status.
        * `transit_gateway_attachment_status` - Current status of the transit gateway attachment.
* `id` - ARN that identifies the firewall.
* `igw_firewall_configuration` - Internet gateway firewall settings. Only set for internet gateway firewalls.
    * `enforcement_mode` - How the internet gateway firewall enforces its rules. `POLICY_CONTROLLED` means the firewall policy that AWS Network Security Manager associates with the firewall sets the enforcement mode.
* `nat_gateway_create_mapping` - List of the NAT gateways attached to a NAT/Proxy firewall, one for each Availability Zone. Network Firewall doesn't return the mappings, so Terraform reads them from the NAT gateways, which requires the `ec2:DescribeNatGateways` permission.
    * `allocation_ids` - Allocation IDs of the Elastic IP addresses associated with the NAT gateway, primary address first.
    * `private_ips` - Private IPv4 addresses of the NAT gateway, primary address first.
    * `subnet_id` - ID of the subnet that the NAT gateway is in.
* `proxy_settings` - Proxy settings of a NAT/Proxy firewall.
    * `certificate_arn` - ARN of the ACM certificate that the HTTPS proxy listener presents to clients.
    * `domain_name` - Custom domain name that clients use to reach the proxy.
    * `listener_property` - Set of proxy listeners.
        * `port` - Port that the listener uses.
        * `type` - Type of traffic that the listener handles.
* `subnet_change_protection` - Whether the firewall is protected against changes to the subnet associations.
* `subnet_mapping` - Set of configuration blocks describing the public subnets. Each subnet must belong to a different Availability Zone in the VPC. AWS Network Firewall creates a firewall endpoint in each subnet.
    * `subnet_id` - Unique identifier for the subnet.
* `tags` - Map of resource tags to associate with the resource. If configured with a provider [`default_tags` configuration block](/docs/providers/aws/index.html#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.
* `transit_gateway_id` - Unique identifier of the transit gateway associated with this firewall.
* `transit_gateway_owner_account_id` - AWS account ID that owns the transit gateway.
* `transparent_filtering_nat_scope` - How a NAT/Proxy firewall handles traffic that isn't sent to its proxy listener.
* `update_token` - String token used when updating a firewall.
* `vpc_id` - Unique identifier of the VPC where AWS Network Firewall should create the firewall.

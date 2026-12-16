---
subcategory: "VPN (Site-to-Site)"
layout: "aws"
page_title: "AWS: aws_vpn_connection"
description: |-
  Fetches details of a Site-to-Site VPN connection. A Site-to-Site VPN connection is an Internet Protocol security (IPsec) VPN connection between a VPC and an on-premises network.
---

# Data Source: aws_vpn_connection

Fetches details of a Site-to-Site VPN connection. A Site-to-Site VPN connection is an IP security (IPsec) VPN connection between a VPC and an on-premises network.

## Example Usage

### Basic Usage

```terraform
data "aws_vpn_connection" "example" {
  filter {
    name   = "customer-gateway-id"
    values = ["cgw-1234567890"]
  }
}

output "vpn_connection_id" {
  value = data.aws_vpn_connection.example.vpn_connection_id
}
```

### Find by VPN Connection ID

```terraform
data "aws_vpn_connection" "example" {
  vpn_connection_id = "vpn-abcd1234567890"
}

output "gateway_association_state" {
  value = data.aws_vpn_connection.example.gateway_association_state
}
```

## Argument Reference

This data source supports the following arguments:

* `filter` - (Optional) Configuration block(s) for filtering. Detailed below.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `vpn_connection_id` - (Optional) Identifier of the EC2 VPN Connection.

### `filter` Block

The `filter` configuration block supports the following arguments:

* `name` - (Required) Name of the filter field. Valid values can be found in the [EC2 `DescribeVPNConnections` API Reference](https://docs.aws.amazon.com/AWSEC2/latest/APIReference/API_DescribeVpnConnections.html).
* `values` - (Required) Set of values that are accepted for the given filter field. Results will be selected if any given value matches.

## Attribute Reference

This data source exports the following attributes in addition to the arguments above:

* `category` - Category of the VPN connection. A value of VPN indicates an AWS VPN connection. A value of VPN-Classic indicates an AWS Classic VPN connection.
* `core_network_arn` - ARN of the core network.
* `core_network_attachment_arn` - ARN of the core network attachment.
* `customer_gateway_configuration` - Configuration information for the VPN connection's customer gateway (in the native XML format).
* `customer_gateway_id` - ID of the customer gateway at your end of the VPN connection.
* `gateway_association_state` - Current state of the gateway association.
* `pre_shared_key_arn` - (ARN) of the Secrets Manager secret storing the pre-shared key(s) for the VPN connection.
* `routes` - List of static routes associated with the VPN connection. [See below](#routes-block).
* `state` - Current state of the VPN connection.
* `tags` - Tags associated to the VPN Connection.
* `transit_gateway_id` - ID of a transit gateway associated with the VPN connection.
* `tunnel_options` - List of objects containing the configuration of each VPN tunnel. [See below](#tunnel_options-block).
* `type` - Type of VPN connection. Currently the only supported type is ipsec.1.
* `vgw_telemetries` - List of objects containing information about the VPN tunnel. [See below](#vgw_telemetries-block).
* `vpn_concentrator_id` - ID of a VPN concentrator associated with the VPN connection.
* `vpn_gateway_id` - ID of a virtual private gateway associated with the VPN connection.

### `routes` Block

* `destination_cidr_block` - CIDR block associated with the local subnet of the customer data center.
* `source` - How the routes were provided.
* `state` - Current state of the static route.

### `tunnel_options` Block

The pre-shared key of each tunnel isn't exported. Use `pre_shared_key_arn` to locate it in AWS Secrets Manager.

* `dpd_timeout_action` - Action to take after a dead peer detection (DPD) timeout occurs.
* `dpd_timeout_seconds` - Number of seconds after which a DPD timeout occurs.
* `enable_tunnel_lifecycle_control` - Whether tunnel endpoint lifecycle control is enabled.
* `ike_versions` - IKE versions permitted for the VPN tunnel.
* `log_options` - Options for logging VPN tunnel activity. [See below](#log_options-block).
* `outside_ip_address` - Outside IP address of the VPN tunnel endpoint.
* `phase1_additional_key_exchange` - Additional key exchange rounds (RFC 9370) permitted for phase 1 IKE negotiations. [See below](#phase1_additional_key_exchange-block).
* `phase1_dh_group_numbers` - Diffie-Hellman group numbers permitted for phase 1 IKE negotiations.
* `phase1_encryption_algorithms` - Encryption algorithms permitted for phase 1 IKE negotiations.
* `phase1_integrity_algorithms` - Integrity algorithms permitted for phase 1 IKE negotiations.
* `phase1_lifetime_seconds` - Lifetime for phase 1 of the IKE negotiation, in seconds.
* `phase2_additional_key_exchange` - Additional key exchange rounds (RFC 9370) permitted for phase 2 IKE negotiations. [See below](#phase2_additional_key_exchange-block).
* `phase2_dh_group_numbers` - Diffie-Hellman group numbers permitted for phase 2 IKE negotiations.
* `phase2_encryption_algorithms` - Encryption algorithms permitted for phase 2 IKE negotiations.
* `phase2_integrity_algorithms` - Integrity algorithms permitted for phase 2 IKE negotiations.
* `phase2_lifetime_seconds` - Lifetime for phase 2 of the IKE negotiation, in seconds.
* `rekey_fuzz_percentage` - Percentage of the rekey window, determined by `rekey_margin_time_seconds`, during which the rekey time is randomly selected.
* `rekey_margin_time_seconds` - Margin time, in seconds, before the phase 1 and phase 2 lifetime expires, during which AWS performs an IKE rekey.
* `replay_window_size` - Number of packets in an IKE replay window.
* `startup_action` - Action to take when establishing the VPN tunnel.
* `tunnel_inside_cidr` - Range of inside IPv4 addresses for the VPN tunnel.
* `tunnel_inside_ipv6_cidr` - Range of inside IPv6 addresses for the VPN tunnel.

### `log_options` Block

* `cloudwatch_log_options` - Options for sending VPN tunnel logs to CloudWatch. [See below](#cloudwatch_log_options-block).

### `cloudwatch_log_options` Block

* `bgp_log_enabled` - Whether BGP logging is enabled for the VPN tunnel.
* `bgp_log_group_arn` - ARN of the CloudWatch log group where BGP logs are sent.
* `bgp_log_output_format` - Format of the BGP logs.
* `log_enabled` - Whether logging is enabled for the VPN tunnel.
* `log_group_arn` - ARN of the CloudWatch log group where logs are sent.
* `log_output_format` - Format of the logs.

### `phase1_additional_key_exchange` Block

Disabled rounds aren't exported.

* `key_exchange_methods` - Key exchange method numbers (IANA IKEv2 transform IDs) permitted for the round. ML-KEM methods are `35` (ML-KEM-512), `36` (ML-KEM-768) and `37` (ML-KEM-1024).
* `requirement` - Whether the round is mandatory (`required`) or negotiated only if the customer gateway device supports it (`optional`).
* `round` - Round number.

### `phase2_additional_key_exchange` Block

Disabled rounds aren't exported.

* `key_exchange_methods` - Key exchange method numbers (IANA IKEv2 transform IDs) permitted for the round. ML-KEM methods are `35` (ML-KEM-512), `36` (ML-KEM-768) and `37` (ML-KEM-1024).
* `requirement` - Whether the round is mandatory (`required`) or negotiated only if the customer gateway device supports it (`optional`).
* `round` - Round number.

### `vgw_telemetries` Block

* `accepted_route_count` - Number of accepted routes.
* `last_status_change` - Date and time of the last change in status.
* `outside_ip_address` - IP address of the virtual private gateway tunnel endpoint.
* `status` - Status of the VPN tunnel.
* `status_message` - Information about the status change.

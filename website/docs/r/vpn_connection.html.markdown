---
subcategory: "VPN (Site-to-Site)"
layout: "aws"
page_title: "AWS: aws_vpn_connection"
description: |-
  Manages a Site-to-Site VPN connection. A Site-to-Site VPN connection is an Internet Protocol security (IPsec) VPN connection between a VPC and an on-premises network.
---

# Resource: aws_vpn_connection

Manages a Site-to-Site VPN connection. A Site-to-Site VPN connection is an IP security (IPsec) VPN connection between a VPC and an on-premises network.
Any new Site-to-Site VPN connection that you create is an [AWS VPN connection](https://docs.aws.amazon.com/vpn/latest/s2svpn/vpn-categories.html).

~> **Note:** All arguments including `tunnel1_preshared_key` and `tunnel2_preshared_key` will be stored in the raw state as plain-text.
[Read more about sensitive data in state](https://www.terraform.io/docs/state/sensitive-data.html).

~> **Note:** The CIDR blocks in the arguments `tunnel1_inside_cidr` and `tunnel2_inside_cidr` must have a prefix of /30 and be a part of a specific range.
[Read more about this in the AWS documentation](https://docs.aws.amazon.com/AWSEC2/latest/APIReference/API_VpnTunnelOptionsSpecification.html).

## Example Usage

### EC2 Transit Gateway

```terraform
resource "aws_ec2_transit_gateway" "example" {}

resource "aws_customer_gateway" "example" {
  bgp_asn    = 65000
  ip_address = "172.0.0.1"
  type       = "ipsec.1"
}

resource "aws_vpn_connection" "example" {
  customer_gateway_id = aws_customer_gateway.example.id
  transit_gateway_id  = aws_ec2_transit_gateway.example.id
  type                = aws_customer_gateway.example.type
}
```

### Virtual Private Gateway

```terraform
resource "aws_vpc" "vpc" {
  cidr_block = "10.0.0.0/16"
}

resource "aws_vpn_gateway" "vpn_gateway" {
  vpc_id = aws_vpc.vpc.id
}

resource "aws_customer_gateway" "customer_gateway" {
  bgp_asn    = 65000
  ip_address = "172.0.0.1"
  type       = "ipsec.1"
}

resource "aws_vpn_connection" "main" {
  vpn_gateway_id      = aws_vpn_gateway.vpn_gateway.id
  customer_gateway_id = aws_customer_gateway.customer_gateway.id
  type                = "ipsec.1"
  static_routes_only  = true
}
```

### AWS Site to Site Private VPN

```terraform
resource "aws_dx_gateway" "example" {
  name            = "terraform_ipsec_vpn_example"
  amazon_side_asn = "64512"
}

resource "aws_ec2_transit_gateway" "example" {
  amazon_side_asn = "64513"
  description     = "terraform_ipsec_vpn_example"
  transit_gateway_cidr_blocks = [
    "10.0.0.0/24",
  ]
}

resource "aws_customer_gateway" "example" {
  bgp_asn    = 64514
  ip_address = "10.0.0.1"
  type       = "ipsec.1"

  tags = {
    Name = "terraform_ipsec_vpn_example"
  }
}

resource "aws_dx_gateway_association" "example" {
  dx_gateway_id         = aws_dx_gateway.example.id
  associated_gateway_id = aws_ec2_transit_gateway.example.id

  allowed_prefixes = [
    "10.0.0.0/8",
  ]
}

data "aws_ec2_transit_gateway_dx_gateway_attachment" "example" {
  transit_gateway_id = aws_ec2_transit_gateway.example.id
  dx_gateway_id      = aws_dx_gateway.example.id

  depends_on = [
    aws_dx_gateway_association.example
  ]
}

resource "aws_vpn_connection" "example" {
  customer_gateway_id                     = aws_customer_gateway.example.id
  outside_ip_address_type                 = "PrivateIpv4"
  transit_gateway_id                      = aws_ec2_transit_gateway.example.id
  transport_transit_gateway_attachment_id = data.aws_ec2_transit_gateway_dx_gateway_attachment.example.id
  type                                    = "ipsec.1"

  tags = {
    Name = "terraform_ipsec_vpn_example"
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `customer_gateway_id` - (Required) ID of the customer gateway.
* `enable_acceleration` - (Optional, Default `false`) Whether to enable acceleration for the VPN connection. Supports only EC2 Transit Gateway.
* `local_ipv4_network_cidr` - (Optional, Default `0.0.0.0/0`) IPv4 CIDR on the customer gateway (on-premises) side of the VPN connection.
* `local_ipv6_network_cidr` - (Optional, Default `::/0`) IPv6 CIDR on the customer gateway (on-premises) side of the VPN connection.
* `outside_ip_address_type` - (Optional, Default `PublicIpv4`) Type of VPN endpoint, either a public Site-to-Site VPN or a private Site-to-Site VPN over AWS Direct Connect. Valid values are `PublicIpv4 | PrivateIpv4`.
* `preshared_key_storage` - (Optional) Storage mode for the pre-shared key (PSK). Valid values are `Standard` (stored in the Site-to-Site VPN service) or `SecretsManager` (stored in AWS Secrets Manager).
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `remote_ipv4_network_cidr` - (Optional, Default `0.0.0.0/0`) IPv4 CIDR on the AWS side of the VPN connection.
* `remote_ipv6_network_cidr` - (Optional, Default `::/0`) IPv6 CIDR on the AWS side of the VPN connection.
* `static_routes_only` - (Optional, Default `false`) Whether the VPN connection uses static routes exclusively. Static routes must be used for devices that don't support BGP.
* `tags` - (Optional) Tags to apply to the connection. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.
* `transit_gateway_id` - (Optional) ID of the EC2 Transit Gateway.
* `transport_transit_gateway_attachment_id` - (Optional) Attachment ID of the Transit Gateway attachment to Direct Connect Gateway. Required when `outside_ip_address_type` is set to `PrivateIpv4`. The ID is obtained through a data source only.
* `tunnel1_dpd_timeout_action` - (Optional, Default `clear`) Action to take after DPD timeout occurs for the first VPN tunnel. Specify restart to restart the IKE initiation. Specify clear to end the IKE session. Valid values are `clear | none | restart`.
* `tunnel1_dpd_timeout_seconds` - (Optional, Default `30`) Number of seconds after which a DPD timeout occurs for the first VPN tunnel. Valid value is equal or higher than `30`.
* `tunnel1_enable_tunnel_lifecycle_control` - (Optional, Default `false`) Whether to enable the tunnel endpoint lifecycle control feature for the first VPN tunnel. Valid values are `true | false`.
* `tunnel1_ike_versions` - (Optional) IKE versions that are permitted for the first VPN tunnel. Valid values are `ikev1 | ikev2`.
* `tunnel1_inside_cidr` - (Optional) CIDR block of the inside IP addresses for the first VPN tunnel. Valid value is a size /30 CIDR block from the 169.254.0.0/16 range.
* `tunnel1_inside_ipv6_cidr` - (Optional) Range of inside IPv6 addresses for the first VPN tunnel. Supports only EC2 Transit Gateway. Valid value is a size /126 CIDR block from the local fd00::/8 range.
* `tunnel1_log_options` - (Optional) Options for logging VPN tunnel activity. See [`tunnel1_log_options`](#tunnel1_log_options-block) below for more details.
* `tunnel1_phase1_additional_key_exchange` - (Optional) Additional key exchange rounds (RFC 9370) that are permitted for the first VPN tunnel for phase 1 IKE negotiations, after the initial Diffie-Hellman exchange. Supported only with IKEv2. Up to 7 blocks. See [Additional Key Exchange](#tunnel1_phase1_additional_key_exchange-tunnel1_phase2_additional_key_exchange-tunnel2_phase1_additional_key_exchange-and-tunnel2_phase2_additional_key_exchange-block) below for more details.
* `tunnel1_phase1_dh_group_numbers` - (Optional) List of one or more Diffie-Hellman group numbers that are permitted for the first VPN tunnel for phase 1 IKE negotiations. Valid values are ` 2 | 14 | 15 | 16 | 17 | 18 | 19 | 20 | 21 | 22 | 23 | 24`.
* `tunnel1_phase1_encryption_algorithms` - (Optional) List of one or more encryption algorithms that are permitted for the first VPN tunnel for phase 1 IKE negotiations. Valid values are `AES128 | AES256 | AES128-GCM-16 | AES256-GCM-16`.
* `tunnel1_phase1_integrity_algorithms` - (Optional) One or more integrity algorithms that are permitted for the first VPN tunnel for phase 1 IKE negotiations. Valid values are `SHA1 | SHA2-256 | SHA2-384 | SHA2-512`.
* `tunnel1_phase1_lifetime_seconds` - (Optional, Default `28800`) Lifetime for phase 1 of the IKE negotiation for the first VPN tunnel, in seconds. Valid value is between `900` and `28800`.
* `tunnel1_phase2_additional_key_exchange` - (Optional) Additional key exchange rounds (RFC 9370) that are permitted for the first VPN tunnel for phase 2 IKE negotiations, after the initial Diffie-Hellman exchange. Supported only with IKEv2. Up to 7 blocks. See [Additional Key Exchange](#tunnel1_phase1_additional_key_exchange-tunnel1_phase2_additional_key_exchange-tunnel2_phase1_additional_key_exchange-and-tunnel2_phase2_additional_key_exchange-block) below for more details.
* `tunnel1_phase2_dh_group_numbers` - (Optional) List of one or more Diffie-Hellman group numbers that are permitted for the first VPN tunnel for phase 2 IKE negotiations. Valid values are `2 | 5 | 14 | 15 | 16 | 17 | 18 | 19 | 20 | 21 | 22 | 23 | 24`.
* `tunnel1_phase2_encryption_algorithms` - (Optional) List of one or more encryption algorithms that are permitted for the first VPN tunnel for phase 2 IKE negotiations. Valid values are `AES128 | AES256 | AES128-GCM-16 | AES256-GCM-16`.
* `tunnel1_phase2_integrity_algorithms` - (Optional) List of one or more integrity algorithms that are permitted for the first VPN tunnel for phase 2 IKE negotiations. Valid values are `SHA1 | SHA2-256 | SHA2-384 | SHA2-512`.
* `tunnel1_phase2_lifetime_seconds` - (Optional, Default `3600`) Lifetime for phase 2 of the IKE negotiation for the first VPN tunnel, in seconds. Valid value is between `900` and `3600`.
* `tunnel1_preshared_key` - (Optional) Preshared key of the first VPN tunnel. The preshared key must be between 8 and 64 characters in length and cannot start with zero(0). Allowed characters are alphanumeric characters, periods(.) and underscores(_). If `preshared_key_storage` is set to `SecretsManager`, this returns strings indicating the keys are redacted and the actual values are stored in Secrets Manager.
* `tunnel1_rekey_fuzz_percentage` - (Optional, Default `100`) Percentage of the rekey window for the first VPN tunnel (determined by `tunnel1_rekey_margin_time_seconds`) during which the rekey time is randomly selected. Valid value is between `0` and `100`.
* `tunnel1_rekey_margin_time_seconds` - (Optional, Default `540`) Margin time, in seconds, before the phase 2 lifetime expires, during which the AWS side of the first VPN connection performs an IKE rekey. The exact time of the rekey is randomly selected based on the value for `tunnel1_rekey_fuzz_percentage`. Valid value is between `60` and half of `tunnel1_phase2_lifetime_seconds`.
* `tunnel1_replay_window_size` - (Optional, Default `1024`) Number of packets in an IKE replay window for the first VPN tunnel. Valid value is between `64` and `2048`.
* `tunnel1_startup_action` - (Optional, Default `add`) Action to take when the establishing the tunnel for the first VPN connection. By default, your customer gateway device must initiate the IKE negotiation and bring up the tunnel. Specify start for AWS to initiate the IKE negotiation. Valid values are `add | start`.
* `tunnel2_dpd_timeout_action` - (Optional, Default `clear`) Action to take after DPD timeout occurs for the second VPN tunnel. Specify restart to restart the IKE initiation. Specify clear to end the IKE session. Valid values are `clear | none | restart`.
* `tunnel2_dpd_timeout_seconds` - (Optional, Default `30`) Number of seconds after which a DPD timeout occurs for the second VPN tunnel. Valid value is equal or higher than `30`.
* `tunnel2_enable_tunnel_lifecycle_control` - (Optional, Default `false`) Whether to enable the tunnel endpoint lifecycle control feature for the second VPN tunnel. Valid values are `true | false`.
* `tunnel2_ike_versions` - (Optional) IKE versions that are permitted for the second VPN tunnel. Valid values are `ikev1 | ikev2`.
* `tunnel2_inside_cidr` - (Optional) CIDR block of the inside IP addresses for the second VPN tunnel. Valid value is a size /30 CIDR block from the 169.254.0.0/16 range.
* `tunnel2_inside_ipv6_cidr` - (Optional) Range of inside IPv6 addresses for the second VPN tunnel. Supports only EC2 Transit Gateway. Valid value is a size /126 CIDR block from the local fd00::/8 range.
* `tunnel2_log_options` - (Optional) Options for logging VPN tunnel activity. See [`tunnel2_log_options`](#tunnel2_log_options-block) below for more details.
* `tunnel2_phase1_additional_key_exchange` - (Optional) Additional key exchange rounds (RFC 9370) that are permitted for the second VPN tunnel for phase 1 IKE negotiations, after the initial Diffie-Hellman exchange. Supported only with IKEv2. Up to 7 blocks. See [Additional Key Exchange](#tunnel1_phase1_additional_key_exchange-tunnel1_phase2_additional_key_exchange-tunnel2_phase1_additional_key_exchange-and-tunnel2_phase2_additional_key_exchange-block) below for more details.
* `tunnel2_phase1_dh_group_numbers` - (Optional) List of one or more Diffie-Hellman group numbers that are permitted for the second VPN tunnel for phase 1 IKE negotiations. Valid values are ` 2 | 14 | 15 | 16 | 17 | 18 | 19 | 20 | 21 | 22 | 23 | 24`.
* `tunnel2_phase1_encryption_algorithms` - (Optional) List of one or more encryption algorithms that are permitted for the second VPN tunnel for phase 1 IKE negotiations. Valid values are `AES128 | AES256 | AES128-GCM-16 | AES256-GCM-16`.
* `tunnel2_phase1_integrity_algorithms` - (Optional) One or more integrity algorithms that are permitted for the second VPN tunnel for phase 1 IKE negotiations. Valid values are `SHA1 | SHA2-256 | SHA2-384 | SHA2-512`.
* `tunnel2_phase1_lifetime_seconds` - (Optional, Default `28800`) Lifetime for phase 1 of the IKE negotiation for the second VPN tunnel, in seconds. Valid value is between `900` and `28800`.
* `tunnel2_phase2_additional_key_exchange` - (Optional) Additional key exchange rounds (RFC 9370) that are permitted for the second VPN tunnel for phase 2 IKE negotiations, after the initial Diffie-Hellman exchange. Supported only with IKEv2. Up to 7 blocks. See [Additional Key Exchange](#tunnel1_phase1_additional_key_exchange-tunnel1_phase2_additional_key_exchange-tunnel2_phase1_additional_key_exchange-and-tunnel2_phase2_additional_key_exchange-block) below for more details.
* `tunnel2_phase2_dh_group_numbers` - (Optional) List of one or more Diffie-Hellman group numbers that are permitted for the second VPN tunnel for phase 2 IKE negotiations. Valid values are `2 | 5 | 14 | 15 | 16 | 17 | 18 | 19 | 20 | 21 | 22 | 23 | 24`.
* `tunnel2_phase2_encryption_algorithms` - (Optional) List of one or more encryption algorithms that are permitted for the second VPN tunnel for phase 2 IKE negotiations. Valid values are `AES128 | AES256 | AES128-GCM-16 | AES256-GCM-16`.
* `tunnel2_phase2_integrity_algorithms` - (Optional) List of one or more integrity algorithms that are permitted for the second VPN tunnel for phase 2 IKE negotiations. Valid values are `SHA1 | SHA2-256 | SHA2-384 | SHA2-512`.
* `tunnel2_phase2_lifetime_seconds` - (Optional, Default `3600`) Lifetime for phase 2 of the IKE negotiation for the second VPN tunnel, in seconds. Valid value is between `900` and `3600`.
* `tunnel2_preshared_key` - (Optional) Preshared key of the second VPN tunnel. The preshared key must be between 8 and 64 characters in length and cannot start with zero(0). Allowed characters are alphanumeric characters, periods(.) and underscores(_). If `preshared_key_storage` is set to `SecretsManager`, this returns strings indicating the keys are redacted and the actual values are stored in Secrets Manager.
* `tunnel2_rekey_fuzz_percentage` - (Optional, Default `100`) Percentage of the rekey window for the second VPN tunnel (determined by `tunnel2_rekey_margin_time_seconds`) during which the rekey time is randomly selected. Valid value is between `0` and `100`.
* `tunnel2_rekey_margin_time_seconds` - (Optional, Default `540`) Margin time, in seconds, before the phase 2 lifetime expires, during which the AWS side of the second VPN connection performs an IKE rekey. The exact time of the rekey is randomly selected based on the value for `tunnel2_rekey_fuzz_percentage`. Valid value is between `60` and half of `tunnel2_phase2_lifetime_seconds`.
* `tunnel2_replay_window_size` - (Optional, Default `1024`) Number of packets in an IKE replay window for the second VPN tunnel. Valid value is between `64` and `2048`.
* `tunnel2_startup_action` - (Optional, Default `add`) Action to take when the establishing the tunnel for the second VPN connection. By default, your customer gateway device must initiate the IKE negotiation and bring up the tunnel. Specify start for AWS to initiate the IKE negotiation. Valid values are `add | start`.
* `tunnel_bandwidth` - (Optional, Default `standard`) Desired bandwidth specification for the VPN tunnel. Valid values are `standard | large`. `standard` supports up to 1.25 Gbps per tunnel, while `large` supports up to 5 Gbps per tunnel. Not supported when `vpn_gateway_id` is specified, or `enable_acceleration` is `true`. In-place updates are supported in the regions described in the [AWS documentation](https://docs.aws.amazon.com/vpn/latest/s2svpn/modify-vpn-connection-options.html#modify-vpn-connection-options-tunnel-bandwidth). In regions where modifying tunnel bandwidth is not supported, changing this option requires first deleting the resource and then creating a new one.
* `tunnel_inside_ip_version` - (Optional, Default `ipv4`) Indicate whether the VPN tunnels process IPv4 or IPv6 traffic. Valid values are `ipv4 | ipv6`. `ipv6` Supports only EC2 Transit Gateway.
* `type` - (Required) Type of VPN connection. The only type AWS supports at this time is "ipsec.1".
* `vpn_concentrator_id` - (Optional) ID of the VPN concentrator to associate with the VPN connection.
* `vpn_gateway_id` - (Optional) ID of the Virtual Private Gateway.

### `tunnel1_log_options` Block

The `tunnel1_log_options` block supports the following arguments:

* `cloudwatch_log_options` - (Optional) Options for sending VPN tunnel logs to CloudWatch. See [CloudWatch Log Options](#cloudwatch_log_options-block) below for more details.

### `tunnel2_log_options` Block

The `tunnel2_log_options` block supports the following arguments:

* `cloudwatch_log_options` - (Optional) Options for sending VPN tunnel logs to CloudWatch. See [CloudWatch Log Options](#cloudwatch_log_options-block) below for more details.

### `tunnel1_phase1_additional_key_exchange`, `tunnel1_phase2_additional_key_exchange`, `tunnel2_phase1_additional_key_exchange`, and `tunnel2_phase2_additional_key_exchange` Block

The `tunnel1_phase1_additional_key_exchange`, `tunnel1_phase2_additional_key_exchange`, `tunnel2_phase1_additional_key_exchange`, and `tunnel2_phase2_additional_key_exchange` blocks support the following arguments:

* `key_exchange_methods` - (Required) List of one or more key exchange method numbers (IANA IKEv2 transform IDs) that are permitted for this round. The initial Diffie-Hellman exchange and each `required` round must use different methods. ML-KEM methods are `35` (ML-KEM-512), `36` (ML-KEM-768) and `37` (ML-KEM-1024). Valid values are `2 | 5 | 14 | 15 | 16 | 17 | 18 | 19 | 20 | 21 | 22 | 23 | 24 | 35 | 36 | 37`.
* `requirement` - (Optional) Whether the round is mandatory. With `required`, the tunnel isn't established unless the customer gateway device negotiates this round. With `optional`, the round is negotiated only if the customer gateway device supports it. Valid values are `required` and `optional`. The default is `required`.
* `round` - (Required) Round number. Round numbers must be unique within a block set. Removing a block disables its round. Valid values are `1` through `7`.

### `cloudwatch_log_options` Block

The `cloudwatch_log_options` blocks supports the following arguments:

* `bgp_log_enabled` - (Optional) Whether to enable the BGP logging feature. The default is `false`.
* `bgp_log_group_arn` - (Optional) ARN of the CloudWatch log group to send BGP logs to.
* `bgp_log_output_format` - (Optional) Set BGP log format. Default format is JSON. Possible values are: `json` and `text`. The default is `json`.
* `log_enabled` - (Optional) Whether to enable the VPN tunnel logging feature. The default is `false`.
* `log_group_arn` - (Optional) ARN of the CloudWatch log group to send logs to.
* `log_output_format` - (Optional) Set log format. Default format is JSON. Possible values are: `json` and `text`. The default is `json`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the VPN Connection.
* `core_network_arn` - ARN of the core network.
* `core_network_attachment_arn` - ARN of the core network attachment.
* `customer_gateway_configuration` - Configuration information for the VPN connection's customer gateway (in the native XML format).
* `id` - Amazon-assigned ID of the VPN connection.
* `preshared_key_arn` - ARN of the Secrets Manager secret storing the pre-shared key(s) for the VPN connection. Note that even if it returns a valid Secrets Manager ARN, the pre-shared key(s) will not be stored in Secrets Manager unless the `preshared_key_storage` argument is set to `SecretsManager`.
* `routes` - Static routes associated with the VPN connection. Detailed below.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).
* `transit_gateway_attachment_id` - When associated with an EC2 Transit Gateway (`transit_gateway_id` argument), the attachment ID. See also the [`aws_ec2_tag` resource](/docs/providers/aws/r/ec2_tag.html) for tagging the EC2 Transit Gateway VPN Attachment.
* `tunnel1_address` - Public IP address of the first VPN tunnel.
* `tunnel1_bgp_asn` - BGP ASN number of the first VPN tunnel.
* `tunnel1_bgp_holdtime` - BGP holdtime of the first VPN tunnel.
* `tunnel1_cgw_inside_address` - RFC 6890 link-local address of the first VPN tunnel (Customer Gateway Side).
* `tunnel1_vgw_inside_address` - RFC 6890 link-local address of the first VPN tunnel (VPN Gateway Side).
* `tunnel2_address` - Public IP address of the second VPN tunnel.
* `tunnel2_bgp_asn` - BGP ASN number of the second VPN tunnel.
* `tunnel2_bgp_holdtime` - BGP holdtime of the second VPN tunnel.
* `tunnel2_cgw_inside_address` - RFC 6890 link-local address of the second VPN tunnel (Customer Gateway Side).
* `tunnel2_vgw_inside_address` - RFC 6890 link-local address of the second VPN tunnel (VPN Gateway Side).
* `vgw_telemetry` - Telemetry for the VPN tunnels. Detailed below.

### `routes` Block

* `destination_cidr_block` - CIDR block associated with the local subnet of the customer data center.
* `source` - How the routes were provided.
* `state` - Current state of the static route.

### `vgw_telemetry` Block

* `accepted_route_count` - Number of accepted routes.
* `certificate_arn` - ARN of the VPN tunnel endpoint certificate.
* `last_status_change` - Date and time of the last change in status.
* `outside_ip_address` - Internet-routable IP address of the virtual private gateway's outside interface.
* `status` - Status of the VPN tunnel.
* `status_message` - If an error occurs, a description of the error.

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import VPN Connections using the VPN connection `id`. For example:

```terraform
import {
  to = aws_vpn_connection.testvpnconnection
  id = "vpn-40f41529"
}
```

Using `terraform import`, import VPN Connections using the VPN connection `id`. For example:

```console
% terraform import aws_vpn_connection.testvpnconnection vpn-40f41529
```

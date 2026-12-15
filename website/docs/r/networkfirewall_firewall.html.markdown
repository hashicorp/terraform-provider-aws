---
subcategory: "Network Firewall"
layout: "aws"
page_title: "AWS: aws_networkfirewall_firewall"
description: |-
  Provides an AWS Network Firewall Firewall resource.
---

# Resource: aws_networkfirewall_firewall

Provides an AWS Network Firewall Firewall Resource

## Example Usage

```terraform
resource "aws_networkfirewall_firewall" "example" {
  name                   = "example"
  firewall_policy_arn    = aws_networkfirewall_firewall_policy.example.arn
  vpc_id                 = aws_vpc.example.id
  enabled_analysis_types = ["TLS_SNI", "HTTP_HOST"]
  subnet_mapping {
    subnet_id = aws_subnet.example.id
  }

  tags = {
    Tag1 = "Value1"
    Tag2 = "Value2"
  }

  timeouts {
    create = "40m"
    update = "50m"
    delete = "1h"
  }
}
```

### Transit Gateway Attached Firewall

```terraform
data "aws_availability_zones" "example" {
  state = "available"
}

resource "aws_networkfirewall_firewall" "example" {
  name                = "example"
  firewall_policy_arn = aws_networkfirewall_firewall_policy.example.arn
  transit_gateway_id  = aws_ec2_transit_gateway.example.id

  availability_zone_mapping {
    availability_zone_id = data.aws_availability_zones.example.zone_ids[0]
  }

  availability_zone_mapping {
    availability_zone_id = data.aws_availability_zones.example.zone_ids[1]
  }
}
```

### Transit Gateway Attached Firewall (Cross Account)

This example creates a Transit Gateway in one AWS account, shares it with a second AWS account using Resource Access Manager (RAM), creates a Network Firewall attached to the Transit Gateway in the second account, and accepts the attachment in the first account with the [`aws_networkfirewall_firewall_transit_gateway_attachment_accepter` resource](/docs/providers/aws/r/networkfirewall_firewall_transit_gateway_attachment_accepter.html).

~> **Note:** This example requires both AWS accounts to be in the same AWS Organization with [RAM sharing with AWS Organizations enabled](https://docs.aws.amazon.com/ram/latest/userguide/getting-started-sharing.html#getting-started-sharing-orgs). Availability Zone IDs are used rather than names because Availability Zone names can map to different physical locations in each account.

```terraform
provider "aws" {
  # Accepter's (Transit Gateway owner's) credentials.
}

provider "aws" {
  alias = "firewall_owner"

  # Firewall owner's credentials.
}

data "aws_caller_identity" "firewall_owner" {
  provider = aws.firewall_owner
}

data "aws_availability_zones" "available" {
  state = "available"

  filter {
    name   = "opt-in-status"
    values = ["opt-in-not-required"]
  }
}

# Accepter's side: create and share the Transit Gateway.
resource "aws_ec2_transit_gateway" "example" {}

resource "aws_ram_resource_share" "example" {
  name = "example"
}

resource "aws_ram_resource_association" "example" {
  resource_arn       = aws_ec2_transit_gateway.example.arn
  resource_share_arn = aws_ram_resource_share.example.arn
}

resource "aws_ram_principal_association" "example" {
  principal          = data.aws_caller_identity.firewall_owner.account_id
  resource_share_arn = aws_ram_resource_share.example.arn
}

# Firewall owner's side: create the firewall attached to the shared Transit Gateway.
resource "aws_networkfirewall_firewall_policy" "example" {
  provider = aws.firewall_owner

  name = "example"

  firewall_policy {
    stateless_fragment_default_actions = ["aws:drop"]
    stateless_default_actions          = ["aws:pass"]
  }
}

resource "aws_networkfirewall_firewall" "example" {
  provider = aws.firewall_owner

  name                = "example"
  firewall_policy_arn = aws_networkfirewall_firewall_policy.example.arn
  transit_gateway_id  = aws_ec2_transit_gateway.example.id

  availability_zone_mapping {
    availability_zone_id = data.aws_availability_zones.available.zone_ids[0]
  }

  # The Transit Gateway must be shared before the firewall can be attached.
  depends_on = [
    aws_ram_principal_association.example,
    aws_ram_resource_association.example,
  ]
}

# Accepter's side: accept the attachment.
resource "aws_networkfirewall_firewall_transit_gateway_attachment_accepter" "example" {
  transit_gateway_attachment_id = aws_networkfirewall_firewall.example.firewall_status[0].transit_gateway_attachment_sync_states[0].attachment_id
}
```

## Argument Reference

This resource supports the following arguments:

* `availability_zone_change_protection` - (Optional) Whether the firewall is protected against changes to its Availability Zone configuration. When set to `true`, you must first disable this protection before adding or removing Availability Zones.
* `availability_zone_mapping` - (Optional) Required when creating a transit gateway-attached firewall. Set of configuration blocks describing the Availability Zones where you want to create firewall endpoints for a transit gateway-attached firewall.
* `delete_protection` - (Optional) Whether the firewall is protected against deletion. Use this setting to protect against accidentally deleting a firewall that is in use. Defaults to `false`.
* `description` - (Optional) Friendly description of the firewall.
* `enabled_analysis_types` - (Optional) Set of types for which to collect analysis metrics. See [Reporting on network traffic in Network Firewall](https://docs.aws.amazon.com/network-firewall/latest/developerguide/reporting.html) for details on how to use the data. Valid values: `TLS_SNI`, `HTTP_HOST`. Defaults to `[]`.
* `encryption_configuration` - (Optional) KMS encryption configuration settings. See [`encryption_configuration` Block](#encryption_configuration-block) below for details.
* `firewall_policy_arn` - (Required) ARN of the VPC Firewall policy.
* `firewall_policy_change_protection` - (Optional) Whether the firewall is protected against a change to the firewall policy association. Use this setting to protect against accidentally modifying the firewall policy for a firewall that is in use. Defaults to `false`.
* `name` - (Required, Forces new resource) Friendly name of the firewall.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `subnet_change_protection` - (Optional) Whether the firewall is protected against changes to the subnet associations. Use this setting to protect against accidentally modifying the subnet associations for a firewall that is in use. Defaults to `false`.
* `subnet_mapping` - (Optional) Required when creating a VPC attached firewall. Set of configuration blocks describing the public subnets. Each subnet must belong to a different Availability Zone in the VPC. AWS Network Firewall creates a firewall endpoint in each subnet. See [`subnet_mapping` Block](#subnet_mapping-block) below for details.
* `tags` - (Optional) Map of resource tags to associate with the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.
* `transit_gateway_id` - (Optional, Forces new resource). Required when creating a transit gateway-attached firewall. The unique identifier of the transit gateway to attach to this firewall. You can provide either a transit gateway from your account or one that has been shared with you through AWS Resource Access Manager
* `vpc_id` - (Optional, Forces new resource)  Required when creating a VPC attached firewall. The unique identifier of the VPC where AWS Network Firewall should create the firewall.

### `availability_zone_mapping` Block

The `availability_zone_mapping` block supports the following arguments:

* `availability_zone_id` - (Required) ID of the Availability Zone where the firewall endpoint is located.

### `encryption_configuration` Block

`encryption_configuration` settings for customer managed KMS keys. Remove this block to use the default AWS-managed KMS encryption (rather than setting `type` to `AWS_OWNED_KMS_KEY`).

* `key_id` - (Optional) ID of the customer managed key. You can use any of the [key identifiers](https://docs.aws.amazon.com/kms/latest/developerguide/concepts.html#key-id) that KMS supports, unless you're using a key that's managed by another account. If you're using a key managed by another account, then specify the key ARN.
* `type` - (Required) Type of AWS KMS key to use for encryption of your Network Firewall resources. Valid values are `CUSTOMER_KMS` and `AWS_OWNED_KMS_KEY`.

### `subnet_mapping` Block

The `subnet_mapping` block supports the following arguments:

* `ip_address_type` - (Optional) Subnet's IP address type. Valid values: `"DUALSTACK"`, `"IPV4"`.
* `subnet_id` - (Required) Unique identifier for the subnet.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN that identifies the firewall.
* `context_store_id` - ID of the Network Manager [context store](https://docs.aws.amazon.com/network-manager/latest/tgwnm/context-stores.html) that the firewall reads resource context from. Set after Network Firewall discovers the context store associated with the firewall's transit gateway, for example with `aws_networkmanager_context_store_association`. The store owner account needs the `NetworkFirewallContextStoreReadOnly` IAM role (see [Setting up context-aware rules](https://docs.aws.amazon.com/network-firewall/latest/developerguide/context-aware-rules-setup.html)).
* `context_store_owner_account_id` - AWS account ID that owns the context store.
* `firewall_status` - Nested list of information about the current status of the firewall.
    * `context_store_sync_state` - Status of the firewall's sync with its context store. May be empty even when the firewall has discovered a context store.
        * `status_message` - Message providing additional information about the sync status.
        * `sync_status` - Sync status. Valid values: `SYNCING`, `PARTIALLY_RESOLVED`, `FULLY_RESOLVED`, `SYNC_FAILED`, `UNRESOLVED`. See [Context store sync state](https://docs.aws.amazon.com/network-firewall/latest/developerguide/troubleshooting-context-aware-rules.html#troubleshoot-context-sync-state).
    * `sync_states` - Set of subnets configured for use by the firewall.
        * `attachment` - Nested list describing the attachment status of the firewall's association with a single VPC subnet.
            * `endpoint_id` - Identifier of the firewall endpoint that AWS Network Firewall has instantiated in the subnet. You use this to identify the firewall endpoint in the VPC route tables, when you redirect the VPC traffic through the endpoint.
            * `subnet_id` - Unique identifier of the subnet that you've specified to be used for a firewall endpoint.
        * `availability_zone` - Availability Zone where the subnet is configured.
    * `transit_gateway_attachment_sync_states` - Set of transit gateway configured for use by the firewall.
        * `attachment_id` - Unique identifier of the transit gateway attachment.
* `id` - ARN that identifies the firewall.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).
* `transit_gateway_owner_account_id` - AWS account ID that owns the transit gateway.
* `update_token` - String token used when updating a firewall.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

- `create` - (Default `60m`)
- `update` - (Default `60m`)
- `delete` - (Default `60m`)

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Network Firewall Firewalls using their `arn`. For example:

```terraform
import {
  to = aws_networkfirewall_firewall.example
  id = "arn:aws:network-firewall:us-west-1:123456789012:firewall/example"
}
```

Using `terraform import`, import Network Firewall Firewalls using their `arn`. For example:

```console
% terraform import aws_networkfirewall_firewall.example arn:aws:network-firewall:us-west-1:123456789012:firewall/example
```

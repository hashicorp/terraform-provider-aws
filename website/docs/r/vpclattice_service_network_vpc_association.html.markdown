---
subcategory: "VPC Lattice"
layout: "aws"
page_title: "AWS: aws_vpclattice_service_network_vpc_association"
description: |-
  Terraform resource for managing an AWS VPC Lattice Service Network VPC Association.
---

# Resource: aws_vpclattice_service_network_vpc_association

Terraform resource for managing an AWS VPC Lattice Service Network VPC Association.

## Example Usage

### Basic Usage

```terraform
resource "aws_vpclattice_service_network_vpc_association" "example" {
  vpc_identifier             = aws_vpc.example.id
  service_network_identifier = aws_vpclattice_service_network.example.id
  security_group_ids         = [aws_security_group.example.id]
}
```

## Argument Reference

This resource supports the following arguments:

* `dns_options` - (Optional) Configuration block for DNS option. See [`dns_options` block](#dns_options-block) below for details.
* `private_dns_enabled` - (Optional) Boolean to indicate whether to enable private DNS for the VPC association. Defaults to `false`.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `security_group_ids` - (Optional) IDs of the security groups.
* `service_network_identifier` - (Required) ID or Amazon Resource Identifier (ARN) of the service network. You must use the ARN if the resources specified in the operation are in different accounts.
* `tags` - (Optional) Key-value mapping of resource tags. If configured with a provider [`default_tags` configuration block](/docs/providers/aws/index.html#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.
* `vpc_identifier` - (Required) ID of the VPC.

~> **NOTE:** When `private_dns_enabled` or `dns_options` is updated in place, the new settings apply only to resource configurations connected to the service network after the update. Resource configurations that are already connected keep their existing DNS records until they are reconnected, either by re-creating this VPC association or by the service network owner removing and re-adding the resource configuration (re-creating the [service network resource association](/docs/providers/aws/r/vpclattice_service_network_resource_association.html)). Re-creating the resource association briefly interrupts access to that resource configuration from every VPC connected to the service network.

### `dns_options` Block

The `dns_options` configuration block supports the following arguments:

* `private_dns_preference` - (Optional) Preference for which private domains have a private hosted zone created for and associated with the specified VPC. Only supported when `private_dns_enabled` is `true`. Valid Values are `VERIFIED_DOMAINS_ONLY`, `ALL_DOMAINS`, `VERIFIED_DOMAINS_AND_SPECIFIED_DOMAINS` and `SPECIFIED_DOMAINS_ONLY`.
* `private_dns_specified_domains` - (Optional) Private domains to create private hosted zones for and associate with the specified VPC. Only supported when `private_dns_enabled` is `true` and `private_dns_preference` is `VERIFIED_DOMAINS_AND_SPECIFIED_DOMAINS` or `SPECIFIED_DOMAINS_ONLY`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the Association.
* `created_by` - Account that created the association.
* `id` - ID of the association.
* `status` - Operations status. Valid Values are CREATE_IN_PROGRESS | ACTIVE | DELETE_IN_PROGRESS | CREATE_FAILED | DELETE_FAILED
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](/docs/providers/aws/index.html#default_tags-configuration-block).

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `5m`)
* `update` - (Default `5m`)
* `delete` - (Default `5m`)

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import VPC Lattice Service Network VPC Association using the `id`. For example:

```terraform
import {
  to = aws_vpclattice_service_network_vpc_association.example
  id = "snsa-05e2474658a88f6ba"
}
```

Using `terraform import`, import VPC Lattice Service Network VPC Association using the `id`. For example:

```console
% terraform import aws_vpclattice_service_network_vpc_association.example snsa-05e2474658a88f6ba
```

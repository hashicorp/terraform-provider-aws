---
subcategory: "VPC Lattice"
layout: "aws"
page_title: "AWS: aws_vpclattice_service_network_resource_association"
description: |-
  Terraform resource for managing an AWS VPC Lattice Service Network Resource Association.
---
# Resource: aws_vpclattice_service_network_resource_association

Terraform resource for managing an AWS VPC Lattice Service Network Resource Association.

## Example Usage

### Basic Usage

```terraform
resource "aws_vpclattice_service_network_resource_association" "example" {
  resource_configuration_identifier = aws_vpclattice_resource_configuration.example.id
  service_network_identifier        = aws_vpclattice_service_network.example.id

  tags = {
    Name = "Example"
  }
}
```

## Argument Reference

The following arguments are required:

* `resource_configuration_identifier` - (Required) Identifier of Resource Configuration to associate to the Service Network.
* `service_network_identifier` - (Required) Identifier of the Service Network to associate the Resource to.

The following arguments are optional:

* `private_dns_enabled` - (Optional) Boolean indicating whether private DNS is enabled for the service network resource association. Defaults to `false`. When set to `true`, the resource configuration identified by `resource_configuration_identifier` must have a custom domain name or a group domain for private DNS.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Map of tags assigned to the resource. If configured with a provider [`default_tags` configuration block](/docs/providers/aws/index.html#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level. If configured with a provider [`default_tags` configuration block](/docs/providers/aws/index.html#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the Service Network Resource Association.
* `dns_entry` - DNS entry of the association in the service network.
* `id` - ID of the association.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

### `dns_entry` Block

The `dns_entry` block exports the following attributes:

* `domain_name` - Domain name of the association in the service network.
* `hosted_zone_id` - ID of the hosted zone containing the domain name.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `10m`)
* `delete` - (Default `10m`)

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import VPC Lattice Service Network Resource Association using the `id`. For example:

```terraform
import {
  to = aws_vpclattice_service_network_resource_association.example
  id = "snra-1234567890abcef12"
}
```

Using `terraform import`, import VPC Lattice Service Network Resource Association using the `id`. For example:

```console
% terraform import aws_vpclattice_service_network_resource_association.example snra-1234567890abcef12
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `vpc-lattice:GetServiceNetworkResourceAssociation`
- `vpc-lattice:ListTagsForResource`

### Write (`apply`)

- `vpc-lattice:AssociateViaAWSService`
- `vpc-lattice:AssociateViaAWSService-EventsAndStates`
- `vpc-lattice:CreateServiceNetworkResourceAssociation`
- `vpc-lattice:DeleteServiceNetworkResourceAssociation`
- `vpc-lattice:GetServiceNetworkResourceAssociation`
- `vpc-lattice:ListTagsForResource`
- `vpc-lattice:TagResource`
- `vpc-lattice:UntagResource`

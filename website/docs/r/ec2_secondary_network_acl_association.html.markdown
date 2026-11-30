---
subcategory: "EC2 (Elastic Compute Cloud)"
layout: "aws"
page_title: "AWS: aws_ec2_secondary_network_acl_association"
description: |-
  Provides an EC2 Secondary Network ACL Association resource.
---

# Resource: aws_ec2_secondary_network_acl_association

Provides an EC2 Secondary Network ACL Association resource.

Associates a secondary network ACL with a secondary subnet.

## Example Usage

```terraform
resource "aws_ec2_secondary_network_acl_association" "example" {
  secondary_network_acl_id = aws_ec2_secondary_network_acl.example.id
  secondary_subnet_id     = aws_ec2_secondary_subnet.example.id
}

resource "aws_ec2_secondary_network_acl" "example" {
  secondary_network_id = aws_ec2_secondary_network.example.id
  address_type         = "ipv4"
}

resource "aws_ec2_secondary_subnet" "example" {
  secondary_network_id = aws_ec2_secondary_network.example.id
  ipv4_cidr_block      = "10.0.0.0/28"
  availability_zone_id = "use1-az6"
}

resource "aws_ec2_secondary_network" "example" {
  network_type         = "virtual-edge"
  availability_zone_id = "use1-az6"
  vlan_mode            = "access"
  default_native_vlan  = 1
}
```

## Argument Reference

This resource supports the following arguments:

* `secondary_network_acl_id` - (Required) ID of the secondary network ACL. Changing this forces a new resource to be created.
* `secondary_subnet_id` - (Required) ID of the secondary subnet to associate with the ACL. Changing this forces a new resource to be created.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) A map of tags to assign to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the resource.
* `availability_zone` - Availability Zone of the resource.
* `availability_zone_id` - ID of the Availability Zone of the resource.
* `id` - ID of the resource.
* `owner_id` - ID of the AWS account that owns the resource.
* `state` - State of the resource.
* `tags_all` - A map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `30m`)
* `delete` - (Default `30m`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_ec2_secondary_network_acl_association.example
  identity = {
    id = "snacl-assoc-0123456789abcdef0"
  }
}

resource "aws_ec2_secondary_network_acl_association" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `id` - (String) ID of the resource.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import EC2 Secondary Network ACL Association using the ID. For example:

```terraform
import {
  to = aws_ec2_secondary_network_acl_association.example
  id = "snacl-assoc-0123456789abcdef0"
}
```

Using `terraform import`, import EC2 Secondary Network ACL Association using the ID. For example:

```console
% terraform import aws_ec2_secondary_network_acl_association.example snacl-assoc-0123456789abcdef0
```

---
subcategory: "EC2 (Elastic Compute Cloud)"
layout: "aws"
page_title: "AWS: aws_ec2_secondary_network_acl_entry"
description: |-
  Provides an EC2 Secondary Network ACL Entry resource.
---

# Resource: aws_ec2_secondary_network_acl_entry

Provides an EC2 Secondary Network ACL Entry resource.

An entry allows or denies traffic of a given protocol, direction and CIDR block for a secondary network ACL. Entries cannot be modified in place; changing any argument replaces the entry.

## Example Usage

```terraform
resource "aws_ec2_secondary_network_acl_entry" "example" {
  secondary_network_acl_id = aws_ec2_secondary_network_acl.example.id
  rule_number              = 100
  direction                = "ingress"
  action                   = "allow"
  protocol                 = 6
  ipv4_cidr_block          = "10.0.0.0/16"

  port_range {
    from = 443
    to   = 443
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `action` - (Required) Whether to `allow` or `deny` matching traffic.
* `direction` - (Required) Direction of the traffic. Valid values are `ingress` and `egress`.
* `protocol` - (Required) IP protocol number.
* `rule_number` - (Required) Rule number of the entry. Entries are evaluated in order of increasing rule number.
* `secondary_network_acl_id` - (Required) ID of the secondary network ACL.
* `ipv4_cidr_block` - (Optional) IPv4 CIDR block to match. Specify either `ipv4_cidr_block` or `ipv6_cidr_block`.
* `ipv6_cidr_block` - (Optional) IPv6 CIDR block to match. Specify either `ipv4_cidr_block` or `ipv6_cidr_block`.
* `port_range` - (Optional) Port range to match. See [`port_range`](#port_range) below.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).

### port_range

* `from` - (Required) First port of the range.
* `to` - (Required) Last port of the range.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

This resource exports no additional attributes.

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import EC2 Secondary Network ACL Entries using the `secondary network ACL ID, direction and rule number separated by a comma (`,`)`. For example:

```terraform
import {
  to = aws_ec2_secondary_network_acl_entry.example
  id = "snacl-0123456789abcdef0,ingress,100"
}
```

Using `terraform import`, import EC2 Secondary Network ACL Entries using the `secondary network ACL ID, direction and rule number separated by a comma (`,`)`. For example:

```console
% terraform import aws_ec2_secondary_network_acl_entry.example snacl-0123456789abcdef0,ingress,100
```

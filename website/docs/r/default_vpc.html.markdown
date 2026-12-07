---
subcategory: "VPC (Virtual Private Cloud)"
layout: "aws"
page_title: "AWS: aws_default_vpc"
description: |-
  Manage a default VPC resource.
---

# Resource: aws_default_vpc

Provides a resource to manage the [default AWS VPC](http://docs.aws.amazon.com/AmazonVPC/latest/UserGuide/default-vpc.html)
in the current AWS Region.

If you created your AWS account after 2013-12-04 you have a default VPC in each AWS Region.

**This is an advanced resource** and has special caveats to be aware of when using it. Please read this document in its entirety before using this resource.

The `aws_default_vpc` resource behaves differently from normal resources in that if a default VPC exists, Terraform does not _create_ this resource, but instead "adopts" it into management.
If no default VPC exists, Terraform creates a new default VPC, which leads to the implicit creation of [other resources](https://docs.aws.amazon.com/vpc/latest/userguide/default-vpc.html#default-vpc-components).
By default, `terraform destroy` does not delete the default VPC but does remove the resource from Terraform state.
Set the `force_destroy` argument to `true` to delete the default VPC.

## Example Usage

Basic usage with tags:

```terraform
resource "aws_default_vpc" "default" {
  tags = {
    Name = "Default VPC"
  }
}
```

## Argument Reference

This resource supports the following arguments:

The arguments of an `aws_default_vpc` differ slightly from those of [`aws_vpc`](vpc.html):

* The `cidr_block` and `instance_tenancy` arguments become computed attributes
* The default value for `enable_dns_hostnames` is `true`

This resource supports the following additional arguments:

* `force_destroy` - (Optional) Whether destroying the resource deletes the default VPC. Default: `false`

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `cidr_block` - The primary IPv4 CIDR block for the VPC
* `instance_tenancy` - The allowed tenancy of instances launched into the VPC
* `network_firewall_association` - Automated Internet Firewall that AWS Network Security Manager manages for the VPC. Empty if the VPC doesn't have one. See [`aws_vpc`](/docs/providers/aws/r/vpc.html#network_firewall_association-block) for its attributes.

## Import

In Terraform v1.12.0 and later, you can use an [`import` block](https://developer.hashicorp.com/terraform/language/import) with the `identity` attribute. For example:

```terraform
import {
  to = aws_default_vpc.example
  identity = {
    id = "vpc-a01106c2"
  }
}

resource "aws_default_vpc" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `id` (String) VPC ID.

#### Optional

* `account_id` (String) AWS account ID for this resource.
* `region` (String) AWS Region for this resource.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Default VPCs using the VPC `id`. For example:

```terraform
import {
  to = aws_default_vpc.default
  id = "vpc-a01106c2"
}
```

Using `terraform import`, import Default VPCs using the VPC `id`. For example:

```console
% terraform import aws_default_vpc.default vpc-a01106c2
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `ec2:DescribeNetworkAcls`
- `ec2:DescribeRouteTables`
- `ec2:DescribeSecurityGroups`
- `ec2:DescribeTags`
- `ec2:DescribeVpcAttribute`
- `ec2:DescribeVpcs`

### Write (`apply`)

- `ec2:AssociateVpcCidrBlock`
- `ec2:CreateDefaultVpc`
- `ec2:CreateTags`
- `ec2:DeleteSecurityGroup`
- `ec2:DeleteTags`
- `ec2:DeleteVpc`
- `ec2:DeleteVpcEndpoints`
- `ec2:DescribeNetworkAcls`
- `ec2:DescribeRouteTables`
- `ec2:DescribeSecurityGroups`
- `ec2:DescribeTags`
- `ec2:DescribeVpcAttribute`
- `ec2:DescribeVpcEndpoints`
- `ec2:DescribeVpcs`
- `ec2:DisassociateVpcCidrBlock`
- `ec2:GetIpamPoolAllocations`
- `ec2:ModifyVpcAttribute`
- `ec2:ModifyVpcTenancy`

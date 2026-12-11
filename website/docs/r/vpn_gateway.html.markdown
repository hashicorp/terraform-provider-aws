---
subcategory: "VPN (Site-to-Site)"
layout: "aws"
page_title: "AWS: aws_vpn_gateway"
description: |-
  Provides a resource to create a VPC VPN Gateway.
---

# Resource: aws_vpn_gateway

Provides a resource to create a VPC VPN Gateway.

## Example Usage

```terraform
resource "aws_vpn_gateway" "vpn_gw" {
  vpc_id = aws_vpc.main.id

  tags = {
    Name = "main"
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `amazon_side_asn` - (Optional) Autonomous System Number (ASN) for the Amazon side of the gateway. If you don't specify an ASN, the virtual private gateway is created with the default ASN.
* `availability_zone` - (Optional) Availability Zone for the virtual private gateway.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Map of tags to assign to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.
* `vpc_id` - (Optional) VPC ID to create in.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the VPN Gateway.
* `id` - ID of the VPN Gateway.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import VPN Gateways using the VPN gateway `id`. For example:

```terraform
import {
  to = aws_vpn_gateway.testvpngateway
  id = "vgw-9a4cacf3"
}
```

Using `terraform import`, import VPN Gateways using the VPN gateway `id`. For example:

```console
% terraform import aws_vpn_gateway.testvpngateway vgw-9a4cacf3
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `ec2:DescribeTags`
- `ec2:DescribeVpnGateways`

### Write (`apply`)

- `ec2:AttachVpnGateway`
- `ec2:CreateTags`
- `ec2:CreateVpnGateway`
- `ec2:DeleteTags`
- `ec2:DeleteVpnGateway`
- `ec2:DescribeTags`
- `ec2:DescribeVpnGateways`
- `ec2:DetachVpnGateway`

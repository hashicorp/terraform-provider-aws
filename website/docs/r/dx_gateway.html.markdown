---
subcategory: "Direct Connect"
layout: "aws"
page_title: "AWS: aws_dx_gateway"
description: |-
  Provides a Direct Connect Gateway.
---

# Resource: aws_dx_gateway

Provides a Direct Connect Gateway.

## Example Usage

```terraform
resource "aws_dx_gateway" "example" {
  name            = "tf-dxg-example"
  amazon_side_asn = "64512"
}
```

## Argument Reference

This resource supports the following arguments:

* `name` - (Required) The name of the connection.
* `amazon_side_asn` - (Required) The ASN to be configured on the Amazon side of the connection. The ASN must be in the private range of 64,512 to 65,534 or 4,200,000,000 to 4,294,967,294.
* `tags` - (Optional) Key-value map of resource tags. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - The ARN of the gateway.
* `id` - The ID of the gateway.
* `owner_account_id` - AWS Account ID of the gateway.
* `tags_all` - A map of tags assigned to the resource, including those inherited from the provider `default_tags` configuration block.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

- `create` - (Default `10m`)
- `delete` - (Default `10m`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_dx_gateway.example
  identity = {
    id = "abcd1234-dcba-5678-be23-cdef9876ab45"
  }
}

resource "aws_dx_gateway" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `id` (String) ID of the Direct Connect Gateway.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Direct Connect Gateways using the gateway `id`. For example:

```terraform
import {
  to = aws_dx_gateway.example
  id = "abcd1234-dcba-5678-be23-cdef9876ab45"
}
```

Using `terraform import`, import Direct Connect Gateways using the gateway `id`. For example:

```console
% terraform import aws_dx_gateway.example abcd1234-dcba-5678-be23-cdef9876ab45
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `directconnect:DescribeDirectConnectGateways`
- `directconnect:DescribeTags`

### Write (`apply`)

- `directconnect:CreateDirectConnectGateway`
- `directconnect:DeleteDirectConnectGateway`
- `directconnect:DescribeDirectConnectGateways`
- `directconnect:DescribeTags`
- `directconnect:TagResource`
- `directconnect:UntagResource`
- `directconnect:UpdateDirectConnectGateway`

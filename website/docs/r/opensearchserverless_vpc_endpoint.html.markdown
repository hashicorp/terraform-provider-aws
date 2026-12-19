---
subcategory: "OpenSearch Serverless"
layout: "aws"
page_title: "AWS: aws_opensearchserverless_vpc_endpoint"
description: |-
  Terraform resource for managing an AWS OpenSearch Serverless VPC Endpoint.
---

# Resource: aws_opensearchserverless_vpc_endpoint

Terraform resource for managing an AWS OpenSearchServerless VPC Endpoint.

## Example Usage

### Basic Usage

```terraform
resource "aws_opensearchserverless_vpc_endpoint" "example" {
  name       = "myendpoint"
  subnet_ids = [aws_subnet.example.id]
  vpc_id     = aws_vpc.example.id
}
```

## Argument Reference

The following arguments are required:

* `name` - (Required) Name of the interface endpoint.
* `subnet_ids` - (Required) One or more subnet IDs from which you'll access OpenSearch Serverless. Up to 6 subnets can be provided.
* `vpc_id` - (Required) ID of the VPC from which you'll access OpenSearch Serverless.

The following arguments are optional:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `security_group_ids` - (Optional) One or more security groups that define the ports, protocols, and sources for inbound traffic that you are authorizing into your endpoint. Up to 5 security groups can be provided.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - Unique identified of the VPC Endpoint.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `30m`)
* `update` - (Default `30m`)
* `delete` - (Default `30m`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_opensearchserverless_vpc_endpoint.example
  identity = {
    id = "vpce-8012925589"
  }
}

resource "aws_opensearchserverless_vpc_endpoint" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `id` (String) Unique identifier for the VPC endpoint.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import OpenSearchServerless VPC Endpoint using the `id`. For example:

```terraform
import {
  to = aws_opensearchserverless_vpc_endpoint.example
  id = "vpce-8012925589"
}
```

Using `terraform import`, import OpenSearchServerless VPC Endpoint using the `id`. For example:

```console
% terraform import aws_opensearchserverless_vpc_endpoint.example vpce-8012925589
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `aoss:BatchGetVpcEndpoint`
- `ec2:DescribeVpcEndpoints`

### Write (`apply`)

- `aoss:BatchGetVpcEndpoint`
- `aoss:CreateVpcEndpoint`
- `aoss:DeleteVpcEndpoint`
- `aoss:UpdateVpcEndpoint`
- `ec2:DescribeVpcEndpoints`

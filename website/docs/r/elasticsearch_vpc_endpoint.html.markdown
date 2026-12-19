---
subcategory: "Elasticsearch"
layout: "aws"
page_title: "AWS: aws_elasticsearch_vpc_endpoint"
description: |-
  Terraform resource for managing an AWS elasticsearch VPC Endpoint.
---

# Resource: aws_elasticsearch_vpc_endpoint

Manages an [AWS Elasticsearch VPC Endpoint](https://docs.aws.amazon.com/elasticsearch-service/latest/APIReference/API_CreateVpcEndpoint.html). Creates an Amazon Elasticsearch Service-managed VPC endpoint.

## Example Usage

### Basic Usage

```terraform

resource "aws_elasticsearch_vpc_endpoint" "foo" {
  domain_arn = aws_elasticsearch_domain.domain_1.arn
  vpc_options {
    security_group_ids = [aws_security_group.test.id, aws_security_group.test2.id]
    subnet_ids         = [aws_subnet.test.id, aws_subnet.test2.id]
  }
}

```

## Argument Reference

This resource supports the following arguments:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `domain_arn` - (Required, Forces new resource) ARN of the domain to create the endpoint for
* `vpc_options` - (Required) Options to specify the subnets and security groups for the endpoint.

### vpc_options

* `security_group_ids` - (Optional) The list of security group IDs associated with the VPC endpoints for the domain. If you do not provide a security group ID, Elasticsearch Service uses the default security group for the VPC.
* `subnet_ids` - (Required) A list of subnet IDs associated with the VPC endpoints for the domain. If your domain uses multiple Availability Zones, you need to provide two subnet IDs, one per zone. Otherwise, provide only one.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - The unique identifier of the endpoint.
* `endpoint` - The connection endpoint ID for connecting to the domain.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `60m`)
* `update` - (Default `60m`)
* `delete` - (Default `90m`)

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Elasticsearch VPC endpoints using the `id`. For example:

```terraform
import {
  to = aws_elasticsearch_vpc_endpoint.example
  id = "endpoint-id"
}
```

Using `terraform import`, import Elasticsearch VPC endpoints using the `id`. For example:

```console
% terraform import aws_elasticsearch_vpc_endpoint.example endpoint-id
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `es:DescribeVpcEndpoints`

### Write (`apply`)

- `es:CreateVpcEndpoint`
- `es:DeleteVpcEndpoint`
- `es:DescribeVpcEndpoints`
- `es:UpdateVpcEndpoint`

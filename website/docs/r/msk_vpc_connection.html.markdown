---
subcategory: "Managed Streaming for Kafka"
layout: "aws"
page_title: "AWS: aws_msk_vpc_connection"
description: |-
  Terraform resource for managing an AWS Managed Streaming for Kafka VPC Connection.
---
# Resource: aws_msk_vpc_connection

Terraform resource for managing an AWS Managed Streaming for Kafka VPC Connection.

## Example Usage

```terraform
resource "aws_msk_vpc_connection" "test" {
  authentication     = "SASL_IAM"
  target_cluster_arn = "aws_msk_cluster.arn"
  vpc_id             = aws_vpc.test.id
  client_subnets     = aws_subnet.test[*].id
  security_groups    = [aws_security_group.test.id]
}
```

## Argument Reference

This resource supports the following arguments:

* `authentication` - (Required) Authentication type for the client VPC connection. Specify one of these auth type strings: SASL_IAM, SASL_SCRAM, or TLS.
* `client_subnets` - (Required) List of subnets in the client VPC to connect to.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `security_groups` - (Required) Security groups to attach to the ENIs for the broker nodes.
* `tags` - (Optional) Map of tags to assign to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.
* `target_cluster_arn` - (Required) ARN of the cluster.
* `vpc_id` - (Required) VPC ID of the remote client.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the VPC connection.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import MSK configurations using the configuration ARN. For example:

```terraform
import {
  to = aws_msk_vpc_connection.example
  id = "arn:aws:kafka:eu-west-2:123456789012:vpc-connection/123456789012/example/38173259-79cd-4ee8-87f3-682ea6023f48-2"
}
```

Using `terraform import`, import MSK configurations using the configuration ARN. For example:

```console
% terraform import aws_msk_vpc_connection.example arn:aws:kafka:eu-west-2:123456789012:vpc-connection/123456789012/example/38173259-79cd-4ee8-87f3-682ea6023f48-2
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `kafka:DescribeVpcConnection`
- `kafka:ListTagsForResource`

### Write (`apply`)

- `kafka:CreateVpcConnection`
- `kafka:DeleteVpcConnection`
- `kafka:DescribeVpcConnection`
- `kafka:ListTagsForResource`
- `kafka:TagResource`
- `kafka:UntagResource`

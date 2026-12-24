---
subcategory: "Transit Gateway"
layout: "aws"
page_title: "AWS: aws_ec2_transit_gateway_network_function_attachment_accepter"
description: |-
  Manages the acceptance of an EC2 Transit Gateway Network Function Attachment by the owner of a Gateway Load Balancer endpoint service
---

# Resource: aws_ec2_transit_gateway_network_function_attachment_accepter

Manages the acceptance of an EC2 Transit Gateway Network Function Attachment by the owner of a Gateway Load Balancer endpoint service. Use this resource in the account that owns the VPC endpoint service when the service requires acceptance. The attachment can be in the same account or in another account. For more information, see [Network function attachments](https://docs.aws.amazon.com/vpc/latest/tgw/tgw-nf-fw.html) in the Amazon VPC Transit Gateways guide.

~> **NOTE:** The endpoint service has one connection per Availability Zone of the network function attachment. Adding an Availability Zone to the attachment adds a connection in the `pendingacceptance` state. Terraform then removes this resource from state on the next refresh and accepts the attachment again on the next apply.

~> **NOTE:** Destroying this resource rejects connections that are still pending, but does not disconnect an attachment that is already accepted. An accepted attachment stays connected until the attachment itself is deleted, and Terraform reports a warning.

## Example Usage

### Same Account

```terraform
data "aws_caller_identity" "current" {}

data "aws_partition" "current" {}

resource "aws_lb" "example" {
  name               = "example"
  load_balancer_type = "gateway"
  subnets            = aws_subnet.example[*].id
}

resource "aws_vpc_endpoint_service" "example" {
  acceptance_required                           = true
  allowed_transit_gateway_attachment_principals = ["arn:${data.aws_partition.current.partition}:iam::${data.aws_caller_identity.current.account_id}:root"]
  gateway_load_balancer_arns                    = [aws_lb.example.arn]
}

resource "aws_ec2_transit_gateway" "example" {}

resource "aws_ec2_transit_gateway_network_function_attachment" "example" {
  availability_zone_ids = ["use1-az1", "use1-az2"]
  service_name          = aws_vpc_endpoint_service.example.service_name
  transit_gateway_id    = aws_ec2_transit_gateway.example.id
}

resource "aws_ec2_transit_gateway_network_function_attachment_accepter" "example" {
  transit_gateway_attachment_id = aws_ec2_transit_gateway_network_function_attachment.example.id
  vpc_endpoint_service_id       = aws_vpc_endpoint_service.example.id
}
```

### Cross-Account

```terraform
# The endpoint service owner's account.
provider "aws" {}

# The Transit Gateway owner's account.
provider "aws" {
  alias = "tgw"
}

data "aws_caller_identity" "tgw" {
  provider = aws.tgw
}

data "aws_partition" "current" {}

# A Gateway Load Balancer in the endpoint service owner's account.
resource "aws_lb" "example" {
  name               = "example"
  load_balancer_type = "gateway"
  subnets            = aws_subnet.example[*].id
}

resource "aws_vpc_endpoint_service" "example" {
  acceptance_required                           = true
  allowed_transit_gateway_attachment_principals = ["arn:${data.aws_partition.current.partition}:iam::${data.aws_caller_identity.tgw.account_id}:root"]
  gateway_load_balancer_arns                    = [aws_lb.example.arn]
}

resource "aws_ec2_transit_gateway" "example" {
  provider = aws.tgw
}

# Availability Zone IDs, unlike names, are the same in every account.

resource "aws_ec2_transit_gateway_network_function_attachment" "example" {
  provider = aws.tgw

  availability_zone_ids = ["use1-az1", "use1-az2"]
  service_name          = aws_vpc_endpoint_service.example.service_name
  transit_gateway_id    = aws_ec2_transit_gateway.example.id
}

resource "aws_ec2_transit_gateway_network_function_attachment_accepter" "example" {
  transit_gateway_attachment_id = aws_ec2_transit_gateway_network_function_attachment.example.id
  vpc_endpoint_service_id       = aws_vpc_endpoint_service.example.id
}
```

## Argument Reference

This resource supports the following arguments:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `transit_gateway_attachment_id` - (Required, Forces new resource) ID of the EC2 Transit Gateway Network Function Attachment to accept.
* `vpc_endpoint_service_id` - (Required, Forces new resource) ID of the Gateway Load Balancer VPC endpoint service.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `state` - Combined state of the attachment's connections to the endpoint service: `pendingacceptance` if any connection awaits acceptance, `available` if all are available, otherwise the state of the first connection that is not available.
* `transit_gateway_attachment_owner` - ID of the AWS account that owns the network function attachment.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `10m`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_ec2_transit_gateway_network_function_attachment_accepter.example
  identity = {
    transit_gateway_attachment_id = "tgw-attach-0123456789abcdef0"
    vpc_endpoint_service_id       = "vpce-svc-0123456789abcdef0"
  }
}

resource "aws_ec2_transit_gateway_network_function_attachment_accepter" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `transit_gateway_attachment_id` (String) ID of the EC2 Transit Gateway Network Function Attachment.
* `vpc_endpoint_service_id` (String) ID of the Gateway Load Balancer VPC endpoint service.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import `aws_ec2_transit_gateway_network_function_attachment_accepter` using the composite identifier `{vpc_endpoint_service_id},{transit_gateway_attachment_id}`. For example:

```terraform
import {
  to = aws_ec2_transit_gateway_network_function_attachment_accepter.example
  id = "vpce-svc-0123456789abcdef0,tgw-attach-0123456789abcdef0"
}
```

Using `terraform import`, import `aws_ec2_transit_gateway_network_function_attachment_accepter` using the composite identifier. For example:

```console
% terraform import aws_ec2_transit_gateway_network_function_attachment_accepter.example vpce-svc-0123456789abcdef0,tgw-attach-0123456789abcdef0
```

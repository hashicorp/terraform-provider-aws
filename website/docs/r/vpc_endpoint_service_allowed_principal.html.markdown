---
subcategory: "VPC (Virtual Private Cloud)"
layout: "aws"
page_title: "AWS: aws_vpc_endpoint_service_allowed_principal"
description: |-
  Provides a resource to allow a principal to discover a VPC endpoint service.
---

# Resource: aws_vpc_endpoint_service_allowed_principal

Provides a resource to allow a principal to discover a VPC endpoint service.

~> **NOTE on VPC Endpoint Services and VPC Endpoint Service Allowed Principals:** Terraform provides both a standalone [VPC Endpoint Service Allowed Principal](vpc_endpoint_service_allowed_principal.html) resource and a VPC Endpoint Service resource with `allowed_principals` and `allowed_transit_gateway_attachment_principals` attributes. For each permission type, use either the attribute or the standalone resource, not both. Doing so will cause a conflict and will overwrite the association.

## Example Usage

### Basic Usage

```terraform
resource "aws_vpc_endpoint_service" "example" {
  acceptance_required        = true
  gateway_load_balancer_arns = [aws_lb.example.arn]
}

resource "aws_vpc_endpoint_service_allowed_principal" "example" {
  vpc_endpoint_service_id = aws_vpc_endpoint_service.example.id
  principal_arn           = data.aws_caller_identity.current.arn
}
```

### Transit Gateway Attachment Permission

```terraform
resource "aws_vpc_endpoint_service" "example" {
  acceptance_required        = true
  gateway_load_balancer_arns = [aws_lb.example.arn]
}

resource "aws_vpc_endpoint_service_allowed_principal" "example" {
  vpc_endpoint_service_id = aws_vpc_endpoint_service.example.id
  principal_arn           = "arn:aws:iam::111122223333:root"
  permission_type         = "transit-gateway-attachment"
}
```

## Argument Reference

This resource supports the following arguments:

* `permission_type` - (Optional) Type of permission to grant. Valid values are `vpc-endpoint` and `transit-gateway-attachment`. Defaults to `vpc-endpoint`. `transit-gateway-attachment` is supported only for Gateway Load Balancer endpoint services, and `principal_arn` must be an account root ARN (`arn:aws:iam::<account-id>:root`). A principal can hold both permission types; use one resource for each.
* `principal_arn` - (Required) ARN of the principal to allow permissions.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `vpc_endpoint_service_id` - (Required) ID of the VPC endpoint service to allow permission.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - ID of the association.

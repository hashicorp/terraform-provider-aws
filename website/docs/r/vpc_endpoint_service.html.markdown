---
subcategory: "VPC (Virtual Private Cloud)"
layout: "aws"
page_title: "AWS: aws_vpc_endpoint_service"
description: |-
  Provides a VPC Endpoint Service resource.
---

# Resource: aws_vpc_endpoint_service

Provides a VPC Endpoint Service resource.
Service consumers can create an _Interface_ [VPC Endpoint](vpc_endpoint.html) to connect to the service.

~> **NOTE on VPC Endpoint Services and VPC Endpoint Service Allowed Principals:** Terraform provides
both a standalone [VPC Endpoint Service Allowed Principal](vpc_endpoint_service_allowed_principal.html) resource
and a VPC Endpoint Service resource with an `allowed_principals` attribute. Do not use the same principal ARN in both
a VPC Endpoint Service resource and a VPC Endpoint Service Allowed Principal resource. Doing so will cause a conflict
and will overwrite the association.

## Example Usage

### Network Load Balancers

```terraform
resource "aws_vpc_endpoint_service" "example" {
  acceptance_required        = false
  network_load_balancer_arns = [aws_lb.example.arn]
}
```

### Gateway Load Balancers

```terraform
resource "aws_vpc_endpoint_service" "example" {
  acceptance_required        = false
  gateway_load_balancer_arns = [aws_lb.example.arn]
}
```

## Argument Reference

This resource supports the following arguments:

* `acceptance_required` - (Required) Whether or not VPC endpoint connection requests to the service must be accepted by the service owner - `true` or `false`.
* `allowed_principals` - (Optional) ARNs of one or more principals allowed to discover the endpoint service.
* `gateway_load_balancer_arns` - (Optional) ARNs of one or more Gateway Load Balancers for the endpoint service.
* `network_load_balancer_arns` - (Optional) ARNs of one or more Network Load Balancers for the endpoint service.
* `private_dns_name` - (Optional) Private DNS name for the service.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `supported_ip_address_types` - (Optional) Supported IP address types. The possible values are `ipv4` and `ipv6`.
* `supported_regions` - (Optional) Set of regions from which service consumers can access the service.
* `tags` - (Optional) Map of tags to assign to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the VPC endpoint service.
* `availability_zones` - Set of Availability Zones in which the service is available.
* `base_endpoint_dns_names` - Set of DNS names for the service.
* `id` - ID of the VPC endpoint service.
* `manages_vpc_endpoints` - Whether or not the service manages its VPC endpoints - `true` or `false`.
* `private_dns_name_configuration` - List of objects containing information about the endpoint service private DNS name configuration.
    * `name` - Name of the record subdomain the service provider needs to create.
    * `state` - Verification state of the VPC endpoint service. Consumers of the endpoint service can use the private name only when the state is `verified`.
    * `type` - Endpoint service verification type, for example `TXT`.
    * `value` - Value the service provider adds to the private DNS name domain record before verification.
* `service_name` - Service name.
* `service_type` - Service type, `Gateway` or `Interface`.
* `state` - State of the VPC endpoint service.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `10m`)
* `update` - (Default `10m`)
* `delete` - (Default `10m`)

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import VPC Endpoint Services using the VPC endpoint service `id`. For example:

```terraform
import {
  to = aws_vpc_endpoint_service.foo
  id = "vpce-svc-0f97a19d3fa8220bc"
}
```

Using `terraform import`, import VPC Endpoint Services using the VPC endpoint service `id`. For example:

```console
% terraform import aws_vpc_endpoint_service.foo vpce-svc-0f97a19d3fa8220bc
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `ec2:DescribeTags`
- `ec2:DescribeVpcEndpointServiceConfigurations`
- `ec2:DescribeVpcEndpointServicePermissions`

### Write (`apply`)

- `ec2:CreateTags`
- `ec2:CreateVpcEndpointServiceConfiguration`
- `ec2:DeleteTags`
- `ec2:DeleteVpcEndpointServiceConfigurations`
- `ec2:DescribeTags`
- `ec2:DescribeVpcEndpointServiceConfigurations`
- `ec2:DescribeVpcEndpointServicePermissions`
- `ec2:ModifyVpcEndpointServiceConfiguration`
- `ec2:ModifyVpcEndpointServicePermissions`

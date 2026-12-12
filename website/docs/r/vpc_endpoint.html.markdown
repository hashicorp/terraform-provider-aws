---
subcategory: "VPC (Virtual Private Cloud)"
layout: "aws"
page_title: "AWS: aws_vpc_endpoint"
description: |-
  Provides a VPC Endpoint resource.
---

# Resource: aws_vpc_endpoint

Provides a VPC Endpoint resource.

~> **NOTE on VPC Endpoints and VPC Endpoint Associations:** Terraform provides both standalone VPC Endpoint Associations for
[Route Tables](vpc_endpoint_route_table_association.html) - (an association between a VPC endpoint and a single `route_table_id`),
[Security Groups](vpc_endpoint_security_group_association.html) - (an association between a VPC endpoint and a single `security_group_id`),
and [Subnets](vpc_endpoint_subnet_association.html) - (an association between a VPC endpoint and a single `subnet_id`) and
a VPC Endpoint resource with `route_table_ids` and `subnet_ids` attributes.
Do not use the same resource ID in both a VPC Endpoint resource and a VPC Endpoint Association resource.
Doing so will cause a conflict of associations and will overwrite the association.

## Example Usage

### Basic

```terraform
resource "aws_vpc_endpoint" "s3" {
  vpc_id       = aws_vpc.main.id
  service_name = "com.amazonaws.us-west-2.s3"
}
```

### Basic w/ Tags

```terraform
resource "aws_vpc_endpoint" "s3" {
  vpc_id       = aws_vpc.main.id
  service_name = "com.amazonaws.us-west-2.s3"

  tags = {
    Environment = "test"
  }
}
```

### Cross-region enabled AWS services

```terraform
resource "aws_vpc_endpoint" "s3" {
  region         = "us-west-2"
  vpc_id         = aws_vpc.main.id
  service_name   = "com.amazonaws.us-east-2.s3"
  service_region = "us-east-2"

  tags = {
    Environment = "test"
  }
}
```

### Interface Endpoint Type

```terraform
resource "aws_vpc_endpoint" "ec2" {
  vpc_id            = aws_vpc.main.id
  service_name      = "com.amazonaws.us-west-2.ec2"
  vpc_endpoint_type = "Interface"

  security_group_ids = [
    aws_security_group.sg1.id,
  ]

  private_dns_enabled = true
}
```

### Interface Endpoint Type with User-Defined IP Address

```terraform
resource "aws_vpc_endpoint" "ec2" {
  vpc_id            = aws_vpc.example.id
  service_name      = "com.amazonaws.us-west-2.ec2"
  vpc_endpoint_type = "Interface"
  subnet_configuration {
    ipv4      = "10.0.1.10"
    subnet_id = aws_subnet.example1.id
  }
  subnet_configuration {
    ipv4      = "10.0.2.10"
    subnet_id = aws_subnet.example2.id
  }
  subnet_ids = [
    aws_subnet.example1.id, aws_subnet.example2.id
  ]
}
```

### Gateway Load Balancer Endpoint Type

```terraform
data "aws_caller_identity" "current" {}

resource "aws_vpc_endpoint_service" "example" {
  acceptance_required        = false
  allowed_principals         = [data.aws_caller_identity.current.arn]
  gateway_load_balancer_arns = [aws_lb.example.arn]
}

resource "aws_vpc_endpoint" "example" {
  service_name      = aws_vpc_endpoint_service.example.service_name
  subnet_ids        = [aws_subnet.example.id]
  vpc_endpoint_type = aws_vpc_endpoint_service.example.service_type
  vpc_id            = aws_vpc.example.id
}
```

### VPC Lattice Resource Configuration Endpoint Type

```terraform
resource "aws_vpc_endpoint" "example" {
  resource_configuration_arn = aws_vpclattice_resource_configuration.example.arn
  subnet_ids                 = [aws_subnet.example.id]
  vpc_endpoint_type          = "Resource"
  vpc_id                     = aws_vpc.example.id
}
```

### VPC Lattice Service Network Endpoint Type

```terraform
resource "aws_vpc_endpoint" "example" {
  service_network_arn = aws_vpclattice_service_network.example.arn
  subnet_ids          = [aws_subnet.example.id]
  vpc_endpoint_type   = "ServiceNetwork"
  vpc_id              = aws_vpc.example.id
}
```

### VPC Lattice Tunnel Endpoint Type

A `Tunnel` endpoint connects to exactly one `CIDR` type [`aws_vpclattice_resource_configuration`](vpclattice_resource_configuration.html), and consumers must send GENEVE-encapsulated traffic (UDP port 6081) to it. See [Access a network segment through a tunnel VPC endpoint](https://docs.aws.amazon.com/vpc/latest/privatelink/use-cidr-endpoint.html).

```terraform
resource "aws_vpc_endpoint" "example" {
  resource_configuration_arn = aws_vpclattice_resource_configuration.example.arn
  security_group_ids         = [aws_security_group.example.id]
  subnet_ids                 = [aws_subnet.example1.id, aws_subnet.example2.id]
  vpc_endpoint_type          = "Tunnel"
  vpc_id                     = aws_vpc.example.id
}
```

### Non-AWS Service

```terraform
resource "aws_vpc_endpoint" "ptfe_service" {
  vpc_id            = var.vpc_id
  service_name      = var.ptfe_service
  vpc_endpoint_type = "Interface"

  security_group_ids = [
    aws_security_group.ptfe_service.id,
  ]

  subnet_ids          = [local.subnet_ids]
  private_dns_enabled = false
}

data "aws_route53_zone" "internal" {
  name         = "vpc.internal."
  private_zone = true
  vpc_id       = var.vpc_id
}

resource "aws_route53_record" "ptfe_service" {
  zone_id = data.aws_route53_zone.internal.zone_id
  name    = "ptfe.${data.aws_route53_zone.internal.name}"
  type    = "CNAME"
  ttl     = "300"
  records = [aws_vpc_endpoint.ptfe_service.dns_entry[0]["dns_name"]]
}
```

~> **NOTE The `dns_entry` output is a list of maps:** Terraform interpolation support for lists of maps requires the `lookup` and `[]` until full support of lists of maps is available

## Argument Reference

This resource supports the following arguments:

* `auto_accept` - (Optional) Whether to accept the VPC endpoint (the VPC endpoint and service need to be in the same AWS account).
* `dns_options` - (Optional) DNS options for the endpoint. See [`dns_options`](#dns_options-block) below.
* `ip_address_type` - (Optional) IP address type for the endpoint. Valid values are `ipv4`, `dualstack`, and `ipv6`.
* `policy` - (Optional) Policy to attach to the endpoint that controls access to the service. This is a JSON formatted string. Defaults to full access. All `Gateway` and some `Interface` endpoints support policies - see the [relevant AWS documentation](https://docs.aws.amazon.com/vpc/latest/userguide/vpc-endpoints-access.html) for more details. For more information about building AWS IAM policy documents with Terraform, see the [AWS IAM Policy Document Guide](https://learn.hashicorp.com/terraform/aws/iam-policy).
* `private_dns_enabled` - (Optional) Whether to associate a private hosted zone with the specified VPC. Applicable for endpoints of type `Interface`, `Resource`, and `ServiceNetwork`. For `Interface` endpoints, available for AWS services and AWS Marketplace partner services only, and most users will want this enabled to allow services within the VPC to automatically use the endpoint. Defaults to `false`. Changing this value updates `Interface`, `Resource`, and `ServiceNetwork` endpoints in place.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `resource_configuration_arn` - (Optional) ARN of a Resource Configuration to connect this VPC Endpoint to. Exactly one of `resource_configuration_arn`, `service_name` or `service_network_arn` is required. Applicable for endpoints of type `Resource` and `Tunnel`. For `Tunnel` endpoints, the resource configuration must be of type `CIDR`.
* `route_table_ids` - (Optional) One or more route table IDs. Applicable for endpoints of type `Gateway`.
* `security_group_ids` - (Optional) ID of one or more security groups to associate with the network interface. Applicable for endpoints of type `Interface`, `Resource`, `ServiceNetwork`, and `Tunnel`. If no security groups are specified, the VPC's [default security group](https://docs.aws.amazon.com/vpc/latest/userguide/VPC_SecurityGroups.html#DefaultSecurityGroup) is associated with the endpoint.
* `service_name` - (Optional) Service name. For AWS services the service name is usually in the form `com.amazonaws.<region>.<service>` (the SageMaker AI Notebook service is an exception to this rule, the service name is in the form `aws.sagemaker.<region>.notebook`). Exactly one of `resource_configuration_arn`, `service_name` or `service_network_arn` is required.
* `service_network_arn` - (Optional) ARN of a Service Network to connect this VPC Endpoint to. Exactly one of `resource_configuration_arn`, `service_name` or `service_network_arn` is required.
* `service_region` - (Optional) AWS region of the VPC Endpoint Service. If specified, the VPC endpoint will connect to the service in the provided region. Applicable for endpoints of type `Interface`.
* `subnet_configuration` - (Optional) Subnet configuration for the endpoint, used to select specific IPv4 and/or IPv6 addresses to the endpoint. See subnet_configuration below.
* `subnet_ids` - (Optional) ID of one or more subnets in which to create a network interface for the endpoint. Applicable for endpoints of type `GatewayLoadBalancer`, `Interface`, `Resource`, `ServiceNetwork`, and `Tunnel`. Interface type endpoints cannot function without being assigned to a subnet. For `Tunnel` endpoints, the subnets must be in the Availability Zones of the resource gateway associated with the resource configuration.
* `tags` - (Optional) Map of tags to assign to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.
* `vpc_endpoint_type` - (Optional) VPC endpoint type, `Gateway`, `GatewayLoadBalancer`, `Interface`, `Resource`, `ServiceNetwork` or `Tunnel`. Defaults to `Gateway`.
* `vpc_id` - (Required) ID of the VPC in which the endpoint will be used.

### `dns_options` Block

* `dns_record_ip_type` - (Optional) DNS records created for the endpoint. Valid values are `ipv4`, `dualstack`, `service-defined`, and `ipv6`.
* `private_dns_only_for_inbound_resolver_endpoint` - (Optional) Whether to enable private DNS only for inbound endpoints. This option is available only for interface endpoints of services that support both gateway and interface endpoints. A gateway endpoint for the same service must be created before an interface endpoint is created. Traffic originating from the VPC is routed to the gateway endpoint, while traffic originating from on-premises is routed to the interface endpoint. Defaults to `false`. This argument can be specified only if `private_dns_enabled` is `true`.
* `private_dns_preference` - (Optional) Preference for which private domains have a private hosted zone created for and associated with the specified VPC. Valid values are `ALL_DOMAINS`, `VERIFIED_DOMAINS_ONLY`, `VERIFIED_DOMAINS_AND_SPECIFIED_DOMAINS`, and `SPECIFIED_DOMAINS_ONLY`. Only supported when `private_dns_enabled` is `true` and when the `vpc_endpoint_type` is `ServiceNetwork` or `Resource`. Changing this value updates the endpoint in place.
* `private_dns_specified_domains` - (Optional) List of private domains to create private hosted zones for and associate with the specified VPC. Must be specified when `private_dns_enabled` is `true` and `private_dns_preference` is set to either `VERIFIED_DOMAINS_AND_SPECIFIED_DOMAINS` or `SPECIFIED_DOMAINS_ONLY`. In all other cases, this argument must not be specified. Changing this value updates the endpoint in place.

~> **NOTE:** When `private_dns_enabled` or `dns_options` is updated in place on a `Resource` or `ServiceNetwork` endpoint, the new settings apply only to resource configurations connected after the update. Resource configurations that are already connected keep their existing DNS records until they are reconnected. For a `Resource` endpoint, re-create the endpoint, which interrupts access through it. For a `ServiceNetwork` endpoint, either re-create the endpoint, which interrupts access through it, or have the service network owner remove and re-add the resource configuration (re-creating the [service network resource association](/docs/providers/aws/r/vpclattice_service_network_resource_association.html)), which briefly interrupts access to that resource configuration from every VPC and endpoint connected to the service network.

### `subnet_configuration` Block

* `ipv4` - (Optional) IPv4 address to assign to the endpoint network interface in the subnet. You must provide an IPv4 address if the VPC endpoint supports IPv4.
* `ipv6` - (Optional) IPv6 address to assign to the endpoint network interface in the subnet. You must provide an IPv6 address if the VPC endpoint supports IPv6.
* `subnet_id` - (Optional) ID of the subnet. Must have a corresponding subnet in the `subnet_ids` argument.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the VPC endpoint.
* `cidr_blocks` - List of CIDR blocks for the exposed AWS service. Applicable for endpoints of type `Gateway`.
* `dns_entry` - DNS entries for the VPC Endpoint. Applicable for endpoints of type `Interface`. See [`dns_entry`](#dns_entry-block) below.
* `id` - ID of the VPC endpoint.
* `network_interface_ids` - One or more network interfaces for the VPC Endpoint. Applicable for endpoints of type `Interface`.
* `owner_id` - ID of the AWS account that owns the VPC endpoint.
* `prefix_list_id` - Prefix list ID of the exposed AWS service. Applicable for endpoints of type `Gateway`.
* `requester_managed` -  Whether or not the VPC Endpoint is being managed by its service - `true` or `false`.
* `state` - State of the VPC endpoint.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

### `dns_entry` Block

* `dns_name` - DNS name.
* `hosted_zone_id` - ID of the private hosted zone.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

- `create` - (Default `10m`)
- `update` - (Default `10m`)
- `delete` - (Default `10m`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_vpc_endpoint.example
  identity = {
    id = "vpce-3ecf2a57"
  }
}

resource "aws_vpc_endpoint" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `id` - (String) ID of the VPC endpoint.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import VPC Endpoints using the VPC endpoint `id`. For example:

```terraform
import {
  to = aws_vpc_endpoint.example
  id = "vpce-3ecf2a57"
}
```

Using `terraform import`, import VPC Endpoints using the VPC endpoint `id`. For example:

```console
% terraform import aws_vpc_endpoint.example vpce-3ecf2a57
```

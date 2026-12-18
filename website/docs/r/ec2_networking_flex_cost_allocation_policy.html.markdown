---
subcategory: "VPC (Virtual Private Cloud)"
layout: "aws"
page_title: "AWS: aws_ec2_networking_flex_cost_allocation_policy"
description: |-
  Manages an Amazon VPC Networking Flexible Cost Allocation policy.
---

# Resource: aws_ec2_networking_flex_cost_allocation_policy

Manages an Amazon VPC Networking Flexible Cost Allocation policy. A policy defines how the data transfer and data processing charges of NAT gateways, EC2 instances or VPC peering connections are itemized in your cost and usage reports. For more information, see [Networking flexible cost allocation](https://docs.aws.amazon.com/vpc/latest/userguide/networking-flex-cost-allocation.html) in the Amazon VPC User Guide. Itemized charges appear only after you enable networking flexible cost allocation in the AWS Cost Management preferences of the management or standalone account, which is only possible in the console.

~> **Note:** Each change to a policy document or to `show_back_enabled` creates a new policy version, which takes effect at `version_expected_effective_at`: at least 60 minutes later, rounded up to the hour. A policy has at most 100 versions, after which you must replace it.

## Example Usage

### Basic Usage

```terraform
resource "aws_ec2_networking_flex_cost_allocation_policy" "example" {
  network_resource_type = "natgw"

  nat_policy_document {
    dimensions            = ["data-transfer", "data-processing"]
    reporting_granularity = ["vpc"]
  }
}
```

### NAT Gateway Charges by Source CIDR

```terraform
resource "aws_ec2_networking_flex_cost_allocation_policy" "example" {
  network_resource_type = "natgw"
  description           = "NAT gateway charges by team"

  nat_policy_document {
    dimensions            = ["data-transfer", "data-processing"]
    reporting_granularity = ["cidr"]

    cidr_range_specifications {
      prefixes_type = "source-prefixes"

      prefix {
        cidr_label = "infra-team"
        cidr_range = "10.0.0.0/16"
      }

      prefix {
        cidr_label = "app-team"
        cidr_range = "10.1.0.0/16"
      }
    }
  }
}
```

### VPC Peering Connection Charges by Peering Connection

```terraform
resource "aws_ec2_networking_flex_cost_allocation_policy" "example" {
  network_resource_type = "pcx"

  pcx_policy_document {
    dimensions            = ["data-transfer"]
    reporting_granularity = ["peering-id"]
  }
}
```

### Organization-Wide Policy

To apply a policy to the accounts of an organization, use an EC2 declarative policy instead of this resource. Member accounts can't modify or delete policies managed by a declarative policy. See [Networking flexible cost allocation in AWS Organizations](https://docs.aws.amazon.com/vpc/latest/userguide/networking-flex-cost-allocation-orgs.html).

```terraform
resource "aws_organizations_policy" "example" {
  name = "networking-flex-cost-allocation"
  type = "DECLARATIVE_POLICY_EC2"

  content = jsonencode({
    ec2_attributes = {
      networking_flex_cost_allocation = {
        natgw = {
          show_back_status      = { "@@assign" = "enabled" }
          reporting_granularity = { "@@assign" = ["vpc"] }
          dimensions            = { "@@assign" = ["data-transfer", "data-processing"] }
        }
      }
    }
  })
}
```

## Argument Reference

The following arguments are required:

* `network_resource_type` - (Required, Forces new resource) Type of network resource the policy applies to. Valid values are `ec2`, `natgw` and `pcx`.

The following arguments are optional:

* `description` - (Optional) Description of the policy. Up to 1024 characters.
* `instance_policy_document` - (Optional) Policy document for EC2 instances. Exactly one policy document is required, and it must match `network_resource_type` (here `ec2`). See [`instance_policy_document` Block](#instance_policy_document-block) below.
* `nat_policy_document` - (Optional) Policy document for NAT gateways. Exactly one policy document is required, and it must match `network_resource_type` (here `natgw`). See [`nat_policy_document` Block](#nat_policy_document-block) below.
* `pcx_policy_document` - (Optional) Policy document for VPC peering connections. Exactly one policy document is required, and it must match `network_resource_type` (here `pcx`). See [`pcx_policy_document` Block](#pcx_policy_document-block) below.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `show_back_enabled` - (Optional) Whether to enable showback reporting for the policy. Defaults to `true`.
* `tags` - (Optional) Map of tags assigned to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level. Tagging on creation requires `ec2:CreateTags` permission with the `ec2:CreateAction` condition key set to `CreateNetworkingFlexCostAllocationPolicy`.

### `instance_policy_document` Block

* `cidr_range_specifications` - (Optional) CIDR ranges to report charges by. Required when `reporting_granularity` is `["cidr"]`, and not allowed otherwise. See [`cidr_range_specifications` Block](#cidr_range_specifications-block) below.
* `dimensions` - (Required) Set of cost dimensions to itemize. Valid value is `data-transfer`.
* `reporting_granularity` - (Required) List with exactly one reporting granularity. Valid values are `account`, `cidr`, `ec2`, `eni`, `subnet` and `vpc`.

### `nat_policy_document` Block

* `cidr_range_specifications` - (Optional) CIDR ranges to report charges by. Required when `reporting_granularity` is `["cidr"]`, and not allowed otherwise. See [`cidr_range_specifications` Block](#cidr_range_specifications-block) below.
* `dimensions` - (Required) Set of cost dimensions to itemize. Valid values are `data-transfer` and `data-processing`.
* `reporting_granularity` - (Required) List with exactly one reporting granularity. Valid values are `account`, `cidr`, `ec2`, `eni`, `subnet` and `vpc`.

### `pcx_policy_document` Block

* `cidr_range_specifications` - (Optional) CIDR ranges to report charges by. Required when `reporting_granularity` is `["cidr"]`, and not allowed otherwise. See [`cidr_range_specifications` Block](#cidr_range_specifications-block) below.
* `dimensions` - (Required) Set of cost dimensions to itemize. Valid value is `data-transfer`.
* `reporting_granularity` - (Required) List with exactly one reporting granularity. Valid values are `account`, `cidr`, `ec2`, `eni`, `peering-id`, `subnet` and `vpc`.

### `cidr_range_specifications` Block

* `prefix` - (Required) One to 100 CIDR ranges with their labels. Each `cidr_range` can appear only once. See [`prefix` Block](#prefix-block) below.
* `prefixes_type` - (Required) Whether the CIDR ranges match the source or the destination of the traffic. Valid values are `source-prefixes` and `destination-prefixes`.

### `prefix` Block

* `cidr_label` - (Required) Label for the CIDR range in the cost and usage report. Up to 64 letters, numbers, hyphens and underscores, starting with a letter or number.
* `cidr_range` - (Required) IPv4 or IPv6 CIDR range. Host bits must be zero.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the policy.
* `id` - ID of the policy.
* `latest_version` - Latest version of the policy.
* `managed_by` - Entity that manages the policy. Valid values are `account` and `declarative-policy` (an AWS Organizations declarative policy).
* `owner_account` - ID of the AWS account that owns the policy.
* `policy_created_at` - Time the policy was created, in [RFC3339 format](https://tools.ietf.org/html/rfc3339#section-5.8).
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).
* `updated_at` - Time the latest version of the policy was created, in [RFC3339 format](https://tools.ietf.org/html/rfc3339#section-5.8).
* `version_expected_effective_at` - Time the latest version of the policy is expected to take effect, in [RFC3339 format](https://tools.ietf.org/html/rfc3339#section-5.8).

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `5m`)
* `update` - (Default `5m`)
* `delete` - (Default `5m`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_ec2_networking_flex_cost_allocation_policy.example
  identity = {
    id = "fcap-0123456789abcdef0"
  }
}

resource "aws_ec2_networking_flex_cost_allocation_policy" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `id` - (String) ID of the policy.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Networking Flexible Cost Allocation policies using the `id`. For example:

```terraform
import {
  to = aws_ec2_networking_flex_cost_allocation_policy.example
  id = "fcap-0123456789abcdef0"
}
```

Using `terraform import`, import Networking Flexible Cost Allocation policies using the `id`. For example:

```console
% terraform import aws_ec2_networking_flex_cost_allocation_policy.example fcap-0123456789abcdef0
```

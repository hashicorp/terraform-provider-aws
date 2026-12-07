---
subcategory: "VPC Lattice"
layout: "aws"
page_title: "AWS: aws_vpclattice_resource_policy"
description: |-
  Terraform resource for managing an AWS VPC Lattice Resource Policy.
---

# Resource: aws_vpclattice_resource_policy

Terraform resource for managing an AWS VPC Lattice Resource Policy.

## Example Usage

### Basic Usage

```terraform
data "aws_caller_identity" "current" {}
data "aws_partition" "current" {}

resource "aws_vpclattice_service_network" "example" {
  name = "example-vpclattice-service-network"
}

resource "aws_vpclattice_resource_policy" "example" {
  resource_arn = aws_vpclattice_service_network.example.arn

  policy = jsonencode({
    Version = "2012-10-17",
    Statement = [{
      Sid    = "test-pol-principals-6"
      Effect = "Allow"
      Principal = {
        "AWS" = "arn:${data.aws_partition.current.partition}:iam::${data.aws_caller_identity.current.account_id}:root"
      }
      Action = [
        "vpc-lattice:CreateServiceNetworkVpcAssociation",
        "vpc-lattice:CreateServiceNetworkServiceAssociation",
        "vpc-lattice:GetServiceNetwork"
      ]
      Resource = aws_vpclattice_service_network.example.arn
    }]
  })
}
```

## Argument Reference

This resource supports the following arguments:

* `policy` - (Required) IAM policy. The policy string in JSON must not contain newlines or blank lines.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `resource_arn` - (Required) ID or ARN of the service network or service for which the policy is created.

## Attribute Reference

This resource exports no additional attributes.

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import VPC Lattice Resource Policy using the `resource_arn`. For example:

```terraform
import {
  to = aws_vpclattice_resource_policy.example
  id = "rft-8012925589"
}
```

Using `terraform import`, import VPC Lattice Resource Policy using the `resource_arn`. For example:

```console
% terraform import aws_vpclattice_resource_policy.example rft-8012925589
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `vpc-lattice:GetResourcePolicy`

### Write (`apply`)

- `vpc-lattice:DeleteResourcePolicy`
- `vpc-lattice:GetResourcePolicy`
- `vpc-lattice:PutResourcePolicy`

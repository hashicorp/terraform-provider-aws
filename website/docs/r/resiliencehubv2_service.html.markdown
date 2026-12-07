---
subcategory: "Resilience Hub V2"
layout: "aws"
page_title: "AWS: aws_resiliencehubv2_service"
description: |-
  Terraform resource for managing an AWS Resilience Hub V2 Service.
---

# Resource: aws_resiliencehubv2_service

Terraform resource for managing an AWS Resilience Hub V2 Service.

A service is the primary building block in Resilience Hub. It comprises AWS resources, code, and observability that together deliver a specific capability. Services can be associated with a resilience policy and a permission model for resource discovery.

~> **NOTE:** The IAM role named in `permission_model.invoker_role_name` must already exist in the account before the service is created.

## Example Usage

### Basic Usage

```terraform
resource "aws_resiliencehubv2_service" "example" {
  name    = "example-service"
  regions = ["us-west-2"]

  permission_model {
    invoker_role_name = "AWSResilienceHubAssessmentRole"
  }
}
```

### With Policy

```terraform
resource "aws_resiliencehubv2_policy" "example" {
  name = "example-policy"

  availability_slo {
    target = 99.9
  }
}

resource "aws_resiliencehubv2_service" "example" {
  name        = "example-service"
  description = "Production API service"
  policy_arn  = aws_resiliencehubv2_policy.example.arn
  regions     = ["us-west-2", "us-east-1"]

  permission_model {
    invoker_role_name = "AWSResilienceHubAssessmentRole"
  }

  tags = {
    Environment = "production"
  }
}
```

### With Associated Systems

```terraform
resource "aws_resiliencehubv2_system" "example" {
  name = "example-system"
}

resource "aws_resiliencehubv2_service" "example" {
  name    = "example-service"
  regions = ["us-west-2"]

  permission_model {
    invoker_role_name = "AWSResilienceHubAssessmentRole"
  }

  associated_system {
    system_arn = aws_resiliencehubv2_system.example.arn
  }
}
```

## Argument Reference

The following arguments are required:

* `name` - (Required) Name of the service. Changing this value requires creating a new resource.
* `permission_model` - (Required) Permission model for resource discovery. See [`permission_model` Block](#permission_model-block) below.
* `regions` - (Required) List of AWS regions where the service operates.

The following arguments are optional:

* `associated_system` - (Optional) Systems to associate with the service. See [`associated_system` Block](#associated_system-block) below.
* `dependency_discovery` - (Optional) Dependency discovery. Valid values: `ENABLED`, `DISABLED`.
* `description` - (Optional) Description of the service.
* `kms_key_id` - (Optional) KMS key ARN.
* `policy_arn` - (Optional) ARN of the resilience policy to associate with this service.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Map of tags to assign to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

### `associated_system` Block

The `associated_system` block supports:

* `system_arn` - (Required) ARN of the system to associate with the service.
* `user_journey_ids` - (Optional) List of user journey identifiers that associate the system with the service.

### `permission_model` Block

The `permission_model` block supports:

* `cross_account_role` - (Optional) Cross-account IAM role. See [`cross_account_role` Block](#cross_account_role-block) below.
* `invoker_role_name` - (Required) Name of the IAM role that Resilience Hub assumes for resource discovery.

### `cross_account_role` Block

The `cross_account_role` block supports:

* `cross_account_role_arn` - (Required) ARN of the IAM Role for the profile.
* `external_id` - (Optional) External ID used for assuming the cross-account role.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the service.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_resiliencehubv2_service.example
  identity = {
    arn = "arn:aws:resiliencehub:us-west-2:123456789012:service/example-service:abc123"
  }
}

resource "aws_resiliencehubv2_service" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

- `arn` (String) ARN of the Resilience Hub V2 Service.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Resilience Hub V2 Service using the `arn`. For example:

```terraform
import {
  to = aws_resiliencehubv2_service.example
  id = "arn:aws:resiliencehub:us-west-2:123456789012:service/example-service:abc123"
}
```

Using `terraform import`, import Resilience Hub V2 Service using the `arn`. For example:

```console
% terraform import aws_resiliencehubv2_service.example arn:aws:resiliencehub:us-west-2:123456789012:service/example-service:abc123
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `resiliencehub:GetService`
- `resiliencehub:ListTagsForResource`

### Write (`apply`)

- `iam:PassRole`
- `resiliencehub:CreateService`
- `resiliencehub:DeleteService`
- `resiliencehub:GetService`
- `resiliencehub:ListTagsForResource`
- `resiliencehub:TagResource`
- `resiliencehub:UntagResource`
- `resiliencehub:UpdateService`

---
subcategory: "CloudWatch Observability Admin"
layout: "aws"
page_title: "AWS: aws_observabilityadmin_telemetry_evaluation"
description: |-
  Manages an AWS CloudWatch Observability Admin Telemetry Evaluation.
---

# Resource: aws_observabilityadmin_telemetry_evaluation

Manages an AWS CloudWatch Observability Admin Telemetry Evaluation.

Telemetry evaluation begins onboarding the caller AWS account to the telemetry config feature, enabling CloudWatch to evaluate and discover the state of telemetry configuration for your AWS resources.

For more information, see the [AWS CloudWatch Observability Admin documentation](https://docs.aws.amazon.com/cloudwatch/latest/observabilityadmin/what-is-observabilityadmin.html).

~> **NOTE:** Only one telemetry evaluation can exist per account per region. Creating this resource enables the feature; destroying it disables the feature.

~> **NOTE:** Do not use this resource in an account where telemetry evaluation is centrally managed by an AWS Organization via [`aws_observabilityadmin_telemetry_evaluation_for_organization`](observabilityadmin_telemetry_evaluation_for_organization.html.markdown). In that case, the per-account `StartTelemetryEvaluation` API silently returns success without changing per-account state, and `GetTelemetryEvaluationStatus` reports the org-derived `RUNNING` status — so `terraform apply` appears to succeed. However, the matching `StopTelemetryEvaluation` call is rejected with `ValidationException: Telemetry evaluation is managed by the caller's organization`, so a later `terraform destroy` will fail and leave the resource in state. Use the organization variant from the management account instead.

## Example Usage

### Basic Usage

```terraform
resource "aws_observabilityadmin_telemetry_evaluation" "example" {}
```

### All Regions

```terraform
resource "aws_observabilityadmin_telemetry_evaluation" "example" {
  all_regions = true
}
```

### Specific Regions

```terraform
resource "aws_observabilityadmin_telemetry_evaluation" "example" {
  regions = ["us-east-1", "eu-west-1"]
}
```

## Argument Reference

The following arguments are optional:

* `all_regions` - (Optional) Whether to start telemetry evaluation in all AWS Regions where CloudWatch Observability Admin is available. The current region becomes the home region. Mutually exclusive with `regions`.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `regions` - (Optional) List of AWS Regions to include in multi-region telemetry evaluation. The current region is always implicitly included. Mutually exclusive with `all_regions`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `failure_reason` - Reason for the failure status. Only populated if `status` is `FAILED_START` or `FAILED_STOP`.
* `status` - Onboarding status of the telemetry config feature. Valid values: `NOT_STARTED`, `STARTING`, `FAILED_START`, `RUNNING`, `STOPPING`, `FAILED_STOP`, `STOPPED`.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

- `create` - (Default `5m`)
- `delete` - (Default `5m`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_observabilityadmin_telemetry_evaluation.example
  identity = {
    region = "us-west-2"
  }
}

resource "aws_observabilityadmin_telemetry_evaluation" "example" {}
```

### Identity Schema

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import CloudWatch Observability Admin Telemetry Evaluation using the region name. For example:

```terraform
import {
  to = aws_observabilityadmin_telemetry_evaluation.example
  id = "us-west-2"
}
```

Using `terraform import`, import CloudWatch Observability Admin Telemetry Evaluation using the region name. For example:

```console
% terraform import aws_observabilityadmin_telemetry_evaluation.example us-west-2
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `observabilityadmin:GetTelemetryEvaluationStatus`

### Write (`apply`)

- `observabilityadmin:GetTelemetryEvaluationStatus`
- `observabilityadmin:StartTelemetryEvaluation`
- `observabilityadmin:StopTelemetryEvaluation`

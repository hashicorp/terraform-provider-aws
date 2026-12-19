---
subcategory: "Continuum"
layout: "aws"
page_title: "AWS: aws_continuum_collector"
description: |-
  Manages the AWS Continuum collector.
---

# Resource: aws_continuum_collector

Manages the AWS Continuum collector for an account and Region. The collector provisions an AWS Config service-linked recorder, a versioned S3 bucket and a KMS key that Continuum uses to gather infrastructure context. Each account can have one collector per Region.

## Example Usage

### Basic Usage

```terraform
resource "aws_continuum_collector" "example" {}
```

### With Kubernetes Cluster Role

```terraform
resource "aws_continuum_collector" "example" {
  kubernetes_cluster_role {
    role_arn    = aws_iam_role.example.arn
    external_id = "example-external-id"
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `kubernetes_cluster_role` - (Optional) IAM role configuration that Continuum uses to read Kubernetes cluster context. See [`kubernetes_cluster_role`](#kubernetes_cluster_role-block) below.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `type` - (Optional, Forces new resource) Collector type. Valid values are `AWS_COLLECTOR`.

### `kubernetes_cluster_role` Block

* `external_id` - (Optional, Sensitive) External ID that Continuum presents when assuming `role_arn`. Continuum does not return this value, so it is not populated by import.
* `role_arn` - (Required) ARN of the IAM role that Continuum assumes to read Kubernetes cluster context.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `collector_arn` - ARN of the collector.
* `collector_id` - ID of the collector.
* `config_recorder_arn` - ARN of the AWS Config recorder that the collector provisioned.
* `created_at` - Time the collector was created.
* `status` - Collector status: `ACTIVE` or `PENDING_DELETION`.
* `updated_at` - Time the collector was last updated.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `3m`)
* `delete` - (Default `3m`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_continuum_collector.example
  identity = {
    collector_id = "abcdef1234567890"
  }
}

resource "aws_continuum_collector" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `collector_id` (String) ID of the collector.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import `aws_continuum_collector` using the `collector_id`. For example:

```terraform
import {
  to = aws_continuum_collector.example
  id = "abcdef1234567890"
}
```

Using `terraform import`, import `aws_continuum_collector` using the `collector_id`. For example:

```console
% terraform import aws_continuum_collector.example abcdef1234567890
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `continuum:GetCollector`

### Write (`apply`)

- `continuum:CreateCollector`
- `continuum:DeleteCollector`
- `continuum:GetCollector`
- `continuum:UpdateCollector`
- `iam:PassRole`

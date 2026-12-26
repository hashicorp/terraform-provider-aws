---
subcategory: "X-Ray"
layout: "aws"
page_title: "AWS: aws_xray_sampling_rule"
description: |-
    Creates and manages an AWS XRay Sampling Rule.
---

# Resource: aws_xray_sampling_rule

Creates and manages an AWS XRay Sampling Rule.

## Example Usage

```terraform
resource "aws_xray_sampling_rule" "example" {
  rule_name      = "example"
  priority       = 9999
  version        = 1
  reservoir_size = 1
  fixed_rate     = 0.05
  url_path       = "*"
  host           = "*"
  http_method    = "*"
  service_type   = "*"
  service_name   = "*"
  resource_arn   = "*"

  attributes = {
    Hello = "Tris"
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `attributes` - (Optional) Matches attributes derived from the request.
* `fixed_rate` - (Required) Percentage of matching requests to instrument, after the reservoir is exhausted.
* `host` - (Required) Matches the hostname from a request URL.
* `http_method` - (Required) Matches the HTTP method of a request.
* `priority` - (Required) Priority of the sampling rule.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `reservoir_size` - (Required) Fixed number of matching requests to instrument per second, prior to applying the fixed rate. The reservoir is not used directly by services, but applies to all services using the rule collectively.
* `resource_arn` - (Required) Matches the ARN of the AWS resource on which the service runs.
* `rule_name` - (Optional) Name of the sampling rule.
* `service_name` - (Required) Matches the `name` that the service uses to identify itself in segments.
* `service_type` - (Required) Matches the `origin` that the service uses to identify its type in segments.
* `tags` - (Optional) Key-value mapping of resource tags. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.
* `url_path` - (Required) Matches the path from a request URL.
* `version` - (Required) Version of the sampling rule format (`1` )

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the sampling rule.
* `id` - Name of the sampling rule.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_xray_sampling_rule.example
  identity = {
    rule_name = "example-rule"
  }
}

resource "aws_xray_sampling_rule" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `rule_name` (String) Sampling rule name.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import XRay Sampling Rules using `rule_name`. For example:

```terraform
import {
  to = aws_xray_sampling_rule.example
  id = "example-rule"
}
```

Using `terraform import`, import XRay Sampling Rules using `rule_name`. For example:

```console
% terraform import aws_xray_sampling_rule.example example-rule
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `xray:GetSamplingRules`
- `xray:ListTagsForResource`

### Write (`apply`)

- `xray:CreateSamplingRule`
- `xray:DeleteSamplingRule`
- `xray:GetSamplingRules`
- `xray:ListTagsForResource`
- `xray:TagResource`
- `xray:UntagResource`
- `xray:UpdateSamplingRule`

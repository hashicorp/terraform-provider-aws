---
subcategory: "Inspector Classic"
layout: "aws"
page_title: "AWS: aws_inspector_assessment_target"
description: |-
  Provides an Inspector Classic Assessment Target.
---

# Resource: aws_inspector_assessment_target

Provides an Inspector Classic Assessment Target

## Example Usage

```terraform
resource "aws_inspector_resource_group" "bar" {
  tags = {
    Name = "foo"
    Env  = "bar"
  }
}

resource "aws_inspector_assessment_target" "foo" {
  name               = "assessment target"
  resource_group_arn = aws_inspector_resource_group.bar.arn
}
```

## Argument Reference

This resource supports the following arguments:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `name` - (Required) The name of the assessment target.
* `resource_group_arn` (Optional) Inspector Resource Group ARN stating tags for instance matching. If not specified, all EC2 instances in the current AWS account and region are included in the assessment target.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - The target assessment ARN.

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_inspector_assessment_target.example
  identity = {
    "arn" = "arn:aws:inspector:us-west-2:123456789012:target/0-12345678"
  }
}

resource "aws_inspector_assessment_target" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

- `arn` (String) ARN of the Inspector assessment target.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Inspector Classic Assessment Targets using their ARN. For example:

```terraform
import {
  to = aws_inspector_assessment_target.example
  id = "arn:aws:inspector:us-east-1:123456789012:target/0-xxxxxxx"
}
```

Using `terraform import`, import Inspector Classic Assessment Targets using their ARN. For example:

```console
% terraform import aws_inspector_assessment_target.example arn:aws:inspector:us-east-1:123456789012:target/0-xxxxxxx
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `inspector:DescribeAssessmentTargets`

### Write (`apply`)

- `inspector:CreateAssessmentTarget`
- `inspector:DeleteAssessmentTarget`
- `inspector:DescribeAssessmentTargets`
- `inspector:UpdateAssessmentTarget`

---
subcategory: "QuickSight"
layout: "aws"
page_title: "AWS: aws_quicksight_template_alias"
description: |-
  Terraform resource for managing an AWS QuickSight Template Alias.
---

# Resource: aws_quicksight_template_alias

Terraform resource for managing an AWS QuickSight Template Alias.

## Example Usage

### Basic Usage

```terraform
resource "aws_quicksight_template_alias" "example" {
  alias_name              = "example-alias"
  template_id             = aws_quicksight_template.test.template_id
  template_version_number = aws_quicksight_template.test.version_number
}
```

## Argument Reference

The following arguments are required:

* `alias_name` - (Required, Forces new resource) Display name of the template alias.
* `template_id` - (Required, Forces new resource) ID of the template.
* `template_version_number` - (Required) Version number of the template.

The following arguments are optional:

* `aws_account_id` - (Optional, Forces new resource) AWS account ID. Defaults to automatically determined account ID of the Terraform AWS provider.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the template alias.
* `id` - Comma-delimited string joining AWS account ID, template ID, and alias name.

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import QuickSight Template Alias using the AWS account ID, template ID, and alias name separated by a comma (`,`). For example:

```terraform
import {
  to = aws_quicksight_template_alias.example
  id = "123456789012,example-id,example-alias"
}
```

Using `terraform import`, import QuickSight Template Alias using the AWS account ID, template ID, and alias name separated by a comma (`,`). For example:

```console
% terraform import aws_quicksight_template_alias.example 123456789012,example-id,example-alias
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `quicksight:DescribeTemplateAlias`

### Write (`apply`)

- `quicksight:CreateTemplateAlias`
- `quicksight:DeleteTemplateAlias`
- `quicksight:DescribeTemplateAlias`
- `quicksight:UpdateTemplateAlias`

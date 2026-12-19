---
subcategory: "Resource Explorer"
layout: "aws"
page_title: "AWS: aws_resourceexplorer2_view"
description: |-
  Provides a resource to manage a Resource Explorer view.
---

# Resource: aws_resourceexplorer2_view

Provides a resource to manage a Resource Explorer view.

## Example Usage

```terraform
resource "aws_resourceexplorer2_index" "example" {
  type = "LOCAL"
}

resource "aws_resourceexplorer2_view" "example" {
  name = "exampleview"

  filters {
    filter_string = "resourcetype:ec2:instance"
  }

  included_property {
    name = "tags"
  }

  depends_on = [aws_resourceexplorer2_index.example]
}
```

## Argument Reference

This resource supports the following arguments:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `default_view` - (Optional) Specifies whether the view is the [_default view_](https://docs.aws.amazon.com/resource-explorer/latest/userguide/manage-views-about.html#manage-views-about-default) for the AWS Region. Default: `false`.
* `filters` - (Optional) Specifies which resources are included in the results of queries made using this view. See [Filters](#filters) below for more details.
* `included_property` - (Optional) Optional fields to be included in search results from this view. See [Included Properties](#included-properties) below for more details.
* `name` - (Required) The name of the view. The name must be no more than 64 characters long, and can include letters, digits, and the dash (-) character. The name must be unique within its AWS Region.
* `scope`- (Optional) The root ARN of the account, an organizational unit (OU), or an organization ARN. If left empty, the default is account.
* `tags` - (Optional) Key-value map of resource tags. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

### Filters

The `filters` block supports the following:

* `filter_string` - (Required) The string that contains the search keywords, prefixes, and operators to control the results that can be returned by a search operation. For more details, see [Search query syntax](https://docs.aws.amazon.com/resource-explorer/latest/userguide/using-search-query-syntax.html).

### Included Properties

The `included_property` block supports the following:

* `name` - (Required) The name of the property that is included in this view. Valid values: `tags`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the Resource Explorer view.
* `tags_all` - A map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_resourceexplorer2_view.example
  identity = {
    "arn" = "arn:aws:resource-explorer-2:us-east-1:123456789012:view/example-view/a1b2c3d4-5678-90ab-cdef-EXAMPLE11111"
  }
}

resource "aws_resourceexplorer2_view" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

- `arn` (String) ARN of the Resource Explorer view.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Resource Explorer views using the `arn`. For example:

```terraform
import {
  to = aws_resourceexplorer2_view.example
  id = "arn:aws:resource-explorer-2:us-west-2:123456789012:view/exampleview/e0914f6c-6c27-4b47-b5d4-6b28381a2421"
}
```

Using `terraform import`, import Resource Explorer views using the `arn`. For example:

```console
% terraform import aws_resourceexplorer2_view.example arn:aws:resource-explorer-2:us-west-2:123456789012:view/exampleview/e0914f6c-6c27-4b47-b5d4-6b28381a2421
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `resource-explorer-2:GetDefaultView`
- `resource-explorer-2:GetView`
- `resource-explorer-2:ListTagsForResource`

### Write (`apply`)

- `resource-explorer-2:AssociateDefaultView`
- `resource-explorer-2:CreateView`
- `resource-explorer-2:DeleteView`
- `resource-explorer-2:DisassociateDefaultView`
- `resource-explorer-2:GetDefaultView`
- `resource-explorer-2:GetView`
- `resource-explorer-2:ListTagsForResource`
- `resource-explorer-2:TagResource`
- `resource-explorer-2:UntagResource`
- `resource-explorer-2:UpdateView`

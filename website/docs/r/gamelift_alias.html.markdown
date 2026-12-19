---
subcategory: "GameLift"
layout: "aws"
page_title: "AWS: aws_gamelift_alias"
description: |-
  Provides a GameLift Alias resource.
---

# Resource: aws_gamelift_alias

Provides a GameLift Alias resource.

## Example Usage

```terraform
resource "aws_gamelift_alias" "example" {
  name        = "example-alias"
  description = "Example Description"

  routing_strategy {
    message = "Example Message"
    type    = "TERMINAL"
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `description` - (Optional) Description of the alias.
* `name` - (Required) Name of the alias.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `routing_strategy` - (Required) Fleet and/or routing type to use for the alias.
* `tags` - (Optional) Key-value map of resource tags. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

#### `routing_strategy` Block

* `fleet_id` - (Optional) ID of the GameLift Fleet to point the alias to.
* `message` - (Optional) Message text to be used with the `TERMINAL` routing strategy.
* `type` - (Required) Type of routing strategyE.g., `SIMPLE` or `TERMINAL`

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - Alias ARN.
* `id` - Alias ID.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import GameLift Aliases using the ID. For example:

```terraform
import {
  to = aws_gamelift_alias.example
  id = "<alias-id>"
}
```

Using `terraform import`, import GameLift Aliases using the ID. For example:

```console
% terraform import aws_gamelift_alias.example <alias-id>
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `gamelift:DescribeAlias`
- `gamelift:ListTagsForResource`

### Write (`apply`)

- `gamelift:CreateAlias`
- `gamelift:DeleteAlias`
- `gamelift:DescribeAlias`
- `gamelift:ListTagsForResource`
- `gamelift:TagResource`
- `gamelift:UntagResource`
- `gamelift:UpdateAlias`

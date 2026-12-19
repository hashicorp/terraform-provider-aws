---
subcategory: "Detective"
layout: "aws"
page_title: "AWS: aws_detective_graph"
description: |-
  Provides a resource to manage an Amazon Detective graph.
---

# Resource: aws_detective_graph

Provides a resource to manage an [AWS Detective Graph](https://docs.aws.amazon.com/detective/latest/APIReference/API_CreateGraph.html). As an AWS account may own only one Detective graph per region, provisioning multiple Detective graphs requires a separate provider configuration for each graph.

## Example Usage

```terraform
resource "aws_detective_graph" "example" {
  tags = {
    Name = "example-detective-graph"
  }
}
```

## Argument Reference

The following arguments are optional:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` -  (Optional) A map of tags to assign to the instance. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `graph_arn` - ARN of the Detective Graph.
* `created_time` - Date and time, in UTC and extended RFC 3339 format, when the Amazon Detective Graph was created.

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_detective_graph.example
  identity = {
    graph_arn = "arn:aws:detective:us-east-1:123456789101:graph:231684d34gh74g4bae1dbc7bd807d02d"
  }
}

resource "aws_detective_graph" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

- `graph_arn` (String) ARN of the Detective graph.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Detective graphs using `graph_arn`. For example:

```terraform
import {
  to = aws_detective_graph.example
  id = "arn:aws:detective:us-east-1:123456789101:graph:231684d34gh74g4bae1dbc7bd807d02d"
}
```

Using `terraform import`, import Detective graphs using `graph_arn`. For example:

```console
% terraform import aws_detective_graph.example arn:aws:detective:us-east-1:123456789101:graph:231684d34gh74g4bae1dbc7bd807d02d
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `detective:ListGraphs`
- `detective:ListTagsForResource`

### Write (`apply`)

- `detective:CreateGraph`
- `detective:DeleteGraph`
- `detective:ListGraphs`
- `detective:ListTagsForResource`
- `detective:TagResource`
- `detective:UntagResource`

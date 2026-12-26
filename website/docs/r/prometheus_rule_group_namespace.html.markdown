---
subcategory: "AMP (Managed Prometheus)"
layout: "aws"
page_title: "AWS: aws_prometheus_rule_group_namespace"
description: |-
  Manages an Amazon Managed Service for Prometheus (AMP) Rule Group Namespace
---

# Resource: aws_prometheus_rule_group_namespace

Manages an Amazon Managed Service for Prometheus (AMP) Rule Group Namespace

## Example Usage

```terraform
resource "aws_prometheus_workspace" "demo" {
}

resource "aws_prometheus_rule_group_namespace" "demo" {
  name         = "rules"
  workspace_id = aws_prometheus_workspace.demo.id
  data         = <<EOF
groups:
  - name: test
    rules:
    - record: metric:recording_rule
      expr: avg(rate(container_cpu_usage_seconds_total[5m]))
EOF
}
```

## Argument Reference

This resource supports the following arguments:

* `data` - (Required) the rule group namespace data that you want to be applied. See more [in AWS Docs](https://docs.aws.amazon.com/prometheus/latest/userguide/AMP-Ruler.html).
* `name` - (Required) Name of the rule group namespace.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Map of tags assigned to the resource. If configured with a provider [`default_tags` configuration block](/docs/providers/aws/index.html#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.
* `workspace_id` - (Required) ID of the prometheus workspace the rule group namespace should be linked to.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the rule group namespace.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](/docs/providers/aws/index.html#default_tags-configuration-block).

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_prometheus_rule_group_namespace.demo
  identity = {
    "arn" = "arn:aws:aps:us-west-2:123456789012:rulegroupsnamespace/IDstring/namespace_name"
  }
}

resource "aws_prometheus_rule_group_namespace" "demo" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

- `arn` (String) ARN of the Prometheus rule group namespace.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import the prometheus rule group namespace using the ARN. For example:

```terraform
import {
  to = aws_prometheus_rule_group_namespace.demo
  id = "arn:aws:aps:us-west-2:123456789012:rulegroupsnamespace/IDstring/namespace_name"
}
```

Using `terraform import`, import the prometheus rule group namespace using the ARN. For example:

```console
% terraform import aws_prometheus_rule_group_namespace.demo arn:aws:aps:us-west-2:123456789012:rulegroupsnamespace/IDstring/namespace_name
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `aps:DescribeRuleGroupsNamespace`
- `aps:ListTagsForResource`

### Write (`apply`)

- `aps:CreateRuleGroupsNamespace`
- `aps:DeleteRuleGroupsNamespace`
- `aps:DescribeRuleGroupsNamespace`
- `aps:ListTagsForResource`
- `aps:PutRuleGroupsNamespace`
- `aps:TagResource`
- `aps:UntagResource`

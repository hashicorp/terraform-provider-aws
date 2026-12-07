---
subcategory: "Glue"
layout: "aws"
page_title: "AWS: aws_glue_workflow"
description: |-
  Provides a Glue Workflow resource.
---

# Resource: aws_glue_workflow

Provides a Glue Workflow resource.
The workflow graph (DAG) can be build using the `aws_glue_trigger` resource.
See the example below for creating a graph with four nodes (two triggers and two jobs).

## Example Usage

```terraform
resource "aws_glue_workflow" "example" {
  name = "example"
}

resource "aws_glue_trigger" "example-start" {
  name          = "trigger-start"
  type          = "ON_DEMAND"
  workflow_name = aws_glue_workflow.example.name

  actions {
    job_name = "example-job"
  }
}

resource "aws_glue_trigger" "example-inner" {
  name          = "trigger-inner"
  type          = "CONDITIONAL"
  workflow_name = aws_glue_workflow.example.name

  predicate {
    conditions {
      job_name = "example-job"
      state    = "SUCCEEDED"
    }
  }

  actions {
    job_name = "another-example-job"
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `default_run_properties` - (Optional) Map of default run properties for this workflow. These properties are passed to all jobs associated to the workflow.
* `description` - (Optional) Description of the workflow.
* `max_concurrent_runs` - (Optional) Prevents exceeding the maximum number of concurrent runs of any of the component jobs. If you leave this parameter blank, there is no limit to the number of concurrent workflow runs.
* `name` - (Optional) Name you assign to this workflow.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Key-value map of resource tags. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of Glue Workflow
* `id` - Workflow name
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Glue Workflows using `name`. For example:

```terraform
import {
  to = aws_glue_workflow.MyWorkflow
  id = "MyWorkflow"
}
```

Using `terraform import`, import Glue Workflows using `name`. For example:

```console
% terraform import aws_glue_workflow.MyWorkflow MyWorkflow
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `glue:GetTags`
- `glue:GetWorkflow`

### Write (`apply`)

- `glue:CreateWorkflow`
- `glue:DeleteWorkflow`
- `glue:GetTags`
- `glue:GetWorkflow`
- `glue:TagResource`
- `glue:UntagResource`
- `glue:UpdateWorkflow`

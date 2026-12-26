---
subcategory: "Batch"
layout: "aws"
page_title: "AWS: aws_batch_scheduling_policy"
description: |-
  Provides a Batch Scheduling Policy resource.
---

# Resource: aws_batch_scheduling_policy

Provides a Batch Scheduling Policy resource.

## Example Usage

```terraform
resource "aws_batch_scheduling_policy" "example" {
  name = "example"

  fair_share_policy {
    compute_reservation = 1
    share_decay_seconds = 3600

    share_distribution {
      share_identifier = "A1*"
      weight_factor    = 0.1
    }

    share_distribution {
      share_identifier = "A2"
      weight_factor    = 0.2
    }
  }

  tags = {
    "Name" = "Example Batch Scheduling Policy"
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `fair_share_policy` - (Optional) Fair share scheduling policy details. The `fair_share_policy` block is documented below.
* `name` - (Required) Name of the scheduling policy.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Key-value map of resource tags. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

### `fair_share_policy` Block

A `fair_share_policy` block supports the following arguments:

* `compute_reservation` - (Optional) Value used to reserve some of the available maximum vCPU for fair share identifiers that have not yet been used. For more information, see [FairsharePolicy](https://docs.aws.amazon.com/batch/latest/APIReference/API_FairsharePolicy.html).
* `share_decay_seconds` - (Optional) Time period to use to calculate a fair share percentage for each fair share identifier in use, in seconds. For more information, see [FairsharePolicy](https://docs.aws.amazon.com/batch/latest/APIReference/API_FairsharePolicy.html).
* `share_distribution` - (Optional) One or more share distribution blocks which define the weights for the fair share identifiers for the fair share policy. For more information, see [FairsharePolicy](https://docs.aws.amazon.com/batch/latest/APIReference/API_FairsharePolicy.html). The `share_distribution` block is documented below.

### `share_distribution` Block

A `share_distribution` block supports the following arguments:

* `share_identifier` - (Required) Fair share identifier or fair share identifier prefix. For more information, see [ShareAttributes](https://docs.aws.amazon.com/batch/latest/APIReference/API_ShareAttributes.html).
* `weight_factor` - (Optional) Weight factor for the fair share identifier. For more information, see [ShareAttributes](https://docs.aws.amazon.com/batch/latest/APIReference/API_ShareAttributes.html).

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the scheduling policy.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Batch Scheduling Policy using the `arn`. For example:

```terraform
import {
  to = aws_batch_scheduling_policy.test_policy
  id = "arn:aws:batch:us-east-1:123456789012:scheduling-policy/sample"
}
```

Using `terraform import`, import Batch Scheduling Policy using the `arn`. For example:

```console
% terraform import aws_batch_scheduling_policy.test_policy arn:aws:batch:us-east-1:123456789012:scheduling-policy/sample
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `batch:DescribeSchedulingPolicies`
- `batch:ListTagsForResource`

### Write (`apply`)

- `batch:CreateSchedulingPolicy`
- `batch:DeleteSchedulingPolicy`
- `batch:DescribeSchedulingPolicies`
- `batch:ListTagsForResource`
- `batch:TagResource`
- `batch:UntagResource`
- `batch:UpdateSchedulingPolicy`

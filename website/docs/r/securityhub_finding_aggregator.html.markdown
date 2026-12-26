---
subcategory: "Security Hub"
layout: "aws"
page_title: "AWS: aws_securityhub_finding_aggregator"
description: |-
  Manages a Security Hub finding aggregator
---

# Resource: aws_securityhub_finding_aggregator

Manages a Security Hub finding aggregator. Security Hub needs to be enabled in a region in order for the aggregator to pull through findings.

## Example Usage

### All Regions Usage

The following example will enable the aggregator for every region.

```terraform
resource "aws_securityhub_account" "example" {}

resource "aws_securityhub_finding_aggregator" "example" {
  linking_mode = "ALL_REGIONS"

  depends_on = [aws_securityhub_account.example]
}
```

### All Regions Except Specified Regions Usage

The following example will enable the aggregator for every region except those specified in `specified_regions`.

```terraform
resource "aws_securityhub_account" "example" {}

resource "aws_securityhub_finding_aggregator" "example" {
  linking_mode      = "ALL_REGIONS_EXCEPT_SPECIFIED"
  specified_regions = ["eu-west-1", "eu-west-2"]

  depends_on = [aws_securityhub_account.example]
}
```

### Specified Regions Usage

The following example will enable the aggregator for every region specified in `specified_regions`.

```terraform
resource "aws_securityhub_account" "example" {}

resource "aws_securityhub_finding_aggregator" "example" {
  linking_mode      = "SPECIFIED_REGIONS"
  specified_regions = ["eu-west-1", "eu-west-2"]

  depends_on = [aws_securityhub_account.example]
}
```

### No Regions Usage

The following example will enable the aggregator but not link any AWS Regions to the home Region.

```terraform
resource "aws_securityhub_account" "example" {}

resource "aws_securityhub_finding_aggregator" "example" {
  linking_mode = "NO_REGIONS"

  depends_on = [aws_securityhub_account.example]
}
```

## Argument Reference

This resource supports the following arguments:

- `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
- `linking_mode` - (Required) Indicates whether to aggregate findings from all of the available Regions or from a specified list. The options are `ALL_REGIONS`, `ALL_REGIONS_EXCEPT_SPECIFIED`, `SPECIFIED_REGIONS` or `NO_REGIONS`. When `ALL_REGIONS` or `ALL_REGIONS_EXCEPT_SPECIFIED` are used, Security Hub will automatically aggregate findings from new Regions as Security Hub supports them and you opt into them.
- `specified_regions` - (Optional) List of regions to include or exclude (required if `linking_mode` is set to `ALL_REGIONS_EXCEPT_SPECIFIED` or `SPECIFIED_REGIONS`)

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

- `arn` - ARN of the Security Hub finding aggregator.

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_securityhub_finding_aggregator.example
  identity = {
    arn = "arn:aws:securityhub:eu-west-1:123456789012:finding-aggregator/abcd1234-abcd-1234-1234-abcdef123456"
  }
}

resource "aws_securityhub_finding_aggregator" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

- `arn` (String) Security Hub finding aggregator ARN.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Security Hub finding aggregators using `arn`. For example:

```terraform
import {
  to = aws_securityhub_finding_aggregator.example
  id = "arn:aws:securityhub:eu-west-1:123456789012:finding-aggregator/abcd1234-abcd-1234-1234-abcdef123456"
}
```

Using `terraform import`, import Security Hub finding aggregators using `arn`. For example:

```console
% terraform import aws_securityhub_finding_aggregator.example arn:aws:securityhub:eu-west-1:123456789012:finding-aggregator/abcd1234-abcd-1234-1234-abcdef123456
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `securityhub:GetFindingAggregator`

### Write (`apply`)

- `securityhub:CreateFindingAggregator`
- `securityhub:DeleteFindingAggregator`
- `securityhub:GetFindingAggregator`
- `securityhub:UpdateFindingAggregator`

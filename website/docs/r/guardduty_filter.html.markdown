---
subcategory: "GuardDuty"
layout: "aws"
page_title: "AWS: aws_guardduty_filter"
description: |-
  Provides a resource to manage a GuardDuty filter
---

# Resource: aws_guardduty_filter

Provides a resource to manage a GuardDuty filter.

## Example Usage

```terraform
resource "aws_guardduty_filter" "MyFilter" {
  name        = "MyFilter"
  action      = "ARCHIVE"
  detector_id = aws_guardduty_detector.example.id
  rank        = 1

  finding_criteria {
    criterion {
      field  = "region"
      equals = ["eu-west-1"]
    }

    criterion {
      field      = "service.additionalInfo.threatListName"
      not_equals = ["some-threat", "another-threat"]
    }

    criterion {
      field        = "updatedAt"
      greater_than = "2020-01-01T00:00:00Z"
      less_than    = "2020-02-01T00:00:00Z"
    }

    criterion {
      field                 = "severity"
      greater_than_or_equal = "4"
    }
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `action` - (Required) Action that is to be applied to the findings that match the filter. Can be one of `ARCHIVE` or `NOOP`.
* `description` - (Optional) Description of the filter.
* `detector_id` - (Required) ID of a GuardDuty detector, attached to your account.
* `finding_criteria` - (Required) Criteria to be used in the filter for querying findings. Contains one or more `criterion` blocks, documented [below](#criterion-block).
* `name` - (Required) Name of your filter.
* `rank` - (Required) Position of the filter in the list of current filters. Also specifies the order in which this filter is applied to the findings.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Tags that you want to add to the Filter resource. A tag consists of a key and a value. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

### `criterion` Block

The `criterion` block supports the following:

* `equals` - (Optional) List of string values to be evaluated.
* `field` - (Required) Name of the field to be evaluated. The full list of field names can be found in [AWS documentation](https://docs.aws.amazon.com/guardduty/latest/ug/guardduty_filter-findings.html#filter_criteria).
* `greater_than` - (Optional) Value to be evaluated. Accepts either an integer given as a string (i.e., enclosed in quotations) or a date in [RFC 3339 format](https://tools.ietf.org/html/rfc3339#section-5.8).
* `greater_than_or_equal` - (Optional) Value to be evaluated. Accepts either an integer given as a string (i.e., enclosed in quotations) or a date in [RFC 3339 format](https://tools.ietf.org/html/rfc3339#section-5.8).
* `less_than` - (Optional) Value to be evaluated. Accepts either an integer given as a string (i.e., enclosed in quotations) or a date in [RFC 3339 format](https://tools.ietf.org/html/rfc3339#section-5.8).
* `less_than_or_equal` - (Optional) Value to be evaluated. Accepts either an integer given as a string (i.e., enclosed in quotations) or a date in [RFC 3339 format](https://tools.ietf.org/html/rfc3339#section-5.8).
* `matches` - (Optional) List of string values to be evaluated as matching conditions.
* `not_equals` - (Optional) List of string values to be evaluated.
* `not_matches` - (Optional) List of string values to be evaluated as non-matching conditions.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the GuardDuty filter.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import GuardDuty filters using the detector ID and filter's name separated by a colon. For example:

```terraform
import {
  to = aws_guardduty_filter.MyFilter
  id = "00b00fd5aecc0ab60a708659477e9617:MyFilter"
}
```

Using `terraform import`, import GuardDuty filters using the detector ID and filter's name separated by a colon. For example:

```console
% terraform import aws_guardduty_filter.MyFilter 00b00fd5aecc0ab60a708659477e9617:MyFilter
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `guardduty:GetFilter`
- `guardduty:ListTagsForResource`

### Write (`apply`)

- `guardduty:CreateFilter`
- `guardduty:DeleteFilter`
- `guardduty:GetFilter`
- `guardduty:ListTagsForResource`
- `guardduty:TagResource`
- `guardduty:UntagResource`
- `guardduty:UpdateFilter`

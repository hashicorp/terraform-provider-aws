---
subcategory: "Backup"
layout: "aws"
page_title: "AWS: aws_backup_report_plan"
description: |-
  Provides an AWS Backup Report Plan resource.
---

# Resource: aws_backup_report_plan

Provides an AWS Backup Report Plan resource.

## Example Usage

```terraform
resource "aws_backup_report_plan" "example" {
  name        = "example_name"
  description = "example description"

  report_delivery_channel {
    formats = [
      "CSV",
      "JSON"
    ]
    s3_bucket_name = "example-bucket-name"
  }

  report_setting {
    report_template = "RESTORE_JOB_REPORT"
  }

  tags = {
    "Name" = "Example Report Plan"
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `description` - (Optional) Description of the report plan with a maximum of 1,024 characters.
* `name` - (Required) Unique name of the report plan. The name must be between 1 and 256 characters, starting with a letter, and consisting of letters, numbers, and underscores.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `report_delivery_channel` - (Required) Object that contains information about where and how to deliver your reports, specifically your Amazon S3 bucket name, S3 key prefix, and the formats of your reports. Detailed below.
* `report_setting` - (Required) Object that identifies the report template for the report. Reports are built using a report template. Detailed below.
* `tags` - (Optional) Metadata that you can assign to help organize the report plans you create. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

### `report_delivery_channel` Block

The `report_delivery_channel` configuration block supports the following arguments:

* `formats` - (Optional) List of the format of your reports: CSV, JSON, or both. If not specified, the default format is CSV.
* `s3_bucket_name` - (Required) Unique name of the S3 bucket that receives your reports.
* `s3_key_prefix` - (Optional) Prefix for where Backup Audit Manager delivers your reports to Amazon S3. The prefix is this part of the following path: s3://your-bucket-name/prefix/Backup/us-west-2/year/month/day/report-name. If not specified, there is no prefix.

### `report_setting` Block

The `report_setting` configuration block supports the following arguments:

* `accounts` - (Optional) List of accounts a report covers.
* `framework_arns` - (Optional) ARNs of the frameworks a report covers.
* `number_of_frameworks` - (Optional) Number of frameworks a report covers.
* `organization_units` - (Optional) List of Organizational Units a report covers.
* `regions` - (Optional) List of regions a report covers.
* `report_template` - (Required) Report template for the report. Reports are built using a report template. The report templates are: `RESOURCE_COMPLIANCE_REPORT` | `CONTROL_COMPLIANCE_REPORT` | `BACKUP_JOB_REPORT` | `COPY_JOB_REPORT` | `RESTORE_JOB_REPORT`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the backup report plan.
* `creation_time` - Date and time that a report plan is created, in Unix format and Coordinated Universal Time (UTC).
* `deployment_status` - Deployment status of a report plan. The statuses are: `CREATE_IN_PROGRESS` | `UPDATE_IN_PROGRESS` | `DELETE_IN_PROGRESS` | `COMPLETED`.
* `id` - ID of the backup report plan.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Backup Report Plan using the `id` which corresponds to the name of the Backup Report Plan. For example:

```terraform
import {
  to = aws_backup_report_plan.test
  id = "<id>"
}
```

Using `terraform import`, import Backup Report Plan using the `id` which corresponds to the name of the Backup Report Plan. For example:

```console
% terraform import aws_backup_report_plan.test <id>
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `backup:DescribeReportPlan`
- `backup:ListTags`

### Write (`apply`)

- `backup:CreateReportPlan`
- `backup:DeleteReportPlan`
- `backup:DescribeReportPlan`
- `backup:ListTags`
- `backup:TagResource`
- `backup:UntagResource`
- `backup:UpdateReportPlan`

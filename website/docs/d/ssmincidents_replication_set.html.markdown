---
subcategory: "SSM Incident Manager Incidents"
layout: "aws"
page_title: "AWS: aws_ssmincidents_replication_set"
description: |-
  Terraform data source for managing an incident replication set in AWS Systems Manager Incident Manager.
---

# Data Source: aws_ssmincidents_replication_set

~> **NOTE:** The AWS Region specified by a Terraform provider must always be one of the Regions specified for the replication set.

Use this Terraform data source to manage a replication set in AWS Systems Manager Incident Manager.

## Example Usage

### Basic Usage

```terraform
data "aws_ssmincidents_replication_set" "example" {}
```

## Argument Reference

This data source does not support any arguments.

## Attribute Reference

This data source exports the following attributes in addition to the arguments above:

* `arn` - ARN of the replication set.
* `created_by` - The ARN of the user who created the replication set.
* `deletion_protected` - If `true`, the last remaining Region in a replication set can’t be deleted.
* `last_modified_by` - The ARN of the user who last modified the replication set.
* `region` - (**Deprecated**) The replication set's Regions. Use `regions` instead.
* `regions` - The replication set's Regions.
* `status` - The overall status of a replication set.
    * Valid Values: `ACTIVE` | `CREATING` | `UPDATING` | `DELETING` | `FAILED`
* `tags` - All tags applied to the replication set.

The `regions` configuration block exports the following attributes for each Region:

* `name` - The name of the Region.
* `kms_key_arn` - ARN of the KMS encryption key.
* `status` - The current status of the Region.
    * Valid Values: `ACTIVE` | `CREATING` | `UPDATING` | `DELETING` | `FAILED`
* `status_message` - More information about the status of a Region.

## IAM Permissions

The following permissions are required to read this data source.

### Read (`plan`)

- `ssm-incidents:GetReplicationSet`
- `ssm-incidents:ListReplicationSets`
- `ssm-incidents:ListTagsForResource`

---
subcategory: "Verified Access"
layout: "aws"
page_title: "AWS: aws_verifiedaccess_group"
description: |-
  Terraform resource for managing a Verified Access Group.
---

# Resource: aws_verifiedaccess_group

Terraform resource for managing a Verified Access Group.

## Example Usage

### Basic Usage

```terraform
resource "aws_verifiedaccess_group" "example" {
  verifiedaccess_instance_id = aws_verifiedaccess_instance.example.id
}
```

### Usage with KMS Key

```terraform
resource "aws_kms_key" "test_key" {
  description = "KMS key for Verified Access Group test"
}

resource "aws_verifiedaccess_group" "test" {
  verifiedaccess_instance_id = aws_verifiedaccess_instance_trust_provider_attachment.test.verifiedaccess_instance_id

  sse_configuration {
    kms_key_arn = aws_kms_key.test_key.arn
  }
}
```

## Argument Reference

The following arguments are required:

* `verifiedaccess_instance_id` - (Required) ID of the verified access instance this group is associated with.

The following arguments are optional:

* `description` - (Optional) Description of the verified access group.
* `policy_document` - (Optional) Policy document that is associated with this resource.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `sse_configuration` - (Optional) Configuration block to use KMS keys for server-side encryption. [See below](#sse_configuration-block).
* `tags` - (Optional) Key-value mapping of resource tags. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

### `sse_configuration` Block

* `customer_managed_key_enabled` - (Optional) Whether the CMK should be used.
* `kms_key_arn` - (Optional) ARN of the KMS key to use.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `creation_time` - Timestamp when the access group was created.
* `deletion_time` - Timestamp when the access group was deleted.
* `last_updated_time` - Timestamp when the access group was last updated.
* `owner` - AWS account number owning this resource.
* `verifiedaccess_group_arn` - ARN of this verified access group.
* `verifiedaccess_group_id` - ID of this verified access group.

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `ec2:DescribeTags`
- `ec2:DescribeVerifiedAccessGroups`
- `ec2:GetVerifiedAccessGroupPolicy`

### Write (`apply`)

- `ec2:CreateTags`
- `ec2:CreateVerifiedAccessGroup`
- `ec2:DeleteTags`
- `ec2:DeleteVerifiedAccessGroup`
- `ec2:DescribeTags`
- `ec2:DescribeVerifiedAccessGroups`
- `ec2:GetVerifiedAccessGroupPolicy`
- `ec2:ModifyVerifiedAccessGroup`
- `ec2:ModifyVerifiedAccessGroupPolicy`

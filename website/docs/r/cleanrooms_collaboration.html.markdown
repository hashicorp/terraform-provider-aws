---
subcategory: "Clean Rooms"
layout: "aws"
page_title: "AWS: aws_cleanrooms_collaboration"
description: |-
  Provides a Clean Rooms Collaboration.
---

# Resource: aws_cleanrooms_collaboration

Provides a AWS Clean Rooms collaboration.
All members included in the definition will be invited to join the collaboration and can create memberships.

## Example Usage

```terraform
resource "aws_cleanrooms_collaboration" "test_collaboration" {
  name                     = "terraform-example-collaboration"
  creator_member_abilities = ["CAN_QUERY", "CAN_RECEIVE_RESULTS"]
  creator_display_name     = "Creator "
  description              = "I made this collaboration with terraform!"
  query_log_status         = "DISABLED"
  analytics_engine         = "SPARK"

  data_encryption_metadata {
    allow_clear_text                            = true
    allow_duplicates                            = true
    allow_joins_on_columns_with_different_names = true
    preserve_nulls                              = false
  }

  member {
    account_id       = 123456789012
    display_name     = "Other member"
    member_abilities = []
  }

  tags = {
    Project = "Terraform"
  }
}
```

## Argument Reference

The following arguments are required:

* `creator_display_name` - (Required - Forces new resource) - Name for the member record for the collaboration creator.
* `creator_member_abilities` - (Required - Forces new resource) - List of member abilities for the creator of the collaboration. Valid values [may be found here](https://docs.aws.amazon.com/clean-rooms/latest/apireference/API_CreateCollaboration.html#API-CreateCollaboration-request-creatorMemberAbilities).
* `description` - (Required) - Description for a collaboration.
* `name` - (Required) - Name of the collaboration.  Collaboration names do not need to be unique.
* `query_log_status` - (Required - Forces new resource) Whether members of the collaboration can enable query logs within their own memberships. Valid values [may be found here](https://docs.aws.amazon.com/clean-rooms/latest/apireference/API_CreateCollaboration.html#API-CreateCollaboration-request-queryLogStatus).

The following arguments are optional:

* `analytics_engine` - (Optional) Analytics engine used by the collaboration. Valid values are `CLEAN_ROOMS_SQL` (deprecated) and `SPARK`.
* `data_encryption_metadata` - (Optional - Forces new resource) Collection of settings which determine how the [c3r client](https://docs.aws.amazon.com/clean-rooms/latest/userguide/crypto-computing.html) will encrypt data for use within this collaboration. [See below](#data_encryption_metadata-configuration-block).
* `member` - (Optional - Forces new resource) Additional members of the collaboration which will be invited to join the collaboration. [See below](#member-configuration-block).
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Key value pairs which tag the collaboration.

### `data_encryption_metadata` Configuration Block

* `allow_clear_text` - (Required - Forces new resource) Whether encrypted tables can contain cleartext data. This is a boolean field.
* `allow_duplicates` - (Required - Forces new resource) Whether Fingerprint columns can contain duplicate entries. This is a boolean field.
* `allow_joins_on_columns_with_different_names` - (Required - Forces new resource) Whether Fingerprint columns can be joined on any other Fingerprint column with a different name. This is a boolean field.
* `preserve_nulls` - (Required - Forces new resource) Whether NULL values are to be copied as NULL to encrypted tables (true) or cryptographically processed (false).

### `member` Configuration Block

* `account_id` - (Required - Forces new resource) Account ID for the invited member.
* `display_name` - (Required - Forces new resource) Display name for the invited member.
* `member_abilities` - (Required - Forces new resource) List of abilities for the invited member. Valid values [may be found here](https://docs.aws.amazon.com/clean-rooms/latest/apireference/API_CreateCollaboration.html#API-CreateCollaboration-request-creatorMemberAbilities).

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the collaboration.
* `create_time` - Date and time the collaboration was created.
* `id` - ID of the collaboration.
* `member.status` - For each member included in the collaboration an additional computed attribute of status is added. These values [may be found here](https://docs.aws.amazon.com/clean-rooms/latest/apireference/API_MemberSummary.html#API-Type-MemberSummary-status).
* `update_time` - Date and time the collaboration was last updated.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

- `create` - (Default `1m`)
- `update` - (Default `1m`)
- `delete` - (Default `1m`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_cleanrooms_collaboration.collaboration
  identity = {
    id = "1234abcd-12ab-34cd-56ef-1234567890ab"
  }
}

resource "aws_cleanrooms_collaboration" "collaboration" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `id` - (String) ID of the cleanrooms collaboration.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import `aws_cleanrooms_collaboration` using the `id`. For example:

```terraform
import {
  to = aws_cleanrooms_collaboration.collaboration
  id = "1234abcd-12ab-34cd-56ef-1234567890ab"
}
```

Using `terraform import`, import `aws_cleanrooms_collaboration` using the `id`. For example:

```console
% terraform import aws_cleanrooms_collaboration.collaboration 1234abcd-12ab-34cd-56ef-1234567890ab
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `cleanrooms:GetCollaboration`
- `cleanrooms:ListMembers`
- `cleanrooms:ListTagsForResource`

### Write (`apply`)

- `cleanrooms:CreateCollaboration`
- `cleanrooms:DeleteCollaboration`
- `cleanrooms:GetCollaboration`
- `cleanrooms:ListMembers`
- `cleanrooms:ListTagsForResource`
- `cleanrooms:TagResource`
- `cleanrooms:UntagResource`
- `cleanrooms:UpdateCollaboration`

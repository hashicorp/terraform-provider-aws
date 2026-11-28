---
subcategory: "Lex V2 Models"
layout: "aws"
page_title: "AWS: aws_lexv2models_slot_type"
description: |-
  Terraform resource for managing an AWS Lex V2 Models Slot Type.
---

# Resource: aws_lexv2models_slot_type

Terraform resource for managing an AWS Lex V2 Models Slot Type.

## Example Usage

### Basic Usage

```terraform
resource "aws_lexv2models_bot" "example" {
  name                        = "example"
  idle_session_ttl_in_seconds = 60
  role_arn                    = aws_iam_role.example.arn

  data_privacy {
    child_directed = true
  }
}

resource "aws_lexv2models_bot_locale" "example" {
  locale_id                        = "en_US"
  bot_id                           = aws_lexv2models_bot.example.id
  bot_version                      = "DRAFT"
  n_lu_intent_confidence_threshold = 0.7
}

resource "aws_lexv2models_bot_version" "example" {
  bot_id = aws_lexv2models_bot.example.id
  locale_specification = {
    (aws_lexv2models_bot_locale.example.locale_id) = {
      source_bot_version = "DRAFT"
    }
  }
}

resource "aws_lexv2models_slot_type" "example" {
  bot_id      = aws_lexv2models_bot.example.id
  bot_version = aws_lexv2models_bot_locale.example.bot_version
  name        = "example"
  locale_id   = aws_lexv2models_bot_locale.example.locale_id
}
```

### value_selection_setting Usage

```terraform
resource "aws_lexv2models_slot_type" "example" {
  bot_id      = aws_lexv2models_bot.example.id
  bot_version = aws_lexv2models_bot_locale.example.bot_version
  name        = "example"
  locale_id   = aws_lexv2models_bot_locale.example.locale_id

  value_selection_setting {
    resolution_strategy = "OriginalValue"

    advanced_recognition_setting {
      audio_recognition_strategy = "UseSlotValuesAsCustomVocabulary"
    }
  }

  slot_type_values {
    sample_value {
      value = "exampleValue"
    }
  }
}
```

## Argument Reference

The following arguments are required:

* `bot_id` - (Required) Identifier of the bot associated with this slot type.
* `bot_version` - (Required) Version of the bot associated with this slot type.
* `locale_id` - (Required) Identifier of the language and locale where this slot type is used. All of the bots, slot types, and slots used by the intent must have the same locale.
* `name` - (Required) Name of the slot type.

The following arguments are optional:

* `account` - (Optional) AWS account ID where this resource will be managed. Defaults to the account of the provider's credentials. See the [Per-Resource Account guide](https://registry.terraform.io/providers/hashicorp/aws/latest/docs/guides/per-resource-account).
* `composite_slot_type_setting` - (Optional) Specifications for a composite slot type. See the [`composite_slot_type_setting`](#composite_slot_type_setting-block) block below.
* `description` - (Optional) Description of the slot type.
* `external_source_setting` - (Optional) Type of external information used to create the slot type. See the [`external_source_setting`](#external_source_setting-block) block below.
* `parent_slot_type_signature` - (Optional) Built-in slot type used as a parent of this slot type. When you define a parent slot type, the new slot type has the configuration of the parent slot type. Only `AMAZON.AlphaNumeric` is supported.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `slot_type_values` - (Optional) List of SlotTypeValue objects that defines the values that the slot type can take. Each value can have a list of synonyms, additional values that help train the machine learning model about the values that it resolves for a slot. See the [`slot_type_values`](#slot_type_values-block) block below.
* `value_selection_setting` - (Optional) Strategy that Amazon Lex uses to select a value from the list of possible values. See the [`value_selection_setting`](#value_selection_setting-block) block below.

### `composite_slot_type_setting` Block

* `sub_slots` - (Optional) Sub slots in the composite slot. See the [`sub_slots`](#sub_slots-block) block below.

### `sub_slots` Block

* `name` - (Required) Name of a constituent sub slot inside a composite slot.
* `slot_type_id` - (Required) Unique identifier assigned to a slot type. This refers to either a built-in slot type or the unique `slot_type_id` of a custom slot type.

### `external_source_setting` Block

* `grammar_slot_type_setting` - (Optional) Settings required for a slot type based on a grammar that you provide. See the [`grammar_slot_type_setting`](#grammar_slot_type_setting-block) block below.

### `grammar_slot_type_setting` Block

* `source` - (Optional) Source of the grammar used to create the slot type. See the [`source`](#source-block) block below.

### `source` Block

* `kms_key_arn` - (Required) KMS key required to decrypt the contents of the grammar, if any.
* `s3_bucket_name` - (Required) Name of the Amazon S3 bucket that contains the grammar source.
* `s3_object_key` - (Required) Path to the grammar in the Amazon S3 bucket.

### `slot_type_values` Block

* `sample_value` - (Optional) Value of the slot type entry. See the [`sample_value`](#sample_value-block) block below.
* `synonyms` - (Optional) List of additional values related to the slot type entry. See the [`synonyms`](#synonyms-block) block below.

### `sample_value` Block

* `value` - (Required) Value that can be used for a slot type.

### `synonyms` Block

* `value` - (Required) Value that can be used for a slot type.

### `value_selection_setting` Block

* `advanced_recognition_setting` - (Optional) Provides settings that enable advanced recognition settings for slot values. You can use this to enable using slot values as a custom vocabulary for recognizing user utterances. See the [`advanced_recognition_setting`](#advanced_recognition_setting-block) block below.
* `regex_filter` - (Optional) Regular expression used to validate the value of the slot. See the [`regex_filter`](#regex_filter-block) block below.
* `resolution_strategy` - (Required) Slot resolution strategy that Amazon Lex uses to return slot type values. Valid values are `OriginalValue`, `TopResolution`, and `Concatenation`.

### `advanced_recognition_setting` Block

* `audio_recognition_strategy` - (Optional) Enables using the slot values as a custom vocabulary for recognizing user utterances. Valid value is `UseSlotValuesAsCustomVocabulary`.

### `regex_filter` Block

* `pattern` - (Required) Regular expression used to validate the value of a slot.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - Comma-delimited string concatenating `bot_id`, `bot_version`, `locale_id`, and `slot_type_id`.
* `slot_type_id` - Unique identifier for the slot type.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `30m`)
* `update` - (Default `30m`)
* `delete` - (Default `30m`)

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Lex V2 Models Slot Type using a comma-delimited string concatenating `bot_id`, `bot_version`, `locale_id`, and `slot_type_id`. For example:

```terraform
import {
  to = aws_lexv2models_slot_type.example
  id = "bot-1234,DRAFT,en_US,slot_type-id-12345678"
}
```

Using `terraform import`, import Lex V2 Models Slot Type using using a comma-delimited string concatenating `bot_id`, `bot_version`, `locale_id`, and `slot_type_id`. For example:

```console
% terraform import aws_lexv2models_slot_type.example bot-1234,DRAFT,en_US,slot_type-id-12345678
```

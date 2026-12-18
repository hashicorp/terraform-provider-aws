---
subcategory: "Lex V2 Models"
layout: "aws"
page_title: "AWS: aws_lexv2models_slot"
description: |-
  Terraform resource for managing an AWS Lex V2 Models Slot.
---

# Resource: aws_lexv2models_slot

Terraform resource for managing an AWS Lex V2 Models Slot.

## Example Usage

### Basic Usage

```terraform
resource "aws_lexv2models_slot" "example" {
  bot_id      = aws_lexv2models_bot.example.id
  bot_version = aws_lexv2models_bot_version.example.bot_version
  intent_id   = aws_lexv2models_intent.example.id
  locale_id   = aws_lexv2models_bot_locale.example.locale_id
  name        = "example"
}
```

### `value_elicitation_setting` Example

~> When using `value_elicitation_setting`, if you do not provide a `prompt_attempts_specification`, AWS Lex will configure default `prompt_attempts_specification`s.
As a result, Terraform will report a difference in the configuration.
To avoid this behavior, include `prompt_attempts_specification` blocks matching the default configuration, as shown below.

```terraform
resource "aws_lexv2models_slot" "example" {
  bot_id      = aws_lexv2models_bot.test.id
  bot_version = aws_lexv2models_bot_locale.test.bot_version
  intent_id   = aws_lexv2models_intent.test.intent_id
  locale_id   = aws_lexv2models_bot_locale.test.locale_id
  name        = "example"

  value_elicitation_setting {
    slot_constraint = "Required"
    prompt_specification {
      allow_interrupt            = true
      max_retries                = 1
      message_selection_strategy = "Random"

      message_group {
        message {
          plain_text_message {
            value = "What is your favorite color?"
          }
        }
      }

      prompt_attempts_specification {
        allow_interrupt = true
        map_block_key   = "Initial"

        allowed_input_types {
          allow_audio_input = true
          allow_dtmf_input  = true
        }

        audio_and_dtmf_input_specification {
          start_timeout_ms = 4000

          audio_specification {
            end_timeout_ms = 640
            max_length_ms  = 15000
          }

          dtmf_specification {
            deletion_character = "*"
            end_character      = "#"
            end_timeout_ms     = 5000
            max_length         = 513
          }
        }

        text_input_specification {
          start_timeout_ms = 30000
        }
      }

      prompt_attempts_specification {
        allow_interrupt = true
        map_block_key   = "Retry1"

        allowed_input_types {
          allow_audio_input = true
          allow_dtmf_input  = true
        }

        audio_and_dtmf_input_specification {
          start_timeout_ms = 4000

          audio_specification {
            end_timeout_ms = 640
            max_length_ms  = 15000
          }

          dtmf_specification {
            deletion_character = "*"
            end_character      = "#"
            end_timeout_ms     = 5000
            max_length         = 513
          }
        }

        text_input_specification {
          start_timeout_ms = 30000
        }
      }

    }
  }
}
```

## Argument Reference

The following arguments are required:

* `bot_id` - (Required) Identifier of the bot associated with the slot.
* `bot_version` - (Required) Version of the bot associated with the slot.
* `intent_id` - (Required) Identifier of the intent that contains the slot.
* `locale_id` - (Required) Identifier of the language and locale that the slot will be used in.
* `name` - (Required) Name of the slot.
* `value_elicitation_setting` - (Required) Prompts that Amazon Lex sends to the user to elicit a response that provides the value for the slot. If you configure this block without `prompt_specification.*.prompt_attempts_specification`, AWS will provide default `prompt_attempts_specification` blocks for the initial prompt (map key `Initial`) and each retry attempt (map keys `Retry1`, `Retry2`, etc.). This will cause Terraform to report differences. Use the `value_elicitation_setting` configuration above in the [`value_elicitation_setting` example](#value_elicitation_setting-example) to avoid differences resulting from AWS default configurations. See the [`value_elicitation_setting`](#value_elicitation_setting-block) block below.

The following arguments are optional:

* `account` - (Optional) AWS account ID where this resource will be managed. Defaults to the account of the provider's credentials. See the [Per-Resource Account guide](https://registry.terraform.io/providers/hashicorp/aws/latest/docs/guides/per-resource-account).
* `description` - (Optional) Description of the slot.
* `multiple_values_setting` - (Optional) Whether the slot returns multiple values in one response. See the [`multiple_values_setting`](#multiple_values_setting-block) block below.
* `obfuscation_setting` - (Optional) How slot values are used in Amazon CloudWatch logs. See the [`obfuscation_setting`](#obfuscation_setting-block) block below.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `slot_type_id` - (Optional) Unique identifier for the slot type associated with this slot.
* `sub_slot_setting` - (Optional) Specifications for the constituent sub slots and the expression for the composite slot. See the [`sub_slot_setting`](#sub_slot_setting-block) block below.

### `multiple_values_setting` Block

* `allow_multiple_values` - (Optional) Whether a slot can return multiple values. When `true`, the slot may return more than one value in a response. When `false`, the slot returns only a single value. Multi-value slots are only available in the `en-US` locale.

### `obfuscation_setting` Block

* `obfuscation_setting_type` - (Required) Whether Amazon Lex obscures slot values in conversation logs. Valid values are `DefaultObfuscation` and `None`.

### `sub_slot_setting` Block

* `expression` - (Optional) Expression text for defining the constituent sub slots in the composite slot using logical `AND` and `OR` operators.
* `slot_specification` - (Optional) Specifications for the constituent sub slots of a composite slot. See the [`slot_specification`](#slot_specification-block) block below.

### `slot_specification` Block

* `map_block_key` - (Required) Name of the constituent sub slot.
* `slot_type_id` - (Required) Unique identifier assigned to the slot type.
* `value_elicitation_setting` - (Required) Elicitation setting details for constituent sub slots of a composite slot. See the [`slot_specification.value_elicitation_setting`](#slot_specificationvalue_elicitation_setting-block) block below.

### `value_elicitation_setting` Block

* `default_value_specification` - (Optional) List of default values for a slot. See the [`default_value_specification`](#default_value_specification-block) block below.
* `prompt_specification` - (Optional) Prompt that Amazon Lex uses to elicit the slot value from the user. See the [`prompt_specification`](#prompt_specification-block) block below.
* `sample_utterance` - (Optional) Specific pattern that users might use to respond to an Amazon Lex request for a slot value. See the [`sample_utterance`](#sample_utterance-block) block below.
* `slot_constraint` - (Required) Whether the slot is required or optional. Valid values are `Required` or `Optional`.
* `slot_resolution_setting` - (Optional) Information about whether assisted slot resolution is turned on for the slot or not. See the [`slot_resolution_setting`](#slot_resolution_setting-block) block below.
* `wait_and_continue_specification` - (Optional) Prompts that Amazon Lex uses while a bot is waiting for customer input. See the [`wait_and_continue_specification`](#wait_and_continue_specification-block) block below.

### `slot_specification.value_elicitation_setting` Block

* `default_value_specification` - (Optional) List of default values for a slot. See the [`default_value_specification`](#default_value_specification-block) block below.
* `prompt_specification` - (Optional) Prompt that Amazon Lex uses to elicit the slot value from the user. See the [`prompt_specification`](#prompt_specification-block) block below.
* `sample_utterance` - (Optional) Specific pattern that users might use to respond to an Amazon Lex request for a slot value. See the [`sample_utterance`](#sample_utterance-block) block below.
* `wait_and_continue_specification` - (Optional) Prompts that Amazon Lex uses while a bot is waiting for customer input. See the [`wait_and_continue_specification`](#wait_and_continue_specification-block) block below.

### `default_value_specification` Block

* `default_value_list` - (Required) List of default values. Amazon Lex chooses the default value to use in the order that they are presented in the list. See the [`default_value_list`](#default_value_list-block) block below.

### `default_value_list` Block

* `default_value` - (Required) Default value to use when a user doesn't provide a value for a slot.

### `prompt_specification` Block

* `allow_interrupt` - (Optional) Whether the user can interrupt a speech prompt from the bot.
* `max_retries` - (Required) Maximum number of times the bot tries to elicit a response from the user using this prompt.
* `message_group` - (Required) Configuration block for messages that Amazon Lex can send to the user. Amazon Lex chooses the actual message to send at runtime. See the [`message_group`](#message_group-block) block below.
* `message_selection_strategy` - (Optional) How a message is selected from a message group among retries. Valid values are `Random` and `Ordered`.
* `prompt_attempts_specification` - (Optional) Configuration block for advanced settings on each attempt of the prompt. See the [`prompt_attempts_specification`](#prompt_attempts_specification-block) block below.

### `message_group` Block

* `message` - (Required) Configuration block for the primary message that Amazon Lex should send to the user. See the [`message` and `variation`](#message-and-variation-block) block below.
* `variation` - (Optional) Configuration blocks for message variations to send to the user. When variations are defined, Amazon Lex chooses the primary message or one of the variations to send to the user. See the [`message` and `variation`](#message-and-variation-block) block below.

### `message` and `variation` Block

* `custom_payload` - (Optional) Configuration block for a message in a custom format defined by the client application. See the [`custom_payload`](#custom_payload-block) block below.
* `image_response_card` - (Optional) Configuration block for a message that defines a response card that the client application can show to the user. See the [`image_response_card`](#image_response_card-block) block below.
* `plain_text_message` - (Optional) Configuration block for a message in plain text format. See the [`plain_text_message`](#plain_text_message-block) block below.
* `ssml_message` - (Optional) Configuration block for a message in Speech Synthesis Markup Language (SSML). See the [`ssml_message`](#ssml_message-block) block below.

### `custom_payload` Block

* `value` - (Required) String that is sent to your application.

### `image_response_card` Block

* `button` - (Optional) Configuration blocks for buttons that should be displayed on the response card. The arrangement of the buttons is determined by the platform that displays the button. See the [`button`](#button-block) block below.
* `image_url` - (Optional) URL of an image to display on the response card. The image URL must be publicly available so that the platform displaying the response card has access to the image.
* `subtitle` - (Optional) Subtitle to display on the response card. The format of the subtitle is determined by the platform displaying the response card.
* `title` - (Required) Title to display on the response card. The format of the title is determined by the platform displaying the response card.

### `button` Block

* `text` - (Required) Text that appears on the button. Use this to tell the user what value is returned when they choose this button.
* `value` - (Required) Value returned to Amazon Lex when the user chooses this button. This must be one of the slot values configured for the slot.

### `plain_text_message` Block

* `value` - (Required) Message to send to the user.

### `ssml_message` Block

* `value` - (Required) SSML text that defines the prompt.

### `prompt_attempts_specification` Block

* `allow_interrupt` - (Optional) Whether the user can interrupt a speech prompt attempt from the bot.
* `allowed_input_types` - (Required) Configuration block for the allowed input types of the prompt attempt. See the [`allowed_input_types`](#allowed_input_types-block) block below.
* `audio_and_dtmf_input_specification` - (Optional) Configuration block for settings on audio and DTMF input. See the [`audio_and_dtmf_input_specification`](#audio_and_dtmf_input_specification-block) block below.
* `map_block_key` - (Required) Which attempt to configure. Valid values are `Initial`, `Retry1`, `Retry2`, `Retry3`, `Retry4`, `Retry5`.
* `text_input_specification` - (Optional) Configuration block for the settings on text input. See the [`text_input_specification`](#text_input_specification-block) block below.

### `allowed_input_types` Block

* `allow_audio_input` - (Required) Whether audio input is allowed.
* `allow_dtmf_input` - (Required) Whether DTMF input is allowed.

### `audio_and_dtmf_input_specification` Block

* `audio_specification` - (Optional) Configuration block for the settings on audio input. See the [`audio_specification`](#audio_specification-block) block below.
* `dtmf_specification` - (Optional) Configuration block for the settings on DTMF input. See the [`dtmf_specification`](#dtmf_specification-block) block below.
* `start_timeout_ms` - (Required) Time for which a bot waits before assuming that the customer isn't going to speak or press a key. This timeout is shared between Audio and DTMF inputs.

### `audio_specification` Block

* `end_timeout_ms` - (Required) Time for which a bot waits after the customer stops speaking to assume the utterance is finished.
* `max_length_ms` - (Required) Time for how long Amazon Lex waits before speech input is truncated and the speech is returned to application.

### `dtmf_specification` Block

* `deletion_character` - (Required) DTMF character that clears the accumulated DTMF digits and immediately ends the input.
* `end_character` - (Required) DTMF character that immediately ends input. If the user does not press this character, the input ends after the end timeout.
* `end_timeout_ms` - (Required) How long the bot should wait after the last DTMF character input before assuming that the input has concluded.
* `max_length` - (Required) Maximum number of DTMF digits allowed in an utterance.

### `text_input_specification` Block

* `start_timeout_ms` - (Required) Time for which a bot waits before re-prompting a customer for text input.

### `sample_utterance` Block

* `utterance` - (Required) Sample utterance that Amazon Lex uses to build its machine-learning model to recognize intents.

### `slot_resolution_setting` Block

* `slot_resolution_strategy` - (Required) Whether assisted slot resolution is turned on for the slot or not. Valid values are `EnhancedFallback` or `Default`. If the value is `EnhancedFallback`, assisted slot resolution is activated when Amazon Lex defaults to the `AMAZON.FallbackIntent`. If the value is `Default`, assisted slot resolution is turned off.

### `wait_and_continue_specification` Block

* `active` - (Optional) Whether the bot will wait for a user to respond. When this field is `false`, wait and continue responses for a slot aren't used. If the active field isn't specified, the default is `true`.
* `continue_response` - (Required) Response that Amazon Lex sends to indicate that the bot is ready to continue the conversation. See the [`continue_response`](#continue_response-block) block below.
* `still_waiting_response` - (Optional) Response that Amazon Lex sends periodically to the user to indicate that the bot is still waiting for input from the user. See the [`still_waiting_response`](#still_waiting_response-block) block below.
* `waiting_response` - (Required) Response that Amazon Lex sends to indicate that the bot is waiting for the conversation to continue. See the [`waiting_response`](#waiting_response-block) block below.

### `continue_response` Block

* `allow_interrupt` - (Optional) Whether the user can interrupt a speech response from Amazon Lex.
* `message_group` - (Required) Configuration blocks for responses that Amazon Lex can send to the user. Amazon Lex chooses the actual response to send at runtime. See the [`message_group`](#message_group-block) block below.

### `waiting_response` Block

* `allow_interrupt` - (Optional) Whether the user can interrupt a speech response from Amazon Lex.
* `message_group` - (Required) Configuration blocks for responses that Amazon Lex can send to the user. Amazon Lex chooses the actual response to send at runtime. See the [`message_group`](#message_group-block) block below.

### `still_waiting_response` Block

* `allow_interrupt` - (Optional) Whether the user can interrupt a speech response from Amazon Lex.
* `frequency_in_seconds` - (Required) How often a message should be sent to the user.
* `message_group` - (Required) One or more message groups, each containing one or more messages, that define the prompts that Amazon Lex sends to the user. See the [`message_group`](#message_group-block) block below.
* `timeout_in_seconds` - (Required) If Amazon Lex waits longer than this length of time for a response, it will stop sending messages.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - Comma-delimited string concatenating `bot_id`, `bot_version`, `intent_id`, `locale_id`, and `slot_id`.
* `slot_id` - Unique identifier associated with the slot.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `30m`)
* `update` - (Default `30m`)
* `delete` - (Default `30m`)

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Lex V2 Models Slot using the `id`. For example:

```terraform
import {
  to = aws_lexv2models_slot.example
  id = "bot-1234,1,intent-5678,en-US,slot-9012"
}
```

Using `terraform import`, import Lex V2 Models Slot using the `id`. For example:

```console
% terraform import aws_lexv2models_slot.example bot-1234,1,intent-5678,en-US,slot-9012
```

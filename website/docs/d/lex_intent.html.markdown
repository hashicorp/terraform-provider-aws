---
subcategory: "Lex Model Building"
layout: "aws"
page_title: "AWS: aws_lex_intent"
description: |-
  Provides details about a specific Amazon Lex Intent
---

# Data Source: aws_lex_intent

Provides details about a specific Amazon Lex Intent.

## Example Usage

```terraform
data "aws_lex_intent" "order_flowers" {
  name    = "OrderFlowers"
  version = "$LATEST"
}
```

## Argument Reference

This data source supports the following arguments:

* `account` - (Optional) AWS account ID where this data source will be read. Defaults to the account of the provider's credentials. See the [Per-Resource Account guide](https://registry.terraform.io/providers/hashicorp/aws/latest/docs/guides/per-resource-account).
* `name` - (Required) Name of the intent. The name is case sensitive.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `version` - (Optional) Version of the intent.

## Attribute Reference

This data source exports the following attributes in addition to the arguments above:

* `arn` - ARN of the Lex intent.
* `checksum` - Checksum identifying the version of the intent that was created. The checksum is not included as an argument because the resource will add it automatically when updating the intent.
* `created_date` - Date when the intent version was created.
* `description` - Description of the intent.
* `last_updated_date` - Date when the $LATEST version of this intent was updated.
* `parent_intent_signature` - Unique identifier for the built-in intent to base this intent on. To find the signature for an intent, see [Standard Built-in Intents](https://developer.amazon.com/public/solutions/alexa/alexa-skills-kit/docs/built-in-intent-ref/standard-intents) in the Alexa Skills Kit.

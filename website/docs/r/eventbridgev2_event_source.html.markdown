---
subcategory: "EventBridge V2"
layout: "aws"
page_title: "AWS: aws_eventbridgev2_event_source"
description: |-
  Manages an Amazon EventBridge V2 event source.
---

# Resource: aws_eventbridgev2_event_source

Manages an Amazon EventBridge V2 event source. An event source forwards events from an AWS service, a partner event source, or a webhook to an EventBridge V2 event bus.

-> **Note:** Webhook credentials are set with the Write-Only arguments `password_wo` and `secret_value_wo`. Write-Only arguments are supported in HashiCorp Terraform 1.11.0 and later. [Learn more](https://developer.hashicorp.com/terraform/language/resources/ephemeral#write-only-arguments).

## Example Usage

### AWS Service Events

```terraform
resource "aws_eventbridgev2_event_bus" "example" {
  name = "example"
}

resource "aws_eventbridgev2_event_source" "example" {
  name          = "example"
  event_bus_arn = aws_eventbridgev2_event_bus.example.arn

  configuration {
    aws_service_events_configuration {
      aws_service = "aws.s3"
      pattern = jsonencode({
        "detail-type" = ["Object Created"]
      })
    }
  }
}
```

### Webhook with a Generated Token

EventBridge generates the token and stores it in the AWS Secrets Manager secret exported as `webhook_secret_arn`. The role must allow `events:PutWebhookEvents` on the event bus and `secretsmanager:GetSecretValue` on the secret.

```terraform
resource "aws_eventbridgev2_event_source" "example" {
  name          = "example"
  event_bus_arn = aws_eventbridgev2_event_bus.example.arn

  configuration {
    webhook_events_configuration {
      role_arn              = aws_iam_role.example.arn
      metadata_http_headers = ["X-Event-Type"]

      auth_configuration {
        static_token_auth_configuration {
          token_http_header = "X-Webhook-Token"
        }
      }
    }
  }
}
```

### Webhook with Standard Webhooks HMAC Signatures

```terraform
resource "aws_eventbridgev2_event_source" "example" {
  name          = "example"
  event_bus_arn = aws_eventbridgev2_event_bus.example.arn

  configuration {
    webhook_events_configuration {
      role_arn = aws_iam_role.example.arn

      auth_configuration {
        hmac_auth_configuration {
          algorithm                  = "SHA256"
          encoding                   = "BASE64"
          signed_message_composition = "MESSAGE_ID_DOT_TIMESTAMP_DOT_BODY"
          signature_http_header      = "webhook-signature"
          signature_prefix           = "v1,"
          delimiter                  = " "
          timestamp_http_header      = "webhook-timestamp"
          message_id_http_header     = "webhook-id"
          secret_encoding            = "BASE64"
          secret_value_wo            = var.webhook_signing_secret
          secret_value_wo_version    = 1
        }
      }

      deduplication_configuration {
        deduplication_type = "CONTENT_BASED"
      }
    }
  }
}
```

## Argument Reference

The following arguments are required:

* `configuration` - (Required) Configuration of the events forwarded to the event bus. See [`configuration` Block](#configuration-block) below.
* `event_bus_arn` - (Required) ARN of the event bus to forward events to. Can be an event bus shared with this account through AWS RAM. Changing this value creates a new resource.
* `name` - (Required) Name of the event source. Must start with an alphanumeric character, contain only alphanumeric characters, periods (`.`), hyphens (`-`), and underscores (`_`), and must not begin with `aws.`. Changing this value creates a new resource.

The following arguments are optional:

* `description` - (Optional) Description of the event source.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Map of tags assigned to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

### `configuration` Block

The `configuration` block supports the following. Exactly one of `aws_service_events_configuration`, `partner_events_configuration`, or `webhook_events_configuration` must be specified. Changing between them creates a new resource.

* `aws_service_events_configuration` - (Optional) Forwards events from an AWS service. See [`aws_service_events_configuration` Block](#aws_service_events_configuration-block) below.
* `partner_events_configuration` - (Optional) Forwards events from a partner event source. See [`partner_events_configuration` Block](#partner_events_configuration-block) below.
* `webhook_events_configuration` - (Optional) Receives events from an external system over an HTTPS webhook. See [`webhook_events_configuration` Block](#webhook_events_configuration-block) below.

### `aws_service_events_configuration` Block

The `aws_service_events_configuration` block supports the following:

* `aws_service` - (Required) AWS service source identifier, for example `aws.s3`. Wildcards and lists are not supported.
* `on_failure_configuration` - (Optional) Destination for events that could not be forwarded. See [`on_failure_configuration` Block](#on_failure_configuration-block) below.
* `pattern` - (Optional) JSON event pattern that selects which of the service's events are forwarded. Do not include `source`, `account`, or `region` as top-level fields. If omitted, all events from the service are forwarded.

### `partner_events_configuration` Block

The `partner_events_configuration` block supports the following:

* `on_failure_configuration` - (Optional) Destination for events that could not be forwarded. See [`on_failure_configuration` Block](#on_failure_configuration-block) below.
* `partner_bus_kms_key_identifier` - (Optional) Identifier of the AWS KMS customer managed key used to encrypt events on the managed partner event bus. Can be a key ID, key ARN, alias name, or alias ARN.
* `partner_event_source_arn` - (Required) ARN of the partner event source to forward. Changing this value creates a new resource.
* `pattern` - (Optional) JSON event pattern that selects which of the partner event source's events are forwarded. If omitted, all events are forwarded.

### `on_failure_configuration` Block

The `on_failure_configuration` block supports the following:

* `arn` - (Required) ARN of the Amazon SQS queue that receives events that could not be forwarded.

### `webhook_events_configuration` Block

The `webhook_events_configuration` block supports the following:

* `auth_configuration` - (Required) How the webhook provider authenticates its requests. See [`auth_configuration` Block](#auth_configuration-block) below.
* `deduplication_configuration` - (Optional) Deduplicates the webhook's events on the event bus. If omitted, events are not deduplicated. See [`deduplication_configuration` Block](#deduplication_configuration-block) below.
* `kms_key_identifier` - (Optional) Identifier of the AWS KMS customer managed key that encrypts the webhook's secret in AWS Secrets Manager. Can be a key ID, key ARN, alias name, or alias ARN. If omitted, the AWS managed key `aws/secretsmanager` is used.
* `log_configuration` - (Optional) Log records that EventBridge delivers for the webhook's requests. If omitted, no logs are delivered. See [`log_configuration` Block](#log_configuration-block) below.
* `metadata_http_headers` - (Optional) Names of up to 20 HTTP request headers to add to each event's metadata. Header names are case-insensitive.
* `role_arn` - (Required) ARN of the IAM role that EventBridge assumes to put the webhook's events on the event bus. The role must allow `events:PutWebhookEvents` on the event bus, `secretsmanager:GetSecretValue` on the webhook's secret, and `kms:Decrypt` when `kms_key_identifier` is set.

### `auth_configuration` Block

The `auth_configuration` block supports the following. Exactly one of `basic_http_auth_configuration`, `hmac_auth_configuration`, or `static_token_auth_configuration` must be specified. Changing between them creates a new resource.

* `basic_http_auth_configuration` - (Optional) HTTP Basic authentication. See [`basic_http_auth_configuration` Block](#basic_http_auth_configuration-block) below.
* `hmac_auth_configuration` - (Optional) HMAC signature authentication. See [`hmac_auth_configuration` Block](#hmac_auth_configuration-block) below.
* `static_token_auth_configuration` - (Optional) Static token authentication. See [`static_token_auth_configuration` Block](#static_token_auth_configuration-block) below.

### `basic_http_auth_configuration` Block

The `basic_http_auth_configuration` block supports the following. Set both `username` and `password_wo`, or neither to have EventBridge generate the credentials.

* `password_wo` - (Optional, Write-Only) Password, 6 to 512 characters. Requires `password_wo_version`.
* `password_wo_version` - (Optional) Version of `password_wo`. Required when `password_wo` is set. Changing this value rotates the password to the current `password_wo`.
* `username` - (Optional) Username, 1 to 512 characters. EventBridge doesn't return the username, so it isn't set on import. Changing this value creates a new resource.

### `hmac_auth_configuration` Block

The `hmac_auth_configuration` block supports the following:

* `algorithm` - (Required) Hash algorithm the provider uses to compute the signature. Valid values: `SHA1`, `SHA256`.
* `delimiter` - (Optional) Separator between parts of the signature header value. Required when `timestamp_http_header` is the same header as `signature_http_header`.
* `encoding` - (Required) How the provider encodes the signature. Valid values: `BASE64`, `HEX`.
* `message_id_http_header` - (Optional) Name of the header that carries the message ID. Required when `signed_message_composition` is `MESSAGE_ID_DOT_TIMESTAMP_DOT_BODY`.
* `secret_encoding` - (Optional) How the secret is encoded. Valid values: `BASE64`, `RAW`. Defaults to `RAW`. Changing this value creates a new resource.
* `secret_value_wo` - (Optional, Write-Only) Signing key shared with the provider, 16 to 512 bytes (measured after decoding when `secret_encoding` is `BASE64`). If omitted, EventBridge generates one. Requires `secret_value_wo_version`.
* `secret_value_wo_version` - (Optional) Version of `secret_value_wo`. Required when `secret_value_wo` is set. Changing this value rotates the signing key to the current `secret_value_wo`.
* `signature_http_header` - (Required) Name of the header that carries the signature, for example `X-Hub-Signature-256`.
* `signature_prefix` - (Optional) Text that precedes the signature in the header value, for example `sha256=`.
* `signed_message_composition` - (Required) How the provider assembles the message it signs. Valid values: `BODY`, `TIMESTAMP_DOT_BODY`, `MESSAGE_ID_DOT_TIMESTAMP_DOT_BODY`.
* `timestamp_http_header` - (Optional) Name of the header that carries the request timestamp. Required when `signed_message_composition` is `TIMESTAMP_DOT_BODY` or `MESSAGE_ID_DOT_TIMESTAMP_DOT_BODY`. Not allowed with `BODY`.
* `timestamp_prefix` - (Optional) Text that precedes the timestamp in the header value, for example `t=`.
* `timestamp_tolerance_in_seconds` - (Optional) Maximum difference, in seconds, between the request timestamp and the time EventBridge receives the request. Valid values: `1` to `900`. Defaults to `300` when `timestamp_http_header` is set.

### `static_token_auth_configuration` Block

The `static_token_auth_configuration` block supports the following:

* `secret_value_wo` - (Optional, Write-Only) Token the provider sends, 6 to 512 characters. EventBridge compares it with the entire header value, so include any prefix such as `Bearer `. If omitted, EventBridge generates one. Requires `secret_value_wo_version`.
* `secret_value_wo_version` - (Optional) Version of `secret_value_wo`. Required when `secret_value_wo` is set. Changing this value rotates the token to the current `secret_value_wo`.
* `token_http_header` - (Required) Name of the header that carries the token, for example `X-Webhook-Token`.

### `deduplication_configuration` Block

The `deduplication_configuration` block supports the following:

* `deduplication_type` - (Required) How duplicate events are detected. Valid values: `CONTENT_BASED`.

### `log_configuration` Block

The `log_configuration` block supports the following:

* `include_payload` - (Optional) Whether the event payload is included in log records. Valid values: `FULL`, `ON_ERROR_ONLY`. Defaults to `ON_ERROR_ONLY`.
* `level` - (Required) Minimum log level. Valid values: `ERROR`, `INFO`, `OFF`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the event source.
* `creation_time` - Time the event source was created, in RFC3339 format.
* `last_modified_time` - Time the event source was last modified, in RFC3339 format.
* `revoked` - Whether the event bus owner has revoked the event source.
* `state` - Lifecycle state of the event source.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).
* `webhook_secret_arn` - ARN of the AWS Secrets Manager secret that holds the webhook's credential. Set for webhook event sources only.
* `webhook_url` - HTTPS URL to configure in the webhook provider. Set for webhook event sources only. This value is sensitive.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `10m`)
* `update` - (Default `10m`)
* `delete` - (Default `10m`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_eventbridgev2_event_source.example
  identity = {
    "arn" = "arn:aws:events:us-east-1:123456789012:event-sourcev2/aws.service/example/abcdefghij0123456789abcde"
  }
}

resource "aws_eventbridgev2_event_source" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

- `arn` (String) ARN of the event source.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import EventBridge V2 event sources using the `arn`. For example:

```terraform
import {
  to = aws_eventbridgev2_event_source.example
  id = "arn:aws:events:us-east-1:123456789012:event-sourcev2/aws.service/example/abcdefghij0123456789abcde"
}
```

Using `terraform import`, import EventBridge V2 event sources using the `arn`. For example:

```console
% terraform import aws_eventbridgev2_event_source.example arn:aws:events:us-east-1:123456789012:event-sourcev2/aws.service/example/abcdefghij0123456789abcde
```

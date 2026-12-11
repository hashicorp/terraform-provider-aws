---
subcategory: "CloudWatch Omni"
layout: "aws"
page_title: "AWS: aws_cloudwatchomni_slo"
description: |-
  Manages an Amazon CloudWatch Omni service level objective (SLO).
---

# Resource: aws_cloudwatchomni_slo

Manages an Amazon CloudWatch Omni service level objective (SLO).

An SLO measures a service level indicator (SLI) in a space against a reliability target over a time window.

## Example Usage

### Event-Based SLI

```terraform
resource "aws_cloudwatchomni_slo" "example" {
  space_id = aws_cloudwatchomni_space.example.space_id
  name     = "checkout-availability"

  objective {
    target = 99.9

    time_window {
      rolling {
        days = 30
      }
    }
  }

  service_attributes {
    service_name = "checkout"
  }

  sli {
    events {
      total {
        expression = "sum(increase(http_requests_total[$__interval]))"
        language   = "PROMQL"
      }

      good {
        expression = "sum(increase(http_requests_total{code=\"200\"}[$__interval]))"
        language   = "PROMQL"
      }
    }
  }
}
```

### Period-Based SLI With a Calendar Window

```terraform
resource "aws_cloudwatchomni_slo" "example" {
  space_id    = aws_cloudwatchomni_space.example.space_id
  name        = "checkout-latency"
  description = "p99 latency under 500 ms"

  objective {
    target                        = 99.5
    warning_budget_consumed_ratio = 0.5

    time_window {
      calendar {
        unit           = "WEEK"
        time_zone      = "Europe/London"
        week_start_day = "SUNDAY"
      }
    }
  }

  service_attributes {
    service_name                = "checkout"
    service_namespace           = "shop"
    deployment_environment_name = "prod"
  }

  sli {
    periods {
      period_minutes = 5

      query {
        expression = "histogram_quantile(0.99, sum(rate(http_request_duration_seconds_bucket[$__interval])) by (le))"
        language   = "PROMQL"
      }

      good {
        comparator = "LTE"
        threshold  = 0.5
      }
    }
  }
}
```

An SLO can't be deleted while an [`aws_cloudwatchomni_alert`](cloudwatchomni_alert.html) uses it. Terraform deletes the alert first when both are destroyed. If an SLO is replaced while an alert still refers to it, set `create_before_destroy` in the SLO's `lifecycle` block so the alert can move to the new SLO before the old one is deleted.

## Argument Reference

The following arguments are required:

* `name` - (Required) Display name of the SLO. Names don't have to be unique within a space.
* `objective` - (Required) Reliability target and the window it's measured over. See [`objective` Block](#objective-block) below.
* `service_attributes` - (Required) Service the SLO is about. These attributes are descriptive only. See [`service_attributes` Block](#service_attributes-block) below.
* `sli` - (Required) What the SLO measures. See [`sli` Block](#sli-block) below.
* `space_id` - (Required, Forces new resource) ID of the space to create the SLO in.

The following arguments are optional:

* `description` - (Optional) Description of the SLO.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Map of tags assigned to the resource. If configured with a provider [`default_tags` configuration block](/docs/providers/aws/index.html#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

### `objective` Block

* `target` - (Required) Target attainment as a percentage, greater than 0 and less than 100, with at most three decimal places. For example, `99.9`.
* `time_window` - (Required) Window the target is measured over. See [`time_window` Block](#time_window-block) below.
* `warning_budget_consumed_ratio` - (Optional) Share of the error budget consumed at which the SLO enters the `WARNING` state, greater than 0 and less than 1. If not set, the SLO never enters `WARNING`.

### `time_window` Block

Exactly one of the following must be set:

* `calendar` - (Optional) Calendar window. See [`calendar` Block](#calendar-block) below.
* `rolling` - (Optional) Rolling window. See [`rolling` Block](#rolling-block) below.

### `calendar` Block

* `time_zone` - (Optional) IANA time zone that defines the period boundaries, such as `Europe/London`. Defaults to `UTC`.
* `unit` - (Required) Calendar unit of the window. Valid values: `WEEK`, `MONTH`.
* `week_start_day` - (Optional) Day the week starts on. Only valid when `unit` is `WEEK`. Defaults to `MONDAY`.

### `rolling` Block

* `days` - (Required) Length of the window in days. Valid values: `1`, `7`, `28`, `30`.

### `service_attributes` Block

* `cloud_account_id` - (Optional) Cloud account the service runs in (OpenTelemetry `cloud.account.id`).
* `cloud_provider` - (Optional) Cloud provider the service runs on (OpenTelemetry `cloud.provider`), such as `aws`.
* `cloud_region` - (Optional) Cloud region the service runs in (OpenTelemetry `cloud.region`).
* `deployment_environment_name` - (Optional) Deployment environment of the service (OpenTelemetry `deployment.environment.name`), such as `prod`.
* `service_name` - (Required) Name of the service (OpenTelemetry `service.name`).
* `service_namespace` - (Optional) Namespace of the service (OpenTelemetry `service.namespace`).

### `sli` Block

Exactly one of the following must be set. Changing the SLI starts a new revision of the SLO.

* `events` - (Optional) Event-based SLI that counts good or bad events against all events. See [`events` Block](#events-block) below.
* `periods` - (Optional) Period-based SLI that classifies each period as good or bad. See [`periods` Block](#periods-block) below.

### `events` Block

Each query expression must contain `$__interval`.

* `bad` - (Optional) Query counting bad events. See [`query` Block](#query-block) below.
* `good` - (Optional) Query counting good events. See [`query` Block](#query-block) below.
* `total` - (Required) Query counting all events. See [`query` Block](#query-block) below.

### `periods` Block

* `bad` - (Optional) A period is bad when its value meets this condition. See [`condition` Block](#condition-block) below.
* `good` - (Optional) A period is good when its value meets this condition. See [`condition` Block](#condition-block) below.
* `period_minutes` - (Optional) Length of each period in minutes, aligned to the clock. Valid values: `1`, `5`. Defaults to `1`.
* `query` - (Required) Query for the per-period value, such as a p99 latency or a success ratio. The expression must contain `$__interval`. See [`query` Block](#query-block) below.

### `condition` Block

* `comparator` - (Required) Comparison applied to the period's value. Valid values: `GT`, `GTE`, `LT`, `LTE`.
* `threshold` - (Required) Value the period's result is compared against.

### `query` Block

* `expression` - (Required) Query expression to evaluate.
* `language` - (Required) Query language of the expression. Valid values: `PROMQL`, `SQL`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the SLO.
* `slo_id` - ID of the SLO.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Import

In Terraform v1.12.0 and later, you can use an [`import` block](https://developer.hashicorp.com/terraform/language/import) with the `identity` attribute. For example:

```terraform
import {
  to = aws_cloudwatchomni_slo.example
  identity = {
    space_id = "12345678-1234-1234-1234-123456789012"
    slo_id   = "0123456789abcdef0123456789abcdef"
  }
}

resource "aws_cloudwatchomni_slo" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `slo_id` (String) SLO ID.
* `space_id` (String) Space ID.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import a CloudWatch Omni SLO using the `space_id` and `slo_id` separated by a comma (`,`). For example:

```terraform
import {
  to = aws_cloudwatchomni_slo.example
  id = "12345678-1234-1234-1234-123456789012,0123456789abcdef0123456789abcdef"
}
```

Using `terraform import`, import a CloudWatch Omni SLO using the `space_id` and `slo_id` separated by a comma (`,`). For example:

```console
% terraform import aws_cloudwatchomni_slo.example 12345678-1234-1234-1234-123456789012,0123456789abcdef0123456789abcdef
```

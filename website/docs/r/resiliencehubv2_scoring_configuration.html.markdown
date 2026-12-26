---
subcategory: "Resilience Hub V2"
layout: "aws"
page_title: "AWS: aws_resiliencehubv2_scoring_configuration"
description: |-
  Terraform resource for managing the AWS Resilience Hub V2 resilience scoring configuration of an account.
---

# Resource: aws_resiliencehubv2_scoring_configuration

Terraform resource for managing the AWS Resilience Hub V2 resilience scoring configuration of an account.

The scoring configuration turns resilience scores on or off for the services in an account and Region, sets the weight of each signal that contributes to a score, and sets the thresholds of the score bands. Each account has exactly one scoring configuration per Region.

~> **NOTE:** Destroying this resource disables resilience scoring for the account in the Region, which clears the resilience scores of its services. Creating this resource fails if scoring is already enabled for the account in the Region, including by an organization standard. To manage an existing configuration, [import](#import) it.

~> **NOTE:** While an organization requires a scoring configuration (`scope = "ORG_STANDARD"`), the other accounts in the organization cannot save their own: creating, updating or destroying this resource in any account other than the one that set the standard fails, and reading it returns the organization's configuration with `source = "ORG"`.

## Example Usage

### Basic Usage

```terraform
resource "aws_resiliencehubv2_scoring_configuration" "example" {
  scope  = "ACCOUNT"
  status = "ENABLED"

  score_thresholds {
    fair = 60
    good = 80
  }

  signals {
    failure_mode_assessment {
      failure_mode_assessment_recency {
        staleness_threshold_days = 30
        status                   = "ENABLED"
        weight                   = 10
      }

      failure_mode_finding_resolution_rate {
        resolution_target_days = 30
        status                 = "ENABLED"
        weight                 = 20
      }

      failure_mode_finding_severity {
        status = "ENABLED"
        weight = 30
      }

      policy_achievability {
        status = "ENABLED"
        weight = 20
      }
    }

    resilience_testing {
      test_run_success_rate {
        status = "ENABLED"
        weight = 20
      }
    }
  }
}
```

### Organization Standard

Only the organization's management account or Resilience Hub delegated administrator can require a scoring configuration for every account in the organization.

```terraform
resource "aws_resiliencehubv2_scoring_configuration" "example" {
  scope  = "ORG_STANDARD"
  status = "ENABLED"

  score_thresholds {
    fair = 60
    good = 80
  }

  signals {
    failure_mode_assessment {
      failure_mode_finding_severity {
        status = "ENABLED"
        weight = 100
      }
    }
  }
}
```

## Argument Reference

The following arguments are required:

* `scope` - (Required) Scope of the scoring configuration. Valid values: `ACCOUNT`, `ORG_STANDARD`. `ORG_STANDARD` requires the configuration for every account in the organization and can only be set by the organization's management account or delegated administrator.
* `status` - (Required) Whether resilience scoring is enabled. Valid values: `ENABLED`, `DISABLED`.

The following arguments are optional:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `score_thresholds` - (Optional) Score thresholds that define the score bands. Required when `status` is `ENABLED`. See [`score_thresholds` Block](#score_thresholds-block) below.
* `signals` - (Optional) Signals that contribute to the resilience score. Required when `status` is `ENABLED`. When set, the weights of the enabled signals must add up to `100`. See [`signals` Block](#signals-block) below.

### `score_thresholds` Block

The `score_thresholds` block supports:

* `fair` - (Required) Lowest score, from `0` to `100`, in the `FAIR` band.
* `good` - (Required) Lowest score, from `0` to `100`, in the `GOOD` band. Must be greater than `fair`.

### `signals` Block

The `signals` block supports:

* `failure_mode_assessment` - (Optional) Signals that use failure mode assessment results. See [`failure_mode_assessment` Block](#failure_mode_assessment-block) below.
* `resilience_testing` - (Optional) Signals that use resilience test results. See [`resilience_testing` Block](#resilience_testing-block) below.

### `failure_mode_assessment` Block

The `failure_mode_assessment` block supports:

* `failure_mode_assessment_recency` - (Optional) Failure mode assessment recency signal. See [`failure_mode_assessment_recency` Block](#failure_mode_assessment_recency-block) below.
* `failure_mode_finding_resolution_rate` - (Optional) Failure mode finding resolution rate signal. See [`failure_mode_finding_resolution_rate` Block](#failure_mode_finding_resolution_rate-block) below.
* `failure_mode_finding_severity` - (Optional) Failure mode finding severity signal. See [`failure_mode_finding_severity` Block](#failure_mode_finding_severity-block) below.
* `policy_achievability` - (Optional) Policy achievability signal. See [`policy_achievability` Block](#policy_achievability-block) below.

### `failure_mode_assessment_recency` Block

The `failure_mode_assessment_recency` block supports:

* `staleness_threshold_days` - (Optional) Number of days, from `1` to `90`, after which the latest assessment counts as stale. Required when the signal is enabled.
* `status` - (Optional) Whether the signal is enabled. Valid values: `ENABLED`, `DISABLED`. A signal without a `status` is disabled.
* `weight` - (Optional) Weight, from `0` to `100`, of the signal in the resilience score. Must be greater than `0` when the signal is enabled.

### `failure_mode_finding_resolution_rate` Block

The `failure_mode_finding_resolution_rate` block supports:

* `resolution_target_days` - (Optional) Target average number of days, from `1` to `90`, to resolve a finding. Required when the signal is enabled.
* `status` - (Optional) Whether the signal is enabled. Valid values: `ENABLED`, `DISABLED`. A signal without a `status` is disabled.
* `weight` - (Optional) Weight, from `0` to `100`, of the signal in the resilience score. Must be greater than `0` when the signal is enabled.

### `failure_mode_finding_severity` Block

The `failure_mode_finding_severity` block supports:

* `status` - (Optional) Whether the signal is enabled. Valid values: `ENABLED`, `DISABLED`. A signal without a `status` is disabled.
* `weight` - (Optional) Weight, from `0` to `100`, of the signal in the resilience score. Must be greater than `0` when the signal is enabled.

### `policy_achievability` Block

The `policy_achievability` block supports:

* `status` - (Optional) Whether the signal is enabled. Valid values: `ENABLED`, `DISABLED`. A signal without a `status` is disabled.
* `weight` - (Optional) Weight, from `0` to `100`, of the signal in the resilience score. Must be greater than `0` when the signal is enabled.

### `resilience_testing` Block

The `resilience_testing` block supports:

* `test_run_success_rate` - (Optional) Test run success rate signal. See [`test_run_success_rate` Block](#test_run_success_rate-block) below.

### `test_run_success_rate` Block

The `test_run_success_rate` block supports:

* `status` - (Optional) Whether the signal is enabled. Valid values: `ENABLED`, `DISABLED`. A signal without a `status` is disabled.
* `weight` - (Optional) Weight, from `0` to `100`, of the signal in the resilience score. Must be greater than `0` when the signal is enabled.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `source` - Source of the active scoring configuration. `SELF` when the account's own configuration is active, `ORG` when the organization's configuration is.
* `updated_at` - Time the configuration was last updated, in [RFC3339 format](https://datatracker.ietf.org/doc/html/rfc3339#section-5.8).

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_resiliencehubv2_scoring_configuration.example
  identity = {
    region = "us-west-2"
  }
}

resource "aws_resiliencehubv2_scoring_configuration" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import the Resilience Hub V2 scoring configuration using the Region. For example:

```terraform
import {
  to = aws_resiliencehubv2_scoring_configuration.example
  id = "us-west-2"
}
```

Using `terraform import`, import the Resilience Hub V2 scoring configuration using the Region. For example:

```console
% terraform import aws_resiliencehubv2_scoring_configuration.example us-west-2
```

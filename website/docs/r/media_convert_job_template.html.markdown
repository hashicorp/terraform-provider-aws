---
subcategory: "Elemental MediaConvert"
layout: "aws"
page_title: "AWS: aws_media_convert_job_template"
description: |-
  Manages an AWS Elemental MediaConvert Job Template.
---

# Resource: aws_media_convert_job_template

Manages an AWS Elemental MediaConvert Job Template.

!> **This resource is experimental.** The `settings_json` argument tracks all settings as a single JSON string, and may produce differences with less granularity than standard `ListNestedBlock`/`SetNestedBlock` arguments. The behavior of this resource may change without notice, and it is not subject to the backwards compatibility guarantee of the provider. Please provide feedback on [this tracking issue](https://github.com/hashicorp/terraform-provider-aws/issues/11189).

## Example Usage

### Basic Usage

```terraform
resource "aws_media_convert_job_template" "example" {
  name = "example"

  settings_json = jsonencode({
    OutputGroups = [{
      Name = "File Group"
      OutputGroupSettings = {
        Type = "FILE_GROUP_SETTINGS"
        FileGroupSettings = {
          Destination = "s3://example-bucket/output/"
        }
      }
      Outputs = [{
        ContainerSettings = {
          Container = "MP4"
        }
        VideoDescription = {
          CodecSettings = {
            Codec = "H_264"
            H264Settings = {
              MaxBitrate      = 5000000
              RateControlMode = "QVBR"
            }
          }
        }
      }]
    }]
  })
}
```

### Settings From a File

```terraform
resource "aws_media_convert_job_template" "example" {
  name          = "example"
  category      = "streaming"
  description   = "HLS adaptive bitrate ladder"
  priority      = 10
  queue         = aws_media_convert_queue.example.arn
  settings_json = file("${path.module}/job_template_settings.json")
}
```

## Argument Reference

The following arguments are required:

* `name` - (Required) Name of the job template.
* `settings_json` - (Required) JSON document containing the job template settings. Must match the structure of the [`JobTemplateSettings`](https://docs.aws.amazon.com/mediaconvert/latest/apireference/jobtemplates-name.html#jobtemplates-name-model-jobtemplatesettings) API object. Keys are matched case-insensitively, so both the console and AWS CLI form (e.g., `OutputGroups`) and the API form (e.g., `outputGroups`) are accepted. Unknown keys are rejected.

The following arguments are optional:

* `category` - (Optional) Category for the job template.
* `description` - (Optional) Description of the job template.
* `priority` - (Optional) Relative priority of jobs created from the job template, from `-50` to `50`. Defaults to `0`.
* `queue` - (Optional) ARN of the queue that jobs created from the job template are submitted to. If not set, jobs are submitted to the default queue.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `status_update_interval` - (Optional) How often MediaConvert sends job status updates to Amazon CloudWatch Events. Valid values are `SECONDS_10`, `SECONDS_12`, `SECONDS_15`, `SECONDS_20`, `SECONDS_30`, `SECONDS_60`, `SECONDS_120`, `SECONDS_180`, `SECONDS_240`, `SECONDS_300`, `SECONDS_360`, `SECONDS_420`, `SECONDS_480`, `SECONDS_540`, `SECONDS_600`. Defaults to `SECONDS_60`.
* `tags` - (Optional) Map of tags assigned to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the job template.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_media_convert_job_template.example
  identity = {
    name = "example"
  }
}

resource "aws_media_convert_job_template" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `name` (String) Name of the job template.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Elemental MediaConvert Job Template using the `name`. For example:

```terraform
import {
  to = aws_media_convert_job_template.example
  id = "example"
}
```

Using `terraform import`, import Elemental MediaConvert Job Template using the `name`. For example:

```console
% terraform import aws_media_convert_job_template.example example
```

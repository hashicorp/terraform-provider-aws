---
subcategory: "Elemental MediaConvert"
layout: "aws"
page_title: "AWS: aws_media_convert_preset"
description: |-
  Manages an AWS Elemental MediaConvert Preset.
---

# Resource: aws_media_convert_preset

Manages an AWS Elemental MediaConvert Preset.

!> **This resource is experimental.** The `settings_json` argument tracks all settings as a single JSON string, and may produce differences with less granularity than standard `ListNestedBlock`/`SetNestedBlock` arguments. The behavior of this resource may change without notice, and it is not subject to the backwards compatibility guarantee of the provider. Please provide feedback on [this tracking issue](https://github.com/hashicorp/terraform-provider-aws/issues/11190).

## Example Usage

### Basic Usage

```terraform
resource "aws_media_convert_preset" "example" {
  name = "example"

  settings_json = jsonencode({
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
  })
}
```

### Settings From a File

```terraform
resource "aws_media_convert_preset" "example" {
  name          = "example"
  category      = "streaming"
  description   = "HLS 1080p rendition"
  settings_json = file("${path.module}/preset_settings.json")
}
```

## Argument Reference

The following arguments are required:

* `name` - (Required) Name of the preset.
* `settings_json` - (Required) JSON document containing the preset settings. Must match the structure of the [`PresetSettings`](https://docs.aws.amazon.com/mediaconvert/latest/apireference/presets-name.html#presets-name-model-presetsettings) API object. Keys are matched case-insensitively, so both the console and AWS CLI form (e.g., `VideoDescription`) and the API form (e.g., `videoDescription`) are accepted. Unknown keys are rejected.

The following arguments are optional:

* `category` - (Optional) Category for the preset.
* `description` - (Optional) Description of the preset.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Map of tags assigned to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the preset.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_media_convert_preset.example
  identity = {
    name = "example"
  }
}

resource "aws_media_convert_preset" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `name` (String) Name of the preset.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Elemental MediaConvert Preset using the `name`. For example:

```terraform
import {
  to = aws_media_convert_preset.example
  id = "example"
}
```

Using `terraform import`, import Elemental MediaConvert Preset using the `name`. For example:

```console
% terraform import aws_media_convert_preset.example example
```

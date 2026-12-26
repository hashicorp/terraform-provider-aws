---
subcategory: "IVS (Interactive Video)"
layout: "aws"
page_title: "AWS: aws_ivs_recording_configuration"
description: |-
  Terraform resource for managing an AWS IVS (Interactive Video) Recording Configuration.
---

# Resource: aws_ivs_recording_configuration

Terraform resource for managing an AWS IVS (Interactive Video) Recording Configuration.

## Example Usage

### Basic Usage

```terraform
resource "aws_ivs_recording_configuration" "example" {
  name = "recording_configuration-1"
  destination_configuration {
    s3 {
      bucket_name = "ivs-stream-archive"
    }
  }
}
```

## Argument Reference

The following arguments are required:

* `destination_configuration` - Object containing destination configuration for where recorded video will be stored.
    * `s3` - S3 destination configuration where recorded videos will be stored.
        * `bucket_name` - S3 bucket name where recorded videos will be stored.

The following arguments are optional:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `name` - (Optional) Recording Configuration name.
* `recording_reconnect_window_seconds` - (Optional) If a broadcast disconnects and then reconnects within the specified interval, the multiple streams will be considered a single broadcast and merged together.
* `tags` - (Optional) A map of tags to assign to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.
* `thumbnail_configuration` - (Optional) Object containing information to enable/disable the recording of thumbnails for a live session and modify the interval at which thumbnails are generated for the live session.
    * `recording_mode` - (Optional) Thumbnail recording mode. Valid values: `DISABLED`, `INTERVAL`.
    * `target_interval_seconds` (Configurable [and required] only if `recording_mode` is `INTERVAL`) - The targeted thumbnail-generation interval in seconds.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the Recording Configuration.
* `state` -  The current state of the Recording Configuration.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Timeouts

[Configuration options](https://www.terraform.io/docs/configuration/blocks/resources/syntax.html#operation-timeouts):

* `create` - (Default `10m`)
* `delete` - (Default `10m`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_ivs_recording_configuration.example
  identity = {
    "arn" = "arn:aws:ivs:us-west-2:123456789012:recording-configuration/abcdABCDefgh"
  }
}

resource "aws_ivs_recording_configuration" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

- `arn` (String) ARN of the IVS recording configuration.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import IVS (Interactive Video) Recording Configuration using the ARN. For example:

```terraform
import {
  to = aws_ivs_recording_configuration.example
  id = "arn:aws:ivs:us-west-2:326937407773:recording-configuration/KAk1sHBl2L47"
}
```

Using `terraform import`, import IVS (Interactive Video) Recording Configuration using the ARN. For example:

```console
% terraform import aws_ivs_recording_configuration.example arn:aws:ivs:us-west-2:326937407773:recording-configuration/KAk1sHBl2L47
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `ivs:GetRecordingConfiguration`
- `ivs:ListTagsForResource`

### Write (`apply`)

- `ivs:CreateRecordingConfiguration`
- `ivs:DeleteRecordingConfiguration`
- `ivs:GetRecordingConfiguration`
- `ivs:ListTagsForResource`
- `ivs:TagResource`
- `ivs:UntagResource`

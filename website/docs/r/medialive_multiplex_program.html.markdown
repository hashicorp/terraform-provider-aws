---
subcategory: "Elemental MediaLive"
layout: "aws"
page_title: "AWS: aws_medialive_multiplex_program"
description: |-
  Terraform resource for managing an AWS MediaLive MultiplexProgram.
---

# Resource: aws_medialive_multiplex_program

Terraform resource for managing an AWS MediaLive MultiplexProgram.

## Example Usage

### Basic Usage

```terraform
data "aws_availability_zones" "available" {
  state = "available"
}

resource "aws_medialive_multiplex" "example" {
  name               = "example-multiplex-changed"
  availability_zones = [data.aws_availability_zones.available.names[0], data.aws_availability_zones.available.names[1]]

  multiplex_settings {
    transport_stream_bitrate                = 1000000
    transport_stream_id                     = 1
    transport_stream_reserved_bitrate       = 1
    maximum_video_buffer_delay_milliseconds = 1000
  }

  start_multiplex = true

  tags = {
    tag1 = "value1"
  }
}

resource "aws_medialive_multiplex_program" "example" {
  program_name = "example_program"
  multiplex_id = aws_medialive_multiplex.example.id

  multiplex_program_settings {
    program_number             = 1
    preferred_channel_pipeline = "CURRENTLY_ACTIVE"

    video_settings {
      constant_bitrate = 100000
    }
  }
}
```

## Argument Reference

The following arguments are required:

* `multiplex_id` - (Required) Multiplex ID.
* `multiplex_program_settings` - (Required) MultiplexProgram settings. See [`multiplex_program_settings` Block](#multiplex_program_settings-block) for more details.
* `program_name` - (Required) Unique program name.

The following arguments are optional:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).

### `multiplex_program_settings` Block

* `preferred_channel_pipeline` - (Required) Enum for preferred channel pipeline. Options are `CURRENTLY_ACTIVE`, `PIPELINE_0`, or `PIPELINE_1`.
* `program_number` - (Required) Unique program number.
* `service_descriptor` - (Optional) Service Descriptor. See [`service_descriptor` Block](#service_descriptor-block) for more details.
* `video_settings` - (Optional) Video settings. See [`video_settings` Block](#video_settings-block) for more details.

### `service_descriptor` Block

* `provider_name` - (Required) Unique provider name.
* `service_name` - (Required) Unique service name.

### `video_settings` Block

* `constant_bitrate` - (Optional) Constant bitrate value.
* `statmux_settings` - (Optional) Statmux settings. See [`statmux_settings` Block](#statmux_settings-block) for more details.

### `statmux_settings` Block

* `maximum_bitrate` - (Optional) Maximum bitrate.
* `minimum_bitrate` - (Optional) Minimum bitrate.
* `priority` - (Optional) Priority value.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - ID of the MultiplexProgram.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

- `create` - (Default `30s`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_medialive_multiplex_program.example
  identity = {
    multiplex_id = "12345678"
    program_name = "example_program"
  }
}

resource "aws_medialive_multiplex_program" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `multiplex_id` (String) ID of the Multiplex.
* `program_name` (String) Unique program name.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import MediaLive MultiplexProgram using the `id`, or a combination of "`program_name`/`multiplex_id`". For example:

```terraform
import {
  to = aws_medialive_multiplex_program.example
  id = "example_program/12345678"
}
```

Using `terraform import`, import MediaLive MultiplexProgram using the `id`, or a combination of "`program_name`/`multiplex_id`". For example:

```console
% terraform import aws_medialive_multiplex_program.example example_program/12345678
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `medialive:DescribeMultiplexProgram`

### Write (`apply`)

- `medialive:CreateMultiplexProgram`
- `medialive:DeleteMultiplexProgram`
- `medialive:DescribeMultiplexProgram`
- `medialive:UpdateMultiplexProgram`

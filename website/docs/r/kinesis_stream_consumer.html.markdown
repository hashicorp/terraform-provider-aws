---
subcategory: "Kinesis"
layout: "aws"
page_title: "AWS: aws_kinesis_stream_consumer"
description: |-
  Manages a Kinesis Stream Consumer.
---

# Resource: aws_kinesis_stream_consumer

Provides a resource to manage a Kinesis Stream Consumer.

-> **Note:** You can register up to 20 consumers per stream. A given consumer can only be registered with one stream at a time.

For more details, see the [Amazon Kinesis Stream Consumer Documentation](https://docs.aws.amazon.com/streams/latest/dev/enhanced-consumers.html).

## Example Usage

```terraform
resource "aws_kinesis_stream" "example" {
  name = "example-stream"

  stream_mode_details {
    stream_mode = "ON_DEMAND"
  }
}

resource "aws_kinesis_stream_consumer" "example" {
  name       = "example-consumer"
  stream_arn = aws_kinesis_stream.example.arn
}
```

## Argument Reference

This resource supports the following arguments:

* `name` - (Required, Forces new resource) Name of the stream consumer.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `stream_arn` - (Required, Forces new resource) ARN of the data stream the consumer is registered with.
* `tags` - (Optional) Map of tags to assign to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the stream consumer.
* `creation_timestamp` - Approximate timestamp in [RFC3339 format](https://tools.ietf.org/html/rfc3339#section-5.8) of when the stream consumer was created.
* `id` - ARN of the stream consumer.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_kinesis_stream_consumer.example
  identity = {
    arn = "arn:aws:kinesis:us-west-2:123456789012:stream/example/consumer/example:1616044553"
  }
}

resource "aws_kinesis_stream_consumer" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

- `arn` (String) ARN of the stream consumer.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Kinesis Stream Consumers using `arn`. For example:

```terraform
import {
  to = aws_kinesis_stream_consumer.example
  id = "arn:aws:kinesis:us-west-2:123456789012:stream/example/consumer/example:1616044553"
}
```

Using `terraform import`, import Kinesis Stream Consumers using `arn`. For example:

```console
% terraform import aws_kinesis_stream_consumer.example arn:aws:kinesis:us-west-2:123456789012:stream/example/consumer/example:1616044553
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `kinesis:DescribeStreamConsumer`
- `kinesis:ListTagsForResource`

### Write (`apply`)

- `kinesis:DeregisterStreamConsumer`
- `kinesis:DescribeStreamConsumer`
- `kinesis:ListTagsForResource`
- `kinesis:RegisterStreamConsumer`
- `kinesis:TagResource`
- `kinesis:UntagResource`

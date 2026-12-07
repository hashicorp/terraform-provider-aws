---
subcategory: "Bedrock AgentCore"
layout: "aws"
page_title: "AWS: aws_bedrockagentcore_browser"
description: |-
  Manages an AWS Bedrock AgentCore Browser.
---

# Resource: aws_bedrockagentcore_browser

Manages an AWS Bedrock AgentCore Browser. Browser provides AI agents with web browsing capabilities, allowing them to navigate websites, extract information, and interact with web content in a controlled environment.

## Example Usage

### Basic Usage

```terraform
resource "aws_bedrockagentcore_browser" "example" {
  name        = "example_browser"
  description = "Browser for web data extraction"

  network_configuration {
    network_mode = "PUBLIC"
  }
}
```

### Browser with VPC Configuration

```terraform
resource "aws_bedrockagentcore_browser" "vpc_example" {
  name        = "vpc_browser"
  description = "Browser with VPC configuration"

  network_configuration {
    network_mode = "VPC"
    vpc_config {
      security_groups = ["sg-12345678"]
      subnets         = ["subnet-12345678", "subnet-87654321"]
    }
  }
}
```

### Browser with Execution Role and Recording

```terraform
data "aws_iam_policy_document" "assume_role" {
  statement {
    effect  = "Allow"
    actions = ["sts:AssumeRole"]
    principals {
      type        = "Service"
      identifiers = ["bedrock-agentcore.amazonaws.com"]
    }
  }
}

resource "aws_iam_role" "example" {
  name               = "bedrock-agentcore-browser-role"
  assume_role_policy = data.aws_iam_policy_document.assume_role.json
}

resource "aws_s3_bucket" "recording" {
  bucket = "browser-recording-bucket"
}

resource "aws_bedrockagentcore_browser" "example" {
  name               = "example_browser"
  description        = "Browser with recording enabled"
  execution_role_arn = aws_iam_role.example.arn

  network_configuration {
    network_mode = "PUBLIC"
  }

  recording {
    enabled = true
    s3_location {
      bucket = aws_s3_bucket.recording.bucket
      prefix = "browser-sessions/"
    }
  }
}
```

## Argument Reference

The following arguments are required:

* `name` - (Required) Name of the browser.
* `network_configuration` - (Required) Network configuration for the browser. See [`network_configuration`](#network_configuration-block) below.

The following arguments are optional:

* `browser_signing` - (Optional) Browser signing configuration that enables cryptographic agent identification using HTTP message signatures. See [`browser_signing`](#browser_signing-block) below.
* `certificate` - (Optional) Certificates to install in the browser. See [`certificate`](#certificate-block) below.
* `description` - (Optional) Description of the browser.
* `enterprise_policy` - (Optional) Enterprise policy files to apply to the browser. See [`enterprise_policy`](#enterprise_policy-block) below.
* `execution_role_arn` - (Optional) ARN of the IAM role that the browser assumes for execution.
* `recording` - (Optional) Recording configuration for browser sessions. See [`recording`](#recording-block) below.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Key-value map of resource tags. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

### `network_configuration` Block

The `network_configuration` object supports the following:

* `network_mode` - (Required) Network mode for the browser. Valid values: `PUBLIC`, `VPC`.
* `vpc_config` - (Optional) VPC configuration when `network_mode` is `VPC`. See [`vpc_config`](#vpc_config-block) below.

### `vpc_config` Block

The `vpc_config` object supports the following:

* `security_groups` - (Required) Set of security group IDs for the VPC configuration.
* `subnets` - (Required) Set of subnet IDs for the VPC configuration.

### `recording` Block

The `recording` object supports the following:

* `enabled` - (Optional) Whether to enable recording for browser sessions. Defaults to `false`.
* `s3_location` - (Optional) S3 location where browser session recordings are stored. See [`s3_location`](#s3_location-block) below.

### `s3_location` Block

The `s3_location` object supports the following:

* `bucket` - (Required) Name of the S3 bucket where recordings are stored.
* `prefix` - (Required) S3 key prefix for recording files.

### `browser_signing` Block

The `browser_signing` object supports the following:

* `enabled` - (Required) Whether to enable browser signing. When enabled, the browser cryptographically signs HTTP requests to identify itself as an AI agent to bot control vendors.

### `enterprise_policy` Block

The `enterprise_policy` block supports the following:

* `location` - (Required) Location of the enterprise policy file. See [`location`](#location-block) below.
* `type` - (Optional) Type of browser enterprise policy. Valid values: `MANAGED`, `RECOMMENDED`.

### `location` Block

The `location` object supports the following:

* `s3` - (Required) S3 location of the enterprise policy file. See [`s3`](#s3-block) below.

### `s3` Block

The `s3` object supports the following:

* `bucket` - (Required) Name of the S3 bucket.
* `prefix` - (Required) Prefix for objects in the S3 bucket.
* `version_id` - (Optional) Version ID of the S3 object. If not specified, the latest version is used.

### `certificate` Block

The `certificate` block supports the following:

* `location` - (Required) Location from which to retrieve the certificate. See [`certificate.location`](#certificatelocation-block) below.

### `certificate.location` Block

The certificate `location` object supports the following:

* `secrets_manager` - (Required) AWS Secrets Manager location of the certificate. See [`secrets_manager`](#secrets_manager-block) below.

### `secrets_manager` Block

The `secrets_manager` object supports the following:

* `secret_arn` - (Required) ARN of the AWS Secrets Manager secret containing the certificate.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `browser_arn` - ARN of the Browser.
* `browser_id` - Unique identifier of the Browser.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `30m`)
* `delete` - (Default `30m`)

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Bedrock AgentCore Browser using the browser ID. For example:

```terraform
import {
  to = aws_bedrockagentcore_browser.example
  id = "BROWSER1234567890"
}
```

Using `terraform import`, import Bedrock AgentCore Browser using the browser ID. For example:

```console
% terraform import aws_bedrockagentcore_browser.example BROWSER1234567890
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `bedrock-agentcore:GetBrowser`
- `bedrock-agentcore:ListTagsForResource`

### Write (`apply`)

- `bedrock-agentcore:CreateBrowser`
- `bedrock-agentcore:DeleteBrowser`
- `bedrock-agentcore:GetBrowser`
- `bedrock-agentcore:ListTagsForResource`
- `bedrock-agentcore:TagResource`
- `bedrock-agentcore:UntagResource`
- `iam:PassRole`

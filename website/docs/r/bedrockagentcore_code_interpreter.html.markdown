---
subcategory: "Bedrock AgentCore"
layout: "aws"
page_title: "AWS: aws_bedrockagentcore_code_interpreter"
description: |-
  Manages an AWS Bedrock AgentCore Code Interpreter.
---

# Resource: aws_bedrockagentcore_code_interpreter

Manages an AWS Bedrock AgentCore Code Interpreter. Code Interpreter provides a secure environment for AI agents to execute Python code, enabling data analysis, calculations, and file processing capabilities.

## Example Usage

### Basic Usage

```terraform
resource "aws_bedrockagentcore_code_interpreter" "example" {
  name        = "example_code_interpreter"
  description = "Code interpreter for data analysis"

  network_configuration {
    network_mode = "PUBLIC"
  }
}
```

### Code Interpreter with Execution Role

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
  name               = "bedrock-agentcore-code-interpreter-role"
  assume_role_policy = data.aws_iam_policy_document.assume_role.json
}

resource "aws_bedrockagentcore_code_interpreter" "example" {
  name               = "example_code_interpreter"
  description        = "Code interpreter with custom execution role"
  execution_role_arn = aws_iam_role.example.arn

  network_configuration {
    network_mode = "SANDBOX"
  }
}
```

## Argument Reference

The following arguments are required:

* `name` - (Required) Name of the code interpreter.
* `network_configuration` - (Required) Network configuration for the code interpreter. See [`network_configuration`](#network_configuration-block) below.

The following arguments are optional:

* `certificate` - (Optional) Certificates to install in the code interpreter. Between 1 and 200 blocks are supported. See [`certificate`](#certificate-block) below.
* `description` - (Optional) Description of the code interpreter.
* `execution_role_arn` - (Optional) ARN of the IAM role that the code interpreter assumes for execution.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Key-value map of resource tags. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

### `certificate` Block

The `certificate` block supports the following:

* `location` - (Required) Location from which to retrieve the certificate. See [`certificate.location`](#certificatelocation-block) below.

### `certificate.location` Block

The certificate `location` object supports the following:

* `secrets_manager` - (Required) AWS Secrets Manager location of the certificate. See [`secrets_manager`](#secrets_manager-block) below.

### `secrets_manager` Block

The `secrets_manager` object supports the following:

* `secret_arn` - (Required) ARN of the AWS Secrets Manager secret containing the certificate.

### `network_configuration` Block

The `network_configuration` object supports the following:

* `network_mode` - (Required) Network mode for the code interpreter. Valid values: `PUBLIC`, `SANDBOX`, `VPC`.
* `vpc_config` - (Optional) VPC configuration. See [`vpc_config`](#vpc_config-block) below.

### `vpc_config` Block

The `vpc_config` block supports the following:

* `security_groups` - (Required) Security groups associated with the VPC configuration.
* `subnets` - (Required) Subnets associated with the VPC configuration.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `code_interpreter_arn` - ARN of the Code Interpreter.
* `code_interpreter_id` - Unique identifier of the Code Interpreter.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `30m`)
* `delete` - (Default `30m`)

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Bedrock AgentCore Code Interpreter using the code interpreter ID. For example:

```terraform
import {
  to = aws_bedrockagentcore_code_interpreter.example
  id = "CODEINTERPRETER1234567890"
}
```

Using `terraform import`, import Bedrock AgentCore Code Interpreter using the code interpreter ID. For example:

```console
% terraform import aws_bedrockagentcore_code_interpreter.example CODEINTERPRETER1234567890
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `bedrock-agentcore:GetCodeInterpreter`
- `bedrock-agentcore:ListTagsForResource`

### Write (`apply`)

- `bedrock-agentcore:CreateCodeInterpreter`
- `bedrock-agentcore:DeleteCodeInterpreter`
- `bedrock-agentcore:GetCodeInterpreter`
- `bedrock-agentcore:ListTagsForResource`
- `bedrock-agentcore:TagResource`
- `bedrock-agentcore:UntagResource`
- `iam:PassRole`

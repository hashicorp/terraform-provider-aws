---
subcategory: "Security Agent"
layout: "aws"
page_title: "AWS: aws_securityagent_agent_space"
description: |-
  Manages an AWS Security Agent Agent Space.
---

# Resource: aws_securityagent_agent_space

Manages an AWS Security Agent Agent Space. An agent space is a dedicated workspace for securing a specific application or project. It holds the security reviews, penetration test configurations, findings and the AWS resources that AWS Security Agent can access.

~> **NOTE:** Integrated third-party resources, such as source code repositories, are not managed by this resource.

## Example Usage

### Basic Usage

```terraform
resource "aws_securityagent_agent_space" "example" {
  name        = "example"
  description = "Customer portal web application"
}
```

### With AWS Resources

```terraform
resource "aws_securityagent_agent_space" "example" {
  name = "example"

  aws_resources {
    iam_roles = [aws_iam_role.example.arn]

    vpcs {
      vpc_arn             = aws_vpc.example.arn
      subnet_arns         = aws_subnet.example[*].arn
      security_group_arns = [aws_security_group.example.arn]
    }
  }
}
```

### With a Customer Managed KMS Key

The KMS key policy must allow AWS Security Agent to use the key. See [Customer managed keys for AWS Security Agent](https://docs.aws.amazon.com/securityagent/latest/userguide/customer-managed-keys.html).

```terraform
resource "aws_securityagent_agent_space" "example" {
  name       = "example"
  kms_key_id = aws_kms_key.example.arn
}
```

## Argument Reference

The following arguments are required:

* `name` - (Required) Name of the agent space.

The following arguments are optional:

* `aws_resources` - (Optional) AWS resources that the agent space can access. See [`aws_resources`](#aws_resources) below.
* `code_review_settings` - (Optional) Code review settings. See [`code_review_settings`](#code_review_settings) below.
* `description` - (Optional) Description of the agent space.
* `kms_key_id` - (Optional) ARN of the AWS KMS key used to encrypt data in the agent space. If not set, the application's default KMS key is used when one is configured. Forces new resource. Once set, the key cannot be removed: removing this argument from the configuration keeps the current key.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Map of tags assigned to the resource. If configured with a provider [`default_tags` configuration block](/docs/providers/aws/index.html#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.
* `target_domain_ids` - (Optional) Set of target domain identifiers associated with the agent space. Removing every target domain forces a new resource.

### `aws_resources`

* `iam_roles` - (Optional) Set of ARNs of IAM roles associated with the agent space.
* `lambda_function_arns` - (Optional) Set of ARNs of Lambda functions associated with the agent space.
* `log_groups` - (Optional) Set of ARNs of CloudWatch Logs log groups associated with the agent space.
* `s3_buckets` - (Optional) Set of ARNs of S3 buckets associated with the agent space.
* `secret_arns` - (Optional) Set of ARNs of Secrets Manager secrets associated with the agent space.
* `vpcs` - (Optional) VPC configurations associated with the agent space. See [`vpcs`](#vpcs) below.

### `vpcs`

* `vpc_arn` - (Required) ARN of the VPC.
* `security_group_arns` - (Optional) Set of ARNs of security groups in the VPC.
* `subnet_arns` - (Optional) Set of ARNs of subnets in the VPC.

### `code_review_settings`

* `controls_scanning` - (Required) Whether controls scanning is enabled for code reviews.
* `general_purpose_scanning` - (Required) Whether general-purpose scanning is enabled for code reviews.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `agent_space_id` - Unique identifier of the agent space.
* `kms_key_id` - ARN of the AWS KMS key that encrypts the agent space, including a key inherited from the application's default.
* `arn` - ARN of the agent space.
* `created_at` - Date and time the agent space was created, in RFC3339 format.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).
* `updated_at` - Date and time the agent space was last updated, in RFC3339 format.

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_securityagent_agent_space.example
  identity = {
    agent_space_id = "as-0123456789abcdef0"
  }
}

resource "aws_securityagent_agent_space" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `agent_space_id` (String) Unique identifier of the agent space.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Security Agent Agent Space using the `agent_space_id`. For example:

```terraform
import {
  to = aws_securityagent_agent_space.example
  id = "as-0123456789abcdef0"
}
```

Using `terraform import`, import Security Agent Agent Space using the `agent_space_id`. For example:

```console
% terraform import aws_securityagent_agent_space.example as-0123456789abcdef0
```

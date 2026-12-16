---
subcategory: "Security Agent"
layout: "aws"
page_title: "AWS: aws_securityagent_agent_space"
description: |-
  Manages an AWS Security Agent Agent Space.
---

# Resource: aws_securityagent_agent_space

Manages an AWS Security Agent Agent Space. An agent space is a dedicated workspace for securing a specific application or project. It holds the security reviews, penetration test configurations, findings and the AWS resources that AWS Security Agent can access.

~> **Note:** Integrated third-party resources, such as source code repositories, are not managed by this resource.

## Example Usage

### Basic Usage

```terraform
resource "aws_securityagent_agent_space" "example" {
  name        = "example"
  description = "Customer portal web application"
}
```

### With AWS Resources

The IAM role in `iam_roles` is shared by every capability in the agent space, including penetration testing, code review and threat modeling. Keep its permissions to the minimum those capabilities need. Its trust policy should restrict the `securityagent.amazonaws.com` principal with `aws:SourceAccount` and an `aws:SourceArn` of `agent-space/*`. See [Create the IAM roles for AWS Security Agent](https://docs.aws.amazon.com/securityagent/latest/userguide/create-iam-role.html).

```terraform
data "aws_caller_identity" "current" {}

data "aws_partition" "current" {}

data "aws_region" "current" {}

data "aws_iam_policy_document" "assume_role" {
  statement {
    actions = ["sts:AssumeRole"]

    principals {
      type        = "Service"
      identifiers = ["securityagent.${data.aws_partition.current.dns_suffix}"]
    }

    condition {
      test     = "StringEquals"
      variable = "aws:SourceAccount"
      values   = [data.aws_caller_identity.current.account_id]
    }

    condition {
      test     = "ArnLike"
      variable = "aws:SourceArn"
      values   = ["arn:${data.aws_partition.current.partition}:securityagent:${data.aws_region.current.region}:${data.aws_caller_identity.current.account_id}:agent-space/*"]
    }
  }
}

resource "aws_iam_role" "example" {
  name               = "example"
  assume_role_policy = data.aws_iam_policy_document.assume_role.json
}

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

  ### Configuration for `aws_vpc.example`, `aws_subnet.example` and `aws_security_group.example` omitted for brevity ###
}
```

### With a Customer Managed KMS Key

The KMS key policy must allow AWS Security Agent to use the key. See [Customer managed keys for AWS Security Agent](https://docs.aws.amazon.com/securityagent/latest/userguide/customer-managed-keys.html).

```terraform
resource "aws_securityagent_agent_space" "example" {
  name       = "example"
  kms_key_id = aws_kms_key.example.arn

  ### Configuration for `aws_kms_key.example` omitted for brevity ###
}
```

## Argument Reference

This resource supports the following arguments:

* `aws_resources` - (Optional) AWS resources that the agent space can access. Members that you omit are cleared on update. See [`aws_resources` Block](#aws_resources-block) below.
* `code_review_settings` - (Optional) Code review settings. See [`code_review_settings` Block](#code_review_settings-block) below.
* `description` - (Optional) Description of the agent space.
* `kms_key_id` - (Optional, Forces new resource) ARN of the AWS KMS key used to encrypt data in the agent space. If not set, the application's default KMS key is used when one is configured. Once set, the key cannot be removed: removing this argument from the configuration keeps the current key.
* `name` - (Required) Name of the agent space.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Map of tags assigned to the resource. If configured with a provider [`default_tags` configuration block](/docs/providers/aws/index.html#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.
* `target_domain_ids` - (Optional) Set of target domain identifiers associated with the agent space. Removing every target domain forces a new resource.

### `aws_resources` Block

The `aws_resources` block supports:

* `iam_roles` - (Optional) Set of ARNs of IAM roles associated with the agent space. The roles are shared by pentest, code review and threat modeling.
* `lambda_function_arns` - (Optional) Set of ARNs of Lambda functions associated with the agent space.
* `log_groups` - (Optional) Set of ARNs of CloudWatch Logs log groups associated with the agent space.
* `s3_buckets` - (Optional) Set of ARNs of S3 buckets associated with the agent space.
* `secret_arns` - (Optional) Set of ARNs of Secrets Manager secrets associated with the agent space.
* `vpcs` - (Optional) VPC configurations associated with the agent space. See [`aws_resources.vpcs` Block](#aws_resourcesvpcs-block) below.

### `aws_resources.vpcs` Block

The `vpcs` block supports:

* `security_group_arns` - (Optional) Set of ARNs of security groups in the VPC.
* `subnet_arns` - (Optional) Set of ARNs of subnets in the VPC.
* `vpc_arn` - (Required) ARN of the VPC.

### `code_review_settings` Block

The `code_review_settings` block supports:

* `controls_scanning` - (Required) Whether controls scanning is enabled for code reviews.
* `general_purpose_scanning` - (Required) Whether general-purpose scanning is enabled for code reviews.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `agent_space_id` - Unique identifier of the agent space.
* `arn` - ARN of the agent space.
* `created_at` - Date and time the agent space was created, in RFC 3339 format.
* `kms_key_id` - ARN of the AWS KMS key that encrypts the agent space, including a key inherited from the application's default.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).
* `updated_at` - Date and time the agent space was last updated, in RFC 3339 format.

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

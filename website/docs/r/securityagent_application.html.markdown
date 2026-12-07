---
subcategory: "Security Agent"
layout: "aws"
page_title: "AWS: aws_securityagent_application"
description: |-
  Manages an AWS Security Agent Application.
---

# Resource: aws_securityagent_application

Manages an AWS Security Agent Application. An application is the top-level configuration for AWS Security Agent, including the IAM role used by the web application and optional encryption and IAM Identity Center settings.

~> **Note:** An AWS account can have only one Security Agent application per Region. Creating a second one in the same Region fails.

## Example Usage

### Basic Usage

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
      values = [
        "arn:${data.aws_partition.current.partition}:securityagent:${data.aws_region.current.region}:${data.aws_caller_identity.current.account_id}:application/*",
        "arn:${data.aws_partition.current.partition}:securityagent:${data.aws_region.current.region}:${data.aws_caller_identity.current.account_id}:agent-space/*",
      ]
    }
  }
}

resource "aws_iam_role" "example" {
  name               = "example"
  assume_role_policy = data.aws_iam_policy_document.assume_role.json
}

resource "aws_securityagent_application" "example" {
  role_arn = aws_iam_role.example.arn
}
```

The role also needs the `AWSSecurityAgentWebAppPolicy` managed policy and the permissions described in [Create the IAM roles for AWS Security Agent](https://docs.aws.amazon.com/securityagent/latest/userguide/create-iam-role.html).

### With IAM Identity Center

The role's trust policy must also allow `sts:SetContext` with the IAM Identity Center context provider. Without it, IAM Identity Center sign-in to the web application fails. See [Create the IAM roles for AWS Security Agent](https://docs.aws.amazon.com/securityagent/latest/userguide/create-iam-role.html).

```terraform
data "aws_caller_identity" "current" {}

data "aws_partition" "current" {}

data "aws_region" "current" {}

data "aws_ssoadmin_instances" "example" {}

data "aws_iam_policy_document" "assume_role" {
  statement {
    sid     = "AllowServiceAssumeRole"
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
      values = [
        "arn:${data.aws_partition.current.partition}:securityagent:${data.aws_region.current.region}:${data.aws_caller_identity.current.account_id}:application/*",
        "arn:${data.aws_partition.current.partition}:securityagent:${data.aws_region.current.region}:${data.aws_caller_identity.current.account_id}:agent-space/*",
      ]
    }
  }

  statement {
    sid     = "AllowServiceSetContext"
    actions = ["sts:SetContext"]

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
      test     = "ForAllValues:ArnEquals"
      variable = "sts:RequestContextProviders"
      values   = ["arn:${data.aws_partition.current.partition}:iam::aws:contextProvider/IdentityCenter"]
    }

    condition {
      test     = "ArnLike"
      variable = "aws:SourceArn"
      values = [
        "arn:${data.aws_partition.current.partition}:securityagent:${data.aws_region.current.region}:${data.aws_caller_identity.current.account_id}:application/*",
        "arn:${data.aws_partition.current.partition}:securityagent:${data.aws_region.current.region}:${data.aws_caller_identity.current.account_id}:agent-space/*",
      ]
    }
  }
}

resource "aws_iam_role" "example" {
  name               = "example"
  assume_role_policy = data.aws_iam_policy_document.assume_role.json
}

resource "aws_securityagent_application" "example" {
  role_arn = aws_iam_role.example.arn

  idc_configuration {
    idc_instance_arn = tolist(data.aws_ssoadmin_instances.example.arns)[0]
  }
}
```

### With a Default KMS Key

The KMS key policy must allow AWS Security Agent to use the key. See [Customer managed keys for AWS Security Agent](https://docs.aws.amazon.com/securityagent/latest/userguide/customer-managed-keys.html).

```terraform
resource "aws_securityagent_application" "example" {
  role_arn           = aws_iam_role.example.arn
  default_kms_key_id = aws_kms_key.example.arn

  ### Configuration for `aws_iam_role.example` and `aws_kms_key.example` omitted for brevity ###
}
```

## Argument Reference

This resource supports the following arguments:

* `default_kms_key_id` - (Optional) ARN of the AWS KMS key used by default to encrypt new Agent Spaces and integrations that do not specify a key. Removing this argument means new Agent Spaces use service-owned encryption. Existing Agent Spaces keep their key.
* `idc_configuration` - (Optional, Forces new resource) IAM Identity Center configuration. See [`idc_configuration` Block](#idc_configuration-block) below.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `role_arn` - (Required) ARN of the IAM role that AWS Security Agent assumes to give web application users permission to call AWS Security Agent APIs. The role's trust policy should restrict the `securityagent.amazonaws.com` principal with `aws:SourceAccount` and `aws:SourceArn` conditions. See [Create the IAM roles for AWS Security Agent](https://docs.aws.amazon.com/securityagent/latest/userguide/create-iam-role.html).
* `tags` - (Optional) Map of tags assigned to the resource. If configured with a provider [`default_tags` configuration block](/docs/providers/aws/index.html#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

### `idc_configuration` Block

The `idc_configuration` block supports:

* `idc_application_arn` - (Read-Only) ARN of the IAM Identity Center application associated with the application.
* `idc_instance_arn` - (Required) ARN of the IAM Identity Center instance. The instance must be in the same Region as the application.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `application_id` - Unique identifier of the application.
* `arn` - ARN of the application.
* `domain` - Domain of the application's web application.
* `name` - Name of the application.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_securityagent_application.example
  identity = {
    application_id = "app-0123456789abcdef0"
  }
}

resource "aws_securityagent_application" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `application_id` (String) Unique identifier of the application.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Security Agent Application using the `application_id`. For example:

```terraform
import {
  to = aws_securityagent_application.example
  id = "app-0123456789abcdef0"
}
```

Using `terraform import`, import Security Agent Application using the `application_id`. For example:

```console
% terraform import aws_securityagent_application.example app-0123456789abcdef0
```

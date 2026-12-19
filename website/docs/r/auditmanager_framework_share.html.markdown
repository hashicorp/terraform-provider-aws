---
subcategory: "Audit Manager"
layout: "aws"
page_title: "AWS: aws_auditmanager_framework_share"
description: |-
  Terraform resource for managing an AWS Audit Manager Framework Share.
---

# Resource: aws_auditmanager_framework_share

Terraform resource for managing an AWS Audit Manager Framework Share.

## Example Usage

### Basic Usage

```terraform
resource "aws_auditmanager_framework_share" "example" {
  destination_account = "123456789012"
  destination_region  = "us-east-1"
  framework_id        = aws_auditmanager_framework.example.id
}
```

## Argument Reference

The following arguments are required:

* `destination_account` - (Required) Amazon Web Services account of the recipient.
* `destination_region` - (Required) Amazon Web Services region of the recipient.
* `framework_id` - (Required) Unique identifier for the shared custom framework.

The following arguments are optional:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `comment` - (Optional) Comment from the sender about the share request.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - Unique identifier for the share request.
* `status` -  Status of the share request.

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_auditmanager_framework_share.example
  identity = {
    id = "abcdef-123456"
  }
}

resource "aws_auditmanager_framework_share" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `id` (String) Unique identifier for the framework share request.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Audit Manager Framework Share using the `id`. For example:

```terraform
import {
  to = aws_auditmanager_framework_share.example
  id = "abcdef-123456"
}
```

Using `terraform import`, import Audit Manager Framework Share using the `id`. For example:

```console
% terraform import aws_auditmanager_framework_share.example abcdef-123456
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `auditmanager:ListAssessmentFrameworkShareRequests`

### Write (`apply`)

- `auditmanager:DeleteAssessmentFrameworkShare`
- `auditmanager:ListAssessmentFrameworkShareRequests`
- `auditmanager:StartAssessmentFrameworkShare`
- `auditmanager:UpdateAssessmentFrameworkShare`

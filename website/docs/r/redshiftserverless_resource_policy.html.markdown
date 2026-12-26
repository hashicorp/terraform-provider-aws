---
subcategory: "Redshift Serverless"
layout: "aws"
page_title: "AWS: aws_redshiftserverless_resource_policy"
description: |-
  Provides a Redshift Serverless Resource Policy resource.
---

# Resource: aws_redshiftserverless_resource_policy

Creates a new Amazon Redshift Serverless Resource Policy.

## Example Usage

```terraform
resource "aws_redshiftserverless_resource_policy" "example" {
  resource_arn = aws_redshiftserverless_snapshot.example.arn
  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect = "Allow"
      Principal = {
        AWS = ["12345678901"]
      }
      Action = [
        "redshift-serverless:RestoreFromSnapshot",
      ]
      Sid = ""
    }]
  })
}
```

## Argument Reference

This resource supports the following arguments:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `resource_arn` - (Required) ARN of the account to create or update a resource policy for.
* `policy` - (Required) The policy to create or update. For example, the following policy grants a user authorization to restore a snapshot.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - ARN of the account to create or update a resource policy for.

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Redshift Serverless Resource Policies using the `resource_arn`. For example:

```terraform
import {
  to = aws_redshiftserverless_resource_policy.example
  id = "example"
}
```

Using `terraform import`, import Redshift Serverless Resource Policies using the `resource_arn`. For example:

```console
% terraform import aws_redshiftserverless_resource_policy.example example
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `redshift-serverless:GetResourcePolicy`

### Write (`apply`)

- `redshift-serverless:DeleteResourcePolicy`
- `redshift-serverless:GetResourcePolicy`
- `redshift-serverless:PutResourcePolicy`

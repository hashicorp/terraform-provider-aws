---
subcategory: "Organizations"
layout: "aws"
page_title: "AWS: aws_organizations_resource_policy"
description: |-
  Provides a resource to manage an AWS Organizations resource policy.
---

# Resource: aws_organizations_resource_policy

Provides a resource to manage a resource-based delegation policy that can be used to delegate policy management for AWS Organizations to specified member accounts to perform policy actions that are by default available only to the management account. See the [_AWS Organizations User Guide_](https://docs.aws.amazon.com/organizations/latest/userguide/orgs_delegate_policies.html) for more information.

## Example Usage

```terraform
resource "aws_organizations_resource_policy" "example" {
  content = <<EOF
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "DelegatingNecessaryDescribeListActions",
      "Effect": "Allow",
      "Principal": {
        "AWS": "arn:aws:iam::123456789012:root"
      },
      "Action": [
        "organizations:DescribeOrganization",
        "organizations:DescribeOrganizationalUnit",
        "organizations:DescribeAccount",
        "organizations:DescribePolicy",
        "organizations:DescribeEffectivePolicy",
        "organizations:ListRoots",
        "organizations:ListOrganizationalUnitsForParent",
        "organizations:ListParents",
        "organizations:ListChildren",
        "organizations:ListAccounts",
        "organizations:ListAccountsForParent",
        "organizations:ListPolicies",
        "organizations:ListPoliciesForTarget",
        "organizations:ListTargetsForPolicy",
        "organizations:ListTagsForResource"
      ],
      "Resource": "*"
    }
  ]
}
EOF
}
```

## Argument Reference

This resource supports the following arguments:

* `content` - (Required) Content for the resource policy. The text must be correctly formatted JSON that complies with the syntax for the resource policy's type. See the [_AWS Organizations User Guide_](https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_delegate_examples.html) for examples.
* `tags` - (Optional) Key-value map of resource tags. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the resource policy.
* `id` - Unique identifier (ID) of the resource policy.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_organizations_resource_policy.example
  identity = {
    id = "rp-12345678"
  }
}

resource "aws_organizations_resource_policy" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `id` (String) Unique identifier (ID) of the resource policy.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import `aws_organizations_resource_policy` using the resource policy ID. For example:

```terraform
import {
  to = aws_organizations_resource_policy.example
  id = "rp-12345678"
}
```

Using `terraform import`, import `aws_organizations_resource_policy` using the resource policy ID. For example:

```console
% terraform import aws_organizations_resource_policy.example rp-12345678
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `organizations:DescribeResourcePolicy`
- `organizations:ListTagsForResource`

### Write (`apply`)

- `organizations:DeleteResourcePolicy`
- `organizations:DescribeResourcePolicy`
- `organizations:ListTagsForResource`
- `organizations:PutResourcePolicy`
- `organizations:TagResource`
- `organizations:UntagResource`

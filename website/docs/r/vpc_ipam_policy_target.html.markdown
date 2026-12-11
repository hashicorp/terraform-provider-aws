---
subcategory: "VPC IPAM (IP Address Manager)"
layout: "aws"
page_title: "AWS: aws_vpc_ipam_policy_target"
description: |-
  Manages the enablement of an IPAM policy for a target.
---

# Resource: aws_vpc_ipam_policy_target

Manages the enablement of an IPAM policy for a target. The target is either the AWS account that owns the IPAM or, when IPAM is integrated with AWS Organizations, an account or organizational unit (OU) in the organization. For more information, see [Managing IPAM policies](https://docs.aws.amazon.com/vpc/latest/ipam/managing-ipam-policies.html) in the _Amazon VPC IPAM User Guide_.

~> **NOTE:** A target can have only one enabled IPAM policy. Enabling a policy for a target replaces any policy already enabled for it, including one managed outside Terraform. Terraform then reports this resource as removed and plans to enable its policy again.

~> **NOTE:** The policy only takes effect when its IPAM uses the Advanced Tier.

## Example Usage

### Own Account

```terraform
data "aws_region" "current" {}

resource "aws_vpc_ipam" "example" {
  tier = "advanced"

  operating_regions {
    region_name = data.aws_region.current.region
  }
}

resource "aws_vpc_ipam_policy" "example" {
  ipam_id = aws_vpc_ipam.example.id
}

resource "aws_vpc_ipam_policy_target" "example" {
  ipam_policy_id = aws_vpc_ipam_policy.example.id
}
```

### Organizational Unit

Enabling a policy for an organization target must be done from the IPAM delegated administrator account. See [`aws_vpc_ipam_organization_admin_account`](vpc_ipam_organization_admin_account.html).

```terraform
resource "aws_vpc_ipam_policy_target" "example" {
  ipam_policy_id         = aws_vpc_ipam_policy.example.id
  organization_target_id = "ou-ab12-cd345678"
}
```

## Argument Reference

This resource supports the following arguments:

* `ipam_policy_id` - (Required, Forces new resource) ID of the IPAM policy to enable.
* `organization_target_id` - (Optional, Forces new resource) ID of the AWS account, organizational unit (OU) or organization in AWS Organizations to enable the policy for. Omit it to enable the policy for the account that owns the IPAM.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).

## Attribute Reference

This resource exports no additional attributes.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `5m`)
* `delete` - (Default `5m`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_vpc_ipam_policy_target.example
  identity = {
    ipam_policy_id         = "ipam-policy-0123456789abcdef0"
    organization_target_id = "ou-ab12-cd345678"
  }
}

resource "aws_vpc_ipam_policy_target" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `ipam_policy_id` (String) ID of the IPAM policy.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `organization_target_id` (String) ID of the organization target. Omit it for the account that owns the IPAM.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import IPAM policy targets using the `ipam_policy_id`, or the `ipam_policy_id` and `organization_target_id` separated by a comma (`,`). For example:

```terraform
import {
  to = aws_vpc_ipam_policy_target.example
  id = "ipam-policy-0123456789abcdef0,ou-ab12-cd345678"
}
```

Using `terraform import`, import IPAM policy targets using the `ipam_policy_id`, or the `ipam_policy_id` and `organization_target_id` separated by a comma (`,`). For example:

```console
% terraform import aws_vpc_ipam_policy_target.example ipam-policy-0123456789abcdef0
% terraform import aws_vpc_ipam_policy_target.example ipam-policy-0123456789abcdef0,ou-ab12-cd345678
```

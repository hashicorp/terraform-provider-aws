---
subcategory: "VPC Lattice"
layout: "aws"
page_title: "AWS: aws_vpclattice_access_log_subscription"
description: |-
  Terraform resource for managing an AWS VPC Lattice Service Network or Services Access log subscription.
---

# Resource: aws_vpclattice_access_log_subscription

Terraform resource for managing an AWS VPC Lattice Service Network or Service Access log subscription.

## Example Usage

### Basic Usage

```terraform
resource "aws_vpclattice_access_log_subscription" "example" {
  resource_identifier = aws_vpclattice_service_network.example.id
  destination_arn     = aws_s3_bucket.bucket.arn
}
```

## Argument Reference

The following arguments are required:

* `destination_arn` - (Required, Forces new resource) ARN of the log destination.
* `resource_identifier` - (Required, Forces new resource) ID or Amazon Resource Identifier (ARN) of the service network or service. You must use the ARN if the resources specified in the operation are in different accounts.

The following arguments are optional:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `service_network_log_type` - (Optional, Forces new resource) Type of log that monitors your Amazon VPC Lattice service networks. Valid values are: `SERVICE`, `RESOURCE`. Defaults to `SERVICE`.
* `tags` - (Optional) Key-value mapping of resource tags. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the access log subscription.
* `id` - ID of the access log subscription.
* `resource_arn` - ARN of the service network or service.

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import VPC Lattice Access Log Subscription using the access log subscription ID. For example:

```terraform
import {
  to = aws_vpclattice_access_log_subscription.example
  id = "rft-8012925589"
}
```

Using `terraform import`, import VPC Lattice Access Log Subscription using the access log subscription ID. For example:

```console
% terraform import aws_vpclattice_access_log_subscription.example rft-8012925589
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `vpc-lattice:GetAccessLogSubscription`
- `vpc-lattice:ListTagsForResource`

### Write (`apply`)

- `vpc-lattice:CreateAccessLogSubscription`
- `vpc-lattice:DeleteAccessLogSubscription`
- `vpc-lattice:GetAccessLogSubscription`
- `vpc-lattice:ListTagsForResource`
- `vpc-lattice:TagResource`
- `vpc-lattice:UntagResource`

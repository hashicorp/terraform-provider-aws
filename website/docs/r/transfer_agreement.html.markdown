---
subcategory: "Transfer Family"
layout: "aws"
page_title: "AWS: aws_transfer_agreement"
description: |-
  Provides a AWS Transfer AS2 Agreement Resource
---

# Resource: aws_transfer_agreement

Provides a AWS Transfer AS2 Agreement resource.

## Example Usage

### Basic

```terraform
resource "aws_transfer_agreement" "example" {
  access_role        = aws_iam_role.test.arn
  base_directory     = "/DOC-EXAMPLE-BUCKET/home/mydirectory"
  description        = "example"
  local_profile_id   = aws_transfer_profile.local.profile_id
  partner_profile_id = aws_transfer_profile.partner.profile_id
  server_id          = aws_transfer_server.test.id
}
```

## Argument Reference

This resource supports the following arguments:

* `access_role` - (Required) IAM Role which provides read and write access to the parent directory of the file location mentioned in the StartFileTransfer request.
* `base_directory` - (Required) Landing directory for the files transferred by using the AS2 protocol.
* `description` - (Optional) Optional description of the transdfer.
* `local_profile_id` - (Required) Unique identifier for the AS2 local profile.
* `partner_profile_id` - (Required) Unique identifier for the AS2 partner profile.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `server_id` - (Required) Unique server identifier for the server instance. This is the specific server the agreement uses.
* `tags` - (Optional) Map of tags to assign to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `agreement_id`  - Unique identifier for the AS2 agreement.
* `arn` - ARN of the agreement.
* `status`  - Status of the agreement which is either ACTIVE or INACTIVE.

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Transfer AS2 Agreement using the `server_id/agreement_id`. For example:

```terraform
import {
  to = aws_transfer_agreement.example
  id = "s-4221a88afd5f4362a/a-4221a88afd5f4362a"
}
```

Using `terraform import`, import Transfer AS2 Agreement using the `server_id/agreement_id`. For example:

```console
% terraform import aws_transfer_agreement.example s-4221a88afd5f4362a/a-4221a88afd5f4362a
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `transfer:DescribeAgreement`
- `transfer:ListTagsForResource`

### Write (`apply`)

- `iam:PassRole`
- `transfer:CreateAgreement`
- `transfer:DeleteAgreement`
- `transfer:DescribeAgreement`
- `transfer:ListTagsForResource`
- `transfer:TagResource`
- `transfer:UntagResource`
- `transfer:UpdateAgreement`

---
subcategory: "SSM Contacts"
layout: "aws"
page_title: "AWS: aws_ssmcontacts_contact_channel"
description: |-
  Terraform resource for managing an AWS SSM Contacts Contact Channel.
---

# Resource: aws_ssmcontacts_contact_channel

Terraform resource for managing an AWS SSM Contacts Contact Channel.

~> **NOTE:** The contact channel needs to be activated in the AWS Systems Manager console, otherwise it can't be used to engage the contact. See the [Contacts section of the Incident Manager User Guide](https://docs.aws.amazon.com/incident-manager/latest/userguide/contacts.html) for more information.

## Example Usage

### Basic Usage

```terraform
resource "aws_ssmcontacts_contact_channel" "example" {
  contact_id = "arn:aws:ssm-contacts:us-west-2:123456789012:contact/contactalias"

  delivery_address {
    simple_address = "email@example.com"
  }

  name = "Example contact channel"
  type = "EMAIL"
}
```

### Usage with SSM Contact

```terraform
resource "aws_ssmcontacts_contact" "example_contact" {
  alias = "example_contact"
  type  = "PERSONAL"
}

resource "aws_ssmcontacts_contact_channel" "example" {
  contact_id = aws_ssmcontacts_contact.example_contact.arn

  delivery_address {
    simple_address = "email@example.com"
  }

  name = "Example contact channel"
  type = "EMAIL"
}
```

## Argument Reference

This resource supports the following arguments:

- `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
- `contact_id` - (Required) ARN of the AWS SSM Contact that the contact channel belongs to.
- `delivery_address` - (Required) Block that contains contact engagement details. See details below.
- `name` - (Required) Name of the contact channel. Must be between 1 and 255 characters, and may contain alphanumerics, underscores (`_`), hyphens (`-`), periods (`.`), and spaces.
- `type` - (Required) Type of the contact channel. One of `SMS`, `VOICE` or `EMAIL`.

### delivery_address

- `simple_address` - (Required) Details to engage this contact channel. The expected format depends on the contact channel type and is described in the [`ContactChannelAddress` section of the SSM Contacts API Reference](https://docs.aws.amazon.com/incident-manager/latest/APIReference/API_SSMContacts_ContactChannelAddress.html).

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

- `activation_status` - Whether the contact channel is activated. The contact channel must be activated to use it to engage the contact. One of `ACTIVATED` or `NOT_ACTIVATED`.
- `arn` - ARN of the contact channel.

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_ssmcontacts_contact_channel.example
  identity = {
    "arn" = "arn:aws:ssm-contacts:us-west-2:123456789012:contact-channel/example"
  }
}

resource "aws_ssmcontacts_contact_channel" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

- `arn` (String) ARN of the contact channel.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import SSM Contact Channel using the `arn`. For example:

```terraform
import {
  to = aws_ssmcontacts_contact_channel.example
  id = "arn:aws:ssm-contacts:us-west-2:123456789012:contact-channel/example"
}
```

Using `terraform import`, import SSM Contact Channel using the `arn`. For example:

```console
% terraform import aws_ssmcontacts_contact_channel.example arn:aws:ssm-contacts:us-west-2:123456789012:contact-channel/example
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `ssm-contacts:GetContactChannel`

### Write (`apply`)

- `ssm-contacts:CreateContactChannel`
- `ssm-contacts:DeleteContactChannel`
- `ssm-contacts:GetContactChannel`
- `ssm-contacts:UpdateContactChannel`

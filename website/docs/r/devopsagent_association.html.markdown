---
subcategory: "DevOps Agent"
layout: "aws"
page_title: "AWS: aws_devopsagent_association"
description: |-
  Manages an AWS Ops Agent association between an Agent Space and a service.
---

# Resource: aws_devopsagent_association

Manages an AWS Ops Agent association between an Agent Space and a service: an AWS monitor account, an AWS source account, or the other side of an Agent Space constellation connection.

Import an existing association before managing it with this resource. The provider needs the `aidevops:ListAssociations` permission to check for existing associations.

For account associations, the caller needs `iam:PassRole` on the role set in `assumable_role_arn` and `agent_elevated_role_arn`, with the `iam:PassedToService` condition set to `aidevops.amazonaws.com`.

For constellations, the connection becomes active after both Agent Space owners create their respective associations. Register the constellation IAM role as an `agentspace` service before creating the association. For role permissions and the supported relationships, see the [AWS Ops Agent constellation guide](https://docs.aws.amazon.com/devopsagent/latest/userguide/agent-space-constellations-connecting-agent-spaces-in-a-constellation.html).

## Example Usage

### AWS Monitor Account

```terraform
data "aws_caller_identity" "current" {}

resource "aws_devopsagent_association" "monitor" {
  agent_space_id = aws_devopsagent_agent_space.example.agent_space_id
  service_id     = "aws"

  configuration {
    aws {
      account_id         = data.aws_caller_identity.current.account_id
      account_type       = "monitor"
      assumable_role_arn = aws_iam_role.monitor.arn
    }
  }
}
```

### AWS Source Account

```terraform
resource "aws_devopsagent_association" "source" {
  agent_space_id = aws_devopsagent_agent_space.example.agent_space_id
  service_id     = "aws"

  configuration {
    source_aws {
      account_id         = "111122223333"
      account_type       = "source"
      assumable_role_arn = "arn:aws:iam::111122223333:role/devops-agent-cross-account"
    }
  }
}
```

### Agent Space Constellation

```terraform
resource "aws_devopsagent_association" "lead" {
  agent_space_id = aws_devopsagent_agent_space.central.agent_space_id
  service_id     = var.constellation_service_id

  configuration {
    agentspace {
      target_agent_space_arn = var.member_agent_space_arn
      relationship_type      = "lead"
    }
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `agent_space_id` - (Required) Identifier of the local Agent Space. Changing this value requires replacement.
* `configuration` - (Required) Configuration of the service the Agent Space is associated with. See [`configuration`](#configuration) below.
* `service_id` - (Required) Identifier of the service. Use `aws` for account associations, or the identifier of the existing `agentspace` service registration for a constellation. Changing this value requires replacement.
* `region` - (Optional) Region of the local Agent Space. Defaults to the Region set in the provider configuration.

### `configuration`

Exactly one of the following blocks must be set. Changing which one is set requires replacement.

* `agentspace` - (Optional) Connection to another Agent Space. See [`agentspace`](#agentspace) below.
* `aws` - (Optional) AWS monitor account. See [`aws`](#aws) below.
* `source_aws` - (Optional) AWS source account. See [`source_aws`](#source_aws) below.

### `agentspace`

* `relationship_type` - (Required) Role of the local Agent Space. Valid values are `lead`, `member`, `dependency`, and `consumer`. Changing this value requires replacement.
* `target_agent_space_arn` - (Required) ARN of the Agent Space on the other side of the connection. Changing this value requires replacement.

### `aws`

* `account_id` - (Required) ID of the AWS account that hosts the Agent Space. Changing this value requires replacement.
* `account_type` - (Required) Type of the account. Valid value is `monitor`. Changing this value requires replacement.
* `agent_elevated_role_arn` - (Optional) ARN of the IAM role the agent assumes for elevated directed actions. Without it, only non-elevated directed actions are available in the account.
* `assumable_role_arn` - (Required) ARN of the IAM role the agent assumes to operate in the account.

### `source_aws`

* `account_id` - (Required) ID of the source AWS account. It must differ from the account that hosts the Agent Space. Changing this value requires replacement.
* `account_type` - (Required) Type of the account. Valid value is `source`. Changing this value requires replacement.
* `agent_elevated_role_arn` - (Optional) ARN of the IAM role the agent assumes for elevated directed actions in the source account. Without it, only non-elevated directed actions are available in the account.
* `assumable_role_arn` - (Required) ARN of the IAM role the agent assumes to operate in the source account.
* `external_id` - (Optional) External ID the agent passes when assuming the roles in the source account, to prevent the confused deputy problem.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `association_id` - Identifier of the association.
* `status` - Validation status returned by AWS for the association.

The `aws` and `source_aws` blocks also export the following attribute:

* `agent_elevated_role_arn_status` - Validation status of `agent_elevated_role_arn`. The service updates it asynchronously after the role is set, so it can change after the apply completes. Valid values are `pending-confirmation`, `valid`, and `invalid`.

## Import

Import an association using the local Agent Space ID and the association ID, separated by a comma.

```terraform
import {
  to = aws_devopsagent_association.lead
  id = "agent-space-id,association-id"
}
```

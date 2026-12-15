---
subcategory: "DevOps Agent"
layout: "aws"
page_title: "AWS: aws_devopsagent_association"
description: |-
  Manages one side of an AWS Ops Agent Agent Space constellation connection.
---

# Resource: aws_devopsagent_association

Manages one side of an AWS Ops Agent Agent Space constellation connection.
The connection becomes active after both Agent Space owners create their respective associations.
Import an existing association before managing it with this resource. The provider needs the `aidevops:ListAssociations` permission to check for existing connections.

Register the constellation IAM role as an `agentspace` service before creating the association. For role permissions and the supported relationships, see the [AWS Ops Agent constellation guide](https://docs.aws.amazon.com/devopsagent/latest/userguide/agent-space-constellations-connecting-agent-spaces-in-a-constellation.html).

## Example Usage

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

* `agent_space_id` - (Required) Identifier of the local Agent Space. Changing this value requires replacement.
* `service_id` - (Required) Identifier of the existing `agentspace` service registration for the constellation role. Changing this value requires replacement.
* `configuration` - (Required) Configuration of the associated service. See [`configuration` Block](#configuration-block) below.
* `region` - (Optional) Region of the local Agent Space. Defaults to the Region set in the provider configuration.

### `configuration` Block

The `configuration` block supports the following:

* `agentspace` - (Required) Constellation connection to another Agent Space. See [`agentspace` Block](#agentspace-block) below.

### `agentspace` Block

The `agentspace` block supports the following:

* `relationship_type` - (Required) Role of the local Agent Space. Valid values are `lead`, `member`, `dependency`, and `consumer`. Changing this value requires replacement.
* `target_agent_space_arn` - (Required) ARN of the Agent Space on the other side of the connection. Changing this value requires replacement.

## Attribute Reference

* `association_id` - Identifier of the association.
* `status` - Validation status returned by AWS for the association.

## Import

Import an association using the local Agent Space ID and the association ID, separated by a comma.

```terraform
import {
  to = aws_devopsagent_association.lead
  id = "agent-space-id,association-id"
}
```

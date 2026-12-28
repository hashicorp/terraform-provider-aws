---
subcategory: "Agent Registry"
layout: "aws"
page_title: "AWS: aws_agentregistry_submit_registry_record_for_approval"
description: |-
  Submits an AWS Agent Registry registry record for approval.
---

# Action: aws_agentregistry_submit_registry_record_for_approval

Submits an AWS Agent Registry registry record for approval. A record starts in `DRAFT` status, and any update to its content returns it to `DRAFT`. Search returns only `APPROVED` records, so a record must be submitted again after each content update.

The action submits the record only when its status is `DRAFT`. For a record in `PENDING_APPROVAL`, `APPROVED`, `REJECTED` or `DEPRECATED` status, the action does nothing, so it is safe to run after every create and update of the record. If a create or update of the record or its registry is still in progress, the action waits for it to finish first. The action returns an error for a record whose create or update failed, or that is waiting for authorization, and for a quarantined record in a registry that approves records automatically.

After submission, the record moves to `PENDING_APPROVAL`, or to `APPROVED` when the registry approves records automatically.

The action needs the `agent-registry:GetRegistryRecord` and `agent-registry:SubmitRegistryRecordForApproval` IAM permissions, and `agent-registry:GetRegistry` to wait for an in-progress create or update of the registry to finish. For a registry encrypted with a customer managed AWS KMS key, the action also needs `kms:Decrypt` on that key.

For information about AWS Agent Registry, see the [Amazon Bedrock AgentCore Developer Guide](https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/registry.html). For specific information about submitting records, see the [SubmitRegistryRecordForApproval](https://docs.aws.amazon.com/agent-registry-control/latest/APIReference/API_SubmitRegistryRecordForApproval.html) page in the AWS Agent Registry Control Plane API Reference.

## Example Usage

### Basic Usage

The record runs the action after it is created and after each update.

```terraform
resource "aws_agentregistry_registry" "example" {
  name = "example"

  discovery_configuration {
    authorizer_type = "AWS_IAM"
  }
}

resource "aws_agentregistry_registry_record" "example" {
  registry_id = aws_agentregistry_registry.example.registry_id
  name        = "example"
  record_type = "CUSTOM"

  descriptors {
    custom {
      data = jsonencode({ team = "platform" })
    }
  }

  lifecycle {
    action_trigger {
      events  = [after_create, after_update]
      actions = [action.aws_agentregistry_submit_registry_record_for_approval.example]
    }
  }
}

action "aws_agentregistry_submit_registry_record_for_approval" "example" {
  config {
    registry_id = aws_agentregistry_registry_record.example.registry_id
    record_id   = aws_agentregistry_registry_record.example.record_id
  }
}
```

### Submit a Record Again

An action that no `action_trigger` lists can be run on demand, for example after the triggered action failed.

```terraform
action "aws_agentregistry_submit_registry_record_for_approval" "resubmit" {
  config {
    registry_id = aws_agentregistry_registry_record.example.registry_id
    record_id   = aws_agentregistry_registry_record.example.record_id
  }
}
```

Run it with `terraform apply -invoke=action.aws_agentregistry_submit_registry_record_for_approval.resubmit`.

## Dependency Management

Put the `action_trigger` on the `aws_agentregistry_registry_record` resource itself, as in [Basic Usage](#basic-usage), so that every change to the record runs the action. A trigger on another resource must change whenever any content argument of the record changes. Don't use the record's `updated_at` as a trigger: submitting the record changes it, so every later plan would show a change.

If the action fails after the record update was applied, later plans show no changes and the trigger doesn't run again, so the record stays in `DRAFT`. Submit the record again on demand with a second action that no `action_trigger` lists, as in [Submit a Record Again](#submit-a-record-again). This is safe because the action does nothing unless the record is in `DRAFT`.

-> **Note:** Terraform 1.16 and later warn that the triggered action references the resource that triggers it ("Reference to triggering resource"), and `terraform apply -invoke` fails for that action ("Reference to uninitialized resource"). The examples on this page work on every Terraform version that supports actions, and the warning is expected. On Terraform 1.16 and later only, you can set `registry_id = caller.registry_id` and `record_id = caller.record_id` in the triggered action instead. This removes the warning, and `-invoke` then also works for the triggered action. Terraform 1.14 and 1.15 don't support `caller`.

## Argument Reference

This action supports the following arguments:

* `record_id` - (Required) ID or ARN of the registry record to submit. A record ARN must be in the registry that `registry_id` names.
* `region` - (Optional) Region where this action should be [run](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `registry_id` - (Required) ID or ARN of the registry that contains the record. Use the ARN for a registry shared from another account.
* `timeout` - (Optional) Timeout in seconds for the action, including any wait for an in-progress create or update of the record or its registry to finish. Must be between 30 and 3600 seconds. Default: `600`.

---
subcategory: "Agent Registry"
layout: "aws"
page_title: "AWS: aws_agentregistry_update_registry_record_status"
description: |-
  Approves, rejects or deprecates an AWS Agent Registry record.
---

# Action: aws_agentregistry_update_registry_record_status

Approves, rejects or deprecates an AWS Agent Registry record. Registry curators use this action to decide on records that are pending approval, or to retire records. Search returns only `APPROVED` records.

If the record already has the requested status, the action does nothing, even if `status_reason` differs. If the record or its registry is being created or updated, the action waits for that to finish first.

The action needs the `agent-registry:GetRegistryRecord` and `agent-registry:UpdateRegistryRecordStatus` IAM permissions, and `agent-registry:GetRegistry` to wait for an in-progress create or update of the registry to finish. For a registry encrypted with a customer managed AWS KMS key, the action also needs `kms:Decrypt` on that key.

~> **Warning:** `DEPRECATED` is irreversible. A deprecated record can't be approved, updated or submitted again; it can only be deleted. Run a `DEPRECATED` action only on demand with `terraform apply -invoke`, and never list it in an `action_trigger`.

A record must be submitted for approval before it can be approved or rejected, for example with the `aws_agentregistry_submit_registry_record_for_approval` action. Every content update returns a record to `DRAFT`, and the service rejects a change from `DRAFT` to `APPROVED`, so submit the record again after each update.

The service decides which changes are allowed:

* A `DRAFT` record can only be deprecated.
* A `PENDING_APPROVAL` record can be approved, rejected or deprecated.
* An `APPROVED` record can be rejected or deprecated.
* A `REJECTED` record can be approved or deprecated.
* A record whose create or update failed (`CREATE_FAILED`, `UPDATE_FAILED`) can only be deprecated.
* A record waiting for a person to authorize access to its source (`CREATE_PENDING_AUTH`, `UPDATE_PENDING_AUTH`) can only be deprecated.
* A quarantined record can't be approved.

For more information, see the [UpdateRegistryRecordStatus](https://docs.aws.amazon.com/agent-registry-control/latest/APIReference/API_UpdateRegistryRecordStatus.html) page in the AWS Agent Registry Control Plane API Reference.

## Example Usage

### Approve a Record

The record is submitted for approval after it is created and after each update. A curator approves it on demand.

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

action "aws_agentregistry_update_registry_record_status" "approve" {
  config {
    registry_id   = aws_agentregistry_registry_record.example.registry_id
    record_id     = aws_agentregistry_registry_record.example.record_id
    status        = "APPROVED"
    status_reason = "Reviewed by the platform team"
  }
}
```

Run it with `terraform apply -invoke=action.aws_agentregistry_update_registry_record_status.approve`.

Terraform 1.16 and later warn that the submit action references the resource that triggers it. See the `aws_agentregistry_submit_registry_record_for_approval` action for why and how to avoid the warning.

### Deprecate a Record from Another Configuration

```terraform
action "aws_agentregistry_update_registry_record_status" "deprecate" {
  config {
    region        = "us-west-2"
    registry_id   = "arn:aws:agent-registry:us-west-2:123456789012:registry/EXAMPLEabcd12345"
    record_id     = "EXAMPLE12345"
    status        = "DEPRECATED"
    status_reason = "Replaced by version 2"
  }
}
```

Run it with `terraform apply -invoke=action.aws_agentregistry_update_registry_record_status.deprecate`.

## Argument Reference

This action supports the following arguments:

* `record_id` - (Required) ID or ARN of the registry record. A record ARN must be in the registry that `registry_id` names.
* `region` - (Optional) Region where this action should be [run](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `registry_id` - (Required) ID or ARN of the registry that contains the record. Use the ARN for a registry shared from another account.
* `status` - (Required) Status to set. Valid values: `APPROVED`, `REJECTED`, `DEPRECATED`.
* `status_reason` - (Required) Reason for the status change, at most 255 characters.
* `timeout` - (Optional) Timeout in seconds for the action, including any wait for an in-progress create or update of the record or its registry to finish. Must be between 30 and 3600 seconds. Default: `600`.

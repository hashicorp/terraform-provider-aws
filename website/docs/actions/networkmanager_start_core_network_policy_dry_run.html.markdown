---
subcategory: "Network Manager"
layout: "aws"
page_title: "AWS: aws_networkmanager_start_core_network_policy_dry_run"
description: |-
  Runs a Dry Run of an AWS Cloud WAN core network policy version.
---

# Action: aws_networkmanager_start_core_network_policy_dry_run

Runs a Dry Run of an AWS Cloud WAN core network policy version, and waits for it to finish. A Dry Run predicts the routes the core network would have if the policy version were executed, without changing the network. For more information, see [Dry Run](https://docs.aws.amazon.com/network-manager/latest/cloudwan/cloudwan-policy-dry-run.html) in the _AWS Cloud WAN User Guide_.

The policy version's change set must be `READY_TO_EXECUTE`: put but not yet executed. If its change set is still being generated, the action waits for it. A Dry Run can't run on the live policy version or on a version made out of date by a newer execution. If a Dry Run of the version is already in progress, the action waits for it instead of starting another one. The core network needs at least one attachment: on a core network without attachments, the Dry Run fails with an internal error.

## Example Usage

```terraform
action "aws_networkmanager_start_core_network_policy_dry_run" "example" {
  config {
    core_network_id   = aws_networkmanager_core_network.example.id
    policy_version_id = var.policy_version_id
  }
}

resource "terraform_data" "dry_run" {
  input = var.policy_version_id

  lifecycle {
    action_trigger {
      events  = [after_create, after_update]
      actions = [action.aws_networkmanager_start_core_network_policy_dry_run.example]
    }
  }
}
```

Run it on its own with `terraform apply -invoke=action.aws_networkmanager_start_core_network_policy_dry_run.example`.

## Argument Reference

This action supports the following arguments:

* `core_network_id` - (Required) ID of the core network.
* `policy_version_id` - (Required) ID of the policy version to run the Dry Run on.

## Timeouts

Configuration options:

* `invoke` - (Default `30m`)

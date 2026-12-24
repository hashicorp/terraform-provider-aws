---
subcategory: "Network Manager"
layout: "aws"
page_title: "AWS: aws_networkmanager_execute_core_network_change_set"
description: |-
  Executes the change set of an AWS Cloud WAN core network policy version.
---

# Action: aws_networkmanager_execute_core_network_change_set

Executes the change set of an AWS Cloud WAN core network policy version, making it the live policy of the core network, and waits for the core network to finish updating. Use it after reviewing the policy version, for example with the [`aws_networkmanager_start_core_network_policy_dry_run`](networkmanager_start_core_network_policy_dry_run.html) action. For more information, see [Deploy a core network policy version](https://docs.aws.amazon.com/network-manager/latest/cloudwan/cloudwan-policy-version-deploy.html) in the _AWS Cloud WAN User Guide_.

If the policy version's change set is still being generated, or is already being executed, the action waits for it. If the policy version is already the live policy, the action does nothing. Executing a policy version makes every newer version that is not yet executed out of date.

## Example Usage

```terraform
action "aws_networkmanager_execute_core_network_change_set" "example" {
  config {
    core_network_id   = aws_networkmanager_core_network.example.id
    policy_version_id = var.policy_version_id
  }
}

resource "terraform_data" "execute" {
  input = var.policy_version_id

  lifecycle {
    action_trigger {
      events  = [after_create, after_update]
      actions = [action.aws_networkmanager_execute_core_network_change_set.example]
    }
  }
}
```

Run it on its own with `terraform apply -invoke=action.aws_networkmanager_execute_core_network_change_set.example`.

## Argument Reference

This action supports the following arguments:

* `core_network_id` - (Required) ID of the core network.
* `policy_version_id` - (Required) ID of the policy version to execute.

## Timeouts

Configuration options:

* `invoke` - (Default `30m`)

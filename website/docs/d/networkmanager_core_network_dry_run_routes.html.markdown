---
subcategory: "Network Manager"
layout: "aws"
page_title: "AWS: aws_networkmanager_core_network_dry_run_routes"
description: |-
  Provides the routes predicted by a Dry Run of an AWS Cloud WAN core network policy version.
---

# Data Source: aws_networkmanager_core_network_dry_run_routes

Provides the routes predicted by a Dry Run of an AWS Cloud WAN core network policy version, for one edge location and one segment or network function group. Each route shows how executing the policy version would change it. For more information, see [Dry Run](https://docs.aws.amazon.com/network-manager/latest/cloudwan/cloudwan-policy-dry-run.html) in the _AWS Cloud WAN User Guide_.

Run the Dry Run first with the [`aws_networkmanager_start_core_network_policy_dry_run`](../actions/networkmanager_start_core_network_policy_dry_run.html.markdown) action. Reading the data source fails if the policy version has no Dry Run results: no Dry Run has run, it is still in progress, or it failed. Results that are out of date, because an attachment or the live policy changed after the Dry Run, are returned with `dry_run_state` set to `STALE`.

## Example Usage

### Basic Usage

```terraform
data "aws_networkmanager_core_network_dry_run_routes" "example" {
  core_network_id   = aws_networkmanager_core_network.example.id
  policy_version_id = 2
  edge_location     = "eu-west-1"
  segment_name      = "production"
}
```

### Check for Removed Routes

Inside a `check` block, a failed read or a failed assertion is reported as a warning and doesn't stop the plan, for example while a Dry Run is still running.

```terraform
check "no_removed_routes_in_production" {
  data "aws_networkmanager_core_network_dry_run_routes" "production" {
    core_network_id       = aws_networkmanager_core_network.example.id
    policy_version_id     = var.policy_version_id
    edge_location         = "eu-west-1"
    segment_name          = "production"
    dry_run_change_states = ["REMOVED"]
  }

  assert {
    condition     = data.aws_networkmanager_core_network_dry_run_routes.production.dry_run_state == "AVAILABLE"
    error_message = "The Dry Run results are stale: run the Dry Run again."
  }

  assert {
    condition     = length(data.aws_networkmanager_core_network_dry_run_routes.production.network_routes) == 0
    error_message = "Policy version ${var.policy_version_id} removes routes from production in eu-west-1."
  }
}
```

## Argument Reference

The following arguments are required:

* `core_network_id` - (Required) ID of the core network.
* `edge_location` - (Required) Edge location to return routes for.
* `policy_version_id` - (Required) ID of the policy version the Dry Run was run on.

The following arguments are optional:

* `destination_filters` - (Optional) Map of destination filters. Valid keys are `TRANSIT_GATEWAY_ATTACHMENT_ID`, `RESOURCE_ID` and `RESOURCE_TYPE`; each value is a list of up to 20 values.
* `dry_run_change_states` - (Optional) Change states the routes must have. Valid values are `ADDED`, `REMOVED`, `UPDATED` and `NO_CHANGES`.
* `exact_cidr_matches` - (Optional) CIDR blocks the routes must match exactly. Up to 10 values.
* `is_overlapping_route` - (Optional) Whether to return only overlapping routes.
* `longest_prefix_matches` - (Optional) CIDR blocks for which to return the most specific route. Up to 10 values.
* `network_function_group_name` - (Optional) Name of the network function group to return routes for. Exactly one of `network_function_group_name` and `segment_name` must be set.
* `prefix_list_ids` - (Optional) IDs of the prefix lists the routes must belong to. Up to 10 values.
* `segment_name` - (Optional) Name of the segment to return routes for. Exactly one of `network_function_group_name` and `segment_name` must be set.
* `states` - (Optional) States of the routes to return. Valid values are `ACTIVE`, `BLACKHOLE` and `PENDING_DEPLOYMENT`.
* `subnet_of_matches` - (Optional) CIDR blocks the route CIDR blocks must be subnets of. Up to 10 values.
* `supernet_of_matches` - (Optional) CIDR blocks the route CIDR blocks must contain. Up to 10 values.
* `types` - (Optional) Types of the routes to return. Valid values are `PROPAGATED`, `STATIC` and `SYSTEM`.

## Attribute Reference

This data source exports the following attributes in addition to the arguments above:

* `change_set_state` - State of the policy version's change set, for example `READY_TO_EXECUTE`.
* `dry_run_state` - State of the Dry Run: `AVAILABLE` or `STALE`.
* `dry_run_updated_at` - Time stamp of the Dry Run results.
* `network_routes` - Routes the policy version would produce. See [`network_routes` Block](#network_routes-block) for details.

### `network_routes` Block

The `network_routes` configuration block exports the following attributes:

* `destination_cidr_block` - CIDR block of the route.
* `destinations` - Destinations of the route. See [`network_routes.destinations` Block](#network_routesdestinations-block) for details.
* `dry_run_change_state` - How executing the policy version would change the route: `ADDED`, `REMOVED`, `UPDATED` or `NO_CHANGES`.
* `is_overlapping_route` - Whether the route overlaps another route.
* `prefix_list_id` - ID of the prefix list the route belongs to.
* `state` - State of the route.
* `type` - Type of the route.

### `network_routes.destinations` Block

The `network_routes.destinations` configuration block exports the following attributes:

* `core_network_attachment_id` - ID of the core network attachment.
* `edge_location` - Edge location of the destination.
* `network_function_group_name` - Name of the network function group.
* `resource_id` - ID of the resource.
* `resource_type` - Type of the resource.
* `segment_name` - Name of the segment.
* `transit_gateway_attachment_id` - ID of the transit gateway attachment.

---
subcategory: "RDS (Relational Database)"
layout: "aws"
page_title: "AWS: aws_rds_reserved_instance"
description: |-
  Manages an RDS DB Reserved Instance
---

# Resource: aws_rds_reserved_instance

Manages an RDS DB Reserved Instance.

~> **NOTE:** Once created, a reservation is valid for the `duration` of the provided `offering_id` and cannot be deleted. Performing a `destroy` will only remove the resource from state. For more information see [RDS Reserved Instances Documentation](https://aws.amazon.com/rds/reserved-instances/) and [PurchaseReservedDBInstancesOffering](https://docs.aws.amazon.com/AmazonRDS/latest/APIReference/API_PurchaseReservedDBInstancesOffering.html).

~> **NOTE:** Due to the expense of testing this resource, we provide it as best effort. If you find it useful, and have the ability to help test or notice issues, consider reaching out to us on [GitHub](https://github.com/hashicorp/terraform-provider-aws).

## Example Usage

```terraform
data "aws_rds_reserved_instance_offering" "test" {
  db_instance_class   = "db.t4g.micro"
  duration            = 31536000
  multi_az            = false
  offering_type       = "All Upfront"
  product_description = "mysql"
}

resource "aws_rds_reserved_instance" "example" {
  offering_id    = data.aws_rds_reserved_instance_offering.test.offering_id
  reservation_id = "optionalCustomReservationID"
  instance_count = 3
}
```

## Argument Reference

The following arguments are required:

* `offering_id` - (Required) ID of the Reserved DB instance offering to purchase. To determine an `offering_id`, see the `aws_rds_reserved_instance_offering` data source.

The following arguments are optional:

* `instance_count` - (Optional) Number of instances to reserve. Default value is `1`.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `reservation_id` - (Optional) Customer-specified identifier to track this reservation.
* `tags` - (Optional) Map of tags to assign to the DB reservation. If configured with a provider [`default_tags` configuration block](/docs/providers/aws/index.html#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN for the reserved DB instance.
* `currency_code` - Currency code for the reserved DB instance.
* `db_instance_class` - DB instance class for the reserved DB instance.
* `duration` - Duration of the reservation in seconds.
* `fixed_price` - Fixed price charged for this reserved DB instance.
* `id` - Unique identifier for the reservation. same as `reservation_id`.
* `lease_id` - Unique identifier for the lease associated with the reserved DB instance. Amazon Web Services Support might request the lease ID for an issue related to a reserved DB instance.
* `multi_az` - Whether the reservation applies to Multi-AZ deployments.
* `offering_type` - Offering type of this reserved DB instance.
* `product_description` - Description of the reserved DB instance.
* `recurring_charges` - Recurring price charged to run this reserved DB instance. See [`recurring_charges`](#recurring_charges-block) below.
* `start_time` - Time the reservation started.
* `state` - State of the reserved DB instance.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).
* `usage_price` - Hourly price charged for this reserved DB instance.

### `recurring_charges` Block

* `recurring_charge_amount` - Amount of the recurring charge.
* `recurring_charge_frequency` - Frequency of the recurring charge.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

- `create` - (Default `30m`)
- `update` - (Default `10m`)
- `delete` - (Default `1m`)

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import RDS DB Instance Reservations using the `instance_id`. For example:

```terraform
import {
  to = aws_rds_reserved_instance.reservation_instance
  id = "CustomReservationID"
}
```

Using `terraform import`, import RDS DB Instance Reservations using the `instance_id`. For example:

```console
% terraform import aws_rds_reserved_instance.reservation_instance CustomReservationID
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `rds:DescribeReservedDBInstances`
- `rds:ListTagsForResource`

### Write (`apply`)

- `rds:AddTagsToResource`
- `rds:DescribeReservedDBInstances`
- `rds:ListTagsForResource`
- `rds:PurchaseReservedDBInstancesOffering`
- `rds:RemoveTagsFromResource`

---
subcategory: "Oracle Database@AWS"
layout: "AWS: aws_odb_network_peering_connection"
page_title: "AWS: aws_odb_network_peering_connection"
description: |-
  Terraform  resource for managing oracle database network peering resource in AWS.
---

# Resource: aws_odb_network_peering_connection

Terraform  resource for managing oracle database network peering resource in AWS. If underlying odb network is shared, ARN must be used while creating network peering.

You can find out more about Oracle Database@AWS from [User Guide](https://docs.aws.amazon.com/odb/latest/UserGuide/what-is-odb.html).

## Example Usage

### Basic Usage

```terraform
resource "aws_odb_network_peering_connection" "example" {
  display_name    = "example"
  odb_network_id  = "my-odb-network-id"
  peer_network_id = "my-vpc-id"
  tags = {
    "env" = "dev"
  }
}
```

## Argument Reference

The following arguments are required:

* `display_name` - (Required) Display name of the ODB network peering connection. Changing this will force Terraform to create a new resource.
* `peer_network_id` - (Required) Unique identifier of the ODB peering connection. Changing this will force Terraform to create a new resource. Either odb_network_id or odb_network_arn should be used.

The following arguments are optional:

* `odb_network_arn` - (Optional) ARN of the ODB network that initiates the peering connection. Changing this will force Terraform to create a new resource. Either odb_network_id or odb_network_arn should be used.
* `odb_network_id` - (Optional) Unique identifier of the ODB network that initiates the peering connection. A sample ID is `odbpcx-abcdefgh12345678`. Changing this will force Terraform to create a new resource.
* `peer_network_cidrs` - (Optional) Set of peer network CIDRs. Adding or removing CIDRs is only supported during an update; during create the value is computed by the service.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Map of tags to assign to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the ODB network peering connection.
* `created_at` - Created time of the ODB network peering connection.
* `id` - Unique identifier of odb network peering connection.
* `odb_peering_connection_type` - Type of the ODB peering connection.
* `peer_network_arn` - ARN of the peer network peering connection.
* `percent_progress` - Progress of the ODB network peering connection.
* `status` - Status of the ODB network peering connection.
* `status_reason` - Reason for the current status of the ODB peering connection.
* `tags_all` - Map of tags assigned to the resource, including inherited tags.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `24h`)
* `update` - (Default `24h`)
* `delete` - (Default `24h`)

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import OpenSearch Ingestion Pipeline using the `id`. For example:

```terraform
import {
  to = aws_odb_network_peering_connection.example
  id = "example"
}
```

Using `terraform import`, import odb network peering using the `id`. For example:

```console
% terraform import aws_odb_network_peering_connection.example example
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `odb:GetOdbPeeringConnection`
- `odb:ListTagsForResource`

### Write (`apply`)

- `odb:CreateOdbPeeringConnection`
- `odb:DeleteOdbPeeringConnection`
- `odb:GetOdbPeeringConnection`
- `odb:ListTagsForResource`
- `odb:TagResource`
- `odb:UntagResource`
- `odb:UpdateOdbPeeringConnection`

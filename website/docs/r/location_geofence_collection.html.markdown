---
subcategory: "Location"
layout: "aws"
page_title: "AWS: aws_location_geofence_collection"
description: |-
  Terraform resource for managing an AWS Location Geofence Collection.
---

# Resource: aws_location_geofence_collection

Terraform resource for managing an AWS Location Geofence Collection.

## Example Usage

```terraform
resource "aws_location_geofence_collection" "example" {
  collection_name = "example"
}
```

## Argument Reference

The following arguments are required:

* `collection_name` - (Required) Name of the geofence collection.

The following arguments are optional:

* `description` - (Optional) Optional description for the geofence collection.
* `kms_key_id` - (Optional) Key identifier for an AWS KMS customer managed key assigned to the Amazon Location resource.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Key-value tags for the geofence collection. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `collection_arn` - ARN for the geofence collection resource. Used when you need to specify a resource across all AWS.
* `create_time` - Timestamp for when the geofence collection resource was created in ISO 8601 format.
* `update_time` - Timestamp for when the geofence collection resource was last updated in ISO 8601 format.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `30m`)
* `update` - (Default `30m`)
* `delete` - (Default `30m`)

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Location Geofence Collection using the `collection_name`. For example:

```terraform
import {
  to = aws_location_geofence_collection.example
  id = "example"
}
```

Using `terraform import`, import Location Geofence Collection using the `collection_name`. For example:

```console
% terraform import aws_location_geofence_collection.example example
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `geo:DescribeGeofenceCollection`
- `geo:ListTagsForResource`

### Write (`apply`)

- `geo:CreateGeofenceCollection`
- `geo:DeleteGeofenceCollection`
- `geo:DescribeGeofenceCollection`
- `geo:ListTagsForResource`
- `geo:TagResource`
- `geo:UntagResource`
- `geo:UpdateGeofenceCollection`

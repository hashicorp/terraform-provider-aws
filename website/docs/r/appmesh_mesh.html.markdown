---
subcategory: "App Mesh"
layout: "aws"
page_title: "AWS: aws_appmesh_mesh"
description: |-
  Provides an AWS App Mesh service mesh resource.
---

# Resource: aws_appmesh_mesh

Provides an AWS App Mesh service mesh resource.

## Example Usage

### Basic

```terraform
resource "aws_appmesh_mesh" "simple" {
  name = "simpleapp"
}
```

### Egress Filter

```terraform
resource "aws_appmesh_mesh" "simple" {
  name = "simpleapp"

  spec {
    egress_filter {
      type = "ALLOW_ALL"
    }
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `name` - (Required) Name to use for the service mesh. Must be between 1 and 255 characters in length.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `spec` - (Optional) Service mesh specification to apply. See [`spec` Block](#spec-block) for details.
* `tags` - (Optional) Map of tags to assign to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

### `spec` Block

* `egress_filter` - (Optional) Egress filter rules for the service mesh. See [`egress_filter` Block](#egress_filter-block) for details.
* `service_discovery` - (Optional) Service discovery information for the service mesh. See [`service_discovery` Block](#service_discovery-block) for details.

### `egress_filter` Block

* `type` - (Optional) Egress filter type. By default, the type is `DROP_ALL`. Valid values are `ALLOW_ALL` and `DROP_ALL`.

### `service_discovery` Block

* `ip_preference` - (Optional) IP version to use to control traffic within the mesh. Valid values are `IPv6_PREFERRED`, `IPv4_PREFERRED`, `IPv4_ONLY`, and `IPv6_ONLY`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the service mesh.
* `created_date` - Creation date of the service mesh.
* `id` - ID of the service mesh.
* `last_updated_date` - Last update date of the service mesh.
* `mesh_owner` - AWS account ID of the service mesh's owner.
* `resource_owner` - Resource owner's AWS account ID.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import App Mesh service meshes using the `name`. For example:

```terraform
import {
  to = aws_appmesh_mesh.simple
  id = "simpleapp"
}
```

Using `terraform import`, import App Mesh service meshes using the `name`. For example:

```console
% terraform import aws_appmesh_mesh.simple simpleapp
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `appmesh:DescribeMesh`
- `appmesh:ListTagsForResource`

### Write (`apply`)

- `appmesh:CreateMesh`
- `appmesh:DeleteMesh`
- `appmesh:DescribeMesh`
- `appmesh:ListTagsForResource`
- `appmesh:TagResource`
- `appmesh:UntagResource`
- `appmesh:UpdateMesh`

---
subcategory: "DSQL"
layout: "aws"
page_title: "AWS: aws_dsql_cluster"
description: |-
  Terraform resource for managing an Amazon Aurora DSQL Cluster.
---

# Resource: aws_dsql_cluster

Terraform resource for managing an Amazon Aurora DSQL Cluster.

## Example Usage

### Basic Usage

```terraform
resource "aws_dsql_cluster" "example" {
  deletion_protection_enabled = true

  tags = {
    Name = "TestCluster"
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `deletion_protection_enabled` - (Optional) Whether deletion protection is enabled in this cluster.
  Default value is `false`.
* `force_destroy` - (Optional) Destroys cluster even if `deletion_protection_enabled` is set to `true`.
  Default value is `false`.
* `kms_encryption_key` - (Optional) The ARN of the AWS KMS key that encrypts data in the DSQL Cluster, or `"AWS_OWNED_KMS_KEY"`.
* `multi_region_properties` - (Optional) Multi-region properties of the DSQL Cluster.
    * `witness_region` - (Required) Witness region for the multi-region clusters. Setting this makes this cluster a multi-region cluster. Changing it recreates the resource.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Set of tags to be associated with the AWS DSQL Cluster resource.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the Cluster.
* `encryption_details` - Encryption configuration details for the DSQL Cluster.
    * `encryption_status` - The status of encryption for the DSQL Cluster.
    * `encryption_type` - The type of encryption that protects the data on the DSQL Cluster.
* `identifier` - Cluster Identifier.
* `multi_region_properties` - Multi-region properties of the DSQL Cluster.
    * `clusters` - List of DSQL Cluster ARNs peered to this cluster.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](/docs/providers/aws/index.html#default_tags-configuration-block).
* `vpc_endpoint_service_name` - The DSQL Cluster's VPC endpoint service name.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `30m`)
* `update` - (Default `30m`)
* `delete` - (Default `30m`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_dsql_cluster.example
  identity = {
    identifier = "abcde1f234ghijklmnop5qr6st"
  }
}

resource "aws_dsql_cluster" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `identifier` (String) Cluster Identifier.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import DSQL Cluster using the `identifier`. For example:

```terraform
import {
  to = aws_dsql_cluster.example
  id = "abcde1f234ghijklmnop5qr6st"
}
```

Using `terraform import`, import DSQL Cluster using the `identifier`. For example:

```console
% terraform import aws_dsql_cluster.example abcde1f234ghijklmnop5qr6st
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `dsql:GetCluster`
- `dsql:GetVpcEndpointServiceName`
- `dsql:ListTagsForResource`

### Write (`apply`)

- `dsql:AddPeerCluster`
- `dsql:CreateCluster`
- `dsql:DeleteCluster`
- `dsql:DeleteClusterPolicy`
- `dsql:GetCluster`
- `dsql:GetVpcEndpointServiceName`
- `dsql:ListTagsForResource`
- `dsql:PutClusterPolicy`
- `dsql:PutMultiRegionProperties`
- `dsql:PutWitnessRegion`
- `dsql:RemovePeerCluster`
- `dsql:TagResource`
- `dsql:UntagResource`
- `dsql:UpdateCluster`

---
subcategory: "OpenSearch"
layout: "aws"
page_title: "AWS: aws_opensearch_authorize_vpc_endpoint_access"
description: |-
  Terraform resource for managing an AWS OpenSearch Authorize VPC Endpoint Access.
---

# Resource: aws_opensearch_authorize_vpc_endpoint_access

Terraform resource for managing an AWS OpenSearch Authorize VPC Endpoint Access.

## Example Usage

### Basic Usage

```terraform
data "aws_caller_identity" "current" {}

resource "aws_opensearch_authorize_vpc_endpoint_access" "test" {
  domain_name = aws_opensearch_domain.test.domain_name
  account     = data.aws_caller_identity.current.account_id
}
```

## Argument Reference

This resource supports the following arguments:

* `account` - (Required) AWS account ID to grant access to.
* `domain_name` - (Required) Name of OpenSearch Service domain to provide access to.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `authorized_principal` - Information about the Amazon Web Services account or service that was provided access to the domain. See [`authorized_principal` Block](#authorized_principal-block) for further details.

### `authorized_principal` Block

* `principal` - IAM principal that is allowed to access to the domain.
* `principal_type` - Type of principal.

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import OpenSearch Authorize VPC Endpoint Access using the `domain_name` and `account` separated by a comma (,). For example:

```terraform
import {
  to = aws_opensearch_authorize_vpc_endpoint_access.example
  id = "authorize_vpc_endpoint_access-id-12345678,123456789012"
}
```

Using `terraform import`, import OpenSearch Authorize VPC Endpoint Access using the `domain_name` and `account` separated by a comma (,). For example:

```console
% terraform import aws_opensearch_authorize_vpc_endpoint_access.example authorize_vpc_endpoint_access-id-12345678,123456789012
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `es:ListVpcEndpointAccess`

### Write (`apply`)

- `es:AuthorizeVpcEndpointAccess`
- `es:ListVpcEndpointAccess`
- `es:RevokeVpcEndpointAccess`

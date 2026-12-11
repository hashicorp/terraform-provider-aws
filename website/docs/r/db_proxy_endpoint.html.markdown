---
subcategory: "RDS (Relational Database)"
layout: "aws"
page_title: "AWS: aws_db_proxy_endpoint"
description: |-
  Provides an RDS DB proxy endpoint resource.
---

# Resource: aws_db_proxy_endpoint

Provides an RDS DB proxy endpoint resource. For additional information, see the [RDS User Guide](https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/rds-proxy-endpoints.html).

## Example Usage

```terraform
resource "aws_db_proxy_endpoint" "example" {
  db_proxy_name          = aws_db_proxy.test.name
  db_proxy_endpoint_name = "example"
  vpc_subnet_ids         = aws_subnet.test[*].id
  target_role            = "READ_ONLY"
}
```

## Argument Reference

This resource supports the following arguments:

* `db_proxy_endpoint_name` - (Required) Identifier for the proxy endpoint. An identifier must begin with a letter and must contain only ASCII letters, digits, and hyphens; it can't end with a hyphen or contain two consecutive hyphens.
* `db_proxy_name` - (Required) Name of the DB proxy associated with the DB proxy endpoint that you create.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Map of tags to assign to the resource.
* `target_role` - (Optional) Whether the DB proxy endpoint can be used for read/write or read-only operations. The default is `READ_WRITE`. Valid values are `READ_WRITE` and `READ_ONLY`.
* `vpc_security_group_ids` - (Optional) One or more VPC security group IDs to associate with the new proxy.
* `vpc_subnet_ids` - (Required) One or more VPC subnet IDs to associate with the new proxy.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN for the proxy endpoint.
* `endpoint` - Endpoint that you can use to connect to the proxy. You include the endpoint value in the connection string for a database client application.
* `id` - Name of the proxy and proxy endpoint separated by `/`, `DB-PROXY-NAME/DB-PROXY-ENDPOINT-NAME`.
* `is_default` - Whether this endpoint is the default endpoint for the associated DB proxy.
* `vpc_id` - VPC ID of the DB proxy endpoint.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

- `create` - (Default `30m`)
- `update` - (Default `30m`)
- `delete` - (Default `60m`)

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import DB proxy endpoints using the `DB-PROXY-NAME/DB-PROXY-ENDPOINT-NAME`. For example:

```terraform
import {
  to = aws_db_proxy_endpoint.example
  id = "example/example"
}
```

Using `terraform import`, import DB proxy endpoints using the `DB-PROXY-NAME/DB-PROXY-ENDPOINT-NAME`. For example:

```console
% terraform import aws_db_proxy_endpoint.example example/example
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `rds:DescribeDBProxyEndpoints`
- `rds:ListTagsForResource`

### Write (`apply`)

- `rds:AddTagsToResource`
- `rds:CreateDBProxyEndpoint`
- `rds:DeleteDBProxyEndpoint`
- `rds:DescribeDBProxyEndpoints`
- `rds:ListTagsForResource`
- `rds:ModifyDBProxyEndpoint`
- `rds:RemoveTagsFromResource`

---
subcategory: "Managed Streaming for Kafka"
layout: "aws"
page_title: "AWS: aws_msk_serverless_cluster"
description: |-
  Terraform resource for managing an Amazon MSK Serverless cluster.
---

# Resource: aws_msk_serverless_cluster

Manages an Amazon MSK Serverless cluster.

-> **Note:** To manage a _provisioned_ Amazon MSK cluster, use the [`aws_msk_cluster`](/docs/providers/aws/r/msk_cluster.html) resource.

## Example Usage

```terraform
resource "aws_msk_serverless_cluster" "example" {
  cluster_name = "Example"

  vpc_config {
    subnet_ids         = aws_subnet.example[*].id
    security_group_ids = [aws_security_group.example.id]
  }

  client_authentication {
    sasl {
      iam {
        enabled = true
      }
    }
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `client_authentication` - (Required) Client authentication information for the serverless cluster. See [`client_authentication` Block](#client_authentication-block) below.
* `cluster_name` - (Required) Name of the serverless cluster.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Map of tags to assign to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.
* `vpc_config` - (Required) VPC configuration information. See [`vpc_config` Block](#vpc_config-block) below.

### `client_authentication` Block

* `sasl` - (Required) Details for client authentication using SASL. See [`sasl` Block](#sasl-block) below.

### `sasl` Block

* `iam` - (Required) Details for client authentication using IAM. See [`iam` Block](#iam-block) below.

### `iam` Block

* `enabled` - (Required) Whether SASL/IAM authentication is enabled or not.

### `vpc_config` Block

* `security_group_ids` - (Optional) Up to five security groups that control inbound and outbound traffic for the serverless cluster.
* `subnet_ids` - (Required) List of subnets in at least two different Availability Zones that host your client applications.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the serverless cluster.
* `bootstrap_brokers_sasl_iam` - One or more DNS names (or IP addresses) and SASL IAM port pairs. For example, `boot-abcdefg.c2.kafka-serverless.eu-central-1.amazonaws.com:9098`. The resource sorts the list alphabetically. AWS may not always return all endpoints so the values may not be stable across applies.
* `cluster_uuid` - UUID of the serverless cluster, for use in IAM policies.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `120m`)
* `delete` - (Default `120m`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_msk_serverless_cluster.example
  identity = {
    "arn" = "arn:aws:kafka:us-west-2:123456789012:cluster/example/279c0212-d057-4dba-9aa9-1c4e5a25bfc7-3"
  }
}

resource "aws_msk_serverless_cluster" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

- `arn` (String) ARN of the MSK serverless cluster.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import MSK serverless cluster using the cluster ARN. For example:

```terraform
import {
  to = aws_msk_serverless_cluster.example
  id = "arn:aws:kafka:us-west-2:123456789012:cluster/example/279c0212-d057-4dba-9aa9-1c4e5a25bfc7-3"
}
```

Using `terraform import`, import MSK serverless cluster using the cluster ARN. For example:

```console
% terraform import aws_msk_serverless_cluster.example arn:aws:kafka:us-west-2:123456789012:cluster/example/279c0212-d057-4dba-9aa9-1c4e5a25bfc7-3
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `kafka:DescribeClusterV2`
- `kafka:GetBootstrapBrokers`
- `kafka:ListTagsForResource`

### Write (`apply`)

- `kafka:CreateClusterV2`
- `kafka:DeleteCluster`
- `kafka:DescribeClusterV2`
- `kafka:GetBootstrapBrokers`
- `kafka:ListTagsForResource`
- `kafka:TagResource`
- `kafka:UntagResource`

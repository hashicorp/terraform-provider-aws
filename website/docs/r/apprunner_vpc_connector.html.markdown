---
subcategory: "App Runner"
layout: "aws"
page_title: "AWS: aws_apprunner_vpc_connector"
description: |-
  Manages an App Runner VPC Connector.
---

# Resource: aws_apprunner_vpc_connector

Manages an App Runner VPC Connector.

## Example Usage

```terraform
resource "aws_apprunner_vpc_connector" "connector" {
  vpc_connector_name = "name"
  subnets            = ["subnet1", "subnet2"]
  security_groups    = ["sg1", "sg2"]
}
```

## Argument Reference

This resource supports the following arguments:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `security_groups` - (Required) List of IDs of security groups that App Runner should use for access to AWS resources under the specified subnets. If not specified, App Runner uses the default security group of the Amazon VPC. The default security group allows all outbound traffic.
* `subnets` - (Required) List of IDs of subnets that App Runner should use when it associates your service with a custom Amazon VPC. Specify IDs of subnets of a single Amazon VPC. App Runner determines the Amazon VPC from the subnets you specify.
* `tags` - (Optional) Key-value map of resource tags. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.
* `vpc_connector_name` - (Required) Name for the VPC connector.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of VPC connector.
* `status` - Current state of the VPC connector. If the status of a connector revision is INACTIVE, it was deleted and can't be used. Inactive connector revisions are permanently removed some time after they are deleted.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).
* `vpc_connector_revision` - Revision of VPC connector. It's unique among all the active connectors ("Status": "ACTIVE") that share the same Name.

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_apprunner_vpc_connector.example
  identity = {
    "arn" = "arn:aws:apprunner:us-east-1:123456789012:vpcconnector/example-vpc-connector/1/a1b2c3d4567890ab"
  }
}

resource "aws_apprunner_vpc_connector" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

- `arn` (String) ARN of the App Runner VPC connector.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import App Runner VPC connector using the `arn`. For example:

```terraform
import {
  to = aws_apprunner_vpc_connector.example
  id = "arn:aws:apprunner:us-east-1:1234567890:vpcconnector/example/1/0a03292a89764e5882c41d8f991c82fe"
}
```

Using `terraform import`, import App Runner VPC connector using the `arn`. For example:

```console
% terraform import aws_apprunner_vpc_connector.example arn:aws:apprunner:us-east-1:1234567890:vpcconnector/example/1/0a03292a89764e5882c41d8f991c82fe
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `apprunner:DescribeVpcConnector`
- `apprunner:ListTagsForResource`

### Write (`apply`)

- `apprunner:CreateVpcConnector`
- `apprunner:DeleteVpcConnector`
- `apprunner:DescribeVpcConnector`
- `apprunner:ListTagsForResource`
- `apprunner:TagResource`
- `apprunner:UntagResource`

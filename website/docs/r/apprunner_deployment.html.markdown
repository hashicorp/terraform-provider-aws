---
subcategory: "App Runner"
layout: "aws"
page_title: "AWS: aws_apprunner_deployment"
description: |-
  Manages an App Runner Deployment Operation.
---

# Resource: aws_apprunner_deployment

Manages an App Runner Deployment Operation.

## Example Usage

```terraform
resource "aws_apprunner_deployment" "example" {
  service_arn = aws_apprunner_service.example.arn
}
```

## Argument Reference

This resource supports the following arguments:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `service_arn` - (Required) ARN of the App Runner service to start the deployment for.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - Unique identifier for the deployment.
* `operation_id` - Unique ID of the operation associated with deployment.
* `status` - Current status of the App Runner service deployment.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `20m`)

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `apprunner:ListOperations`

### Write (`apply`)

- `apprunner:ListOperations`
- `apprunner:StartDeployment`

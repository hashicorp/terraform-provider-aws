---
subcategory: "ECS (Elastic Container)"
layout: "aws"
page_title: "AWS: aws_ecs_express_gateway_service"
description: |-
  Manages an ECS Express Gateway Service.
---

# Resource: aws_ecs_express_gateway_service

Manages an [ECS Express service](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/express-service-overview.html). The Express service provides a simplified way to deploy containerized applications with automatic provisioning and management of AWS infrastructure including Application Load Balancers (ALBs), target groups, security groups, and auto-scaling policies. This service offers built-in load balancing, auto-scaling, and networking capabilities with zero-downtime deployments.

-> **Note:** To prevent a race condition during service deletion, make sure to set `depends_on` to the related `aws_iam_role_policy` or `aws_iam_role_policy_attachment` resources. Otherwise, the policy may be destroyed too soon and the ECS service will then get stuck in the `DRAINING` state.

## Example Usage

### Basic Usage

```terraform
resource "aws_ecs_express_gateway_service" "example" {
  execution_role_arn      = aws_iam_role.execution.arn
  infrastructure_role_arn = aws_iam_role.infrastructure.arn

  primary_container {
    image = "nginx:latest"
  }
}
```

### Container Logging, Environment Variables, and Secrets

```terraform
resource "aws_ecs_express_gateway_service" "example" {
  execution_role_arn      = aws_iam_role.execution.arn
  infrastructure_role_arn = aws_iam_role.infrastructure.arn
  health_check_path       = "/health"

  primary_container {
    image          = "my-app:latest"
    container_port = 8080
    command        = ["./start.sh"]

    aws_logs_configuration {
      log_group = aws_cloudwatch_log_group.app.name
    }

    environment {
      name  = "ENV"
      value = "production"
    }

    environment {
      name  = "PORT"
      value = "8080"
    }

    secret {
      name       = "DB_PASSWORD"
      value_from = aws_secretsmanager_secret.db_password.arn
    }
  }
}
```

### Custom Networking

```terraform
resource "aws_ecs_express_gateway_service" "example" {
  service_name            = "my-express-service"
  cluster                 = aws_ecs_cluster.main.name
  execution_role_arn      = aws_iam_role.execution.arn
  infrastructure_role_arn = aws_iam_role.infrastructure.arn
  cpu                     = "256"
  memory                  = "512"

  primary_container {
    image          = "nginx:latest"
    container_port = 80
  }

  network_configuration {
    subnets         = [aws_subnet.private_a.id, aws_subnet.private_b.id]
    security_groups = [aws_security_group.app.id]
  }
}
```

### Service Updates and Deletion

### Updates

When you update an Express service configuration, a new service revision is created and deployed using a canary deployment strategy with zero downtime. For more information, see [Updating an Express service](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/express-service-update.html).

### Deletion

When an Express service is deleted, it enters a `DRAINING` state where existing tasks are allowed to complete gracefully before termination. The deletion process is irreversible - once initiated, the service and all its associated AWS infrastructure (load balancers, target groups, etc.) will be permanently removed. During the draining process, no new tasks are started, and the service becomes unavailable once all tasks have completed.

## Argument Reference

The following arguments are required:

* `execution_role_arn` - (Required) ARN of the IAM role that allows ECS to pull container images and publish container logs to Amazon CloudWatch.
* `infrastructure_role_arn` - (Required) ARN of the IAM role that allows ECS to manage AWS infrastructure on your behalf. **Important:** The infrastructure role cannot be modified after the service is created. Changing this forces a new resource to be created.

The following arguments are optional:

* `cluster` - (Optional) Name or ARN of the ECS cluster. Defaults to `default`.
* `cpu` - (Optional) Number of CPU units used by the task. Valid values are powers of 2 between 256 and 4096. Defaults to `1024`.
* `cpu_architecture` - (Optional) CPU architecture of the tasks. Valid values are `X86_64` and `ARM64`. Defaults to `X86_64`.
* `health_check_path` - (Optional) Path for health check requests. Defaults to `/`.
* `memory` - (Optional) Amount of memory (in MiB) used by the task. Valid values are between 512 and 8192. Defaults to `2048`.
* `network_configuration` - (Optional) Network configuration for the service. See [`network_configuration` Block](#network_configuration-block) below.
* `region` - (Optional) AWS region where the service will be created. If not specified, the region configured in the provider will be used.
* `scaling_target` - (Optional) Auto-scaling configuration for the service. See [`scaling_target` Block](#scaling_target-block) below.
* `service_name` - (Optional) Name of the service. If not specified, a name will be generated. Changing this forces a new resource to be created.
* `tags` - (Optional) Key-value map of resource tags. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.
* `task_role_arn` - (Optional) ARN of the IAM role that allows your Amazon ECS container task to make calls to other AWS services.
* `wait_for_steady_state` - (Optional) Whether to wait for the service to reach a steady state before considering the operation complete. Defaults to `false`.

### `primary_container` Block

The `primary_container` configuration block supports the following:

* `aws_logs_configuration` - (Optional) CloudWatch Logs configuration for the container. See [`aws_logs_configuration` Block](#aws_logs_configuration-block) below.
* `command` - (Optional) Command to run in the container. Overrides the default command from the Docker image.
* `container_port` - (Optional) Port on which the container listens for connections. Defaults to `80`.
* `image` - (Required) Docker image to use for the container.

#### `aws_logs_configuration` Block

The `aws_logs_configuration` configuration block supports the following:

* `log_group` - (Required) CloudWatch log group name.
* `log_stream_prefix` - (Optional) Prefix for log stream names. If not specified, a default prefix will be used.

#### `environment` Block

The `environment` configuration block supports the following:

* `name` - (Required) Name of the environment variable.
* `value` - (Required) Value of the environment variable.

#### `repository_credentials` Block

The `repository_credentials` configuration block supports the following:

* `credentials_parameter` - (Required) ARN of the AWS Systems Manager parameter containing the repository credentials.

#### `secret` Block

The `secret` configuration block supports the following:

* `name` - (Required) Name of the secret.
* `value_from` - (Required) ARN of the AWS Secrets Manager secret or AWS Systems Manager parameter containing the secret value.

### `network_configuration` Block

The `network_configuration` configuration block supports the following:

* `security_groups` - (Optional) Security groups associated with the task. If not specified, the default security group for the VPC is used.
* `subnets` - (Optional) Subnets associated with the task. At least 2 subnets must be specified when using network configuration. If not specified, default subnets will be used.

### `scaling_target` Block

The `scaling_target` configuration block supports the following:

* `auto_scaling_metric` - (Optional) Metric to use for auto-scaling. Valid values are `AVERAGE_CPU`, `AVERAGE_MEMORY` and `REQUEST_COUNT_PER_TARGET`.
* `auto_scaling_target_value` - (Optional) Target value for the auto-scaling metric (as a percentage). Defaults to `60`.
* `max_task_count` - (Optional) Maximum number of tasks to run. Defaults to `20`.
* `min_task_count` - (Optional) Minimum number of tasks to run. Defaults to `1`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `current_deployment` - (**Deprecated**) ARN of the current deployment.
* `ingress_paths` - List of ingress paths for the service. See [`ingress_paths` Block](#ingress_paths-block) below.
* `service_arn` - ARN of the Express Gateway Service.
* `service_revision_arn` - ARN of the service revision.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

### `ingress_paths` Block

The `ingress_paths` block exports the following attributes:

* `access_type` - Access type for the ingress path.
* `endpoint` - Endpoint for the ingress path.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `30m`)
* `update` - (Default `30m`)
* `delete` - (Default `20m`)

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import ECS Express Gateway Services using the service ARN. For example:

```terraform
import {
  to = aws_ecs_express_gateway_service.example
  id = "arn:aws:ecs:us-west-2:123456789012:service/my-cluster/my-express-gateway-service"
}
```

Using `terraform import`, import ECS Express Gateway Services using the service ARN. For example:

```console
% terraform import aws_ecs_express_gateway_service.example arn:aws:ecs:us-west-2:123456789012:service/my-cluster/my-express-gateway-service
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `ec2:DescribeSecurityGroups`
- `ecs:DescribeExpressGatewayService`
- `ecs:ListTagsForResource`

### Write (`apply`)

- `ec2:DescribeSecurityGroups`
- `ecs:AssociateGatewayWithCluster`
- `ecs:CreateCluster`
- `ecs:CreateExpressGatewayService`
- `ecs:CreateGateway`
- `ecs:DeleteExpressGatewayService`
- `ecs:DescribeExpressGatewayService`
- `ecs:DescribeServiceDeployments`
- `ecs:DescribeServices`
- `ecs:ListServiceDeployments`
- `ecs:ListTagsForResource`
- `ecs:RegisterTaskDefinition`
- `ecs:TagResource`
- `ecs:UntagResource`
- `ecs:UpdateExpressGatewayService`
- `iam:PassRole`

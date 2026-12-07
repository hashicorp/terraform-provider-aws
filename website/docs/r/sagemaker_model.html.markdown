---
subcategory: "SageMaker AI"
layout: "aws"
page_title: "AWS: aws_sagemaker_model"
description: |-
  Manages an Amazon SageMaker AI Model.
---

# Resource: aws_sagemaker_model

Manages an Amazon SageMaker AI Model.

## Example Usage

### Basic Usage

```terraform
resource "aws_sagemaker_model" "example" {
  name               = "my-model"
  execution_role_arn = aws_iam_role.example.arn

  primary_container {
    image = data.aws_sagemaker_prebuilt_ecr_image.test.registry_path
  }
}

resource "aws_iam_role" "example" {
  assume_role_policy = data.aws_iam_policy_document.assume_role.json
}

data "aws_iam_policy_document" "assume_role" {
  statement {
    actions = ["sts:AssumeRole"]

    principals {
      type        = "Service"
      identifiers = ["sagemaker.amazonaws.com"]
    }
  }
}

data "aws_sagemaker_prebuilt_ecr_image" "test" {
  repository_name = "kmeans"
}
```

### Model Artifacts in Amazon S3

This example uses a custom inference image from Amazon ECR and model artifacts uploaded to Amazon S3. The inference image must be pushed to the repository before the model is created, and the execution role must be able to pull the image and read the model artifacts.

```terraform
resource "aws_s3_bucket" "example" {
  bucket = "example"
}

resource "aws_s3_object" "example" {
  bucket = aws_s3_bucket.example.bucket
  key    = "model.tar.gz"
  source = "model.tar.gz"
}

resource "aws_ecr_repository" "example" {
  name = "example"
}

data "aws_iam_policy_document" "assume_role" {
  statement {
    actions = ["sts:AssumeRole"]

    principals {
      type        = "Service"
      identifiers = ["sagemaker.amazonaws.com"]
    }
  }
}

resource "aws_iam_role" "example" {
  name               = "example-sagemaker-model"
  assume_role_policy = data.aws_iam_policy_document.assume_role.json
}

data "aws_iam_policy_document" "example" {
  statement {
    actions   = ["s3:GetObject"]
    resources = ["${aws_s3_bucket.example.arn}/*"]
  }

  statement {
    actions   = ["ecr:GetAuthorizationToken"]
    resources = ["*"]
  }

  statement {
    actions = [
      "ecr:BatchCheckLayerAvailability",
      "ecr:BatchGetImage",
      "ecr:GetDownloadUrlForLayer",
    ]
    resources = [aws_ecr_repository.example.arn]
  }
}

resource "aws_iam_role_policy" "example" {
  name   = "example-sagemaker-model"
  role   = aws_iam_role.example.id
  policy = data.aws_iam_policy_document.example.json
}

resource "aws_sagemaker_model" "example" {
  name               = "example"
  execution_role_arn = aws_iam_role.example.arn

  primary_container {
    image          = "${aws_ecr_repository.example.repository_url}:latest"
    model_data_url = "s3://${aws_s3_object.example.bucket}/${aws_s3_object.example.key}"
  }

  depends_on = [aws_iam_role_policy.example]
}
```

## Argument Reference

This resource supports the following arguments:

* `container` (Optional) -  Specifies containers in the inference pipeline. If not specified, the `primary_container` argument is required. Fields are documented below.
* `enable_network_isolation` (Optional) - Isolates the model container. No inbound or outbound network calls can be made to or from the model container.
* `execution_role_arn` - (Required) A role that SageMaker AI can assume to access model artifacts and docker images for deployment.
* `inference_execution_config` - (Optional) Specifies details of how containers in a multi-container endpoint are called. See [Inference Execution Config](#inference-execution-config).
* `name` - (Optional) Name of the model (must be unique). If omitted, Terraform will assign a random, unique name.
* `primary_container` - (Optional) Primary docker image containing inference code that is used when the model is deployed for predictions.  If not specified, the `container` argument is required. Fields are documented below.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) A map of tags to assign to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.
* `vpc_config` (Optional) - Specifies the VPC that you want your model to connect to. This configuration is used in hosting services and in batch transform. See [VPC Config](#vpc-config).

The `primary_container` and `container` block both support:

* `additional_model_data_source` - (Optional) Additional data sources that are available to the model in addition to those specified in `model_data_source`. See [Additional Model Data Source](#additional-model-data-source).
* `container_hostname` - (Optional) DNS host name for the container.
* `environment` - (Optional) Environment variables for the Docker container.
* `image` - (Optional) Registry path where the inference code image is stored in Amazon ECR.
* `image_config` - (Optional) Whether the model container is in Amazon ECR or a private Docker registry accessible from your VPC. For more information see [Using a Private Docker Registry for Real-Time Inference Containers](https://docs.aws.amazon.com/sagemaker/latest/dg/your-algorithms-containers-inference-private.html). see [Image Config](#image-config).
* `inference_specification_name` - (Optional) Inference specification name in the model package version.
* `mode` - (Optional) Container hosts value. Allowed values are: `SingleModel` and `MultiModel`. The default value is `SingleModel`.
* `model_data_source` - (Optional) Location of model data to deploy. Use this for uncompressed model deployment. For information about how to deploy an uncompressed model, see [Deploying uncompressed models](https://docs.aws.amazon.com/sagemaker/latest/dg/large-model-inference-uncompressed.html) in the _AWS SageMaker AI Developer Guide_.
* `model_data_url` - (Optional) URL for the S3 location where model artifacts are stored.
* `model_package_name` - (Optional) ARN of the model package to use to create the model.
   A list of key value pairs.
* `multi_model_config` - (Optional) Specifies additional configuration for multi-model endpoints. see [Multi Model Config](#multi-model-config).

### Image Config

* `repository_access_mode` - (Required) Whether the model container is in Amazon ECR or a private Docker registry accessible from your VPC. Allowed values are: `Platform` and `Vpc`.
* `repository_auth_config` - (Optional) Specifies an authentication configuration for the private docker registry where your model image is hosted. Specify a value for this property only if you specified `Vpc` as the value for the RepositoryAccessMode field, and the private Docker registry where the model image is hosted requires authentication. see [Repository Auth Config](#repository-auth-config).

#### Repository Auth Config

* `repository_credentials_provider_arn` - (Required) ARN of an AWS Lambda function that provides credentials to authenticate to the private Docker registry where your model image is hosted. For information about how to create an AWS Lambda function, see [Create a Lambda function with the console](https://docs.aws.amazon.com/lambda/latest/dg/getting-started-create-function.html) in the _AWS Lambda Developer Guide_.

### Model Data Source

* `s3_data_source` - (Required) S3 location of model data to deploy. See [S3 Data Source](#s3-data-source).

### Additional Model Data Source

* `channel_name` - (required) Custom name for the additional model data source object. It will be stored in `/opt/ml/additional-model-data-sources/<channel_name>/`.
* `s3_data_source` - (Required) S3 location of model data to deploy. See [S3 Data Source](#s3-data-source).

#### S3 Data Source

* `compression_type` - (Required) How the model data is prepared. Allowed values are: `None` and `Gzip`.
* `hub_access_config` - (Optional) Configuration for deploying a model from a SageMaker JumpStart private hub. See [Hub Access Config](#hub-access-config).
* `model_access_config` - (Optional) Specifies the access configuration file for the ML model. You can explicitly accept the model end-user license agreement (EULA) within the [`model_access_config` configuration block](#model-access-config). See [Model Access Config](#model-access-config).
* `s3_data_type` - (Required) Type of model data to deploy. Allowed values are: `S3Object` and `S3Prefix`.
* `s3_uri` - (Required) The S3 path of model data to deploy.

#### Hub Access Config

* `hub_content_arn` - (Required) Versioned ARN of the private hub content to deploy, such as the `versioned_hub_content_arn` of an [`aws_sagemaker_hub_content_reference`](sagemaker_hub_content_reference.html). `s3_uri` must match the hub content's hosting artifact URI.

#### Model Access Config

* `accept_eula` - (Required) Specifies agreement to the model end-user license agreement (EULA). The value must be set to `true` in order to accept the EULA that this model requires. You are responsible for reviewing and complying with any applicable license terms and making sure they are acceptable for your use case before downloading or using a model.

### Multi Model Config

* `model_cache_setting` - (Optional) Whether to cache models for a multi-model endpoint. By default, multi-model endpoints cache models so that a model does not have to be loaded into memory each time it is invoked. Some use cases do not benefit from model caching. For example, if an endpoint hosts a large number of models that are each invoked infrequently, the endpoint might perform better if you disable model caching. To disable model caching, set the value of this parameter to `Disabled`. Allowed values are: `Enabled` and `Disabled`.

### Inference Execution Config

* `mode` - (Required) How containers in a multi-container are run. Allowed values are: `Serial` and `Direct`.

### VPC Config

* `security_group_ids` - (Required) List of security group IDs you want to be applied to your training job or model. Specify the security groups for the VPC that is specified in the Subnets field.
* `subnets` - (Required) List of subnet IDs in the VPC to which you want to connect your training job or model.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN assigned by AWS to this model.
* `name` - Name of the model.
* `tags_all` - A map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import models using the `name`. For example:

```terraform
import {
  to = aws_sagemaker_model.example
  id = "model-foo"
}
```

Using `terraform import`, import models using the `name`. For example:

```console
% terraform import aws_sagemaker_model.example model-foo
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `sagemaker:DescribeModel`
- `sagemaker:ListTags`

### Write (`apply`)

- `iam:PassRole`
- `sagemaker:AddTags`
- `sagemaker:CreateModel`
- `sagemaker:DeleteModel`
- `sagemaker:DeleteTags`
- `sagemaker:DescribeModel`
- `sagemaker:ListTags`

---
subcategory: "EC2 Image Builder"
layout: "aws"
page_title: "AWS: aws_imagebuilder_distribution_configuration"
description: |-
    Manage an Image Builder Distribution Configuration
---

# Resource: aws_imagebuilder_distribution_configuration

Manages an Image Builder Distribution Configuration.

## Example Usage

```terraform
resource "aws_imagebuilder_distribution_configuration" "example" {
  name = "example"

  distribution {
    ami_distribution_configuration {
      ami_tags = {
        CostCenter = "IT"
      }

      name = "example-{{ imagebuilder:buildDate }}"

      launch_permission {
        user_ids = ["123456789012"]
      }
    }

    launch_template_configuration {
      launch_template_id = "lt-0aaa1bcde2ff3456"
    }

    region = "us-east-1"
  }
}
```

## Argument Reference

The following arguments are required:

* `name` - (Required) Name of the distribution configuration.
* `distribution` - (Required) One or more configuration blocks with distribution settings. Detailed below.

The following arguments are optional:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `description` - (Optional) Description of the distribution configuration.
* `tags` - (Optional) Key-value map of resource tags for the distribution configuration. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

### distribution

The following arguments are required:

* `region` - (Required) AWS Region for the distribution.

The following arguments are optional:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `ami_distribution_configuration` - (Optional) Configuration block with AMI distribution settings. Detailed below.
* `container_distribution_configuration` - (Optional) Configuration block with container distribution settings. Detailed below.
* `fast_launch_configuration` - (Optional) Set of Windows faster-launching configurations to use for AMI distribution. Detailed below.
* `launch_template_configuration` - (Optional) Set of launch template configuration settings that apply to image distribution. Detailed below.
* `license_configuration_arns` - (Optional) Set of ARNs of License Manager License Configurations.
* `s3_export_configuration` - (Optional) Configuration block with S3 export settings. Detailed below.
* `ssm_parameter_configuration` - (Optional) Configuration block with SSM parameter configuration to use as AMI ID output. Detailed below.

### ami_distribution_configuration

The following arguments are optional:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `ami_tags` - (Optional) Key-value map of tags to apply to the distributed AMI.
* `description` - (Optional) Description to apply to the distributed AMI.
* `kms_key_id` - (Optional) ARN of the KMS Key to encrypt the distributed AMI.
* `launch_permission` - (Optional) Configuration block of EC2 launch permissions to apply to the distributed AMI. Detailed below.
* `name` - (Optional) Name to apply to the distributed AMI.
* `target_account_ids` - (Optional) Set of AWS Account identifiers to distribute the AMI.

### launch_permission

The following arguments are optional:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `organization_arns` - (Optional) Set of AWS Organization ARNs to assign.
* `organizational_unit_arns` - (Optional) Set of AWS Organizational Unit ARNs to assign.
* `user_groups` - (Optional) Set of EC2 launch permission user groups to assign. Use `all` to distribute a public AMI.
* `user_ids` - (Optional) Set of AWS Account identifiers to assign.

### container_distribution_configuration

* `container_tags` - (Optional) Set of tags that are attached to the container distribution configuration.
* `description` - (Optional) Description of the container distribution configuration.
* `target_repository` (Required) Configuration block with the destination repository for the container distribution configuration.

### target_repository

* `repository_name` - (Required) The name of the container repository where the output container image is stored. This name is prefixed by the repository location.
* `service` - (Required) The service in which this image is registered. Valid values: `ECR`.

### fast_launch_configuration

* `account_id` - (Required) The owner account ID for the fast-launch enabled Windows AMI.
* `enabled` - (Required) A Boolean that represents the current state of faster launching for the Windows AMI. Set to `true` to start using Windows faster launching, or `false` to stop using it.
* `launch_template` - (Optional) Configuration block for the launch template that the fast-launch enabled Windows AMI uses when it launches Windows instances to create pre-provisioned snapshots. Detailed below.
* `max_parallel_launches` - (Optional) The maximum number of parallel instances that are launched for creating resources.
* `snapshot_configuration` - (Optional) Configuration block for managing the number of snapshots that are created from pre-provisioned instances for the Windows AMI when faster launching is enabled. Detailed below.

### launch_template

* `launch_template_id` - (Optional) The ID of the launch template to use for faster launching for a Windows AMI.
* `launch_template_name` - (Optional) The name of the launch template to use for faster launching for a Windows AMI.
* `launch_template_version` - (Optional) The version of the launch template to use for faster launching for a Windows AMI.

### snapshot_configuration

* `target_resource_count` - (Optional) The number of pre-provisioned snapshots to keep on hand for a fast-launch enabled Windows AMI.

### launch_template_configuration

* `default` - (Optional) Indicates whether to set the specified Amazon EC2 launch template as the default launch template. Defaults to `true`.
* `account_id` - The account ID that this configuration applies to.
* `launch_template_id` - (Required) The ID of the Amazon EC2 launch template to use.

### s3_export_configuration

* `disk_image_format` - (Required) The disk image format of the exported image (`RAW`, `VHD`, or `VMDK`)
* `role_name` - (Required) The name of the IAM role to use for exporting.
* `s3_bucket` - (Required) The name of the S3 bucket to store the exported image in. The bucket needs to exist before the export configuration is created.
* `s3_prefix` - (Optional) The prefix for the exported image.

### ssm_parameter_configuration

* `parameter_name` - (Required) Name of the SSM parameter that will store the AMI ID after distribution.
* `ami_account_id` - (Optional) AWS account ID that will own the parameter in the given region. This account must be specified as a target account in the distribution settings.
* `data_type` - (Optional) Data type of the SSM parameter. Valid values are `text` and `aws:ec2:image`. AWS recommends using `aws:ec2:image`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - ARN of the distribution configuration.
* `arn` - (Required) ARN of the distribution configuration.
* `date_created` - Date the distribution configuration was created.
* `date_updated` - Date the distribution configuration was updated.
* `tags_all` - A map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_imagebuilder_distribution_configuration.example
  identity = {
    "arn" = "arn:aws:imagebuilder:us-east-1:123456789012:distribution-configuration/example"
  }
}

resource "aws_imagebuilder_distribution_configuration" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

- `arn` (String) ARN of the Image Builder distribution configuration.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import `aws_imagebuilder_distribution_configurations` resources using the ARN. For example:

```terraform
import {
  to = aws_imagebuilder_distribution_configuration.example
  id = "arn:aws:imagebuilder:us-east-1:123456789012:distribution-configuration/example"
}
```

Using `terraform import`, import `aws_imagebuilder_distribution_configurations` resources using the ARN. For example:

```console
% terraform import aws_imagebuilder_distribution_configuration.example arn:aws:imagebuilder:us-east-1:123456789012:distribution-configuration/example
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `imagebuilder:GetDistributionConfiguration`
- `imagebuilder:ListTagsForResource`

### Write (`apply`)

- `iam:PassRole`
- `imagebuilder:CreateDistributionConfiguration`
- `imagebuilder:DeleteDistributionConfiguration`
- `imagebuilder:GetDistributionConfiguration`
- `imagebuilder:ListTagsForResource`
- `imagebuilder:TagResource`
- `imagebuilder:UntagResource`
- `imagebuilder:UpdateDistributionConfiguration`

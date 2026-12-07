---
subcategory: "EC2 Image Builder"
layout: "aws"
page_title: "AWS: aws_imagebuilder_distribution_configuration"
description: |-
    Provides details about an Image Builder Distribution Configuration
---

# Data Source: aws_imagebuilder_distribution_configuration

Provides details about an Image Builder Distribution Configuration.

## Example Usage

```terraform
data "aws_imagebuilder_distribution_configuration" "example" {
  arn = "arn:aws:imagebuilder:us-west-2:aws:distribution-configuration/example"
}
```

## Argument Reference

This data source supports the following arguments:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `arn` - (Required) ARN of the distribution configuration.

## Attribute Reference

This data source exports the following attributes in addition to the arguments above:

* `date_created` - Date the distribution configuration was created.
* `date_updated` - Date the distribution configuration was updated.
* `description` - Description of the distribution configuration.
* `distribution` - Set of distributions.
    * `ami_distribution_configuration` - Nested list of AMI distribution configuration.
        * `ami_tags` - Key-value map of tags to apply to distributed AMI.
        * `description` - Description to apply to distributed AMI.
        * `kms_key_id` - ARN of KMS Key to encrypt AMI.
        * `launch_permission` - Nested list of EC2 launch permissions.
            * `organization_arns` - Set of AWS Organization ARNs.
            * `organizational_unit_arns` - Set of AWS Organizational Unit ARNs.
            * `user_groups` - Set of EC2 launch permission user groups.
            * `user_ids` - Set of AWS Account identifiers.
        * `target_account_ids` - Set of target AWS Account identifiers.
    * `container_distribution_configuration` - Nested list of container distribution configurations.
        * `container_tags` - Set of tags that are attached to the container distribution configuration.
        * `description` - Description of the container distribution configuration.
        * `target_repository` - Set of destination repositories for the container distribution configuration.
            * `repository_name` - Name of the container repository where the output container image is stored.
            * `service` - Service in which the image is registered.
    * `fast_launch_configuration` - Nested list of Windows faster-launching configurations to use for AMI distribution.
        * `account_id` - The owner account ID for the fast-launch enabled Windows AMI.
        * `enabled` - A Boolean that represents the current state of faster launching for the Windows AMI.
        * `launch_template` - Nested list of launch templates that the fast-launch enabled Windows AMI uses when it launches Windows instances to create pre-provisioned snapshots.
            * `launch_template_id` - The ID of the launch template to use for faster launching for a Windows AMI.
            * `launch_template_name` - The name of the launch template to use for faster launching for a Windows AMI.
            * `launch_template_version` - The version of the launch template to use for faster launching for a Windows AMI.
        * `max_parallel_launches` - The maximum number of parallel instances that are launched for creating resources.
        * `snapshot_configuration` - Nested list of configurations for managing the number of snapshots that are created from pre-provisioned instances for the Windows AMI when faster launching is enabled.
            * `target_resource_count` - The number of pre-provisioned snapshots to keep on hand for a fast-launch enabled Windows AMI.
    * `launch_template_configuration` - Nested list of launch template configurations.
        * `default` - Whether the specified Amazon EC2 launch template is set as the default launch template.
        * `launch_template_id` - ID of the Amazon EC2 launch template.
        * `account_id` - The account ID that this configuration applies to.
    * `license_configuration_arns` - Set of ARNs of License Manager License Configurations.
    * `region` - AWS Region of distribution.
    * `s3_export_configuration` - Nested list of S3 export configuration.
        * `disk_image_format` - The disk image format of the exported image (`RAW`, `VHD`, or `VMDK`)
        * `role_name` - The name of the IAM role to use for exporting.
        * `s3_bucket` - The name of the S3 bucket to store the exported image in.
        * `s3_prefix` - The prefix for the exported image.
    * `ssm_parameter_configuration` - Nested list of SSM parameter configuration.
        * `parameter_name` - Name of the SSM parameter used to store the AMI ID after distribution.
        * `ami_account_id` - The AWS account ID that own the parameter in the given region.
        * `data_type` - The data type of the SSM parameter.
* `name` - Name of the distribution configuration.
* `tags` - Key-value map of resource tags for the distribution configuration.

## IAM Permissions

The following permissions are required to read this data source.

### Read (`plan`)

- `imagebuilder:GetDistributionConfiguration`

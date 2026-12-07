---
subcategory: "Lightsail"
layout: "aws"
page_title: "AWS: aws_lightsail_instance"
description: |-
  Manages a Lightsail Instance.
---

# Resource: aws_lightsail_instance

Manages a Lightsail Instance. Use this resource to create easy virtual private servers with custom software already setup.

~> **Note:** Lightsail is currently only supported in a limited number of AWS Regions, please see ["Regions and Availability Zones in Amazon Lightsail"](https://lightsail.aws.amazon.com/ls/docs/overview/article/understanding-regions-and-availability-zones-in-amazon-lightsail) for more details

## Example Usage

### Basic Usage

```terraform
resource "aws_lightsail_instance" "example" {
  name              = "example"
  availability_zone = "us-east-1b"
  blueprint_id      = "amazon_linux_2"
  bundle_id         = "nano_3_0"
  key_pair_name     = "some_key_name"
  tags = {
    foo = "bar"
  }
}
```

### Example With User Data

Lightsail user data is handled differently than EC2 user data. Lightsail user data only accepts a single lined string. The below example shows installing apache and creating the index page.

```terraform
resource "aws_lightsail_instance" "example" {
  name              = "example"
  availability_zone = "us-east-1b"
  blueprint_id      = "amazon_linux_2"
  bundle_id         = "nano_3_0"
  user_data         = "sudo yum install -y httpd && sudo systemctl start httpd && sudo systemctl enable httpd && echo '<h1>Deployed via Terraform</h1>' | sudo tee /var/www/html/index.html"
}
```

### Enable Auto Snapshots

```terraform
resource "aws_lightsail_instance" "example" {
  name              = "example"
  availability_zone = "us-east-1b"
  blueprint_id      = "amazon_linux_2"
  bundle_id         = "nano_3_0"
  add_on {
    type          = "AutoSnapshot"
    snapshot_time = "06:00"
    status        = "Enabled"
  }
  tags = {
    foo = "bar"
  }
}
```

## Argument Reference

The following arguments are required:

* `availability_zone` - (Required) Availability Zone in which to create your instance. A list of available zones can be obtained using the AWS CLI command: [`aws lightsail get-regions --include-availability-zones`](https://awscli.amazonaws.com/v2/documentation/api/latest/reference/lightsail/get-regions.html).
* `blueprint_id` - (Required) ID for a virtual private server image. A list of available blueprint IDs can be obtained using the AWS CLI command: [`aws lightsail get-blueprints`](https://awscli.amazonaws.com/v2/documentation/api/latest/reference/lightsail/get-blueprints.html).
* `bundle_id` - (Required) Bundle of specification information. A list of available bundle IDs can be obtained using the AWS CLI command: [`aws lightsail get-bundles`](https://awscli.amazonaws.com/v2/documentation/api/latest/reference/lightsail/get-bundles.html).
* `name` - (Required) Name of the Lightsail Instance. Names must be unique within each AWS Region in your Lightsail account.

The following arguments are optional:

* `add_on` - (Optional) Add-on configuration for the instance. [See below](#add_on-block).
* `ip_address_type` - (Optional) IP address type of the Lightsail Instance. Valid values: `dualstack`, `ipv4`, `ipv6`. Default: `dualstack`.
* `key_pair_name` - (Optional) Name of your key pair. Created in the Lightsail console (cannot use `aws_key_pair` at this time).
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Map of tags to assign to the resource. To create a key-only tag, use an empty string as the value. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.
* `user_data` - (Optional) Single lined launch script as a string to configure server with additional user data.

### `add_on` Block

Add-on configuration for the instance. The `add_on` configuration block supports the following arguments:

* `snapshot_time` - (Required) Daily time when an automatic snapshot will be created. Must be in HH:00 format, and in an hourly increment and specified in Coordinated Universal Time (UTC). The snapshot will be automatically created between the time specified and up to 45 minutes after.
* `status` - (Required) Status of the add-on. Valid values: `Enabled`, `Disabled`.
* `type` - (Required) Add-on type. There is currently only one valid type `AutoSnapshot`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the Lightsail instance (matches `id`).
* `cpu_count` - Number of vCPUs the instance has.
* `created_at` - Timestamp when the instance was created.
* `id` - ARN of the Lightsail instance (matches `arn`).
* `ipv6_addresses` - List of IPv6 addresses for the Lightsail instance.
* `is_static_ip` - Whether this instance has a static IP assigned to it.
* `private_ip_address` - Private IP address of the instance.
* `public_ip_address` - Public IP address of the instance.
* `ram_size` - Amount of RAM in GB on the instance (e.g., 1.0).
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).
* `username` - User name for connecting to the instance (e.g., ec2-user).

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Lightsail Instances using their name. For example:

```terraform
import {
  to = aws_lightsail_instance.example
  id = "example"
}
```

Using `terraform import`, import Lightsail Instances using their name. For example:

```console
% terraform import aws_lightsail_instance.example 'example'
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `lightsail:GetInstance`

### Write (`apply`)

- `lightsail:CreateInstances`
- `lightsail:DeleteInstance`
- `lightsail:DisableAddOn`
- `lightsail:EnableAddOn`
- `lightsail:GetInstance`
- `lightsail:GetOperation`
- `lightsail:SetIpAddressType`
- `lightsail:TagResource`
- `lightsail:UntagResource`

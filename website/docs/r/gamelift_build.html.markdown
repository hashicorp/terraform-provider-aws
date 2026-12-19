---
subcategory: "GameLift"
layout: "aws"
page_title: "AWS: aws_gamelift_build"
description: |-
  Provides a GameLift Build resource.
---

# Resource: aws_gamelift_build

Provides an GameLift Build resource.

## Example Usage

```terraform
resource "aws_gamelift_build" "test" {
  name             = "example-build"
  operating_system = "WINDOWS_2012"

  storage_location {
    bucket   = aws_s3_bucket.test.id
    key      = aws_s3_object.test.key
    role_arn = aws_iam_role.test.arn
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `name` - (Required) Name of the build
* `operating_system` - (Required) Operating system that the game server binaries are built to run on. Valid values: `WINDOWS_2012`, `AMAZON_LINUX`, `AMAZON_LINUX_2`, `WINDOWS_2016`, `AMAZON_LINUX_2023`.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `storage_location` - (Required) Information indicating where your game build files are stored. See below.
* `tags` - (Optional) Key-value map of resource tags. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.
* `version` - (Optional) Version that is associated with this build.

#### `storage_location` Block

* `bucket` - (Required) Name of your S3 bucket.
* `key` - (Required) Name of the zip file containing your build files.
* `object_version` - (Optional) Specific version of the file. If not set, the latest version of the file is retrieved.
* `role_arn` - (Required) ARN of the access role that allows Amazon GameLift to access your S3 bucket.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - GameLift Build ARN.
* `id` - GameLift Build ID.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import GameLift Builds using the ID. For example:

```terraform
import {
  to = aws_gamelift_build.example
  id = "<build-id>"
}
```

Using `terraform import`, import GameLift Builds using the ID. For example:

```console
% terraform import aws_gamelift_build.example <build-id>
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `gamelift:DescribeBuild`
- `gamelift:ListTagsForResource`

### Write (`apply`)

- `gamelift:CreateBuild`
- `gamelift:DeleteBuild`
- `gamelift:DescribeBuild`
- `gamelift:ListTagsForResource`
- `gamelift:TagResource`
- `gamelift:UntagResource`
- `gamelift:UpdateBuild`
- `iam:PassRole`

---
subcategory: "Signer"
layout: "aws"
page_title: "AWS: aws_signer_signing_profile"
description: |-
  Provides a Signer Signing Profile data source.
---

# Data Source: aws_signer_signing_profile

Provides information about a Signer Signing Profile.

## Example Usage

```terraform
data "aws_signer_signing_profile" "production_signing_profile" {
  name = "prod_profile_DdW3Mk1foYL88fajut4mTVFGpuwfd4ACO6ANL0D1uIj7lrn8adK"
}
```

## Argument Reference

This data source supports the following arguments:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `name` - (Required) Name of the target signing profile.

## Attribute Reference

This data source exports the following attributes in addition to the arguments above:

* `arn` - ARN for the signing profile.
* `platform_display_name` - A human-readable name for the signing platform associated with the signing profile.
* `platform_id` - ID of the platform that is used by the target signing profile.
* `revocation_record` - Revocation information for a signing profile.
* `signature_validity_period` - The validity period for a signing job.
* `signing_material` - AWS Certificate Manager certificate that will be used to sign code with the new signing profile.
    * `certificate_arn` - ARN of the certificate used for signing.
* `signing_parameters` - Map of key-value pairs for signing.
* `status` - Status of the target signing profile.
* `tags` - List of tags associated with the signing profile.
* `version` - Current version of the signing profile.
* `version_arn` - Signing profile ARN, including the profile version.

## IAM Permissions

The following permissions are required to read this data source.

### Read (`plan`)

- `signer:GetSigningProfile`

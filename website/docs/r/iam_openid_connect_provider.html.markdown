---
subcategory: "IAM (Identity & Access Management)"
layout: "aws"
page_title: "AWS: aws_iam_openid_connect_provider"
description: |-
  Provides an IAM OpenID Connect provider.
---

# Resource: aws_iam_openid_connect_provider

Provides an IAM OpenID Connect provider.

## Example Usage

### Basic Usage

```terraform
resource "aws_iam_openid_connect_provider" "default" {
  url = "https://accounts.google.com"

  client_id_list = [
    "266362248691-342342xasdasdasda-apps.googleusercontent.com",
  ]

  thumbprint_list = ["cf23df2207d99a74fbe169e3eba035e633b65d94"]
}
```

### Without A Thumbprint

```terraform
resource "aws_iam_openid_connect_provider" "default" {
  url = "https://accounts.google.com"

  client_id_list = [
    "266362248691-342342xasdasdasda-apps.googleusercontent.com",
  ]
}
```

### Trusted Identity Propagation (TIP)

```terraform
resource "aws_iam_openid_connect_provider" "github" {
  url            = "https://token.actions.githubusercontent.com"
  client_id_list = ["sts.amazonaws.com"]

  context_provider {
    subject_source_key = "sub"
    subject_type_value = "workload"

    key_definition {
      source_key = "repository_id"
      target_key = "repositoryId"
    }

    key_definition {
      source_key = "environment"
      target_key = "environment"
    }
  }
}
```

Changes to the context provider apply in place. Removing the block disables trusted identity propagation on the OIDC provider. If the provider is associated with an IAM Identity Center instance, remove that association in AWS before removing the block.

~> **NOTE:** If you configured trusted identity propagation outside Terraform on an existing managed OIDC provider, add the matching `context_provider` block before the first apply after upgrading. Refresh reads the settings from AWS into state. If the block is absent from your Terraform configuration, the plan removes those settings from AWS.

## Argument Reference

This resource supports the following arguments:

* `client_id_list` - (Required) List of client IDs (audiences) that identify the application registered with the OpenID Connect provider. This is the value sent as the `client_id` parameter in OAuth requests.
* `context_provider` - (Optional) Trusted identity propagation configuration. Supports one block. See [`context_provider` Block](#context_provider-block) below.
* `tags` - (Optional) Map of resource tags for the IAM OIDC provider. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.
* `thumbprint_list` - (Optional) List of server certificate thumbprints for the OpenID Connect (OIDC) identity provider's server certificate(s). For certain OIDC identity providers (e.g., Auth0, GitHub, GitLab, Google, or those using an Amazon S3-hosted JWKS endpoint), AWS relies on its own library of trusted root certificate authorities (CAs) for validation instead of using any configured thumbprints. In these cases, any configured `thumbprint_list` is retained in the configuration but not used for verification. For other IdPs, if no `thumbprint_list` is provided, IAM automatically retrieves and uses the top intermediate CA thumbprint from the OIDC IdP server certificate. However, if a `thumbprint_list` is initially configured and later removed, Terraform does not prompt IAM to retrieve a thumbprint the same way. Instead, it continues using the original thumbprint list from the initial configuration. This differs from the behavior when creating an `aws_iam_openid_connect_provider` without a `thumbprint_list`.
* `url` - (Required) URL of the identity provider, corresponding to the `iss` claim.

### `context_provider` Block

* `key_definition` - (Optional) Claim mapping. You can specify up to 10 mappings. See [`key_definition` Block](#context_providerkey_definition-block) below.
* `subject_source_key` - (Required) OIDC claim that supplies the subject.
* `subject_type_source_key` - (Optional) OIDC claim that supplies the subject type. Conflicts with `subject_type_value`.
* `subject_type_value` - (Optional) Static subject type, such as `user` or `workload`. Conflicts with `subject_type_source_key`.

### `context_provider.key_definition` Block

* `source_key` - (Required) OIDC claim to read.
* `target_key` - (Optional) Trusted context key to map the claim value into. Defaults to the value of `source_key`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN assigned by AWS for this provider.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Import

If the imported provider has a context provider, include its `context_provider` block in your configuration to retain it on the next apply.

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_iam_openid_connect_provider.example
  identity = {
    "arn" = "arn:aws:iam::123456789012:oidc-provider/example.com"
  }
}

resource "aws_iam_openid_connect_provider" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

- `arn` (String) ARN of the IAM OpenID Connect provider.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import IAM OpenID Connect Providers using the `arn`. For example:

```terraform
import {
  to = aws_iam_openid_connect_provider.default
  id = "arn:aws:iam::123456789012:oidc-provider/accounts.google.com"
}
```

Using `terraform import`, import IAM OpenID Connect Providers using the `arn`. For example:

```console
% terraform import aws_iam_openid_connect_provider.default arn:aws:iam::123456789012:oidc-provider/accounts.google.com
```

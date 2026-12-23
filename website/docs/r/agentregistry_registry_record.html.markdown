---
subcategory: "Agent Registry"
layout: "aws"
page_title: "AWS: aws_agentregistry_registry_record"
description: |-
  Manages an AWS Agent Registry registry record.
---

# Resource: aws_agentregistry_registry_record

Manages an AWS Agent Registry registry record.

A registry record describes one agentic component, such as an MCP server, an agent, or an agent skill, in a registry.

~> **NOTE:** Sources that need a person to sign in through a browser (OAuth authorization code grants and GitHub repositories) aren't supported by this resource.

## Example Usage

### Custom Record

```terraform
resource "aws_agentregistry_registry" "example" {
  name = "example-registry"

  discovery_configuration {
    authorizer_type = "AWS_IAM"
  }
}

resource "aws_agentregistry_registry_record" "example" {
  registry_id = aws_agentregistry_registry.example.registry_id
  name        = "example-record"
  record_type = "CUSTOM"

  descriptors {
    custom {
      data = jsonencode({ key = "value" })
    }
  }
}
```

### MCP Server Record

```terraform
resource "aws_agentregistry_registry_record" "example" {
  registry_id    = aws_agentregistry_registry.example.registry_id
  name           = "example-mcp-server"
  record_type    = "MCP"
  description    = "Example MCP server"
  record_version = "1.0.0"

  descriptors {
    mcp_server {
      data = jsonencode({
        "$schema"   = "https://static.modelcontextprotocol.io/schemas/2025-12-11/server.schema.json"
        name        = "io.example/example-mcp-server"
        description = "Example MCP server"
        version     = "1.0.0"
      })
    }
  }
}
```

### Agent Skill From a Local Package

```terraform
resource "aws_agentregistry_registry_record" "example" {
  registry_id = aws_agentregistry_registry.example.registry_id
  name        = "example-skill"
  record_type = "SKILL"

  descriptors {
    agent_skills_definition {}
  }

  artifact {
    filename    = "${path.module}/example-skill.zip"
    source_hash = filesha256("${path.module}/example-skill.zip")
  }
}
```

### Agent Skill Synchronized From Amazon S3

The registry reads the package with an IAM role that it assumes. The role trusts the `agent-registry.amazonaws.com` service principal and can read the object.

```terraform
data "aws_caller_identity" "current" {}

resource "aws_iam_role" "example" {
  name = "example-agent-registry-skill-source"

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect    = "Allow"
      Action    = "sts:AssumeRole"
      Principal = { Service = "agent-registry.amazonaws.com" }
      Condition = {
        StringEquals = { "aws:SourceAccount" = data.aws_caller_identity.current.account_id }
      }
    }]
  })
}

resource "aws_iam_role_policy" "example" {
  role = aws_iam_role.example.id

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Effect   = "Allow"
        Action   = "s3:GetObject"
        Resource = "arn:aws:s3:::example-bucket/skills/*"
      },
      {
        Effect   = "Allow"
        Action   = "s3:ListBucket"
        Resource = "arn:aws:s3:::example-bucket"
      },
    ]
  })
}

resource "aws_agentregistry_registry_record" "example" {
  registry_id = aws_agentregistry_registry.example.registry_id
  # Must match the name in the package's SKILL.md.
  name        = "example-skill"
  record_type = "SKILL"

  descriptors {
    agent_skills_definition {
      additional_data {
        skill_package {
          source {
            from_url {
              url = "s3://example-bucket/skills/example-skill.zip"

              credential_provider_configuration {
                credential_provider_type = "IAM"

                credential_provider {
                  iam_credential_provider {
                    role_arn = aws_iam_role.example.arn
                  }
                }
              }
            }
          }
        }
      }
    }
  }

  # Change the value to synchronize the record again, for example after uploading a new package.
  synchronization_trigger = "1"

  depends_on = [aws_iam_role_policy.example]
}
```

## Argument Reference

The following arguments are required:

* `name` - (Required) Name of the record. When the record is synchronized from a source that sets the name, the configured value must match it.
* `record_type` - (Required) Type of the record. Valid values: `AGENT`, `CUSTOM`, `GATEWAY`, `MCP`, `SKILL`, `WEB_BOT`.
* `registry_id` - (Required, Forces new resource) ID or ARN of the registry that holds the record. See [Records in a Shared Registry](#records-in-a-shared-registry).

The following arguments are optional:

* `artifact` - (Optional) Skill package uploaded from a local file. Applies to `SKILL` records only. [See below](#artifact-block).
* `custom_metadata` - (Optional) JSON-encoded custom metadata for the record. The registry may validate it against the registry's custom metadata schema.
* `description` - (Optional) Description of the record. If not set, a synchronized source may set it. Removing the argument from the configuration doesn't clear the value.
* `descriptors` - (Optional) Descriptor of the record. Exactly one descriptor type must be set. [See below](#descriptors-block).
* `display_name` - (Optional) Display name of the record.
* `record_version` - (Optional) Version of the record. If not set, a synchronized source may set it. The value can't be removed once set.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `synchronization_trigger` - (Optional) Arbitrary value. Changing it synchronizes the record again from its descriptor sources. The value isn't read back, so after an import the first apply with a value set synchronizes the record once.
* `tags` - (Optional) Map of tags assigned to the resource. If configured with a provider [`default_tags` configuration block](/docs/providers/aws/index.html#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

### `artifact` Block

The `artifact` configuration block supports the following arguments:

* `filename` - (Required) Path to a local ZIP file of at most 5 MiB that holds the skill package. The `SKILL.md` file must be at the root of the archive.
* `source_hash` - (Optional) Lowercase hex SHA-256 digest of the file, for example `filesha256("example-skill.zip")`. When set, a change of the value plans an update, and a package changed outside Terraform is detected by its digest. When not set, only a change of `filename` plans an update. Because an upload returns an approved record to `DRAFT`, an update doesn't upload a file that the record already serves as an uploaded package.

An `artifact` can't be combined with `skill_md.source`, `skill_md.data` or `skill_package.source`.

### `descriptors` Block

The `descriptors` configuration block supports exactly one of the following:

* `a2a_agent_card` - (Optional) A2A agent card. [See below](#a2a_agent_card-block).
* `agent_skills_definition` - (Optional) Agent skill. [See below](#agent_skills_definition-block).
* `agui` - (Optional) AG-UI descriptor. [See below](#source-only-descriptors).
* `custom` - (Optional) Custom descriptor. [See below](#custom-block).
* `http` - (Optional) HTTP descriptor. [See below](#source-only-descriptors).
* `mcp_server` - (Optional) MCP server. [See below](#mcp_server-block).
* `signature_agent_card` - (Optional) Signature agent card. [See below](#signature_agent_card-block).

For each descriptor, `data` and `data_schema_version` can also be set by a synchronized `source`. Removing `data` from the configuration doesn't clear the value.

### `a2a_agent_card` Block

* `data` - (Optional) Agent card content, as a JSON string.
* `data_schema_version` - (Optional) Schema version of the agent card.
* `source` - (Optional) Location to synchronize the agent card from. [See below](#source-block).

### `agent_skills_definition` Block

* `additional_data` - (Optional) Skill content. [See below](#additional_data-block-agent-skill).
* `data` - (Optional) Skill definition content, as a JSON string.
* `data_schema_version` - (Optional) Schema version of the skill definition.

### `additional_data` Block (Agent Skill)

At most one of `skill_md.source` and `skill_package.source` can be set. `skill_md.data` can't be combined with `skill_package.source`.

* `skill_md` - (Optional) `SKILL.md` file of the skill. Supports `data`, `data_schema_version` and a [`source`](#source-block) block.
* `skill_package` - (Optional) Skill package. Supports a [`source`](#source-block) block that points to a ZIP file.
* `source_configuration` - (Optional) Settings for the skill source. Supports an `s3` block with `bucket_owner_account_id` (Required), the AWS account ID that must own the source bucket. The `source_configuration` block is required for an `s3://` source without a credential provider. Without `source_configuration`, a source with an IAM credential provider uses the role's account.

### Source-Only Descriptors

The `agui` and `http` blocks support a [`source`](#source-block) block.

### `custom` Block

* `data` - (Optional) Descriptor content, as a JSON string.

### `mcp_server` Block

* `additional_data` - (Optional) Additional MCP server content. Supports a `tools` block (Required) with `data` and `data_schema_version`.
* `data` - (Optional) MCP server definition, as a JSON string.
* `data_schema_version` - (Optional) Schema version of the server definition.
* `source` - (Optional) Location to synchronize the server definition from. [See below](#source-block).

### `signature_agent_card` Block

* `additional_data` - (Optional) Supports `category` (Required), the category of the bot. Valid values: `advertising`, `ai_assistant`, `ai_content_optimization`, `ai_search`, `ai_training`, `archiver`, `content_fetcher`, `email_client`, `http_library`, `link_checker`, `miscellaneous`, `monitoring`, `page_preview`, `scraping_framework`, `search_engine`, `security`, `seo`, `social_media`.
* `data` - (Optional) Signature agent card content, as a JSON string.
* `data_schema_version` - (Optional) Schema version of the signature agent card.
* `source` - (Optional) Location to synchronize the signature agent card from. [See below](#source-block).

### `source` Block

* `from_url` - (Required) URL source. [See below](#from_url-block).

### `from_url` Block

* `credential_provider_configuration` - (Optional) Credentials used to read the URL. At most one can be set. [See below](#credential_provider_configuration-block).
* `url` - (Required) URL of the content, for example an `https://` URL or an `s3://` URI.

### `credential_provider_configuration` Block

* `credential_provider` - (Required) Credential provider. Exactly one of `iam_credential_provider` or `oauth_credential_provider` must be set. [See below](#credential_provider-block).
* `credential_provider_type` - (Required) Type of the credential provider. Valid values: `IAM`, `OAUTH`.

### `credential_provider` Block

* `iam_credential_provider` - (Optional) IAM credentials. Supports `role_arn` (Required), the ARN of the IAM role to assume, `region` (Optional) and `service` (Optional), the signing Region and service name.
* `oauth_credential_provider` - (Optional) OAuth credentials. Supports `provider_arn` (Required), the ARN of the OAuth2 credential provider, `grant_type` (Required), the OAuth grant type, which must be `CLIENT_CREDENTIALS`, and `scopes` (Optional).

### Records in a Shared Registry

To manage a record in a registry that another account shares with you through AWS RAM, set `registry_id` to the registry ARN. The share must grant record management, for example with the `AWSRAMPermissionAgentRegistryForPublisher` managed permission. `AWSRAMPermissionAgentRegistryForConsumer` grants only discovery. No AWS RAM managed permission grants `agent-registry:TagResource`, so `tags` and provider `default_tags` can't be set on such a record.

### Failed Records

When a create fails, Terraform marks the record as tainted, so the next apply replaces it. When an update fails, the record keeps the status `UPDATE_FAILED`, and refreshing it shows a warning with `status_reason`. The registry ignores a request that changes nothing, so to retry the update, do one of the following:

* Change an argument, for example `description` or a descriptor's `data`.
* Change `synchronization_trigger`, for a record whose descriptor source the registry synchronizes.
* Upload a changed skill package: change `source_hash` (or `filename` when `source_hash` isn't set).
* Replace the record with `terraform apply -replace`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `created_at` - Time at which the record was created, in RFC 3339 format.
* `created_by` - Identity that created the record.
* `created_by_auto_detection` - Whether the record was created by registry auto-detection.
* `custom_metadata_schema_compliance_status` - Whether `custom_metadata` complies with the registry's custom metadata schema. Values: `COMPLIANT`, `NON_COMPLIANT`.
* `record_arn` - ARN of the record.
* `record_id` - ID of the record.
* `registry_arn` - ARN of the registry that holds the record.
* `status` - Status of the record, for example `DRAFT`, `PENDING_APPROVAL` or `APPROVED`.
* `status_reason` - Reason for the status, if any.
* `synchronized_source` - Details of the last synchronization. Contains a `github` block with `commit_id`, `synchronized_at` and `url`, or a `s3` block with `etag`, `synchronized_at`, `url` and `version_id`.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).
* `updated_at` - Time at which the record was last updated, in RFC 3339 format.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `30m`)
* `update` - (Default `30m`)
* `delete` - (Default `30m`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_agentregistry_registry_record.example
  identity = {
    record_arn = "arn:aws:agent-registry:us-west-2:123456789012:registry/exampleregistry/record/examplerecord"
  }
}

resource "aws_agentregistry_registry_record" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `record_arn` (String) ARN of the registry record.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import an Agent Registry Registry Record using the `record_arn`. For example:

```terraform
import {
  to = aws_agentregistry_registry_record.example
  id = "arn:aws:agent-registry:us-west-2:123456789012:registry/exampleregistry/record/examplerecord"
}
```

An import doesn't read `artifact` or `synchronization_trigger`. With an `artifact` block in the configuration, the first apply plans an update, which doesn't upload the file when the record already serves it as an uploaded package. After an import, `registry_id` holds the registry ID for a registry in your account, else the registry ARN; a configuration that uses the other form plans one in-place update that makes no API call.

Using `terraform import`, import an Agent Registry Registry Record using the `record_arn`. For example:

```console
% terraform import aws_agentregistry_registry_record.example arn:aws:agent-registry:us-west-2:123456789012:registry/exampleregistry/record/examplerecord
```

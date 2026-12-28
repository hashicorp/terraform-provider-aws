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

~> **NOTE:** To manage a record in a registry that another account shares with you through AWS RAM, set `registry_id` to the registry ARN. The share must grant record management, for example with the `AWSRAMPermissionAgentRegistryForPublisher` managed permission. `AWSRAMPermissionAgentRegistryForConsumer` grants only discovery. No AWS RAM managed permission grants `agent-registry:TagResource`, so `tags` and provider `default_tags` can't be set on such a record.

When a create fails, Terraform marks the record as tainted, so the next apply replaces it. When an update fails, the record keeps the status `UPDATE_FAILED`, and refreshing it shows a warning with `status_reason`. The registry ignores a request that changes nothing, so to retry the update, do one of the following:

* Change an argument, for example `description` or a descriptor's `data`.
* Change `synchronization_trigger`, for a record whose descriptor source the registry synchronizes.
* Upload a changed skill package: change `source_hash` (or `filename` when `source_hash` isn't set).
* Replace the record with `terraform apply -replace`.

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

### Agent Skill With an Inline SKILL.md File

```terraform
resource "aws_agentregistry_registry_record" "example" {
  registry_id = aws_agentregistry_registry.example.registry_id
  name        = "example-skill"
  record_type = "SKILL"

  descriptors {
    agent_skills_definition {
      additional_data {
        skill_md {
          data = <<-EOT
            ---
            name: example-skill
            description: Says hello.
            ---

            # Example skill

            Says hello.
          EOT
        }
      }
    }
  }
}
```

### Agent Skill From a Local Package

```terraform
resource "aws_agentregistry_registry_record" "example" {
  registry_id = aws_agentregistry_registry.example.registry_id
  # Must match the name in the package's SKILL.md.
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

* `name` - (Required) Name of the record. Up to 255 characters: letters, digits, underscores (`_`), hyphens (`-`), periods (`.`) and slashes (`/`), starting with a letter or digit. When the record is synchronized from a source that sets the name, the configured value must match it.
* `record_type` - (Required) Type of the record. Valid values: `AGENT`, `CUSTOM`, `GATEWAY`, `MCP`, `SKILL`, `WEB_BOT`. Changing it updates the record in place; the descriptor must be one that the new type allows.
* `registry_id` - (Required) ID or ARN of the registry that holds the record. For a registry that another account shares, use the ARN. Changing to another registry forces a new resource; switching between the ID and the ARN of the same registry doesn't.

The following arguments are optional:

* `artifact` - (Optional) Skill package uploaded from a local file. Applies to `SKILL` records only. [See below](#artifact-block).
* `custom_metadata` - (Optional) JSON-encoded custom metadata for the record, an object whose values are strings of up to 128 characters or booleans. The registry accepts it only when the registry has a custom metadata schema, and validates it against that schema.
* `description` - (Optional) Description of the record, up to 4096 characters. If not set, a synchronized source may set it. Removing the argument from the configuration doesn't clear the value.
* `descriptors` - (Optional) Descriptor of the record. Exactly one descriptor type must be set. [See below](#descriptors-block).
* `display_name` - (Optional) Display name of the record, up to 255 characters.
* `record_version` - (Optional) Version of the record. Up to 255 characters: letters, digits, periods (`.`) and hyphens (`-`). If not set, a synchronized source may set it. The value can't be removed once set.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `synchronization_trigger` - (Optional) Arbitrary value. Changing it synchronizes the record again from its descriptor sources. The value isn't read back, so after an import the first apply with a value set synchronizes the record once.
* `tags` - (Optional) Map of tags assigned to the resource. If configured with a provider [`default_tags` configuration block](/docs/providers/aws/index.html#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

### `artifact` Block

An `artifact` can't be combined with `skill_md.source`, `skill_md.data` or `skill_package.source`.

The `artifact` configuration block supports the following arguments:

* `filename` - (Required) Path to a local ZIP file of at most 5 MiB that holds the skill package. The `SKILL.md` file must be at the root of the archive.
* `source_hash` - (Optional) Lowercase hex SHA-256 digest of the file, for example `filesha256("example-skill.zip")`. When set, a change of the value plans an update, and a package changed outside Terraform is detected by its digest. When not set, only a change of `filename` plans an update. Because an upload returns an approved record to `DRAFT`, an update doesn't upload a file that the record already serves as an uploaded package.

### `descriptors` Block

For an `a2a_agent_card` or `mcp_server` descriptor, and for a `skill_md` file, `data` and `data_schema_version` can also be set by a synchronized `source`. Removing `data` from the configuration doesn't clear the value.

The `descriptors` configuration block supports exactly one of the following:

* `a2a_agent_card` - (Optional) A2A agent card. [See below](#a2a_agent_card-block).
* `agent_skills_definition` - (Optional) Agent skill. [See below](#agent_skills_definition-block).
* `agui` - (Optional) AG-UI descriptor. [See below](#agui-block).
* `custom` - (Optional) Custom descriptor. [See below](#custom-block).
* `http` - (Optional) HTTP descriptor. [See below](#http-block).
* `mcp_server` - (Optional) MCP server. [See below](#mcp_server-block).
* `signature_agent_card` - (Optional) Signature agent card. [See below](#signature_agent_card-block).

### `a2a_agent_card` Block

At least one of `data` and `source` must be set. When an update adds `source` or changes its URL and `data` isn't set, the update synchronizes the record from the source.

* `data` - (Optional) Agent card content, as a JSON string.
* `data_schema_version` - (Optional) Schema version of the agent card.
* `source` - (Optional) Location to synchronize the agent card from. [See below](#source-block).

### `agent_skills_definition` Block

* `additional_data` - (Optional) Skill content. [See below](#agent_skills_definitionadditional_data-block).
* `data` - (Optional) Skill definition content, as a JSON string.
* `data_schema_version` - (Optional) Schema version of the skill definition.

### `agent_skills_definition.additional_data` Block

At least one of `skill_md`, `skill_package` and `source_configuration` must be set. At most one of `skill_md.source` and `skill_package.source` can be set. `skill_md.data` can't be combined with `skill_package.source`.

* `skill_md` - (Optional) `SKILL.md` file of the skill. [See below](#skill_md-block).
* `skill_package` - (Optional) Skill package. [See below](#skill_package-block).
* `source_configuration` - (Optional) Settings for the skill source. The block is required for an `s3://` source without a credential provider. Without it, a source with an IAM credential provider uses the role's account. [See below](#source_configuration-block).

### `skill_md` Block

At least one of `data` and `source` must be set.

* `data` - (Optional) Content of the `SKILL.md` file.
* `data_schema_version` - (Optional) Schema version of the `SKILL.md` file.
* `source` - (Optional) Location to synchronize the `SKILL.md` file from. [See below](#source-block).

### `skill_package` Block

* `source` - (Required) Location of the ZIP file to synchronize the skill package from. [See below](#source-block).

### `source_configuration` Block

* `s3` - (Required) Settings for an `s3://` source. [See below](#source_configurations3-block).

### `source_configuration.s3` Block

* `bucket_owner_account_id` - (Required) AWS account ID that must own the source bucket.

### `agui` Block

The descriptor holds only a source. It is used with `record_type` `AGENT`.

* `source` - (Required) Location of the AG-UI descriptor. A credential provider can't be set. [See below](#source-block).

### `custom` Block

* `data` - (Required) Descriptor content, as a JSON string.

### `http` Block

The descriptor holds only a source. It is used with `record_type` `AGENT`.

* `source` - (Required) Location of the HTTP descriptor. A credential provider can't be set. [See below](#source-block).

### `mcp_server` Block

At least one of `data` and `source` must be set. When an update adds `source` or changes its URL and neither `data` nor `additional_data.tools` is set, the update synchronizes the record from the source.

* `additional_data` - (Optional) Additional MCP server content. [See below](#mcp_serveradditional_data-block).
* `data` - (Optional) MCP server definition, as a JSON string.
* `data_schema_version` - (Optional) Schema version of the server definition.
* `source` - (Optional) Location to synchronize the server definition from. [See below](#source-block).

### `mcp_server.additional_data` Block

* `tools` - (Required) Tools of the MCP server. [See below](#tools-block).

### `tools` Block

* `data` - (Required) Tool definitions, as a JSON string.
* `data_schema_version` - (Optional) Schema version of the tool definitions.

### `signature_agent_card` Block

The registry doesn't synchronize the signature agent card from its source. It is used with `record_type` `WEB_BOT`.

* `additional_data` - (Optional) Additional signature agent card content. [See below](#signature_agent_cardadditional_data-block).
* `data` - (Required) Signature agent card content, as a JSON string.
* `data_schema_version` - (Optional) Schema version of the signature agent card.
* `source` - (Optional) Location of the signature agent card, stored as a link only. The registry doesn't read it, and a credential provider can't be set. [See below](#source-block).

### `signature_agent_card.additional_data` Block

* `category` - (Required) Category of the bot. Valid values: `advertising`, `ai_assistant`, `ai_content_optimization`, `ai_search`, `ai_training`, `archiver`, `content_fetcher`, `email_client`, `http_library`, `link_checker`, `miscellaneous`, `monitoring`, `page_preview`, `scraping_framework`, `search_engine`, `security`, `seo`, `social_media`.

### `source` Block

* `from_url` - (Required) URL source. [See below](#from_url-block).

### `from_url` Block

* `credential_provider_configuration` - (Optional) Credentials used to read the URL. At most one can be set. [See below](#credential_provider_configuration-block).
* `url` - (Required) URL of the content, for example an `https://` URL or an `s3://` URI.

### `credential_provider_configuration` Block

* `credential_provider` - (Required) Credential provider. Exactly one of `iam_credential_provider` or `oauth_credential_provider` must be set. [See below](#credential_provider-block).
* `credential_provider_type` - (Required) Type of the credential provider. Valid values: `IAM`, `OAUTH`.

### `credential_provider` Block

* `iam_credential_provider` - (Optional) IAM credentials. [See below](#iam_credential_provider-block).
* `oauth_credential_provider` - (Optional) OAuth credentials. [See below](#oauth_credential_provider-block).

### `iam_credential_provider` Block

* `region` - (Optional) Region used to sign requests.
* `role_arn` - (Required) ARN of the IAM role to assume.
* `service` - (Optional) Service name used to sign requests.

### `oauth_credential_provider` Block

* `custom_parameters` - (Optional, Sensitive) Map of additional parameters to send in the OAuth 2.0 token request. Keys are up to 256 characters: letters, digits, periods (`.`), underscores (`_`) and hyphens (`-`). Values are up to 2048 characters.
* `grant_type` - (Required) OAuth 2.0 grant type. Must be `CLIENT_CREDENTIALS`.
* `provider_arn` - (Required) ARN of the OAuth 2.0 credential provider in Amazon Bedrock AgentCore Identity.
* `scopes` - (Optional) List of OAuth 2.0 scopes to request with the access token.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `created_at` - Time at which the record was created, in RFC 3339 format.
* `created_by` - AWS account ID that created the record.
* `created_by_auto_detection` - Whether the record was created by registry auto-detection.
* `custom_metadata_schema_compliance_status` - Whether `custom_metadata` complies with the registry's custom metadata schema. Values: `COMPLIANT`, `NON_COMPLIANT`.
* `provenance` - Where registry auto-detection found the record, for a record that it created. [See below](#provenance-block).
* `quarantine_reason` - Reason given for the quarantine of the workload that the record describes.
* `quarantine_status` - Quarantine status of the workload that the record describes, if it is quarantined. Values: `QUARANTINING`, `QUARANTINED`, `UNQUARANTINING`.
* `quarantined_at` - Time at which the workload was quarantined, in RFC 3339 format.
* `quarantined_by` - AWS account ID that quarantined the workload.
* `record_arn` - ARN of the record.
* `record_id` - ID of the record.
* `registry_arn` - ARN of the registry that holds the record.
* `status` - Status of the record, for example `DRAFT`, `PENDING_APPROVAL` or `APPROVED`.
* `status_reason` - Reason for the status, if any.
* `synchronized_source` - Details of the last synchronization. [See below](#synchronized_source-block).
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).
* `updated_at` - Time at which the record was last updated, in RFC 3339 format.

### `provenance` Block

The `provenance` block exports the following attributes:

* `relation` - Relation between the record and its source. Values: `DETECTED_FROM`.
* `source_details` - Details of the source. One block is set, matching `source_type`. [See below](#source_details-block).
* `source_id` - ID of the source that the record was detected from.
* `source_type` - Type of the source. Values: `AWS::BedrockAgentCore::Gateway`, `AWS::BedrockAgentCore::Runtime`, `AWS::DevOpsAgent::AgentSpace`, `AWS::EKS::Deployment`, `AWS::QuickSight::Agent`.

### `source_details` Block

The `source_details` block exports the following attributes:

* `agentcore_gateway` - Amazon Bedrock AgentCore gateway that the record was detected from. [See below](#agentcore_gateway-block).
* `agentcore_runtime` - Amazon Bedrock AgentCore runtime that the record was detected from. [See below](#agentcore_runtime-block).
* `devops_agent_agent_space` - AWS DevOps Agent agent space that the record was detected from. [See below](#devops_agent_agent_space-block).
* `eks_deployment` - Amazon EKS Deployment that the record was detected from. [See below](#eks_deployment-block).
* `quick_agent` - Amazon Quick agent that the record was detected from. [See below](#quick_agent-block).

### `agentcore_gateway` Block

The `agentcore_gateway` block exports the following attributes:

* `authorizer_configuration` - Authorizer configuration of the gateway. [See below](#authorizer_configuration-block).
* `authorizer_type` - Type of the gateway's authorizer.
* `protocol_type` - Protocol type of the gateway, for example `MCP`.
* `workload_identity_details` - Workload identity of the gateway, if one is configured. [See below](#workload_identity_details-block).
* `workload_identity_template_arn` - ARN of the workload identity template of the gateway, if one is configured.

### `agentcore_runtime` Block

The `agentcore_runtime` block exports the following attributes:

* `authorizer_configuration` - Authorizer configuration of the runtime. [See below](#authorizer_configuration-block).
* `protocol_configuration` - Protocol configuration of the runtime. [See below](#protocol_configuration-block).
* `workload_identity_details` - Workload identity of the runtime, if one is configured. [See below](#workload_identity_details-block).
* `workload_identity_template_arn` - ARN of the workload identity template of the runtime, if one is configured.

### `authorizer_configuration` Block

The `authorizer_configuration` block exports the following attributes:

* `custom_jwt_authorizer` - Custom JWT authorizer. [See below](#custom_jwt_authorizer-block).

### `custom_jwt_authorizer` Block

The `custom_jwt_authorizer` block exports the following attributes:

* `allowed_audience` - Audience values accepted during JWT validation.
* `allowed_clients` - Client identifiers accepted during JWT validation.
* `allowed_scopes` - Scopes accepted during JWT validation.
* `custom_claim` - Custom claims validated beyond the standard OIDC claims. [See below](#custom_claim-block).
* `discovery_url` - OpenID Connect discovery URL of the identity provider.
* `private_endpoint` - Private endpoint used to reach the discovery URL. [See below](#private_endpoint-block).
* `private_endpoint_override` - Per-domain private endpoint overrides. [See below](#private_endpoint_override-block).

### `custom_claim` Block

The `custom_claim` block exports the following attributes:

* `authorizing_claim_match_value` - Claim match criteria. [See below](#authorizing_claim_match_value-block).
* `inbound_token_claim_name` - Name of the claim validated in the inbound JWT.
* `inbound_token_claim_value_type` - Type of the claim value, `STRING` or `STRING_ARRAY`.

### `authorizing_claim_match_value` Block

The `authorizing_claim_match_value` block exports the following attributes:

* `claim_match_operator` - Operator used to match claim values, for example `EQUALS`.
* `claim_match_value` - Value matched against. [See below](#claim_match_value-block).

### `claim_match_value` Block

The `claim_match_value` block exports the following attributes:

* `match_value_string` - Single string value matched.
* `match_value_string_list` - Set of string values matched.

### `private_endpoint` Block

The `private_endpoint` block exports the following attributes:

* `managed_vpc_resource` - Private endpoint backed by a service-managed VPC resource. [See below](#managed_vpc_resource-block).
* `self_managed_lattice_resource` - Private endpoint backed by a self-managed VPC Lattice resource configuration. [See below](#self_managed_lattice_resource-block).

### `managed_vpc_resource` Block

The `managed_vpc_resource` block exports the following attributes:

* `endpoint_ip_address_type` - IP address type of the private endpoint, `IPV4` or `IPV6`.
* `routing_domain` - Routing domain used to resolve traffic through the private endpoint.
* `security_group_ids` - IDs of the security groups of the private endpoint network interfaces.
* `subnet_ids` - IDs of the subnets of the private endpoint network interfaces.
* `tags` - Tags of the service-managed VPC resource.
* `vpc_identifier` - ID of the VPC of the private endpoint.

### `self_managed_lattice_resource` Block

The `self_managed_lattice_resource` block exports the following attributes:

* `resource_configuration_identifier` - ID or ARN of the VPC Lattice resource configuration.

### `private_endpoint_override` Block

The `private_endpoint_override` block exports the following attributes:

* `domain` - Domain name that the override applies to.
* `private_endpoint` - Private endpoint used to reach the domain. [See above](#private_endpoint-block).

### `protocol_configuration` Block

The `protocol_configuration` block exports the following attributes:

* `server_protocol` - Server protocol of the runtime, for example `MCP`, `HTTP` or `A2A`.

### `workload_identity_details` Block

The `workload_identity_details` block exports the following attributes:

* `workload_identity_arn` - ARN of the workload identity.

### `devops_agent_agent_space` Block

The `devops_agent_agent_space` block exports the following attributes:

* `created_at` - Time at which the agent space was created, in RFC 3339 format.
* `updated_at` - Time at which the agent space was last updated, in RFC 3339 format.

### `eks_deployment` Block

The `eks_deployment` block exports the following attributes:

* `cluster_arn` - ARN of the Amazon EKS cluster that runs the Deployment.
* `deployment_name` - Name of the Kubernetes Deployment.
* `namespace` - Kubernetes namespace of the Deployment.
* `service_account_name` - Kubernetes service account that the Deployment's pods run as, if the pod template sets one.
* `workload_identity_template_arn` - ARN of the workload identity template of the EKS Pod Identity association for the service account, if any.
* `workload_type` - Value of the Deployment's `agent-registry.amazonaws.com/workload-type` label, from which the record type is derived.

### `quick_agent` Block

The `quick_agent` block exports the following attributes:

* `created_at` - Time at which the agent was created, in RFC 3339 format.
* `updated_at` - Time at which the agent was last updated, in RFC 3339 format.

### `synchronized_source` Block

The `synchronized_source` block exports the following attributes:

* `github` - Last synchronization from a GitHub repository. [See below](#synchronized_sourcegithub-block).
* `s3` - Last synchronization from Amazon S3. [See below](#synchronized_sources3-block).

### `synchronized_source.github` Block

The `synchronized_source.github` block exports the following attributes:

* `commit_id` - Commit that the branch or tag pointed to when the registry read the source.
* `synchronized_at` - Time of the synchronization, in RFC 3339 format.
* `url` - URL that was synchronized.

### `synchronized_source.s3` Block

The `synchronized_source.s3` block exports the following attributes:

* `etag` - Entity tag of the object that was synchronized, when the object has no version ID.
* `synchronized_at` - Time of the synchronization, in RFC 3339 format.
* `url` - URL of the object that was synchronized.
* `version_id` - Version ID of the object that was synchronized, if the bucket is versioned.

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

An import doesn't read `artifact` or `synchronization_trigger`. With an `artifact` block in the configuration, the first apply plans an update, which doesn't upload the file when the record already serves it as an uploaded package. After an import, `registry_id` holds the registry ID for a registry in your account, else the registry ARN; a configuration that uses the other form plans one in-place update that doesn't call `UpdateRegistryRecord`.

Using `terraform import`, import an Agent Registry Registry Record using the `record_arn`. For example:

```console
% terraform import aws_agentregistry_registry_record.example arn:aws:agent-registry:us-west-2:123456789012:registry/exampleregistry/record/examplerecord
```

---
subcategory: "Agent Registry"
layout: "aws"
page_title: "AWS: aws_agentregistry_registry_record"
description: |-
  Provides details about an AWS Agent Registry record.
---

# Data Source: aws_agentregistry_registry_record

Provides details about an AWS Agent Registry record.

## Example Usage

### Basic Usage

```terraform
data "aws_agentregistry_registry_record" "example" {
  registry_id = "exampleregistry"
  record_id   = "examplerecord"
}
```

### Lookup by ARN

For a record in a registry shared from another account, `registry_id` must be the registry ARN.

```terraform
data "aws_agentregistry_registry_record" "example" {
  registry_id = "arn:aws:agent-registry:us-west-2:123456789012:registry/exampleregistry"
  record_id   = "arn:aws:agent-registry:us-west-2:123456789012:registry/exampleregistry/record/examplerecord"
}
```

## Argument Reference

The following arguments are required:

* `record_id` - (Required) ID or ARN of the record. An ARN must name a record in the registry given by `registry_id`. The configured value is kept, whether it is an ID or an ARN. Use `record_arn` for the ARN.
* `registry_id` - (Required) ID or ARN of the registry that holds the record. Must be the registry ARN for a registry shared from another account. The configured value is kept, whether it is an ID or an ARN. Use `registry_arn` for the ARN.

The following arguments are optional:

* `region` - (Optional) Region where this data source will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).

## Attribute Reference

This data source exports the following attributes in addition to the arguments above:

* `artifact` - Skill package of the record's latest revision, uploaded or synchronized from a `skill_package` source. Absent while the record is being created or its package is being switched. [See below](#artifact-block).
* `created_at` - Time at which the record was created, in RFC 3339 format.
* `created_by` - AWS account ID that created the record.
* `created_by_auto_detection` - Whether the record was created by registry auto-detection.
* `custom_metadata` - JSON-encoded custom metadata of the record.
* `custom_metadata_schema_compliance_status` - Whether `custom_metadata` complies with the registry's custom metadata schema. Values: `COMPLIANT`, `NON_COMPLIANT`.
* `description` - Description of the record.
* `descriptors` - Descriptor of the record. [See below](#descriptors-block).
* `display_name` - Display name of the record.
* `name` - Name of the record.
* `provenance` - Where registry auto-detection found the record, for a record that it created. [See below](#provenance-block).
* `quarantine_reason` - Reason given for the quarantine of the workload that the record describes.
* `quarantine_status` - Quarantine status of the workload that the record describes, if it is quarantined. Values: `QUARANTINING`, `QUARANTINED`, `UNQUARANTINING`.
* `quarantined_at` - Time at which the workload was quarantined, in RFC 3339 format.
* `quarantined_by` - AWS account ID that quarantined the workload.
* `record_arn` - ARN of the record.
* `record_type` - Type of the record, for example `AGENT`, `CUSTOM`, `MCP` or `SKILL`.
* `record_version` - Version of the record.
* `registry_arn` - ARN of the registry that holds the record.
* `status` - Status of the record, for example `DRAFT`, `PENDING_APPROVAL` or `APPROVED`.
* `status_reason` - Reason for the status, if any.
* `synchronized_source` - Details of the last synchronization. [See below](#synchronized_source-block).
* `tags` - Map of tags assigned to the record. For a record in a registry shared from another account, `tags` is empty when the caller isn't allowed to list the record's tags, and the data source returns a warning naming the record ARN. When the provider sets both `skip_credentials_validation` and `skip_requesting_account_id`, so the caller's account ID isn't known, this applies to every record whose `registry_id` is an ARN.
* `updated_at` - Time at which the record was last updated, in RFC 3339 format.

### `artifact` Block

The package's download URL isn't exported, because it is a bearer URL that must not be logged or stored.

The `artifact` block exports the following attributes:

* `sha256` - Hex SHA-256 digest of the skill package.

### `descriptors` Block

The `descriptors` block exports the following attributes. Exactly one is set:

* `a2a_agent_card` - A2A agent card. [See below](#a2a_agent_card-block).
* `agent_skills_definition` - Agent skill. [See below](#agent_skills_definition-block).
* `agui` - AG-UI descriptor. [See below](#agui-block).
* `custom` - Custom descriptor. [See below](#custom-block).
* `http` - HTTP descriptor. [See below](#http-block).
* `mcp_server` - MCP server. [See below](#mcp_server-block).
* `signature_agent_card` - Signature agent card. [See below](#signature_agent_card-block).

### `a2a_agent_card` Block

The `a2a_agent_card` block exports the following attributes:

* `data` - Agent card content, as a JSON string.
* `data_schema_version` - Schema version of the agent card.
* `source` - Location that the agent card is synchronized from. [See below](#source-block).

### `agent_skills_definition` Block

The `agent_skills_definition` block exports the following attributes:

* `additional_data` - Skill content. [See below](#agent_skills_definitionadditional_data-block).
* `data` - Skill definition content, as a JSON string.
* `data_schema_version` - Schema version of the skill definition.

### `agent_skills_definition.additional_data` Block

The `agent_skills_definition.additional_data` block exports the following attributes:

* `skill_md` - `SKILL.md` file of the skill. [See below](#skill_md-block).
* `skill_package` - Skill package. [See below](#skill_package-block).
* `source_configuration` - Settings for the skill source. [See below](#source_configuration-block).

### `skill_md` Block

The `skill_md` block exports the following attributes:

* `data` - Content of the `SKILL.md` file.
* `data_schema_version` - Schema version of the `SKILL.md` file.
* `source` - Location that the `SKILL.md` file is synchronized from. [See below](#source-block).

### `skill_package` Block

The `skill_package` block exports the following attributes:

* `source` - Location of the ZIP file that the skill package is synchronized from. [See below](#source-block).

### `source_configuration` Block

The `source_configuration` block exports the following attributes:

* `s3` - Settings for an `s3://` source. [See below](#source_configurations3-block).

### `source_configuration.s3` Block

The `source_configuration.s3` block exports the following attributes:

* `bucket_owner_account_id` - AWS account ID that must own the source bucket.

### `agui` Block

The `agui` block exports the following attributes:

* `source` - Location of the AG-UI descriptor. [See below](#source-block).

### `custom` Block

The `custom` block exports the following attributes:

* `data` - Descriptor content, as a JSON string.

### `http` Block

The `http` block exports the following attributes:

* `source` - Location of the HTTP descriptor. [See below](#source-block).

### `mcp_server` Block

The `mcp_server` block exports the following attributes:

* `additional_data` - Additional MCP server content. [See below](#mcp_serveradditional_data-block).
* `data` - MCP server definition, as a JSON string.
* `data_schema_version` - Schema version of the server definition.
* `source` - Location that the server definition is synchronized from. [See below](#source-block).

### `mcp_server.additional_data` Block

The `mcp_server.additional_data` block exports the following attributes:

* `tools` - Tools of the MCP server. [See below](#tools-block).

### `tools` Block

The `tools` block exports the following attributes:

* `data` - Tool definitions, as a JSON string.
* `data_schema_version` - Schema version of the tool definitions.

### `signature_agent_card` Block

The `signature_agent_card` block exports the following attributes:

* `additional_data` - Additional signature agent card content. [See below](#signature_agent_cardadditional_data-block).
* `data` - Signature agent card content, as a JSON string.
* `data_schema_version` - Schema version of the signature agent card.
* `source` - Location of the signature agent card, stored as a link only. [See below](#source-block).

### `signature_agent_card.additional_data` Block

The `signature_agent_card.additional_data` block exports the following attributes:

* `category` - Category of the bot, for example `ai_assistant` or `search_engine`.

### `source` Block

The `source` block exports the following attributes:

* `from_url` - URL source. [See below](#from_url-block).

### `from_url` Block

The `from_url` block exports the following attributes:

* `credential_provider_configuration` - Credentials used to read the URL. [See below](#credential_provider_configuration-block).
* `url` - URL of the content, for example an `https://` URL or an `s3://` URI.

### `credential_provider_configuration` Block

The `credential_provider_configuration` block exports the following attributes:

* `credential_provider` - Credential provider. [See below](#credential_provider-block).
* `credential_provider_type` - Type of the credential provider, `IAM` or `OAUTH`.

### `credential_provider` Block

The `credential_provider` block exports the following attributes:

* `iam_credential_provider` - IAM credentials. [See below](#iam_credential_provider-block).
* `oauth_credential_provider` - OAuth credentials. [See below](#oauth_credential_provider-block).

### `iam_credential_provider` Block

The `iam_credential_provider` block exports the following attributes:

* `region` - Region used to sign requests.
* `role_arn` - ARN of the IAM role to assume.
* `service` - Service name used to sign requests.

### `oauth_credential_provider` Block

The `oauth_credential_provider` block exports the following attributes:

* `custom_parameters` - Always null. The additional parameters sent in the OAuth 2.0 token request are sensitive, so they aren't exported.
* `grant_type` - OAuth 2.0 grant type.
* `provider_arn` - ARN of the OAuth 2.0 credential provider in Amazon Bedrock AgentCore Identity.
* `scopes` - List of OAuth 2.0 scopes requested with the access token.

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

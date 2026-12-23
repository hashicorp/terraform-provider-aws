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

* `record_id` - (Required) ID or ARN of the record. An ARN must name a record in the registry given by `registry_id`.
* `registry_id` - (Required) ID or ARN of the registry that holds the record. Must be the registry ARN for a registry shared from another account.

Both arguments keep the configured value, whether it is an ID or an ARN. Use `record_arn` and `registry_arn` for the ARNs.

The following arguments are optional:

* `region` - (Optional) Region where this data source will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).

## Attribute Reference

This data source exports the following attributes in addition to the arguments above:

* `artifact` - Skill package of the record's latest revision, uploaded or synchronized from a `skill_package` source. Contains `sha256`, the hex SHA-256 digest of the package. Absent while the record is being created or its package is being switched. The package's download URL isn't exported, because it is a bearer URL that must not be logged or stored.
* `created_at` - Time at which the record was created, in RFC 3339 format.
* `created_by` - Identity that created the record.
* `created_by_auto_detection` - Whether the record was created by registry auto-detection.
* `custom_metadata` - JSON-encoded custom metadata of the record.
* `custom_metadata_schema_compliance_status` - Whether `custom_metadata` complies with the registry's custom metadata schema. Values: `COMPLIANT`, `NON_COMPLIANT`.
* `description` - Description of the record.
* `descriptors` - Descriptor of the record. [See below](#descriptors).
* `display_name` - Display name of the record.
* `name` - Name of the record.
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
* `synchronized_source` - Details of the last synchronization. Contains a `github` block with `commit_id`, `synchronized_at` and `url`, or a `s3` block with `etag`, `synchronized_at`, `url` and `version_id`.
* `tags` - Map of tags assigned to the record. For a record in a registry shared from another account, `tags` is empty when the caller isn't allowed to list the record's tags.
* `updated_at` - Time at which the record was last updated, in RFC 3339 format.

### `descriptors`

Exactly one of the following is set:

* `a2a_agent_card` - A2A agent card, with `data` (JSON), `data_schema_version` and [`source`](#source).
* `agent_skills_definition` - Agent skill, with `data` (JSON), `data_schema_version` and `additional_data`:
    * `skill_md` - `SKILL.md` file of the skill, with `data`, `data_schema_version` and [`source`](#source).
    * `skill_package` - Skill package, with [`source`](#source).
    * `source_configuration` - Settings for the skill source. Contains an `s3` block with `bucket_owner_account_id`.
* `agui` - AG-UI descriptor, with [`source`](#source).
* `custom` - Custom descriptor, with `data` (JSON).
* `http` - HTTP descriptor, with [`source`](#source).
* `mcp_server` - MCP server, with `data` (JSON), `data_schema_version`, [`source`](#source) and `additional_data`, which contains a `tools` block with `data` and `data_schema_version`.
* `signature_agent_card` - Signature agent card, with `data` (JSON), `data_schema_version`, [`source`](#source) and `additional_data`, which contains the bot `category`.

### `source`

* `from_url` - URL source:
    * `credential_provider_configuration` - Credentials used to read the URL, with `credential_provider_type` (`IAM` or `OAUTH`) and `credential_provider`:
        * `iam_credential_provider` - IAM credentials, with `role_arn`, `region` and `service`.
        * `oauth_credential_provider` - OAuth credentials, with `provider_arn`, `grant_type` and `scopes`.
    * `url` - URL of the content, for example an `https://` URL or an `s3://` URI.

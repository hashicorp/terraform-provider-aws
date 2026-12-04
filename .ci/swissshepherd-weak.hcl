# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

provider_source = "registry.terraform.io/hashicorp/aws"
provider_dir    = "."
schema_json     = "terraform-providers-schema/schema.json"

file_aliases = {
  "list_resource/aws_ami_launch_permission" = "aws_ec2_ami_launch_permission"
}

ignore_contents_check = [
  "data_source/aws_kms_secret",
]

# ─── Type overrides ─────────────────────────────────────────────────────────
# Define bylines, frontmatter requirements, and other AWS-specific conventions.

type "resource" {
  schema_kind   = "resource"
  website_paths = ["website/docs/r/{name}.html.markdown"]
  title_prefix  = "Resource"

  arguments_bylines = [
    "This resource supports the following arguments:",
    "The following arguments are required:",
    "The following arguments are optional:",
    "This resource does not support any arguments.",
  ]
  attributes_bylines = [
    "This resource exports the following attributes in addition to the arguments above:",
    "This resource exports no additional attributes.",
  ]

  section "title" { required = true }
  section "example" { required = true }
  section "arguments" { required = true }
  section "attributes" { required = true }
  section "timeouts" {}
  section "import" {}
  section "iam_permissions" { heading_text = "IAM Permissions" }
  section "signature" { forbidden = true }

  frontmatter_require = ["description", "page_title"]
  frontmatter_forbid  = ["sidebar_current"]

  region_aware = true
}

type "data_source" {
  schema_kind   = "data_source"
  website_paths = ["website/docs/d/{name}.html.markdown"]
  title_prefix  = "Data Source"

  arguments_bylines = [
    "This data source supports the following arguments:",
    "The following arguments are required:",
    "The following arguments are optional:",
    "This data source does not support any arguments.",
  ]
  attributes_bylines = [
    "This data source exports the following attributes in addition to the arguments above:",
    "This data source exports no additional attributes.",
  ]

  section "title" { required = true }
  section "example" { required = true }
  section "arguments" { required = true }
  section "attributes" { required = true }
  section "timeouts" {}
  section "import" { forbidden = true }
  section "iam_permissions" { heading_text = "IAM Permissions" }
  section "signature" { forbidden = true }

  frontmatter_require = ["description", "page_title"]
  frontmatter_forbid  = ["sidebar_current"]

  region_aware = true
}

type "ephemeral" {
  schema_kind   = "ephemeral"
  website_paths = ["website/docs/ephemeral-resources/{name}.html.markdown"]
  title_prefix  = "Ephemeral"

  arguments_bylines = [
    "This ephemeral resource supports the following arguments:",
    "The following arguments are required:",
    "The following arguments are optional:",
    "This ephemeral resource does not support any arguments.",
  ]
  attributes_bylines = [
    "This ephemeral resource exports the following attributes in addition to the arguments above:",
    "This ephemeral resource exports no additional attributes.",
  ]

  section "title" { required = true }
  section "example" { required = true }
  section "arguments" { required = true }
  section "attributes" { required = true }
  section "usage_notes" {}
  section "timeouts" { forbidden = true }
  section "import" { forbidden = true }
  section "signature" { forbidden = true }

  frontmatter_require = ["description", "page_title"]
  frontmatter_forbid  = ["sidebar_current"]

  region_aware = true
}

type "function" {
  schema_kind   = "function"
  website_paths = ["website/docs/functions/{name}.html.markdown"]
  title_prefix  = "Function"

  arguments_heading              = "Arguments"
  allow_missing_arguments_byline = true

  section "title" { required = true }
  section "example" { required = true }
  section "signature" { required = true }
  section "arguments" { required = true }
  section "attributes" { forbidden = true }
  section "timeouts" { forbidden = true }
  section "import" { forbidden = true }

  frontmatter_require = ["description", "page_title"]
  frontmatter_forbid  = ["sidebar_current"]

  region_aware = false
}

type "list_resource" {
  schema_kind   = "list_resource"
  website_paths = ["website/docs/list-resources/{name}.html.markdown"]
  title_prefix  = "List Resource"

  arguments_bylines = [
    "This list resource supports the following arguments:",
    "The following arguments are required:",
    "The following arguments are optional:",
    "This list resource does not support any arguments.",
  ]

  section "title" { required = true }
  section "example" { required = true }
  section "arguments" { required = true }
  section "attributes" { forbidden = true }
  section "timeouts" { forbidden = true }
  section "import" { forbidden = true }
  section "signature" { forbidden = true }

  frontmatter_require = ["description", "page_title"]
  frontmatter_forbid  = ["sidebar_current"]

  region_aware = true
}

type "action" {
  schema_kind   = "action"
  website_paths = ["website/docs/actions/{name}.html.markdown"]
  title_prefix  = "Action"

  arguments_bylines = [
    "This action supports the following arguments:",
    "The following arguments are required:",
    "The following arguments are optional:",
    "This action does not support any arguments.",
  ]

  section "title" { required = true }
  section "example" { required = true }
  section "dependency_management" {}
  section "arguments" { required = true }
  section "attributes" { forbidden = true }
  section "timeouts" { forbidden = true }
  section "import" { forbidden = true }
  section "signature" { forbidden = true }

  frontmatter_require = ["description", "page_title", "subcategory"]
  frontmatter_forbid  = ["sidebar_current"]

  region_aware = false
}

# ─── Check blocks ───────────────────────────────────────────────────────────

check "banned_glosses" {
  enabled = true

  # Lexical item. When an abbreviation stops functioning primarily as an abbreviation and becomes a
  # "lexical item," glossing makes documentation _less_ readable. The expansion contributes no
  # information. E.g., a typical reader understands what a URL is. Glossing it adds no information.
  # Therefore, "URL" is a lexical item.
  #
  # Test for whether to add a banned gloss:
  #   - Does the expansion materially improve the reader's understanding?

  banned_glosses = {
    "Amazon Machine Image"              = "AMI"
    "Amazon Resource Name"              = "ARN"
    "Amazon Resource Names"             = "ARNs"
    "Application Programming Interface" = "API"
    "Central Processing Unit"           = "CPU"
    "Command-Line Interface"            = "CLI"
    "Domain Name System"                = "DNS"
    "Elastic Compute Cloud"             = "EC2"
    "Extensible Markup Language"        = "XML"
    "Graphics Processing Unit"          = "GPU"
    "HyperText Markup Language"         = "HTML"
    "Hypertext Transfer Protocol"       = "HTTP"
    "Internet Protocol"                 = "IP"
    "JavaScript Object Notation"        = "JSON"
    "Key Management Service"            = "KMS"
    "Relational Database Service"       = "RDS"
    "Simple Storage Service"            = "S3"
    "Software Development Kit"          = "SDK"
    "Structured Query Language"         = "SQL"
    "Transmission Control Protocol"     = "TCP"
    "Transport Layer Security"          = "TLS"
    "Unicode Transformation Format"     = "UTF"
    "Uniform Resource Identifier"       = "URI"
    "Uniform Resource Locator"          = "URL"
    "Universal Serial Bus"              = "USB"
    "Virtual Private Cloud"             = "VPC"
    "Virtual Private Network"           = "VPN"
    "YAML Ain't Markup Language"        = "YAML"
  }

  skip_frontmatter = true
  severity         = "error"
}

check "prose_casing" {
  enabled  = true
  severity = "warning"

  enforce_casing = [
    "ACL", "ACM", "ACMPCA", "Amazon WorkSpaces", "AMI", "API Gateway",
    "App Mesh", "App Runner", "AppConfig", "AppFabric", "AppFlow",
    "Application Auto Scaling", "AppStream", "AppSync", "ARN", "ASG", "ASN",
    "Auto Scaling group", "Auto Scaling groups", "AWS Auto Scaling",
    "AWS WorkSpaces", "BGP", "BYOIP", "CIDR", "CloudFormation", "CloudFront",
    "CloudHSM", "CloudTrail", "CloudWatch", "CMK", "CNAME", "CodeArtifact",
    "CodeBuild", "CodeCatalyst", "CodeCommit", "CodeConnections",
    "CodeDeploy", "CodeGuru", "CodePipeline", "CoIP", "CSV", "DataBrew",
    "DataSync", "DataZone", "DAX", "DB", "DHCP", "DKIM", "DLM", "DMS",
    "DNSSEC", "DocDB", "DynamoDB", "EBS", "EC2", "EC2 Auto Scaling", "ECMP",
    "ECR", "ECS", "EFS", "EIP", "EKS", "ElastiCache", "Elasticsearch", "ELB",
    "EMR", "EventBridge", "FIFO", "FMS", "FQDNs", "FSx", "GameLift", "GCM",
    "GraphQL", "gRPC", "GuardDuty", "HAProxy", "HSM", "HVM", "IAM", "IoT",
    "IPAM", "IPSet", "iSCSI", "JDBC", "KMS", "Lake Formation", "MFA",
    "MicroVMs", "MSK", "MWAA", "MySQL", "NFS", "OAuth", "OIDC", "OpsWorks",
    "PHP", "PITR", "POSIX", "QLDB", "QuickSight", "RabbitMQ", "RDS", "RFC",
    "SageMaker", "SASL", "Security Hub", "SFN", "SMB", "SMS", "SMTP", "SNS",
    "SQS", "SSM", "SSO", "STS", "SWF", "TTL", "VGW", "VoIP", "VPC", "VPN",
    "WAF", "WAFv2", "WorkLink", "WorkMail", "XSS", "YAML",
  ]

  skip_frontmatter = true
}

check "schema_docs" {
  enabled = true

  byline      = true
  coverage    = true
  deprecated  = true
  description = true
  format      = true
  heading     = true
  labels      = true
  ordering    = true

  nested_object_attributes = true
  allow_inline_read_only   = true

  # Data source `tags` is Optional+Computed in the schema whether the data
  # source filters on it or only returns it. Document a filter under Argument
  # Reference and an output under Attribute Reference. Remove once output-only
  # `tags` is Computed-only in the schema (#50581).
  allow_either_section = ["data_source/tags"]

  block_heading_styles = [
    "`{Parent}` `{Block}` Block",
    "`{Path}` Block",
    "`{Block}` Block",
    "{Block} Block",
    "{Block} block",
    "{Block} Configuration Block",
    "{Block} Argument Reference",
    "{Block} Attribute Reference",
    "{Title} Arguments",
    "{Title} Argument Reference",
    "{Title} Attribute Reference",
    "Nested Schema for `{Path}`",
    "`{Path}`",
    "`{Block}`",
    "{Block}",
    "{Title}",
  ]

  prefer_block_heading_styles = [
    "`{Path}` Block",
    "`{Parent}` `{Block}` Block",
    "`{Block}` Block",
  ]

  ignore_targets = [
    "data_source/aws_account_primary_contact",
    "data_source/aws_account_regions",
    "data_source/aws_acm_certificate",
    "data_source/aws_acmpca_certificate_authority",
    "data_source/aws_ami_ids",
    "data_source/aws_ami",
    "data_source/aws_apigatewayv2_api",
    "data_source/aws_appintegrations_event_integration",
    "data_source/aws_appmesh_gateway_route",
    "data_source/aws_appmesh_mesh",
    "data_source/aws_appmesh_route",
    "data_source/aws_appmesh_virtual_gateway",
    "data_source/aws_appmesh_virtual_router",
    "data_source/aws_appmesh_virtual_service",
    "data_source/aws_arn",
    "data_source/aws_athena_named_query",
    "data_source/aws_auditmanager_control",
    "data_source/aws_auditmanager_framework",
    "data_source/aws_canonical_user_id",
    "data_source/aws_ce_cost_category",
    "data_source/aws_ce_tags",
    "data_source/aws_cloudformation_export",
    "data_source/aws_cloudformation_stack",
    "data_source/aws_cloudformation_type",
    "data_source/aws_cloudfront_cache_policy",
    "data_source/aws_cloudfront_connection_group",
    "data_source/aws_cloudfront_distribution_tenant",
    "data_source/aws_cloudfront_distribution",
    "data_source/aws_cloudfront_origin_access_control",
    "data_source/aws_cloudfront_origin_access_identities",
    "data_source/aws_cloudfront_origin_access_identity",
    "data_source/aws_cloudfront_origin_request_policy",
    "data_source/aws_cloudfront_realtime_log_config",
    "data_source/aws_cloudfront_response_headers_policy",
    "data_source/aws_cloudhsm_v2_cluster",
    "data_source/aws_cloudtrail_service_account",
    "data_source/aws_cloudwatch_contributor_managed_insight_rules",
    "data_source/aws_cloudwatch_event_bus",
    "data_source/aws_cloudwatch_event_buses",
    "data_source/aws_cloudwatch_event_connection",
    "data_source/aws_cloudwatch_event_source",
    "data_source/aws_cloudwatch_log_data_protection_policy_document",
    "data_source/aws_cloudwatch_log_group",
    "data_source/aws_cloudwatch_log_groups",
    "data_source/aws_codeartifact_authorization_token",
    "data_source/aws_codeartifact_repository_endpoint",
    "data_source/aws_codebuild_fleet",
    "data_source/aws_codecatalyst_dev_environment",
    "data_source/aws_codecommit_approval_rule_template",
    "data_source/aws_codecommit_repository",
    "data_source/aws_codeguruprofiler_profiling_group",
    "data_source/aws_codestarconnections_connection",
    "data_source/aws_cognito_identity_pool",
    "data_source/aws_cognito_user_group",
    "data_source/aws_cognito_user_groups",
    "data_source/aws_cognito_user_pool_client",
    "data_source/aws_cognito_user_pool",
    "data_source/aws_cognito_user_pools",
    "data_source/aws_connect_bot_association",
    "data_source/aws_connect_contact_flow_module",
    "data_source/aws_connect_contact_flow",
    "data_source/aws_connect_hours_of_operation",
    "data_source/aws_connect_instance_storage_config",
    "data_source/aws_connect_instance",
    "data_source/aws_connect_queue",
    "data_source/aws_connect_quick_connect",
    "data_source/aws_connect_routing_profile",
    "data_source/aws_connect_security_profile",
    "data_source/aws_connect_user_hierarchy_group",
    "data_source/aws_connect_user_hierarchy_structure",
    "data_source/aws_connect_user",
    "data_source/aws_connect_vocabulary",
    "data_source/aws_controltower_controls",
    "data_source/aws_cur_report_definition",
    "data_source/aws_customer_gateway",
    "data_source/aws_datapipeline_pipeline_definition",
    "data_source/aws_datapipeline_pipeline",
    "data_source/aws_datazone_domain",
    "data_source/aws_datazone_environment_blueprint",
    "data_source/aws_devopsguru_notification_channel",
    "data_source/aws_devopsguru_resource_collection",
    "data_source/aws_directory_service_directory",
    "data_source/aws_dms_certificate",
    "data_source/aws_dms_endpoint",
    "data_source/aws_dms_replication_instance",
    "data_source/aws_dms_replication_subnet_group",
    "data_source/aws_dms_replication_task",
    "data_source/aws_docdb_engine_version",
    "data_source/aws_docdb_orderable_db_instance",
    "data_source/aws_dx_connection",
    "data_source/aws_dx_gateway",
    "data_source/aws_dx_location",
    "data_source/aws_dx_router_configuration",
    "data_source/aws_dynamodb_table",
    "data_source/aws_dynamodb_tables",
    "data_source/aws_ebs_default_kms_key",
    "data_source/aws_ebs_snapshot_ids",
    "data_source/aws_ebs_snapshot",
    "data_source/aws_ebs_volume",
    "data_source/aws_ebs_volumes",
    "data_source/aws_ec2_capacity_block_offering",
    "data_source/aws_ec2_capacity_block_reservation",
    "data_source/aws_ec2_client_vpn_endpoint",
    "data_source/aws_ec2_coip_pool",
    "data_source/aws_ec2_coip_pools",
    "data_source/aws_ec2_host",
    "data_source/aws_ec2_instance_type_offering",
    "data_source/aws_ec2_instance_type_offerings",
    "data_source/aws_ec2_instance_type",
    "data_source/aws_ec2_instance_types",
    "data_source/aws_ec2_local_gateway_route_table",
    "data_source/aws_ec2_local_gateway_route_tables",
    "data_source/aws_ec2_local_gateway_virtual_interface_group",
    "data_source/aws_ec2_local_gateway_virtual_interface_groups",
    "data_source/aws_ec2_local_gateway_virtual_interface",
    "data_source/aws_ec2_local_gateway",
    "data_source/aws_ec2_local_gateways",
    "data_source/aws_ec2_managed_prefix_list",
    "data_source/aws_ec2_managed_prefix_lists",
    "data_source/aws_ec2_network_insights_analysis",
    "data_source/aws_ec2_network_insights_path",
    "data_source/aws_ec2_public_ipv4_pool",
    "data_source/aws_ec2_public_ipv4_pools",
    "data_source/aws_ec2_service_link_virtual_interface",
    "data_source/aws_ec2_service_link_virtual_interfaces",
    "data_source/aws_ec2_spot_price",
    "data_source/aws_ec2_transit_gateway_attachment",
    "data_source/aws_ec2_transit_gateway_attachments",
    "data_source/aws_ec2_transit_gateway_connect_peer",
    "data_source/aws_ec2_transit_gateway_connect",
    "data_source/aws_ec2_transit_gateway_dx_gateway_attachment",
    "data_source/aws_ec2_transit_gateway_multicast_domain",
    "data_source/aws_ec2_transit_gateway_peering_attachment",
    "data_source/aws_ec2_transit_gateway_peering_attachments",
    "data_source/aws_ec2_transit_gateway_route_table_associations",
    "data_source/aws_ec2_transit_gateway_route_table_propagations",
    "data_source/aws_ec2_transit_gateway_route_table_routes",
    "data_source/aws_ec2_transit_gateway_route_table",
    "data_source/aws_ec2_transit_gateway_route_tables",
    "data_source/aws_ec2_transit_gateway_vpc_attachment",
    "data_source/aws_ec2_transit_gateway_vpc_attachments",
    "data_source/aws_ec2_transit_gateway_vpn_attachment",
    "data_source/aws_ec2_transit_gateway",
    "data_source/aws_ecr_image",
    "data_source/aws_ecr_images",
    "data_source/aws_ecr_lifecycle_policy_document",
    "data_source/aws_ecr_pull_through_cache_rule",
    "data_source/aws_ecr_repositories",
    "data_source/aws_ecr_repository_creation_template",
    "data_source/aws_ecr_repository",
    "data_source/aws_ecrpublic_images",
    "data_source/aws_ecs_cluster",
    "data_source/aws_efs_access_point",
    "data_source/aws_efs_file_system",
    "data_source/aws_efs_mount_target",
    "data_source/aws_eip",
    "data_source/aws_eips",
    "data_source/aws_eks_access_entry",
    "data_source/aws_eks_addon_version",
    "data_source/aws_eks_addon",
    "data_source/aws_eks_cluster_versions",
    "data_source/aws_eks_cluster",
    "data_source/aws_eks_node_group",
    "data_source/aws_elastic_beanstalk_application",
    "data_source/aws_elastic_beanstalk_solution_stack",
    "data_source/aws_elasticache_cluster",
    "data_source/aws_elasticache_replication_group",
    "data_source/aws_elasticache_reserved_cache_node_offering",
    "data_source/aws_elasticache_serverless_cache",
    "data_source/aws_elasticache_subnet_group",
    "data_source/aws_elasticache_user",
    "data_source/aws_elasticsearch_domain",
    "data_source/aws_elb_service_account",
    "data_source/aws_elb",
    "data_source/aws_emr_release_labels",
    "data_source/aws_emr_supported_instance_types",
    "data_source/aws_emrcontainers_virtual_cluster",
    "data_source/aws_iam_access_keys",
    "data_source/aws_iam_group",
    "data_source/aws_iam_openid_connect_provider",
    "data_source/aws_iam_outbound_web_identity_federation",
    "data_source/aws_iam_policy_document",
    "data_source/aws_iam_policy",
    "data_source/aws_iam_principal_policy_simulation",
    "data_source/aws_iam_role",
    "data_source/aws_iam_roles",
    "data_source/aws_iam_saml_provider",
    "data_source/aws_iam_server_certificate",
    "data_source/aws_iam_user_ssh_key",
    "data_source/aws_iam_user",
    "data_source/aws_iam_users",
    "data_source/aws_identitystore_group_memberships",
    "data_source/aws_identitystore_group",
    "data_source/aws_identitystore_groups",
    "data_source/aws_identitystore_user",
    "data_source/aws_identitystore_users",
    "data_source/aws_imagebuilder_components",
    "data_source/aws_imagebuilder_container_recipe",
    "data_source/aws_imagebuilder_container_recipes",
    "data_source/aws_imagebuilder_distribution_configuration",
    "data_source/aws_imagebuilder_distribution_configurations",
    "data_source/aws_imagebuilder_image_pipeline",
    "data_source/aws_imagebuilder_image_pipelines",
    "data_source/aws_imagebuilder_image_recipe",
    "data_source/aws_imagebuilder_image_recipes",
    "data_source/aws_imagebuilder_image",
    "data_source/aws_imagebuilder_infrastructure_configuration",
    "data_source/aws_imagebuilder_infrastructure_configurations",
    "data_source/aws_inspector_rules_packages",
    "data_source/aws_instance",
    "data_source/aws_instances",
    "data_source/aws_internet_gateway",
    "data_source/aws_iot_endpoint",
    "data_source/aws_iot_registration_code",
    "data_source/aws_ip_ranges",
    "data_source/aws_lakeformation_data_lake_settings",
    "data_source/aws_lakeformation_permissions",
    "data_source/aws_launch_configuration",
    "data_source/aws_launch_template",
    "data_source/aws_lb_hosted_zone_id",
    "data_source/aws_lb_listener_rule",
    "data_source/aws_lb_listener",
    "data_source/aws_lb_target_group",
    "data_source/aws_lb_trust_store",
    "data_source/aws_lb",
    "data_source/aws_lbs",
    "data_source/aws_lex_bot",
    "data_source/aws_lex_intent",
    "data_source/aws_lex_slot_type",
    "data_source/aws_licensemanager_grants",
    "data_source/aws_licensemanager_received_license",
    "data_source/aws_licensemanager_received_licenses",
    "data_source/aws_location_map",
    "data_source/aws_location_place_index",
    "data_source/aws_quicksight_analysis",
    "data_source/aws_quicksight_data_set",
    "data_source/aws_redshift_cluster_credentials",
    "data_source/aws_redshift_cluster",
    "data_source/aws_redshift_data_shares",
    "data_source/aws_redshift_orderable_cluster",
    "data_source/aws_redshift_producer_data_shares",
    "data_source/aws_redshift_subnet_group",
    "data_source/aws_redshiftserverless_credentials",
    "data_source/aws_redshiftserverless_namespace",
    "data_source/aws_redshiftserverless_workgroup",
    "data_source/aws_region",
    "data_source/aws_regions",
    "data_source/aws_resourceexplorer2_search",
    "data_source/aws_resourcegroupstaggingapi_resources",
    "data_source/aws_route_table",
    "data_source/aws_route_tables",
    "data_source/aws_route",
    "data_source/aws_route53_records",
    "data_source/aws_route53_resolver_endpoint",
    "data_source/aws_route53_resolver_firewall_config",
    "data_source/aws_route53_resolver_firewall_domain_list",
    "data_source/aws_route53_resolver_firewall_rule_group_association",
    "data_source/aws_route53_resolver_firewall_rule_group",
    "data_source/aws_route53_resolver_firewall_rules",
    "data_source/aws_route53_resolver_query_log_config",
    "data_source/aws_route53_resolver_rule",
    "data_source/aws_route53_resolver_rules",
    "data_source/aws_route53_traffic_policy_document",
    "data_source/aws_route53_zone",
    "data_source/aws_route53_zones",
    "data_source/aws_route53profiles_profiles",
    "data_source/aws_s3_bucket_notification",
    "data_source/aws_s3_bucket_object_lock_configuration",
    "data_source/aws_s3control_multi_region_access_point",
    "data_source/aws_savingsplans_offerings",
    "data_source/aws_savingsplans_savings_plan",
    "data_source/aws_secretsmanager_secret_rotation",
    "data_source/aws_security_group",
    "data_source/aws_security_groups",
    "data_source/aws_securityhub_standards_control_associations",
    "data_source/aws_serverlessapplicationrepository_application",
    "data_source/aws_service_discovery_dns_namespace",
    "data_source/aws_service_discovery_http_namespace",
    "data_source/aws_service_discovery_service",
    "data_source/aws_service_principal",
    "data_source/aws_service",
    "data_source/aws_servicecatalog_constraint",
    "data_source/aws_servicecatalog_launch_paths",
    "data_source/aws_servicecatalog_portfolio_constraints",
    "data_source/aws_servicecatalog_portfolio",
    "data_source/aws_servicecatalog_product",
    "data_source/aws_servicecatalog_provisioning_artifacts",
    "data_source/aws_servicecatalogappregistry_application",
    "data_source/aws_servicecatalogappregistry_attribute_group_associations",
    "data_source/aws_servicecatalogappregistry_attribute_group",
    "data_source/aws_servicequotas_service_quota",
    "data_source/aws_servicequotas_templates",
    "data_source/aws_sfn_activity",
    "data_source/aws_sfn_alias",
    "data_source/aws_sfn_state_machine",
    "data_source/aws_signer_signing_job",
    "data_source/aws_signer_signing_profile",
    "data_source/aws_spot_datafeed_subscription",
    "data_source/aws_sqs_queue",
    "data_source/aws_sqs_queues",
    "data_source/aws_ssm_document",
    "data_source/aws_ssm_instances",
    "data_source/aws_ssm_maintenance_windows",
    "data_source/aws_ssm_parameter",
    "data_source/aws_ssm_parameters_by_path",
    "data_source/aws_ssm_patch_baseline",
    "data_source/aws_ssm_patch_baselines",
    "data_source/aws_ssmcontacts_contact_channel",
    "data_source/aws_ssmcontacts_contact",
    "data_source/aws_ssmcontacts_plan",
    "data_source/aws_ssmcontacts_rotation",
    "data_source/aws_ssmincidents_replication_set",
    "data_source/aws_ssmincidents_response_plan",
    "data_source/aws_ssoadmin_application_assignments",
    "data_source/aws_ssoadmin_application_providers",
    "data_source/aws_ssoadmin_permission_set",
    "data_source/aws_ssoadmin_principal_application_assignments",
    "data_source/aws_storagegateway_local_disk",
    "data_source/aws_subnet",
    "data_source/aws_subnets",
    "data_source/aws_synthetics_runtime_version",
    "data_source/aws_synthetics_runtime_versions",
    "resource/aws_accessanalyzer_analyzer",
    "resource/aws_accessanalyzer_archive_rule",
    "resource/aws_account_alternate_contact",
    "resource/aws_account_primary_contact",
    "resource/aws_account_region",
    "resource/aws_acm_certificate",
    "resource/aws_acmpca_certificate_authority_certificate",
    "resource/aws_acmpca_certificate_authority",
    "resource/aws_acmpca_certificate",
    "resource/aws_acmpca_permission",
    "resource/aws_acmpca_policy",
    "resource/aws_ami_copy",
    "resource/aws_ami_from_instance",
    "resource/aws_ami_launch_permission",
    "resource/aws_ami",
    "resource/aws_amplify_app",
    "resource/aws_amplify_backend_environment",
    "resource/aws_amplify_branch",
    "resource/aws_amplify_domain_association",
    "resource/aws_amplify_webhook",
    "resource/aws_arczonalshift_autoshift_observer_notification_status",
    "resource/aws_arczonalshift_zonal_autoshift_configuration",
    "resource/aws_athena_data_catalog",
    "resource/aws_athena_database",
    "resource/aws_athena_named_query",
    "resource/aws_athena_prepared_statement",
    "resource/aws_athena_workgroup",
    "resource/aws_auditmanager_account_registration",
    "resource/aws_auditmanager_assessment_delegation",
    "resource/aws_auditmanager_assessment_report",
    "resource/aws_auditmanager_assessment",
    "resource/aws_auditmanager_control",
    "resource/aws_auditmanager_framework_share",
    "resource/aws_auditmanager_framework",
    "resource/aws_autoscaling_attachment",
    "resource/aws_autoscaling_group_tag",
    "resource/aws_autoscaling_group",
    "resource/aws_autoscaling_lifecycle_hook",
    "resource/aws_autoscaling_notification",
    "resource/aws_autoscaling_policy",
    "resource/aws_autoscaling_schedule",
    "resource/aws_autoscaling_traffic_source_attachment",
    "resource/aws_autoscalingplans_scaling_plan",
    "resource/aws_ce_anomaly_monitor",
    "resource/aws_ce_anomaly_subscription",
    "resource/aws_ce_cost_allocation_tag",
    "resource/aws_ce_cost_category",
    "resource/aws_chatbot_slack_channel_configuration",
    "resource/aws_chatbot_teams_channel_configuration",
    "resource/aws_chime_voice_connector_group",
    "resource/aws_chime_voice_connector_logging",
    "resource/aws_chime_voice_connector_origination",
    "resource/aws_chime_voice_connector_streaming",
    "resource/aws_chime_voice_connector_termination_credentials",
    "resource/aws_chime_voice_connector_termination",
    "resource/aws_chime_voice_connector",
    "resource/aws_chimesdkmediapipelines_media_insights_pipeline_configuration",
    "resource/aws_chimesdkvoice_global_settings",
    "resource/aws_chimesdkvoice_sip_media_application",
    "resource/aws_chimesdkvoice_sip_rule",
    "resource/aws_chimesdkvoice_voice_profile_domain",
    "resource/aws_cleanrooms_collaboration",
    "resource/aws_cleanrooms_configured_table",
    "resource/aws_cleanrooms_membership",
    "resource/aws_cloud9_environment_ec2",
    "resource/aws_cloud9_environment_membership",
    "resource/aws_cloudformation_stack_instances",
    "resource/aws_cloudformation_stack_set_instance",
    "resource/aws_cloudformation_stack_set",
    "resource/aws_cloudformation_stack",
    "resource/aws_cloudformation_type",
    "resource/aws_cloudfront_anycast_ip_list",
    "resource/aws_cloudfront_cache_policy",
    "resource/aws_cloudfront_connection_function",
    "resource/aws_cloudfront_connection_group",
    "resource/aws_cloudfront_continuous_deployment_policy",
    "resource/aws_cloudfront_distribution_tenant",
    "resource/aws_cloudfront_distribution",
    "resource/aws_cloudfront_field_level_encryption_config",
    "resource/aws_cloudfront_field_level_encryption_profile",
    "resource/aws_cloudfront_function",
    "resource/aws_cloudfront_key_group",
    "resource/aws_cloudfront_key_value_store",
    "resource/aws_cloudfront_monitoring_subscription",
    "resource/aws_cloudfront_multitenant_distribution",
    "resource/aws_cloudfront_origin_access_control",
    "resource/aws_cloudfront_origin_access_identity",
    "resource/aws_cloudfront_origin_request_policy",
    "resource/aws_cloudfront_public_key",
    "resource/aws_cloudfront_realtime_log_config",
    "resource/aws_cloudfront_response_headers_policy",
    "resource/aws_cloudfront_trust_store",
    "resource/aws_cloudfront_vpc_origin",
    "resource/aws_cloudfrontkeyvaluestore_keys_exclusive",
    "resource/aws_cloudhsm_v2_cluster",
    "resource/aws_cloudhsm_v2_hsm",
    "resource/aws_cloudsearch_domain_service_access_policy",
    "resource/aws_cloudsearch_domain",
    "resource/aws_cloudtrail_event_data_store",
    "resource/aws_cloudtrail_organization_delegated_admin_account",
    "resource/aws_cloudtrail",
    "resource/aws_cloudwatch_alarm_mute_rule",
    "resource/aws_cloudwatch_composite_alarm",
    "resource/aws_cloudwatch_contributor_insight_rule",
    "resource/aws_cloudwatch_contributor_managed_insight_rule",
    "resource/aws_cloudwatch_dashboard",
    "resource/aws_cloudwatch_event_api_destination",
    "resource/aws_cloudwatch_event_archive",
    "resource/aws_cloudwatch_event_bus_policy",
    "resource/aws_cloudwatch_event_bus",
    "resource/aws_cloudwatch_event_connection",
    "resource/aws_cloudwatch_event_endpoint",
    "resource/aws_cloudwatch_event_permission",
    "resource/aws_cloudwatch_event_rule",
    "resource/aws_cloudwatch_event_target",
    "resource/aws_cloudwatch_log_account_policy",
    "resource/aws_cloudwatch_log_anomaly_detector",
    "resource/aws_cloudwatch_log_data_protection_policy",
    "resource/aws_cloudwatch_log_delivery_destination_policy",
    "resource/aws_cloudwatch_log_delivery_destination",
    "resource/aws_cloudwatch_log_delivery_source",
    "resource/aws_cloudwatch_log_delivery",
    "resource/aws_cloudwatch_log_destination_policy",
    "resource/aws_cloudwatch_log_destination",
    "resource/aws_cloudwatch_log_group",
    "resource/aws_cloudwatch_log_metric_filter",
    "resource/aws_cloudwatch_log_resource_policy",
    "resource/aws_cloudwatch_log_storage_tier_policy",
    "resource/aws_cloudwatch_log_stream",
    "resource/aws_cloudwatch_log_subscription_filter",
    "resource/aws_cloudwatch_log_transformer",
    "resource/aws_cloudwatch_metric_alarm",
    "resource/aws_cloudwatch_metric_stream",
    "resource/aws_cloudwatch_query_definition",
    "resource/aws_codeartifact_domain_permissions_policy",
    "resource/aws_codeartifact_domain",
    "resource/aws_codeartifact_repository_permissions_policy",
    "resource/aws_codeartifact_repository",
    "resource/aws_codebuild_fleet",
    "resource/aws_codebuild_project",
    "resource/aws_codebuild_report_group",
    "resource/aws_codebuild_resource_policy",
    "resource/aws_codebuild_source_credential",
    "resource/aws_codebuild_webhook",
    "resource/aws_codecatalyst_dev_environment",
    "resource/aws_codecatalyst_project",
    "resource/aws_codecatalyst_source_repository",
    "resource/aws_codecommit_approval_rule_template_association",
    "resource/aws_codecommit_approval_rule_template",
    "resource/aws_codecommit_repository",
    "resource/aws_codecommit_trigger",
    "resource/aws_codeconnections_connection",
    "resource/aws_codeconnections_host",
    "resource/aws_codedeploy_app",
    "resource/aws_codedeploy_deployment_config",
    "resource/aws_codedeploy_deployment_group",
    "resource/aws_codeguruprofiler_profiling_group",
    "resource/aws_codegurureviewer_repository_association",
    "resource/aws_codepipeline_custom_action_type",
    "resource/aws_codepipeline_webhook",
    "resource/aws_codepipeline",
    "resource/aws_codestarconnections_connection",
    "resource/aws_codestarconnections_host",
    "resource/aws_codestarnotifications_notification_rule",
    "resource/aws_cognito_identity_pool_provider_principal_tag",
    "resource/aws_cognito_identity_pool_roles_attachment",
    "resource/aws_cognito_identity_pool",
    "resource/aws_cognito_identity_provider",
    "resource/aws_cognito_log_delivery_configuration",
    "resource/aws_cognito_managed_login_branding",
    "resource/aws_cognito_managed_user_pool_client",
    "resource/aws_cognito_resource_server",
    "resource/aws_cognito_risk_configuration",
    "resource/aws_cognito_user_group",
    "resource/aws_cognito_user_in_group",
    "resource/aws_cognito_user_pool_client",
    "resource/aws_cognito_user_pool_domain",
    "resource/aws_cognito_user_pool_ui_customization",
    "resource/aws_cognito_user_pool",
    "resource/aws_cognito_user",
    "resource/aws_comprehend_document_classifier",
    "resource/aws_comprehend_entity_recognizer",
    "resource/aws_computeoptimizer_enrollment_status",
    "resource/aws_computeoptimizer_recommendation_preferences",
    "resource/aws_config_aggregate_authorization",
    "resource/aws_config_config_rule",
    "resource/aws_config_configuration_aggregator",
    "resource/aws_config_configuration_recorder_status",
    "resource/aws_config_configuration_recorder",
    "resource/aws_config_conformance_pack",
    "resource/aws_config_delivery_channel",
    "resource/aws_config_organization_conformance_pack",
    "resource/aws_config_organization_custom_policy_rule",
    "resource/aws_config_organization_custom_rule",
    "resource/aws_config_organization_managed_rule",
    "resource/aws_config_remediation_configuration",
    "resource/aws_config_retention_configuration",
    "resource/aws_connect_bot_association",
    "resource/aws_connect_contact_flow_module",
    "resource/aws_connect_contact_flow",
    "resource/aws_connect_hours_of_operation",
    "resource/aws_connect_instance_storage_config",
    "resource/aws_connect_instance",
    "resource/aws_connect_lambda_function_association",
    "resource/aws_connect_phone_number",
    "resource/aws_connect_queue",
    "resource/aws_connect_quick_connect",
    "resource/aws_connect_routing_profile",
    "resource/aws_connect_security_profile",
    "resource/aws_connect_user_hierarchy_group",
    "resource/aws_connect_user_hierarchy_structure",
    "resource/aws_connect_user",
    "resource/aws_connect_vocabulary",
    "resource/aws_controltower_baseline",
    "resource/aws_controltower_control",
    "resource/aws_controltower_landing_zone",
    "resource/aws_cur_report_definition",
    "resource/aws_customer_gateway",
    "resource/aws_customerprofiles_domain",
    "resource/aws_customerprofiles_profile",
    "resource/aws_dataexchange_data_set",
    "resource/aws_dataexchange_event_action",
    "resource/aws_dataexchange_revision_assets",
    "resource/aws_dataexchange_revision",
    "resource/aws_datapipeline_pipeline_definition",
    "resource/aws_datapipeline_pipeline",
    "resource/aws_datasync_agent",
    "resource/aws_datasync_location_azure_blob",
    "resource/aws_datasync_location_efs",
    "resource/aws_datasync_location_fsx_lustre_file_system",
    "resource/aws_datasync_location_fsx_ontap_file_system",
    "resource/aws_datasync_location_fsx_openzfs_file_system",
    "resource/aws_datasync_location_fsx_windows_file_system",
    "resource/aws_datasync_location_hdfs",
    "resource/aws_datasync_location_nfs",
    "resource/aws_datasync_location_object_storage",
    "resource/aws_datasync_location_s3",
    "resource/aws_datasync_location_smb",
    "resource/aws_datasync_task",
    "resource/aws_datazone_asset_type",
    "resource/aws_datazone_domain",
    "resource/aws_datazone_environment_blueprint_configuration",
    "resource/aws_datazone_environment_profile",
    "resource/aws_datazone_environment",
    "resource/aws_datazone_form_type",
    "resource/aws_datazone_glossary_term",
    "resource/aws_datazone_glossary",
    "resource/aws_datazone_project",
    "resource/aws_datazone_user_profile",
    "resource/aws_dax_cluster",
    "resource/aws_dax_parameter_group",
    "resource/aws_dax_subnet_group",
    "resource/aws_default_network_acl",
    "resource/aws_default_route_table",
    "resource/aws_default_security_group",
    "resource/aws_default_subnet",
    "resource/aws_default_vpc_dhcp_options",
    "resource/aws_default_vpc",
    "resource/aws_detective_graph",
    "resource/aws_detective_member",
    "resource/aws_devicefarm_device_pool",
    "resource/aws_devicefarm_instance_profile",
    "resource/aws_devicefarm_network_profile",
    "resource/aws_devicefarm_project",
    "resource/aws_devicefarm_test_grid_project",
    "resource/aws_devicefarm_upload",
    "resource/aws_devopsguru_event_sources_config",
    "resource/aws_devopsguru_notification_channel",
    "resource/aws_devopsguru_resource_collection",
    "resource/aws_devopsguru_service_integration",
    "resource/aws_directory_service_conditional_forwarder",
    "resource/aws_directory_service_directory",
    "resource/aws_directory_service_radius_settings",
    "resource/aws_directory_service_region",
    "resource/aws_directory_service_shared_directory",
    "resource/aws_directory_service_trust",
    "resource/aws_dlm_lifecycle_policy",
    "resource/aws_dms_certificate",
    "resource/aws_dms_endpoint",
    "resource/aws_dms_event_subscription",
    "resource/aws_dms_replication_config",
    "resource/aws_dms_replication_instance",
    "resource/aws_dms_replication_subnet_group",
    "resource/aws_dms_replication_task",
    "resource/aws_dms_s3_endpoint",
    "resource/aws_docdb_cluster_instance",
    "resource/aws_docdb_cluster_parameter_group",
    "resource/aws_docdb_cluster_snapshot",
    "resource/aws_docdb_cluster",
    "resource/aws_docdb_event_subscription",
    "resource/aws_docdb_global_cluster",
    "resource/aws_docdb_subnet_group",
    "resource/aws_docdbelastic_cluster",
    "resource/aws_drs_replication_configuration_template",
    "resource/aws_dsql_cluster",
    "resource/aws_dx_bgp_peer",
    "resource/aws_dx_connection_association",
    "resource/aws_dx_connection_confirmation",
    "resource/aws_dx_connection",
    "resource/aws_dx_gateway_association_proposal",
    "resource/aws_dx_gateway_association",
    "resource/aws_dx_gateway",
    "resource/aws_dx_hosted_connection",
    "resource/aws_dx_hosted_private_virtual_interface_accepter",
    "resource/aws_dx_hosted_private_virtual_interface",
    "resource/aws_dx_hosted_public_virtual_interface_accepter",
    "resource/aws_dx_hosted_public_virtual_interface",
    "resource/aws_dx_hosted_transit_virtual_interface_accepter",
    "resource/aws_dx_hosted_transit_virtual_interface",
    "resource/aws_dx_lag",
    "resource/aws_dx_macsec_key_association",
    "resource/aws_dx_private_virtual_interface",
    "resource/aws_dx_public_virtual_interface",
    "resource/aws_dx_transit_virtual_interface",
    "resource/aws_dynamodb_contributor_insights",
    "resource/aws_dynamodb_global_secondary_index",
    "resource/aws_dynamodb_global_table",
    "resource/aws_dynamodb_kinesis_streaming_destination",
    "resource/aws_dynamodb_resource_policy",
    "resource/aws_dynamodb_table_export",
    "resource/aws_dynamodb_table_replica",
    "resource/aws_dynamodb_table",
    "resource/aws_dynamodb_tag",
    "resource/aws_ebs_default_kms_key",
    "resource/aws_ebs_encryption_by_default",
    "resource/aws_ebs_fast_snapshot_restore",
    "resource/aws_ebs_snapshot_block_public_access",
    "resource/aws_ebs_snapshot_copy",
    "resource/aws_ebs_snapshot_import",
    "resource/aws_ebs_snapshot",
    "resource/aws_ebs_volume_copy",
    "resource/aws_ebs_volume",
    "resource/aws_ec2_allowed_images_settings",
    "resource/aws_ec2_availability_zone_group",
    "resource/aws_ec2_capacity_block_reservation",
    "resource/aws_ec2_capacity_reservation",
    "resource/aws_ec2_carrier_gateway",
    "resource/aws_ec2_client_vpn_authorization_rule",
    "resource/aws_ec2_client_vpn_endpoint",
    "resource/aws_ec2_client_vpn_network_association",
    "resource/aws_ec2_client_vpn_route",
    "resource/aws_ec2_default_credit_specification",
    "resource/aws_ec2_fleet",
    "resource/aws_ec2_host",
    "resource/aws_ec2_image_block_public_access",
    "resource/aws_ec2_instance_connect_endpoint",
    "resource/aws_ec2_instance_metadata_defaults",
    "resource/aws_ec2_instance_state",
    "resource/aws_ec2_local_gateway_route_table_vpc_association",
    "resource/aws_ec2_managed_prefix_list_entry",
    "resource/aws_ec2_managed_prefix_list",
    "resource/aws_ec2_network_insights_access_scope",
    "resource/aws_ec2_network_insights_analysis",
    "resource/aws_ec2_network_insights_path",
    "resource/aws_ec2_secondary_network",
    "resource/aws_ec2_secondary_subnet",
    "resource/aws_ec2_subnet_cidr_reservation",
    "resource/aws_ec2_tag",
    "resource/aws_ec2_traffic_mirror_filter_rule",
    "resource/aws_ec2_traffic_mirror_filter",
    "resource/aws_ec2_traffic_mirror_session",
    "resource/aws_ec2_traffic_mirror_target",
    "resource/aws_ec2_transit_gateway_connect_peer",
    "resource/aws_ec2_transit_gateway_connect",
    "resource/aws_ec2_transit_gateway_default_route_table_association",
    "resource/aws_ec2_transit_gateway_default_route_table_propagation",
    "resource/aws_ec2_transit_gateway_metering_policy_entry",
    "resource/aws_ec2_transit_gateway_metering_policy",
    "resource/aws_ec2_transit_gateway_multicast_domain_association",
    "resource/aws_ec2_transit_gateway_multicast_domain",
    "resource/aws_ec2_transit_gateway_multicast_group_member",
    "resource/aws_ec2_transit_gateway_multicast_group_source",
    "resource/aws_ec2_transit_gateway_peering_attachment_accepter",
    "resource/aws_ec2_transit_gateway_peering_attachment",
    "resource/aws_ec2_transit_gateway_policy_table",
    "resource/aws_ec2_transit_gateway_prefix_list_reference",
    "resource/aws_ec2_transit_gateway_route_table",
    "resource/aws_ec2_transit_gateway_route",
    "resource/aws_ec2_transit_gateway_vpc_attachment_accepter",
    "resource/aws_ec2_transit_gateway_vpc_attachment",
    "resource/aws_ec2_transit_gateway",
    "resource/aws_ecr_account_setting",
    "resource/aws_ecr_lifecycle_policy",
    "resource/aws_ecr_pull_through_cache_rule",
    "resource/aws_ecr_registry_policy",
    "resource/aws_ecr_registry_scanning_configuration",
    "resource/aws_ecr_replication_configuration",
    "resource/aws_ecr_repository_creation_template",
    "resource/aws_ecr_repository_policy",
    "resource/aws_ecr_repository",
    "resource/aws_ecrpublic_repository_policy",
    "resource/aws_ecrpublic_repository",
    "resource/aws_efs_access_point",
    "resource/aws_efs_backup_policy",
    "resource/aws_efs_file_system_policy",
    "resource/aws_efs_file_system",
    "resource/aws_efs_mount_target",
    "resource/aws_efs_replication_configuration",
    "resource/aws_egress_only_internet_gateway",
    "resource/aws_eip_association",
    "resource/aws_eip_domain_name",
    "resource/aws_eip",
    "resource/aws_eks_access_entry",
    "resource/aws_eks_access_policy_association",
    "resource/aws_eks_addon",
    "resource/aws_eks_capability",
    "resource/aws_eks_cluster",
    "resource/aws_eks_fargate_profile",
    "resource/aws_eks_identity_provider_config",
    "resource/aws_eks_node_group",
    "resource/aws_eks_pod_identity_association",
    "resource/aws_elastic_beanstalk_application_version",
    "resource/aws_elastic_beanstalk_application",
    "resource/aws_elastic_beanstalk_configuration_template",
    "resource/aws_elastic_beanstalk_environment",
    "resource/aws_elasticache_cluster",
    "resource/aws_elasticache_global_replication_group",
    "resource/aws_elasticache_parameter_group",
    "resource/aws_elasticache_replication_group",
    "resource/aws_elasticache_reserved_cache_node",
    "resource/aws_elasticache_serverless_cache",
    "resource/aws_elasticache_subnet_group",
    "resource/aws_elasticache_user_group",
    "resource/aws_elasticache_user",
    "resource/aws_elasticsearch_domain_policy",
    "resource/aws_elasticsearch_domain_saml_options",
    "resource/aws_elasticsearch_domain",
    "resource/aws_elasticsearch_vpc_endpoint",
    "resource/aws_elastictranscoder_pipeline",
    "resource/aws_elastictranscoder_preset",
    "resource/aws_elb_attachment",
    "resource/aws_elb",
    "resource/aws_emr_block_public_access_configuration",
    "resource/aws_emr_cluster",
    "resource/aws_emr_instance_fleet",
    "resource/aws_emr_instance_group",
    "resource/aws_emr_managed_scaling_policy",
    "resource/aws_emr_security_configuration",
    "resource/aws_emr_studio_session_mapping",
    "resource/aws_emr_studio",
    "resource/aws_emrcontainers_job_template",
    "resource/aws_emrcontainers_virtual_cluster",
    "resource/aws_emrserverless_application",
    "resource/aws_evidently_feature",
    "resource/aws_evidently_launch",
    "resource/aws_evidently_project",
    "resource/aws_evidently_segment",
    "resource/aws_iam_account_alias",
    "resource/aws_iam_account_password_policy",
    "resource/aws_iam_group_membership",
    "resource/aws_iam_group_policies_exclusive",
    "resource/aws_iam_group_policy_attachment",
    "resource/aws_iam_group_policy_attachments_exclusive",
    "resource/aws_iam_group_policy",
    "resource/aws_iam_group",
    "resource/aws_iam_instance_profile",
    "resource/aws_iam_openid_connect_provider",
    "resource/aws_iam_outbound_web_identity_federation",
    "resource/aws_iam_policy_attachment",
    "resource/aws_iam_policy",
    "resource/aws_iam_role_policies_exclusive",
    "resource/aws_iam_role_policy_attachment",
    "resource/aws_iam_role_policy_attachments_exclusive",
    "resource/aws_iam_role_policy",
    "resource/aws_iam_role",
    "resource/aws_iam_saml_provider",
    "resource/aws_iam_security_token_service_preferences",
    "resource/aws_iam_server_certificate",
    "resource/aws_iam_service_linked_role",
    "resource/aws_iam_service_specific_credential",
    "resource/aws_iam_signing_certificate",
    "resource/aws_iam_user_group_membership",
    "resource/aws_iam_user_login_profile",
    "resource/aws_iam_user_policies_exclusive",
    "resource/aws_iam_user_policy_attachment",
    "resource/aws_iam_user_policy_attachments_exclusive",
    "resource/aws_iam_user_policy",
    "resource/aws_iam_user_ssh_key",
    "resource/aws_iam_user",
    "resource/aws_iam_virtual_mfa_device",
    "resource/aws_identitystore_group_membership",
    "resource/aws_identitystore_group",
    "resource/aws_identitystore_user",
    "resource/aws_imagebuilder_component",
    "resource/aws_imagebuilder_container_recipe",
    "resource/aws_imagebuilder_distribution_configuration",
    "resource/aws_imagebuilder_image_pipeline",
    "resource/aws_imagebuilder_image_recipe",
    "resource/aws_imagebuilder_image",
    "resource/aws_imagebuilder_infrastructure_configuration",
    "resource/aws_imagebuilder_lifecycle_policy",
    "resource/aws_imagebuilder_workflow",
    "resource/aws_inspector_assessment_target",
    "resource/aws_inspector_assessment_template",
    "resource/aws_inspector_resource_group",
    "resource/aws_inspector2_enabler",
    "resource/aws_inspector2_filter",
    "resource/aws_inspector2_organization_configuration",
    "resource/aws_instance",
    "resource/aws_internet_gateway_attachment",
    "resource/aws_internet_gateway",
    "resource/aws_internetmonitor_monitor",
    "resource/aws_invoicing_invoice_unit",
    "resource/aws_iot_authorizer",
    "resource/aws_iot_billing_group",
    "resource/aws_iot_ca_certificate",
    "resource/aws_iot_certificate",
    "resource/aws_iot_domain_configuration",
    "resource/aws_iot_indexing_configuration",
    "resource/aws_iot_logging_options",
    "resource/aws_iot_policy_attachment",
    "resource/aws_iot_policy",
    "resource/aws_iot_provisioning_template",
    "resource/aws_iot_role_alias",
    "resource/aws_iot_thing_group_membership",
    "resource/aws_iot_thing_group",
    "resource/aws_iot_thing_principal_attachment",
    "resource/aws_iot_thing_type",
    "resource/aws_iot_thing",
    "resource/aws_iot_topic_rule_destination",
    "resource/aws_iot_topic_rule",
    "resource/aws_ivs_channel",
    "resource/aws_ivs_playback_key_pair",
    "resource/aws_ivs_recording_configuration",
    "resource/aws_ivschat_logging_configuration",
    "resource/aws_ivschat_room",
    "resource/aws_lakeformation_data_cells_filter",
    "resource/aws_lakeformation_data_lake_settings",
    "resource/aws_lakeformation_identity_center_configuration",
    "resource/aws_lakeformation_lf_tag_expression",
    "resource/aws_lakeformation_lf_tag",
    "resource/aws_lakeformation_permissions",
    "resource/aws_lakeformation_resource_lf_tag",
    "resource/aws_lakeformation_resource_lf_tags",
    "resource/aws_lakeformation_resource",
    "resource/aws_launch_configuration",
    "resource/aws_launch_template",
    "resource/aws_lb_cookie_stickiness_policy",
    "resource/aws_lb_listener_certificate",
    "resource/aws_lb_listener_rule",
    "resource/aws_lb_listener",
    "resource/aws_lb_ssl_negotiation_policy",
    "resource/aws_lb_target_group_attachment",
    "resource/aws_lb_target_group",
    "resource/aws_lb_trust_store_revocation",
    "resource/aws_lb_trust_store",
    "resource/aws_lb",
    "resource/aws_lex_bot_alias",
    "resource/aws_lex_bot",
    "resource/aws_lex_intent",
    "resource/aws_lex_slot_type",
    "resource/aws_lexv2models_bot_locale",
    "resource/aws_lexv2models_bot_version",
    "resource/aws_lexv2models_bot",
    "resource/aws_lexv2models_intent",
    "resource/aws_lexv2models_slot_type",
    "resource/aws_lexv2models_slot",
    "resource/aws_licensemanager_association",
    "resource/aws_licensemanager_grant_accepter",
    "resource/aws_licensemanager_grant",
    "resource/aws_licensemanager_license_configuration",
    "resource/aws_lightsail_certificate",
    "resource/aws_lightsail_container_service_deployment_version",
    "resource/aws_lightsail_container_service",
    "resource/aws_lightsail_database",
    "resource/aws_lightsail_distribution",
    "resource/aws_lightsail_instance",
    "resource/aws_load_balancer_backend_server_policy",
    "resource/aws_load_balancer_listener_policy",
    "resource/aws_load_balancer_policy",
    "resource/aws_location_geofence_collection",
    "resource/aws_location_map",
    "resource/aws_location_place_index",
    "resource/aws_location_route_calculator",
    "resource/aws_location_tracker_association",
    "resource/aws_location_tracker",
    "resource/aws_rbin_rule",
    "resource/aws_redshift_authentication_profile",
    "resource/aws_redshift_cluster_iam_roles",
    "resource/aws_redshift_cluster_snapshot",
    "resource/aws_redshift_cluster",
    "resource/aws_redshift_data_share_authorization",
    "resource/aws_redshift_data_share_consumer_association",
    "resource/aws_redshift_endpoint_access",
    "resource/aws_redshift_endpoint_authorization",
    "resource/aws_redshift_event_subscription",
    "resource/aws_redshift_hsm_client_certificate",
    "resource/aws_redshift_hsm_configuration",
    "resource/aws_redshift_idc_application",
    "resource/aws_redshift_integration",
    "resource/aws_redshift_logging",
    "resource/aws_redshift_parameter_group",
    "resource/aws_redshift_partner",
    "resource/aws_redshift_resource_policy",
    "resource/aws_redshift_scheduled_action",
    "resource/aws_redshift_snapshot_copy_grant",
    "resource/aws_redshift_snapshot_copy",
    "resource/aws_redshift_snapshot_schedule_association",
    "resource/aws_redshift_snapshot_schedule",
    "resource/aws_redshift_subnet_group",
    "resource/aws_redshift_usage_limit",
    "resource/aws_redshiftdata_statement",
    "resource/aws_redshiftserverless_custom_domain_association",
    "resource/aws_redshiftserverless_endpoint_access",
    "resource/aws_redshiftserverless_namespace",
    "resource/aws_redshiftserverless_resource_policy",
    "resource/aws_redshiftserverless_snapshot",
    "resource/aws_redshiftserverless_usage_limit",
    "resource/aws_redshiftserverless_workgroup",
    "resource/aws_resiliencehub_resiliency_policy",
    "resource/aws_resourceexplorer2_index",
    "resource/aws_resourceexplorer2_view",
    "resource/aws_resourcegroups_group",
    "resource/aws_resourcegroups_resource",
    "resource/aws_rolesanywhere_profile",
    "resource/aws_rolesanywhere_trust_anchor",
    "resource/aws_route_table_association",
    "resource/aws_route_table",
    "resource/aws_route",
    "resource/aws_route53_cidr_collection",
    "resource/aws_route53_cidr_location",
    "resource/aws_route53_delegation_set",
    "resource/aws_route53_health_check",
    "resource/aws_route53_key_signing_key",
    "resource/aws_route53_query_log",
    "resource/aws_route53_record",
    "resource/aws_route53_records_exclusive",
    "resource/aws_route53_resolver_config",
    "resource/aws_route53_resolver_dnssec_config",
    "resource/aws_route53_resolver_endpoint",
    "resource/aws_route53_resolver_firewall_config",
    "resource/aws_route53_resolver_firewall_domain_list",
    "resource/aws_route53_resolver_firewall_rule_group_association",
    "resource/aws_route53_resolver_firewall_rule_group",
    "resource/aws_route53_resolver_firewall_rule",
    "resource/aws_route53_resolver_query_log_config_association",
    "resource/aws_route53_resolver_query_log_config",
    "resource/aws_route53_resolver_rule_association",
    "resource/aws_route53_resolver_rule",
    "resource/aws_route53_traffic_policy_instance",
    "resource/aws_route53_traffic_policy",
    "resource/aws_route53_vpc_association_authorization",
    "resource/aws_route53_zone_association",
    "resource/aws_route53_zone",
    "resource/aws_route53domains_delegation_signer_record",
    "resource/aws_route53domains_domain",
    "resource/aws_route53domains_registered_domain",
    "resource/aws_route53profiles_association",
    "resource/aws_route53profiles_profile",
    "resource/aws_route53profiles_resource_association",
    "resource/aws_route53recoverycontrolconfig_cluster",
    "resource/aws_route53recoverycontrolconfig_control_panel",
    "resource/aws_route53recoverycontrolconfig_routing_control",
    "resource/aws_route53recoverycontrolconfig_safety_rule",
    "resource/aws_route53recoveryreadiness_recovery_group",
    "resource/aws_route53recoveryreadiness_resource_set",
    "resource/aws_rum_app_monitor",
    "resource/aws_rum_metrics_destination",
    "resource/aws_sagemaker_algorithm",
    "resource/aws_sagemaker_app_image_config",
    "resource/aws_sagemaker_app",
    "resource/aws_sagemaker_code_repository",
    "resource/aws_sagemaker_data_quality_job_definition",
    "resource/aws_sagemaker_device_fleet",
    "resource/aws_sagemaker_device",
    "resource/aws_sagemaker_domain",
    "resource/aws_sagemaker_endpoint_configuration",
    "resource/aws_sagemaker_endpoint",
    "resource/aws_sagemaker_feature_group",
    "resource/aws_sagemaker_flow_definition",
    "resource/aws_sagemaker_hub",
    "resource/aws_sagemaker_human_task_ui",
    "resource/aws_sagemaker_hyper_parameter_tuning_job",
    "resource/aws_sagemaker_image_version",
    "resource/aws_sagemaker_image",
    "resource/aws_sagemaker_labeling_job",
    "resource/aws_sagemaker_mlflow_app",
    "resource/aws_sagemaker_mlflow_tracking_server",
    "resource/aws_sagemaker_model_card_export_job",
    "resource/aws_sagemaker_model_card",
    "resource/aws_sagemaker_model_package_group_policy",
    "resource/aws_sagemaker_model_package_group",
    "resource/aws_sagemaker_model",
    "resource/aws_sagemaker_monitoring_schedule",
    "resource/aws_sagemaker_notebook_instance_lifecycle_configuration",
    "resource/aws_sagemaker_notebook_instance",
    "resource/aws_sagemaker_pipeline",
    "resource/aws_sagemaker_project",
    "resource/aws_sagemaker_servicecatalog_portfolio_status",
    "resource/aws_sagemaker_space",
    "resource/aws_sagemaker_studio_lifecycle_config",
    "resource/aws_sagemaker_training_job",
    "resource/aws_sagemaker_user_profile",
    "resource/aws_sagemaker_workforce",
    "resource/aws_sagemaker_workteam",
    "resource/aws_savingsplans_savings_plan",
    "resource/aws_scheduler_schedule_group",
    "resource/aws_scheduler_schedule",
    "resource/aws_schemas_discoverer",
    "resource/aws_schemas_registry_policy",
    "resource/aws_schemas_registry",
    "resource/aws_schemas_schema",
    "resource/aws_security_group_rule",
    "resource/aws_security_group",
    "resource/aws_securityhub_account",
    "resource/aws_securityhub_action_target",
    "resource/aws_securityhub_aggregator_v2",
    "resource/aws_securityhub_automation_rule_v2",
    "resource/aws_securityhub_automation_rule",
    "resource/aws_securityhub_configuration_policy_association",
    "resource/aws_securityhub_configuration_policy",
    "resource/aws_securityhub_connector_v2",
    "resource/aws_securityhub_finding_aggregator",
    "resource/aws_securityhub_insight",
    "resource/aws_securityhub_invite_accepter",
    "resource/aws_securityhub_member",
    "resource/aws_securityhub_organization_admin_account",
    "resource/aws_securityhub_organization_configuration",
    "resource/aws_securityhub_product_subscription",
    "resource/aws_securityhub_standards_control_association",
    "resource/aws_securityhub_standards_control",
    "resource/aws_securityhub_standards_subscription",
    "resource/aws_securitylake_aws_log_source",
    "resource/aws_securitylake_custom_log_source",
    "resource/aws_securitylake_data_lake",
    "resource/aws_securitylake_subscriber_notification",
    "resource/aws_securitylake_subscriber",
    "resource/aws_service_discovery_http_namespace",
    "resource/aws_service_discovery_instance",
    "resource/aws_service_discovery_private_dns_namespace",
    "resource/aws_service_discovery_public_dns_namespace",
    "resource/aws_service_discovery_service",
    "resource/aws_servicecatalog_constraint",
    "resource/aws_servicecatalog_portfolio_share",
    "resource/aws_servicecatalog_portfolio",
    "resource/aws_servicecatalog_principal_portfolio_association",
    "resource/aws_servicecatalog_product_portfolio_association",
    "resource/aws_servicecatalog_product",
    "resource/aws_servicecatalog_provisioned_product",
    "resource/aws_servicecatalog_provisioning_artifact",
    "resource/aws_servicecatalog_service_action",
    "resource/aws_servicecatalog_tag_option",
    "resource/aws_servicecatalogappregistry_application",
    "resource/aws_servicecatalogappregistry_attribute_group",
    "resource/aws_servicequotas_auto_management",
    "resource/aws_servicequotas_service_quota",
    "resource/aws_servicequotas_template",
    "resource/aws_sfn_activity",
    "resource/aws_sfn_alias",
    "resource/aws_sfn_state_machine",
    "resource/aws_shield_application_layer_automatic_response",
    "resource/aws_shield_drt_access_log_bucket_association",
    "resource/aws_shield_drt_access_role_arn_association",
    "resource/aws_shield_proactive_engagement",
    "resource/aws_shield_protection_group",
    "resource/aws_shield_protection_health_check_association",
    "resource/aws_shield_protection",
    "resource/aws_signer_signing_job",
    "resource/aws_signer_signing_profile_permission",
    "resource/aws_signer_signing_profile",
    "resource/aws_snapshot_create_volume_permission",
    "resource/aws_sns_platform_application",
    "resource/aws_sns_sms_preferences",
    "resource/aws_sns_topic_data_protection_policy",
    "resource/aws_sns_topic_policy",
    "resource/aws_sns_topic_subscription",
    "resource/aws_sns_topic",
    "resource/aws_spot_datafeed_subscription",
    "resource/aws_spot_fleet_request",
    "resource/aws_spot_instance_request",
    "resource/aws_sqs_queue_redrive_allow_policy",
    "resource/aws_sqs_queue_redrive_policy",
    "resource/aws_sqs_queue",
    "resource/aws_ssm_activation",
    "resource/aws_ssm_association",
    "resource/aws_ssm_default_patch_baseline",
    "resource/aws_ssm_document",
    "resource/aws_ssm_maintenance_window_target",
    "resource/aws_ssm_maintenance_window_task",
    "resource/aws_ssm_maintenance_window",
    "resource/aws_ssm_parameter",
    "resource/aws_ssm_patch_baseline",
    "resource/aws_ssm_patch_group",
    "resource/aws_ssm_resource_data_sync",
    "resource/aws_ssmcontacts_contact_channel",
    "resource/aws_ssmcontacts_contact",
    "resource/aws_ssmcontacts_plan",
    "resource/aws_ssmcontacts_rotation",
    "resource/aws_ssmincidents_replication_set",
    "resource/aws_ssmincidents_response_plan",
    "resource/aws_ssmquicksetup_configuration_manager",
    "resource/aws_ssoadmin_account_assignment",
    "resource/aws_ssoadmin_application_access_scope",
    "resource/aws_ssoadmin_application_assignment_configuration",
    "resource/aws_ssoadmin_application_assignment",
    "resource/aws_ssoadmin_application",
    "resource/aws_ssoadmin_customer_managed_policy_attachment",
    "resource/aws_ssoadmin_customer_managed_policy_attachments_exclusive",
    "resource/aws_ssoadmin_instance_access_control_attributes",
    "resource/aws_ssoadmin_managed_policy_attachment",
    "resource/aws_ssoadmin_permission_set_inline_policy",
    "resource/aws_ssoadmin_permission_set",
    "resource/aws_ssoadmin_permissions_boundary_attachment",
    "resource/aws_ssoadmin_trusted_token_issuer",
    "resource/aws_storagegateway_cache",
    "resource/aws_storagegateway_cached_iscsi_volume",
    "resource/aws_storagegateway_file_system_association",
    "resource/aws_storagegateway_gateway",
    "resource/aws_storagegateway_nfs_file_share",
    "resource/aws_storagegateway_smb_file_share",
    "resource/aws_storagegateway_stored_iscsi_volume",
    "resource/aws_storagegateway_tape_pool",
    "resource/aws_storagegateway_upload_buffer",
    "resource/aws_storagegateway_working_storage",
    "resource/aws_subnet",
    "resource/aws_swf_domain",
    "resource/aws_synthetics_canary",
    "resource/aws_synthetics_group_association",
    "resource/aws_synthetics_group",
  ]

  # These mirror reuse graphs, not trees: QuickSight analysis/dashboard/template
  # have 8,609 block paths but only 381 distinct shapes (one recurs at 907 paths),
  # and WAFv2 statements nest recursively. Path-keyed `coverage` would want a
  # section per path, so only `coverage` is off; every other sub-check runs.
  # See swissshepherd#74.
  override {
    targets = [
      "resource/aws_quicksight_analysis",
      "resource/aws_quicksight_dashboard",
      "resource/aws_quicksight_template",
      "resource/aws_wafv2_rule_group",
      "resource/aws_wafv2_web_acl",
      "resource/aws_wafv2_web_acl_rule",
    ]
    coverage = false
  }
}

check "import_section" {
  enabled                  = true
  require_identity_section = true

  ignore_targets = [
  ]
}

check "frontmatter" {
  enabled = true

  require_subcategory = true
  require_page_title  = true
  require_description = true
  require_layout      = true

  allow_subcategories_file = "website/allowed-subcategories.txt"

  allow_empty_subcategory_targets = [
    "arn_build",
    "arn_parse",
    "trim_iam_role_path",
    "user_agent",
  ]
}

check "section_presence" {
  enabled                = true
  allow_unknown_sections = false
  enforce_order          = true
}

check "timeouts_section" {
  enabled = true
}

check "region_argument" {
  enabled = true
  ignore_resources = [
    "aws_default_subnet",
    "aws_default_vpc",
    "aws_default_vpc_dhcp_options",
    "aws_kms_secrets",
  ]
}

check "file_check" {
  enabled                   = true
  max_file_size             = 500000
  allow_extensions          = [".html.markdown"]
  allow_registry_extensions = [".md"]
  inline_links              = true
}

check "file_match" {
  enabled = true
  ignore_missing = [
    "aws_alb",
    "aws_alb_listener",
    "aws_alb_listener_certificate",
    "aws_alb_listener_rule",
    "aws_alb_target_group",
    "aws_alb_target_group_attachment",
    "aws_alb_trust_store",
    "aws_alb_trust_store_revocation",
    "aws_albs",
  ]
}

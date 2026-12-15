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
  description = true
  format      = true
  heading     = true
  labels      = true
  ordering    = true
  deprecated  = true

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

  # Mirrors the QuickSight API's visual model, a reuse graph rather than a tree:
  # with nested_object_attributes, path-keyed `coverage` wants ~21,000 Read-Only
  # entries. Only `coverage` is off; every other sub-check runs. See swissshepherd#74.
  override {
    targets  = ["data_source/aws_quicksight_analysis"]
    coverage = false
  }
}

check "import_section" {
  enabled                  = true
  require_identity_section = true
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

# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

data "aws_caller_identity" "current" {}

# Private bucket: the registry reads the SKILL.md file with the role below.
resource "aws_s3_bucket" "test" {
  bucket        = var.rName
  force_destroy = true
}

resource "aws_s3_bucket_public_access_block" "test" {
  bucket = aws_s3_bucket.test.id

  block_public_acls       = true
  block_public_policy     = true
  ignore_public_acls      = true
  restrict_public_buckets = true
}

resource "aws_s3_object" "skill_md" {
  bucket  = aws_s3_bucket.test.id
  key     = "skills/SKILL.md"
  content = <<-EOT
    ---
    name: tf-acc-test-skill
    description: Acceptance test skill, synchronized SKILL.md.
    ---

    # Acceptance test skill

    Says hello.
  EOT

  depends_on = [aws_s3_bucket_public_access_block.test]
}

data "aws_service_principal" "agent_registry" {
  service_name = "agent-registry"
}

data "aws_iam_policy_document" "assume_role" {
  statement {
    actions = ["sts:AssumeRole"]

    principals {
      type        = "Service"
      identifiers = [data.aws_service_principal.agent_registry.name]
    }

    condition {
      test     = "StringEquals"
      variable = "aws:SourceAccount"
      values   = [data.aws_caller_identity.current.account_id]
    }
  }
}

resource "aws_iam_role" "test" {
  name               = var.rName
  assume_role_policy = data.aws_iam_policy_document.assume_role.json
}

data "aws_iam_policy_document" "read" {
  statement {
    actions   = ["s3:GetObject"]
    resources = ["${aws_s3_bucket.test.arn}/*"]
  }

  statement {
    actions   = ["s3:ListBucket"]
    resources = [aws_s3_bucket.test.arn]
  }
}

resource "aws_iam_role_policy" "test" {
  role   = aws_iam_role.test.id
  policy = data.aws_iam_policy_document.read.json
}

resource "aws_agentregistry_registry" "test" {
  name = var.rName

  discovery_configuration {
    authorizer_type = "AWS_IAM"
  }
}

# Only the SKILL.md file is synchronized from S3.
resource "aws_agentregistry_registry_record" "test" {
  registry_id = aws_agentregistry_registry.test.registry_id
  # Must equal the name in the SKILL.md file.
  name        = "tf-acc-test-skill"
  record_type = "SKILL"

  descriptors {
    agent_skills_definition {
      additional_data {
        skill_md {
          source {
            from_url {
              url = "s3://${aws_s3_object.skill_md.bucket}/${aws_s3_object.skill_md.key}"

              credential_provider_configuration {
                credential_provider_type = "IAM"

                credential_provider {
                  iam_credential_provider {
                    role_arn = aws_iam_role.test.arn
                  }
                }
              }
            }
          }
        }

        # Optional with a role: the bucket must be owned by this account.
        source_configuration {
          s3 {
            bucket_owner_account_id = data.aws_caller_identity.current.account_id
          }
        }
      }
    }
  }

  depends_on = [aws_iam_role_policy.test]
}

variable "rName" {
  description = "Name for resource"
  type        = string
  nullable    = false
}

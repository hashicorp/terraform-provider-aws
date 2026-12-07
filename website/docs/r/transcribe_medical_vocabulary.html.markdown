---
subcategory: "Transcribe"
layout: "aws"
page_title: "AWS: aws_transcribe_medical_vocabulary"
description: |-
  Terraform resource for managing an AWS Transcribe MedicalVocabulary.
---

# Resource: aws_transcribe_medical_vocabulary

Terraform resource for managing an AWS Transcribe MedicalVocabulary.

## Example Usage

### Basic Usage

```terraform
resource "aws_s3_bucket" "example" {
  bucket        = "example-medical-vocab-123"
  force_destroy = true
}

resource "aws_s3_object" "object" {
  bucket = aws_s3_bucket.example.id
  key    = "transcribe/test1.txt"
  source = "test.txt"
}

resource "aws_transcribe_medical_vocabulary" "example" {
  vocabulary_name     = "example"
  language_code       = "en-US"
  vocabulary_file_uri = "s3://${aws_s3_bucket.example.id}/${aws_s3_object.object.key}"

  tags = {
    tag1 = "value1"
    tag2 = "value3"
  }

  depends_on = [
    aws_s3_object.object
  ]
}
```

## Argument Reference

The following arguments are required:

* `language_code` - (Required) Language code you selected for your medical vocabulary. US English (en-US) is the only language supported with Amazon Transcribe Medical.
* `vocabulary_file_uri` - (Required) Amazon S3 location (URI) of the text file that contains your custom medical vocabulary.
* `vocabulary_name` - (Required) Name of the Medical Vocabulary.

The following arguments are optional:

* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Map of tags to assign to the MedicalVocabulary. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the MedicalVocabulary.
* `download_uri` - Generated download URI.
* `id` - Name of the MedicalVocabulary.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `30m`)
* `update` - (Default `30m`)
* `delete` - (Default `30m`)

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Transcribe MedicalVocabulary using the `vocabulary_name`. For example:

```terraform
import {
  to = aws_transcribe_medical_vocabulary.example
  id = "example-name"
}
```

Using `terraform import`, import Transcribe MedicalVocabulary using the `vocabulary_name`. For example:

```console
% terraform import aws_transcribe_medical_vocabulary.example example-name
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `transcribe:GetMedicalVocabulary`
- `transcribe:ListTagsForResource`

### Write (`apply`)

- `transcribe:CreateMedicalVocabulary`
- `transcribe:DeleteMedicalVocabulary`
- `transcribe:GetMedicalVocabulary`
- `transcribe:ListTagsForResource`
- `transcribe:TagResource`
- `transcribe:UntagResource`
- `transcribe:UpdateMedicalVocabulary`

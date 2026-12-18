---
subcategory: "Context"
layout: "aws"
page_title: "AWS: aws_context_ontology"
description: |-
  Manages an AWS Context Ontology.
---

# Resource: aws_context_ontology

Manages an AWS Context Ontology.

AWS Context has no API to update an ontology, so changing any argument other than `tags` replaces the ontology.

## Example Usage

### Basic Usage

```terraform
resource "aws_context_ontology" "example" {
  name   = "sales"
  source = file("${path.module}/sales.ttl")
}
```

## Argument Reference

The following arguments are required:

* `name` - (Required, Forces new resource) Display name of the ontology.
* `source` - (Required, Forces new resource) OWL ontology document in the format given by `source_format`.

The following arguments are optional:

* `description` - (Optional, Forces new resource) Description of the ontology.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `source_format` - (Optional, Forces new resource) Format of `source`. Valid values: `TURTLE`. Defaults to `TURTLE`.
* `tags` - (Optional) Key-value map of resource tags. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the ontology.
* `ontology_id` - ID of the ontology, assigned by AWS Context.
* `status` - Status of the ontology. Valid values: `DRAFT`, `PUBLISHED`.
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).
* `version` - Current default version of the ontology, in `MAJOR.MINOR.PATCH` form.

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_context_ontology.example
  identity = {
    ontology_id = "abcdef0123456789"
  }
}

resource "aws_context_ontology" "example" {
  ### Configuration omitted for brevity ###
}
```

### Identity Schema

#### Required

* `ontology_id` (String) ID of the ontology.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Context Ontology using the `ontology_id`. For example:

```terraform
import {
  to = aws_context_ontology.example
  id = "abcdef0123456789"
}
```

Using `terraform import`, import Context Ontology using the `ontology_id`. For example:

```console
% terraform import aws_context_ontology.example abcdef0123456789
```

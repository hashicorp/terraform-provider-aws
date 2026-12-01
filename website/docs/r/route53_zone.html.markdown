---
subcategory: "Route 53"
layout: "aws"
page_title: "AWS: aws_route53_zone"
description: |-
  Manages a Route53 Hosted Zone
---

# Resource: aws_route53_zone

Manages a Route53 Hosted Zone. For managing DNS Security Extensions (DNSSEC), see the [`aws_route53_key_signing_key`](route53_key_signing_key.html) and [`aws_route53_hosted_zone_dnssec`](route53_hosted_zone_dnssec.html) resources.

## Example Usage

### Public Zone

```terraform
resource "aws_route53_zone" "primary" {
  name = "example.com"
}
```

### Public Subdomain Zone

For use in subdomains, note that you need to create a
`aws_route53_record` of type `NS` as well as the subdomain
zone.

```terraform
resource "aws_route53_zone" "main" {
  name = "example.com"
}

resource "aws_route53_zone" "dev" {
  name = "dev.example.com"

  tags = {
    Environment = "dev"
  }
}

resource "aws_route53_record" "dev-ns" {
  zone_id = aws_route53_zone.main.zone_id
  name    = "dev.example.com"
  type    = "NS"
  ttl     = "30"
  records = aws_route53_zone.dev.name_servers
}
```

### Private Zone

~> **NOTE:** Terraform provides both exclusive VPC associations defined in-line in this resource via `vpc` configuration blocks and a separate [Zone VPC Association](/docs/providers/aws/r/route53_zone_association.html) resource. At this time, you cannot use in-line VPC associations in conjunction with any `aws_route53_zone_association` resources with the same zone ID otherwise it will cause a perpetual difference in plan output. You can optionally use the generic Terraform resource [lifecycle configuration block](https://www.terraform.io/docs/configuration/meta-arguments/lifecycle.html) with `ignore_changes` to manage additional associations via the `aws_route53_zone_association` resource.

~> **NOTE:** Private zones require at least one VPC association at all times.

```terraform
resource "aws_vpc" "primary" {
  cidr_block           = "10.6.0.0/16"
  enable_dns_hostnames = true
  enable_dns_support   = true
}

resource "aws_vpc" "secondary" {
  cidr_block           = "10.7.0.0/16"
  enable_dns_hostnames = true
  enable_dns_support   = true
}

resource "aws_route53_zone" "private" {
  name = "example.com"

  vpc {
    vpc_id = aws_vpc.primary.id
  }

  # Add multiple `vpc` blocks to associate additional VPCs
  vpc {
    vpc_id = aws_vpc.secondary.id
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `name` - (Required) This is the name of the hosted zone.
* `change_guardrail` - (Optional) Configuration block(s) for the zone's optional change guardrails. Guardrails not configured here are left as they are. Detailed below.
* `comment` - (Optional) A comment for the hosted zone. Defaults to 'Managed by Terraform'.
* `delegation_set_id` - (Optional) The ID of the reusable delegation set whose NS records you want to assign to the hosted zone. Conflicts with `vpc` as delegation sets can only be used for public zones.
* `enable_accelerated_recovery` - (Optional) Boolean to indicate whether to enable accelerated recovery for the hosted zone. Defaults to `false`. Once set, switching to `false` requires explicitly specifying `false` rather than removing the argument.
* `enable_public_dns_fallback` - (Optional) Whether to enable public DNS fallback for the hosted zone. Fallback applies to every VPC associated with the zone. Supported only for private hosted zones on the `ADVANCED` tier. Once set, switching to `false` requires explicitly specifying `false` rather than removing the argument.
* `force_destroy` - (Optional) Whether to destroy all records (possibly managed outside of Terraform) in the zone when destroying the zone. Records are deleted in batches of 100 and enabled change guardrails still apply, so a guardrail such as `ALIAS_TARGET_CHECK` can reject a batch; batches already deleted stay deleted. Set such guardrails to `DISABLED` before destroying the zone.
* `hosted_zone_tier` - (Optional) Tier of the hosted zone. Valid values are `STANDARD` and `ADVANCED`. Defaults to `STANDARD`. Once set, moving to `STANDARD` requires explicitly specifying `STANDARD` rather than removing the argument, and permanently deletes the zone's change history. See [Hosted zone tiers](https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/hosted-zone-tiers.html) for details.
* `tags` - (Optional) A map of tags to assign to the zone. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.
* `vpc` - (Optional) Configuration block(s) specifying VPC(s) to associate with a private hosted zone. Conflicts with the `delegation_set_id` argument in this resource and any [`aws_route53_zone_association` resource](/docs/providers/aws/r/route53_zone_association.html) specifying the same zone ID. Detailed below.

### `change_guardrail` Argument Reference

* `name` - (Required) Name of the guardrail. Valid values are `NS_OCCLUSION_CHECK`, `ALIAS_TARGET_CHECK`, `ACTIVE_RECORD_CHECK` and `ACTIVE_DELEGATION_CHECK`. All but `NS_OCCLUSION_CHECK` require `hosted_zone_tier` to be `ADVANCED` when enabled. On the `STANDARD` tier, `ALIAS_TARGET_CHECK` is set by the tier and can't be configured, and `ACTIVE_RECORD_CHECK` and `ACTIVE_DELEGATION_CHECK` can only be `DISABLED`.
* `status` - (Required) Status of the guardrail. Valid values are `ENABLED` and `DISABLED`.

When no `change_guardrail` block is configured, and on import, Terraform records all four optional guardrails. Removing a `change_guardrail` block stops managing that guardrail and leaves its status unchanged.

Moving `hosted_zone_tier` to `STANDARD` fails at plan time while the configuration enables an `ADVANCED`-only guardrail or `enable_public_dns_fallback`; set `ACTIVE_RECORD_CHECK` and `ACTIVE_DELEGATION_CHECK` to `DISABLED` (and `enable_public_dns_fallback` to `false`) in the same configuration to downgrade. Route 53 can also reject the tier change while an `ADVANCED`-only guardrail that Terraform doesn't manage is still enabled. For `ACTIVE_RECORD_CHECK` or `ACTIVE_DELEGATION_CHECK`, add a `change_guardrail` block that sets it to `DISABLED`. Once `ALIAS_TARGET_CHECK` has been explicitly set to `ENABLED`, Route 53 rejects the downgrade until it is set to `DISABLED`; do that while the zone is still `ADVANCED`, then remove its block and downgrade.

### `vpc` Argument Reference

* `vpc_id` - (Required) ID of the VPC to associate.
* `vpc_region` - (Optional) Region of the VPC to associate. Defaults to AWS provider region.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the Hosted Zone.
* `change_history_retention_starts_at` - Earliest date and time ([RFC3339 format](https://tools.ietf.org/html/rfc3339#section-5.8)) from which you can read the change history of the hosted zone. Empty when Change History is off.
* `change_history_status` - Status of Change History for the hosted zone. Valid values are `ENABLED` and `DISABLED`. Route 53 turns Change History on for `ADVANCED` zones.
* `zone_id` - The Hosted Zone ID. This can be referenced by zone records.
* `name_servers` - A list of name servers in associated (or default) delegation set.
  Find more about delegation sets in [AWS docs](https://docs.aws.amazon.com/Route53/latest/APIReference/actions-on-reusable-delegation-sets.html).
* `primary_name_server` - The Route 53 name server that created the SOA record.
* `tags_all` - A map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `30m`)
* `update` - (Default `30m`)
* `delete` - (Default `30m`)

## Import

In Terraform v1.12.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) with the `identity` attribute to import Route53 Zones. For example:

```terraform
import {
  to = aws_route53_zone.myzone
  identity = {
    zone_id = "Z1D633PJN98FT9"
  }
}
```

### Identity Schema

#### Required

* `zone_id` (String) The Hosted Zone ID.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Route53 Zones using the zone `id`. For example:

```terraform
import {
  to = aws_route53_zone.myzone
  id = "Z1D633PJN98FT9"
}
```

Using `terraform import`, import Route53 Zones using the zone `id`. For example:

```console
% terraform import aws_route53_zone.myzone Z1D633PJN98FT9
```

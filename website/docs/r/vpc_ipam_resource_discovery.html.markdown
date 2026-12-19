---
subcategory: "VPC IPAM (IP Address Manager)"
layout: "aws"
page_title: "AWS: aws_vpc_ipam_resource_discovery"
description: |-
  Provides an IPAM Resource Discovery resource.
---

# Resource: aws_vpc_ipam_resource_discovery

Provides an IPAM Resource Discovery resource. IPAM Resource Discoveries are resources meant for multi-organization customers. If you wish to use a single IPAM across multiple orgs, a resource discovery can be created and shared from a subordinate organization to the management organizations IPAM delegated admin account. For a full deployment example, see `aws_vpc_ipam_resource_discovery_association` resource.

## Example Usage

Basic usage:

```terraform
data "aws_region" "current" {}

resource "aws_vpc_ipam_resource_discovery" "main" {
  description = "My IPAM Resource Discovery"
  operating_regions {
    region_name = data.aws_region.current.region
  }

  tags = {
    Test = "Main"
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `description` - (Optional) Description for the IPAM Resource Discovery.
* `operating_regions` - (Required) Regions the Resource Discovery will enable IPAM features for usage and monitoring. Locale is the Region where you want to make an IPAM pool available for allocations. You can only create pools with locales that match the operating Regions of the IPAM Resource Discovery. You can only create VPCs from a pool whose locale matches the VPC's Region. You specify a region using the [region_name](#operating_regions-block) parameter. **You must set your provider block region as an operating_region.**
* `organizational_unit_exclusion` - (Optional) Add an Organizational Unit (OU) exclusion to IPAM. If IPAM is integrated with AWS Organizations and OU exclusion is added, IPAM will not manage the IP addresses in accounts in the OU exclusion. Refer to [IPAM Quotas](https://docs.aws.amazon.com/vpc/latest/ipam/quotas-ipam.html) for the limit of exclusions that can be created.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `tags` - (Optional) Map of tags to assign to the resource. If configured with a provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block) present, tags with matching keys will overwrite those defined at the provider-level.

### `operating_regions` Block

* `region_name` - (Required) Name of the Region you want to add to the IPAM.

### `organizational_unit_exclusion` Block

The `organizational_unit_exclusion` configuration block supports the following arguments:

* `organizations_entity_path` - (Required) AWS Organizations entity path. Build the path for the OU(s) using AWS Organizations IDs separated by a `/`. Include all child OUs by ending the path with `/*`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of IPAM Resource Discovery
* `id` - ID of the IPAM Resource Discovery
* `ipam_resource_discovery_region` - Home region of the Resource Discovery
* `is_default` - Boolean to identify if the Resource Discovery is the accounts default resource discovery
* `owner_id` - Account ID for the account that manages the Resource Discovery
* `tags_all` - Map of tags assigned to the resource, including those inherited from the provider [`default_tags` configuration block](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#default_tags-configuration-block).

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `3m`)
* `update` - (Default `3m`)
* `delete` - (Default `3m`)

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import IPAMs using the IPAM resource discovery `id`. For example:

```terraform
import {
  to = aws_vpc_ipam_resource_discovery.example
  id = "ipam-res-disco-0178368ad2146a492"
}
```

Using `terraform import`, import IPAMs using the IPAM resource discovery `id`. For example:

```console
% terraform import aws_vpc_ipam_resource_discovery.example ipam-res-disco-0178368ad2146a492
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `ec2:DescribeIpamResourceDiscoveries`
- `ec2:DescribeTags`

### Write (`apply`)

- `ec2:CreateIpamResourceDiscovery`
- `ec2:CreateTags`
- `ec2:DeleteIpamResourceDiscovery`
- `ec2:DeleteTags`
- `ec2:DescribeIpamResourceDiscoveries`
- `ec2:DescribeTags`
- `ec2:ModifyIpamResourceDiscovery`

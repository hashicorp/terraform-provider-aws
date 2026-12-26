---
subcategory: "WAF"
layout: "aws"
page_title: "AWS: aws_wafv2_web_acl"
description: |-
  Retrieves the summary of a WAFv2 Web ACL.
---

# Data Source: aws_wafv2_web_acl

Retrieves the summary of a WAFv2 Web ACL.

## Example Usage

### Lookup by name

```terraform
data "aws_wafv2_web_acl" "example" {
  name  = "some-web-acl"
  scope = "REGIONAL"
}
```

### Lookup by associated resource

```terraform
data "aws_wafv2_web_acl" "alb_example" {
  resource_arn = "arn:aws:elasticloadbalancing:us-east-1:123456789012:loadbalancer/app/my-alb/xxxxx"
  scope        = "REGIONAL"
}

data "aws_wafv2_web_acl" "cloudfront_example" {
  resource_arn = "arn:aws:cloudfront::123456789012:distribution/XXX"
  scope        = "CLOUDFRONT"
}
```

## Argument Reference

This data source supports the following arguments:

* `name` - (Optional) Name of the WAFv2 Web ACL. Exactly one of `name` or `resource_arn` must be specified.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `resource_arn` - (Optional) ARN of the AWS resource associated with the Web ACL. This can be an ARN of an Application Load Balancer, Amazon API Gateway REST API, AWS AppSync GraphQL API, Amazon Cognito user pool, AWS App Runner service, AWS Verified Access instance, AWS Amplify application, or Amazon Bedrock AgentCore Gateway. Exactly one of `name` or `resource_arn` must be specified.
* `scope` - (Required) Whether this is for an AWS CloudFront distribution or for a regional application. Valid values are `CLOUDFRONT` or `REGIONAL`. To work with CloudFront, you must also specify the region `us-east-1` (N. Virginia) on the AWS provider.

## Attribute Reference

This data source exports the following attributes in addition to the arguments above:

* `arn` - ARN of the entity.
* `description` - Description of the WebACL that helps with identification.
* `id` - Unique identifier of the WebACL.

## IAM Permissions

The following permissions are required to read this data source.

### Read (`plan`)

- `appsync:GetWebACLForResource`
- `cloudfront:GetDistribution`
- `elasticloadbalancing:GetLoadBalancerWebACL`
- `wafv2:GetWebACL`
- `wafv2:GetWebACLForResource`
- `wafv2:ListWebACLs`

---
subcategory: "Lambda Web"
layout: "aws"
page_title: "AWS: aws_lambdaweb_function_endpoint"
description: |-
  Manages an AWS Lambda Web endpoint.
---

# Resource: aws_lambdaweb_function_endpoint

Manages an AWS Lambda Web function endpoint. An endpoint exposes the web function over HTTPS and routes traffic to one or more revisions.

## Example Usage

### Basic Usage

```terraform
resource "aws_lambdaweb_function_endpoint" "example" {
  function_name = aws_lambdaweb_function_revision.example.function_name
  endpoint_name = "canary"
  endpoint_type = "HomeRegion"
  auth_type     = "ApplicationManaged"
}
```

### Weighted (Canary) Routing

```terraform
resource "aws_lambdaweb_function_endpoint" "example" {
  function_name        = aws_lambdaweb_function.example.function_name
  endpoint_name        = "prod"
  endpoint_type        = "MultiRegion"
  regions              = ["us-east-1", "eu-west-1"]
  auth_type            = "IamAuth"
  auto_deployment_mode = "Disabled"

  revision_weight {
    revision_id = aws_lambdaweb_function_revision.example[0].revision_id
    weight      = 90
  }

  revision_weight {
    revision_id = aws_lambdaweb_function_revision.example[1].revision_id
    weight      = 10
  }
}
```

### Behind CloudFront

An endpoint is a plain HTTPS origin, so a distribution can front it to add edge
caching for static paths and terminate TLS closer to the viewer. Use
`domain_name` as the origin: on a `MultiRegion` endpoint it routes each request
to the nearest deployed Region, and `regional_domain_names` is empty because the
service does not publish per-Region domains for that endpoint type.

```terraform
resource "aws_lambdaweb_function_endpoint" "app" {
  function_name        = aws_lambdaweb_function.example.function_name
  endpoint_name        = "public"
  endpoint_type        = "MultiRegion"
  regions              = ["us-east-1", "eu-west-1"]
  auth_type            = "ApplicationManaged"
  auto_deployment_mode = "Disabled"

  revision_weight {
    revision_id = aws_lambdaweb_function_revision.example[0].revision_id
    weight      = 100
  }
}

data "aws_cloudfront_cache_policy" "disabled" {
  name = "Managed-CachingDisabled"
}

data "aws_cloudfront_origin_request_policy" "all_viewer_except_host" {
  name = "Managed-AllViewerExceptHostHeader"
}

resource "aws_cloudfront_distribution" "app" {
  enabled = true

  origin {
    origin_id   = "lambdaweb"
    domain_name = aws_lambdaweb_function_endpoint.app.domain_name

    custom_origin_config {
      origin_protocol_policy = "https-only"
      origin_ssl_protocols   = ["TLSv1.2"]
      http_port              = 80
      https_port             = 443
    }
  }

  default_cache_behavior {
    target_origin_id       = "lambdaweb"
    viewer_protocol_policy = "redirect-to-https"

    allowed_methods = ["GET", "HEAD", "OPTIONS", "PUT", "POST", "PATCH", "DELETE"]
    cached_methods  = ["GET", "HEAD"]

    # The endpoint routes on its own domain, so the viewer Host header must not
    # be forwarded, and dynamic responses must not be cached.
    cache_policy_id          = data.aws_cloudfront_cache_policy.disabled.id
    origin_request_policy_id = data.aws_cloudfront_origin_request_policy.all_viewer_except_host.id
  }

  restrictions {
    geo_restriction {
      restriction_type = "none"
    }
  }

  viewer_certificate {
    cloudfront_default_certificate = true
  }
}
```

~> **Note:** Do not set `default_root_object` on a distribution that fronts a
web function. CloudFront rewrites `/` to that object after viewer-request
functions run, which frameworks that own their routing answer with a 404.

Streaming survives the extra hop: a Server-Sent Events response is relayed
without buffering. Origin groups, on the other hand, reject behaviors that allow
write methods, so a failover group can only serve the read paths and writes need
a behavior pointing at a single origin. A `PerRegion` endpoint is the one that
publishes `regional_domain_names`, which is what an origin group needs for its
primary and failover members.

## Argument Reference

The following arguments are required:

* `auth_type` - (Required) Authentication mode. Valid values are `ApplicationManaged` and `IamAuth`. Can be changed in place; the endpoint keeps its domain name.
* `endpoint_name` - (Required) Name of the endpoint, up to 64 characters. Changing this forces a new resource.
* `endpoint_type` - (Required) Endpoint type. Valid values are `HomeRegion`, `MultiRegion`, and `PerRegion`. Changing this forces a new resource.
* `function_name` - (Required) Name of the function this endpoint belongs to, up to 64 characters. Changing this forces a new resource.

The following arguments are optional:

* `auto_deployment_mode` - (Optional) Deployment mode. `LatestRevision` makes the endpoint follow the latest revision automatically; `Disabled` requires explicit `revision_weight`s. `MultiRegion` and `PerRegion` endpoints require `Disabled`. Defaults to `LatestRevision`.
* `description` - (Optional) Description of the endpoint.
* `region` - (Optional) Region where this resource will be managed. Defaults to the Region set in the provider configuration.
* `regions` - (Optional) Regions the endpoint spans. The maximum number of Regions per endpoint is a service quota, enforced by the API. Required for `MultiRegion` and `PerRegion` endpoints: specify at least one Region other than the home Region, which is added automatically. For `HomeRegion` endpoints, omit this argument or specify only the home Region. Changing this forces a new resource.
* `revision_weight` - (Optional) Traffic routing. Required when `auto_deployment_mode` is `Disabled` and must be omitted when `LatestRevision`. One or two entries; weights must sum to 100. [See below](#revision_weight-block). When a new revision is rolled on the function, update these weights to shift traffic to it — with `auto_deployment_mode = "Disabled"` traffic never moves automatically.
* `scaling_config` - (Optional) Scaling limits for the endpoint. When unset, the endpoint has no `max_environments` limit; removing the block clears a previously set limit. [See below](#scaling_config-block).
* `throttle_config` - (Optional) Request throttling for the endpoint. When unset, the endpoint has no `rate_limit`; removing the block clears a previously set limit. [See below](#throttle_config-block).

### `revision_weight` Block

* `revision_id` - (Required) ID of the revision to route traffic to.
* `weight` - (Required) Percentage of traffic for this revision (1-100). With one entry the weight must be 100; with two entries the weights must sum to 100.

### `scaling_config` Block

* `max_environments` - (Required) Maximum number of concurrent execution environments the endpoint may scale to, minimum 2.

### `throttle_config` Block

* `rate_limit` - (Required) Maximum request rate for the endpoint, in requests per second. The service only accepts quantized values: `0`, `100`-`1000` in steps of 100, and `2000`-`10000` in steps of 1000.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the endpoint in the format `arn:aws:lambda:{region}:{account}:web-function/{function_name}/endpoint/{endpoint_name}`.
* `domain_name` - HTTPS domain name of the endpoint. Empty for `PerRegion` endpoints, which only expose `regional_domain_names`.
* `regional_domain_names` - Map of Region to that Region's independent domain name.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `15m`)
* `update` - (Default `15m`)
* `delete` - (Default `15m`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) supports resource identity. Import a Lambda Web Endpoint using its identity attributes, `function_name` and `endpoint_name`. For example:

```terraform
import {
  to = aws_lambdaweb_function_endpoint.example

  identity = {
    function_name = "example"
    endpoint_name = "canary"
  }
}
```

### Identity Schema

#### Required

* `endpoint_name` (String) Name of the endpoint.
* `function_name` (String) Name of the function.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import a Lambda Web Endpoint using the `function_name` and `endpoint_name` separated by a comma (`,`). For example:

```terraform
import {
  to = aws_lambdaweb_function_endpoint.example
  id = "example,canary"
}
```

Using `terraform import`, import a Lambda Web Endpoint using the `function_name` and `endpoint_name` separated by a comma (`,`). For example:

```console
% terraform import aws_lambdaweb_function_endpoint.example example,canary
```

## IAM Permissions

The following permissions are required to manage this resource.

### Read (`plan`)

- `lambda:GetWebFunctionEndpoint`

### Write (`apply`)

- `lambda:CreateWebFunctionEndpoint`
- `lambda:DeleteWebFunctionEndpoint`
- `lambda:GetWebFunctionEndpoint`
- `lambda:UpdateWebFunctionEndpoint`

---
subcategory: "ELB (Elastic Load Balancing)"
layout: "aws"
page_title: "AWS: aws_lb_listener_rule"
description: |-
  Terraform data source for managing an AWS ELB (Elastic Load Balancing) Listener Rule.
---

# Data Source: aws_lb_listener_rule

Provides information about an AWS Elastic Load Balancing Listener Rule.

## Example Usage

### Match by Rule ARN

```terraform
variable "lb_rule_arn" {
  type = string
}

data "aws_lb_listener_rule" "example" {
  arn = var.lb_rule_arn
}
```

### Match by Listener ARN and Priority

```terraform
variable "lb_listener_arn" {
  type = string
}

variable "lb_rule_priority" {
  type = number
}

data "aws_lb_listener_rule" "example" {
  listener_arn = var.lb_listener_arn
  priority     = var.lb_rule_priority
}
```

## Argument Reference

This data source supports the following arguments:

* `account` - (Optional) AWS account ID where this data source will be read. Defaults to the account of the provider's credentials. See the [Per-Resource Account guide](https://registry.terraform.io/providers/hashicorp/aws/latest/docs/guides/per-resource-account).
* `arn` - (Optional) ARN of the Listener Rule. Either `arn` or `listener_arn` must be set.
* `listener_arn` - (Optional) ARN of the associated Listener. Either `arn` or `listener_arn` must be set.
* `priority` - (Optional) Priority of the Listener Rule within the Listener. Must be set if `listener_arn` is set, otherwise must not be set.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).

## Attribute Reference

This data source exports the following attributes in addition to the arguments above:

* `action` - List of actions associated with the rule, sorted by `order`. [Detailed below](#action-block).
* `condition` - Set of conditions associated with the rule. [Detailed below](#condition-block).
* `tags` - Tags assigned to the Listener Rule.
* `transform` - Block for transform to apply to requests that match this rule. [Detailed below](#transform-block).

### `action` Block

* `authenticate_cognito` - Action to authenticate using Amazon Cognito. [Detailed below](#authenticate_cognito-block).
* `authenticate_oidc` - Action to authenticate using OIDC. [Detailed below](#authenticate_oidc-block).
* `fixed_response` - Action to return a fixed response. [Detailed below](#fixed_response-block).
* `forward` - Action to forward the request. [Detailed below](#forward-block).
* `jwt_validation` - Action to validate using JWT. [Detailed below](#jwt_validation-block).
* `order` - Evaluation order of the action.
* `redirect` - Action to redirect the request. [Detailed below](#redirect-block).
* `type` - Type of the action, indicates which sub-block will be populated.

#### `authenticate_cognito` Block

* `authentication_request_extra_params` - Set of additional parameters for the request.
* `on_unauthenticated_request` - Behavior when the client is not authenticated.
* `scope` - Set of user claims requested.
* `session_cookie_name` - Name of the cookie used to maintain session information.
* `session_timeout` - Maximum duration of the authentication session in seconds.
* `user_pool_arn` - ARN of the Cognito user pool.
* `user_pool_client_id` - ID of the Cognito user pool client.
* `user_pool_domain` - Domain prefix or fully-qualified domain name of the Cognito user pool.

#### `authenticate_oidc` Block

* `authentication_request_extra_params` - Set of additional parameters for the request.
* `authorization_endpoint` - Authorization endpoint of the IdP.
* `client_id` - OAuth 2.0 client identifier.
* `issuer` - OIDC issuer identifier of the IdP.
* `on_unauthenticated_request` - Behavior when the client is not authenticated.
* `scope` - Set of user claims requested.
* `session_cookie_name` - Name of the cookie used to maintain session information.
* `session_timeout` - Maximum duration of the authentication session in seconds.
* `token_endpoint` - Token endpoint of the IdP.
* `user_info_endpoint` - User info endpoint of the IdP.

#### `fixed_response` Block

* `content_type` - Content type of the response.
* `message_body` - Message body of the response.
* `status_code` - HTTP response code of the response.

#### `forward` Block

* `stickiness` - Target group stickiness for the rule. [Detailed below](#stickiness-block).
* `target_group` - Set of target groups for the action. [Detailed below](#target_group-block).

#### `stickiness` Block

* `duration` - Time period, in seconds, during which requests from a client should be routed to the same target group.
* `enabled` - Whether target group stickiness is enabled.

#### `target_group` Block

* `arn` - ARN of the target group.
* `weight` - Weight of the target group.

#### `jwt_validation` Block

* `additional_claim` - Additional claims to validate. [Detailed below](#additional_claim-block).
* `issuer` - Issuer of the JWT.
* `jwks_endpoint` - JSON Web Key Set (JWKS) endpoint.

#### `additional_claim` Block

* `format` - Format of the claim value.
* `name` - Name of the claim to validate.
* `values` - List of expected values of the claim.

#### `redirect` Block

* `host` - Hostname.
* `path` - Absolute path, starting with `/`.
* `port` - Port.
* `protocol` - Protocol.
* `query` - Query parameters.
* `status_code` - HTTP redirect code.

### `condition` Block

* `host_header` - Host header patterns to match. [Detailed below](#host_header-block).
* `http_header` - HTTP header and values to match. [Detailed below](#http_header-block).
* `http_request_method` - HTTP request methods to match. [Detailed below](#http_request_method-block).
* `path_pattern` - Path patterns to compare against the request URL. [Detailed below](#path_pattern-block).
* `query_string` - Query string parameters to match. [Detailed below](#query_string-block).
* `source_ip` - Source IP address to match. [Detailed below](#source_ip-block).

#### `host_header` Block

* `regex_values` - Set of regular expressions to compare against the host header.
* `values` - Set of host header value patterns to match.

#### `http_header` Block

* `http_header_name` - Name of the HTTP header to match.
* `regex_values` - Set of regular expression to compare against the HTTP header.
* `values` - Set of values to compare against the value of the HTTP header.

#### `http_request_method` Block

* `values` - Set of HTTP request methods or verbs to match.

#### `path_pattern` Block

* `regex_values` - Set of regular expressions to compare against the request URL.
* `values` - Set of path patterns to compare against the request URL.

#### `query_string` Block

* `values` - Set of query string key-value pairs to match. [Detailed below](#query_stringvalues-block).

#### `query_string.values` Block

* `key` - Query string key pattern to match.
* `value` - Query string value pattern to match.

#### `source_ip` Block

* `ip_address_type` - IP address type for Network Load Balancers.
* `values` - Set of source IP addresses in CIDR format for Application Load Balancers

### `transform` Block

* `host_header_rewrite_config` - Block for host header rewrite. [Detailed below](#host_header_rewrite_config-block).
* `type` - Type of transform.
* `url_rewrite_config` - Block for URL rewrite. [Detailed below](#url_rewrite_config-block).

#### `host_header_rewrite_config` Block

* `rewrite` - Block for host header rewrite configuration. [Detailed below](#rewrite-block).

#### `url_rewrite_config` Block

* `rewrite` - Block for URL rewrite configuration. [Detailed below](#rewrite-block).

#### `rewrite` Block

* `regex` - Regular expression to match in the input string.
* `replace` - Replacement string to use when rewriting the matched input.

---
subcategory: "ELB (Elastic Load Balancing)"
layout: "aws"
page_title: "AWS: aws_lb_listener"
description: |-
  Provides a Load Balancer Listener data source.
---

# Data Source: aws_lb_listener

~> **Note:** `aws_alb_listener` is known as `aws_lb_listener`. The functionality is identical.

Provides information about a Load Balancer Listener.

This data source can prove useful when a module accepts an LB Listener as an input variable and needs to know the LB it is attached to, or other information specific to the listener in question.

## Example Usage

```terraform
# get listener from listener arn

variable "listener_arn" {
  type = string
}

data "aws_lb_listener" "listener" {
  arn = var.listener_arn
}

# get listener from load_balancer_arn and port

data "aws_lb" "selected" {
  name = "default-public"
}

data "aws_lb_listener" "selected443" {
  load_balancer_arn = data.aws_lb.selected.arn
  port              = 443
}
```

## Argument Reference

This data source supports the following arguments:

* `arn` - (Optional) ARN of the listener. Required if `load_balancer_arn` and `port` is not set.
* `load_balancer_arn` - (Optional) ARN of the load balancer. Required if `arn` is not set.
* `port` - (Optional) Port of the listener. Required if `arn` is not set.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).

## Attribute Reference

This data source exports the following attributes in addition to the arguments above:

* `alpn_policy` - Name of the Application-Layer Protocol Negotiation (ALPN) policy.
* `certificate_arn` - ARN of the default SSL server certificate.
* `default_action` - Configuration block for default actions. [See below](#default_action-block).
* `mutual_authentication` - Mutual authentication configuration information. [See below](#mutual_authentication-block).
* `protocol` - Protocol for connections from clients to the load balancer.
* `ssl_policy` - Name of the SSL Policy for the listener.
* `tags` - Map of tags assigned to the resource.

### `default_action` Block

* `authenticate_cognito` - Configuration block for using Amazon Cognito to authenticate users. [See below](#authenticate_cognito-block).
* `authenticate_oidc` - Configuration block for an identity provider that is compliant with OpenID Connect (OIDC). [See below](#authenticate_oidc-block).
* `fixed_response` - Information for creating an action that returns a custom HTTP response. [See below](#fixed_response-block).
* `forward` - Configuration block for creating an action that distributes requests among one or more target groups. [See below](#forward-block).
* `jwt_validation` - Configuration block for a JWT validation action. [See below](#jwt_validation-block).
* `order` - Order for the action.
* `redirect` - Configuration block for creating a redirect action. [See below](#redirect-block).
* `target_group_arn` - ARN of the Target Group to which traffic is routed.
* `type` - Type of routing action.

### `authenticate_cognito` Block

* `authentication_request_extra_params` - Query parameters to include in the redirect request to the authorization endpoint.
* `on_unauthenticated_request` - Behavior if the user is not authenticated.
* `scope` - Set of user claims requested from the IdP.
* `session_cookie_name` - Name of the cookie used to maintain session information.
* `session_timeout` - Maximum duration of the authentication session, in seconds.
* `user_pool_arn` - ARN of the Cognito user pool.
* `user_pool_client_id` - ID of the Cognito user pool client.
* `user_pool_domain` - Domain prefix or fully-qualified domain name of the Cognito user pool.

### `authenticate_oidc` Block

* `authentication_request_extra_params` - Query parameters to include in the redirect request to the authorization endpoint.
* `authorization_endpoint` - Authorization endpoint of the IdP.
* `client_id` - OAuth 2.0 client identifier.
* `client_secret` - OAuth 2.0 client secret.
* `issuer` - OIDC issuer identifier of the IdP.
* `on_unauthenticated_request` - Behavior if the user is not authenticated.
* `scope` - Set of user claims requested from the IdP.
* `session_cookie_name` - Name of the cookie used to maintain session information.
* `session_timeout` - Maximum duration of the authentication session, in seconds.
* `token_endpoint` - Token endpoint of the IdP.
* `user_info_endpoint` - User info endpoint of the IdP.

### `fixed_response` Block

* `content_type` - Content type.
* `message_body` - Message body.
* `status_code` - HTTP response code.

### `forward` Block

* `stickiness` - Configuration block for target group stickiness. [See below](#stickiness-block).
* `target_group` - Set of target group blocks. [See below](#target_group-block).

### `stickiness` Block

* `duration` - Time period, in seconds, during which requests from a client are routed to the same target group.
* `enabled` - Whether target group stickiness is enabled.

### `target_group` Block

* `arn` - ARN of the target group.
* `weight` - Weight.

### `jwt_validation` Block

* `additional_claim` - Configuration block for additional claims to validate. [See below](#additional_claim-block).
* `issuer` - Issuer of the JWT.
* `jwks_endpoint` - JSON Web Key Set (JWKS) endpoint.

### `additional_claim` Block

* `format` - Format of the claim value.
* `name` - Name of the claim to validate.
* `values` - List of expected values of the claim.

### `redirect` Block

* `host` - Hostname.
* `path` - Absolute path, starting with the leading "/".
* `port` - Port.
* `protocol` - Protocol.
* `query` - Query parameters.
* `status_code` - HTTP redirect code.

### `mutual_authentication` Block

* `advertise_trust_store_ca_names` - Whether trust store CA certificate names are advertised. Valid values are `off` and `on`.
* `client_certificate_identity_filter` - Client certificate identity filters. Network Load Balancers only. See below.
* `ignore_client_certificate_expiry` - Whether client certificate expiry is ignored.
* `mode` - Mutual authentication mode. Valid values are `off`, `passthrough`, and `verify`.
* `trust_store_arn` - ARN of the elbv2 Trust Store.

#### `client_certificate_identity_filter` Block

* `action` - Action taken when the client certificate matches.
* `field` - Client certificate field matched.
* `match_type` - How `value` is matched against the field.
* `value` - Value matched.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

- `read` - (Default `20m`)

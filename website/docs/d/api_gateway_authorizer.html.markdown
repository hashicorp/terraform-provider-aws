---
subcategory: "API Gateway"
layout: "aws"
page_title: "AWS: aws_api_gateway_authorizer"
description: |-
  Provides details about a specific API Gateway Authorizer.
---

# Data Source: aws_api_gateway_authorizer

Provides details about a specific API Gateway Authorizer.

## Example Usage

```terraform
data "aws_api_gateway_authorizer" "example" {
  rest_api_id   = aws_api_gateway_rest_api.example.id
  authorizer_id = data.aws_api_gateway_authorizers.example.ids[0]
}
```

## Argument Reference

This data source supports the following arguments:

* `authorizer_id` - (Required) Authorizer identifier.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `rest_api_id` - (Required) ID of the associated REST API.

## Attribute Reference

This data source exports the following attributes in addition to the arguments above:

* `arn` - ARN of the API Gateway Authorizer.
* `authorizer_credentials` - Credentials required for the authorizer.
* `authorizer_result_ttl_in_seconds` - TTL of cached authorizer results in seconds.
* `authorizer_uri` - Authorizer's URI.
* `identity_source` - Source of the identity in an incoming request.
* `identity_validation_expression` - Validation expression for the incoming identity.
* `jwt_configuration` - JWT configuration of the authorizer, set only when `type` is `JWT`.
    * `default_algorithms` - Signing algorithms that the authorizer accepts.
    * `issuer` - Issuers that the authorizer trusts.
        * `additional_claim` - Additional claim rules for the issuer.
            * `claim_name` - Name of the claim to check.
            * `expected_values` - Accepted value for the claim.
            * `format` - Format of the claim value.
            * `required` - Whether the token must contain the claim.
        * `audiences` - Audiences that the issuer can issue tokens for.
        * `issuer` - OpenID Connect (OIDC) issuer URL.
        * `jwks_uri` - JSON Web Key Set (JWKS) URI that API Gateway resolved from the issuer's OIDC discovery document.
* `name` - Name of the authorizer.
* `provider_arns` - List of the Amazon Cognito user pool ARNs.
* `type` - Type of the authorizer.

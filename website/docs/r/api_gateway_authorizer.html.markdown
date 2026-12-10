---
subcategory: "API Gateway"
layout: "aws"
page_title: "AWS: aws_api_gateway_authorizer"
description: |-
  Provides an API Gateway Authorizer.
---

# Resource: aws_api_gateway_authorizer

Provides an API Gateway Authorizer.

## Example Usage

### Lambda Authorizer

```terraform
resource "aws_api_gateway_authorizer" "demo" {
  name                   = "demo"
  rest_api_id            = aws_api_gateway_rest_api.demo.id
  authorizer_uri         = aws_lambda_function.authorizer.invoke_arn
  authorizer_credentials = aws_iam_role.invocation_role.arn
}

resource "aws_api_gateway_rest_api" "demo" {
  name = "auth-demo"
}

data "aws_iam_policy_document" "invocation_assume_role" {
  statement {
    effect = "Allow"

    principals {
      type        = "Service"
      identifiers = ["apigateway.amazonaws.com"]
    }

    actions = ["sts:AssumeRole"]
  }
}

resource "aws_iam_role" "invocation_role" {
  name               = "api_gateway_auth_invocation"
  path               = "/"
  assume_role_policy = data.aws_iam_policy_document.invocation_assume_role.json
}

data "aws_iam_policy_document" "invocation_policy" {
  statement {
    effect    = "Allow"
    actions   = ["lambda:InvokeFunction"]
    resources = [aws_lambda_function.authorizer.arn]
  }
}

resource "aws_iam_role_policy" "invocation_policy" {
  name   = "default"
  role   = aws_iam_role.invocation_role.id
  policy = data.aws_iam_policy_document.invocation_policy.json
}

data "aws_iam_policy_document" "lambda_assume_role" {
  statement {
    effect  = "Allow"
    actions = ["sts:AssumeRole"]

    principals {
      type        = "Service"
      identifiers = ["lambda.amazonaws.com"]
    }
  }
}

resource "aws_iam_role" "lambda" {
  name               = "demo-lambda"
  assume_role_policy = data.aws_iam_policy_document.lambda_assume_role.json
}

resource "aws_lambda_function" "authorizer" {
  filename      = "lambda-function.zip"
  function_name = "api_gateway_authorizer"
  role          = aws_iam_role.lambda.arn
  handler       = "exports.example"

  source_code_hash = filebase64sha256("lambda-function.zip")
}
```

### JWT Authorizer

```terraform
resource "aws_api_gateway_authorizer" "example" {
  name        = "example"
  rest_api_id = aws_api_gateway_rest_api.example.id
  type        = "JWT"

  jwt_configuration {
    default_algorithms = ["RS256"]

    issuer {
      issuer    = "https://${aws_cognito_user_pool.example.endpoint}"
      audiences = [aws_cognito_user_pool_client.example.id]

      additional_claim {
        claim_name      = "token_use"
        required        = true
        expected_values = ["access"]
      }
    }
  }
}
```

## Argument Reference

This resource supports the following arguments:

* `authorizer_credentials` - (Optional) Credentials required for the authorizer. To specify an IAM Role for API Gateway to assume, use the IAM Role ARN. Not supported for type `JWT`.
* `authorizer_result_ttl_in_seconds` - (Optional) TTL of cached authorizer results in seconds. Defaults to `300`. Not supported for type `JWT`.
* `authorizer_uri` - (Optional, required for type `TOKEN`/`REQUEST`) Authorizer's URI. This must be a well-formed Lambda function URI in the form of `arn:aws:apigateway:{region}:lambda:path/{service_api}`, e.g., `arn:aws:apigateway:us-west-2:lambda:path/2015-03-31/functions/arn:aws:lambda:us-west-2:012345678912:function:my-function/invocations`. Not supported for type `JWT`.
* `identity_source` - (Optional) Source of the identity in an incoming request. Defaults to `method.request.header.Authorization`. For `REQUEST` type, this may be a comma-separated list of values, including headers, query string parameters and stage variables - e.g., `"method.request.header.SomeHeaderName,method.request.querystring.SomeQueryStringName,stageVariables.SomeStageVariableName"`
* `identity_validation_expression` - (Optional) Validation expression for the incoming identity. For `TOKEN` type, this value should be a regular expression. The incoming token from the client is matched against this expression, and will proceed if the token matches. If the token doesn't match, the client receives a 401 Unauthorized response. Not supported for type `JWT`.
* `jwt_configuration` - (Optional, required for type `JWT`) JWT configuration of the authorizer. See [`jwt_configuration`](#jwt_configuration) below.
* `name` - (Required) Name of the authorizer
* `provider_arns` - (Optional, required for type `COGNITO_USER_POOLS`) List of the Amazon Cognito user pool ARNs. Each element is of this format: `arn:aws:cognito-idp:{region}:{account_id}:userpool/{user_pool_id}`. Not supported for type `JWT`.
* `region` - (Optional) Region where this resource will be [managed](https://docs.aws.amazon.com/general/latest/gr/rande.html#regional-endpoints). Defaults to the Region set in the [provider configuration](https://registry.terraform.io/providers/hashicorp/aws/latest/docs#aws-configuration-reference).
* `rest_api_id` - (Required) ID of the associated REST API
* `type` - (Optional) Type of the authorizer. Possible values are `TOKEN` for a Lambda function using a single authorization token submitted in a custom header, `REQUEST` for a Lambda function using incoming request parameters, `COGNITO_USER_POOLS` for using an Amazon Cognito user pool, or `JWT` for validating JSON Web Tokens issued by an OpenID Connect (OIDC) or OAuth 2.0 identity provider. Defaults to `TOKEN`. Changing the type to or from `COGNITO_USER_POOLS` or `JWT` forces a new resource to be created.

### `jwt_configuration`

The `jwt_configuration` block supports the following arguments:

* `default_algorithms` - (Required) Set of signing algorithms that the authorizer accepts, applied to every issuer. Valid values are `RS256`, `RS384`, `RS512`, `ES256`, `ES384` and `ES512`.
* `issuer` - (Required) Issuers that the authorizer trusts. Between 1 and 10 blocks, with unique issuer URLs. See [`issuer`](#issuer) below.

API Gateway replaces the whole JWT configuration on every update.

### `issuer`

The `issuer` block supports the following arguments:

* `additional_claim` - (Optional) Additional claim rules for the issuer. Up to 10 blocks, with unique claim names. See [`additional_claim`](#additional_claim) below.
* `audiences` - (Required) Set of audiences that the issuer can issue tokens for. Up to 100 values. The token's `aud` claim must contain at least one of them.
* `issuer` - (Required) OpenID Connect (OIDC) issuer URL. Must be an absolute `https` URL with no user information, query or fragment, and must exactly match the token's `iss` claim. API Gateway reads the issuer's OIDC discovery document when the authorizer is created or updated.

### `additional_claim`

The `additional_claim` block supports the following arguments:

* `claim_name` - (Required) Name of the claim to check. Cannot be `iss`, `aud`, `exp`, `nbf`, `iat`, `scope` or `scp`.
* `expected_values` - (Optional) List with at most one accepted value for the claim. When set, a claim that is present must match it exactly (case-sensitive).
* `format` - (Optional) Format of the claim value. The only valid value is `SINGLE_STRING`, which is also the default.
* `required` - (Optional) Whether the token must contain the claim. Defaults to `false`.

The two arguments combine as follows:

* `required = true` with an expected value: the claim must be present and match the value.
* `required = true` without an expected value: the claim must be present, with any value.
* `required = false` with an expected value: if the claim is present it must match the value; a token without the claim passes.
* `required = false` without an expected value: the rule checks nothing.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `arn` - ARN of the API Gateway Authorizer
* `id` - Authorizer identifier.
* `jwt_configuration[0].issuer[*].jwks_uri` - JSON Web Key Set (JWKS) URI that API Gateway resolved from the issuer's OIDC discovery document.

## Import

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import AWS API Gateway Authorizer using the `REST-API-ID/AUTHORIZER-ID`. For example:

```terraform
import {
  to = aws_api_gateway_authorizer.authorizer
  id = "12345abcde/example"
}
```

Using `terraform import`, import AWS API Gateway Authorizer using the `REST-API-ID/AUTHORIZER-ID`. For example:

```console
% terraform import aws_api_gateway_authorizer.authorizer 12345abcde/example
```

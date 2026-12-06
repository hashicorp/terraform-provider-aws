// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package apigateway_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/apigateway"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfapigateway "github.com/hashicorp/terraform-provider-aws/internal/service/apigateway"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccAPIGatewayMethod_basic(t *testing.T) {
	ctx := acctest.Context(t)
	var conf apigateway.GetMethodOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_api_gateway_method.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); acctest.PreCheckAPIGatewayTypeEDGE(t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.APIGatewayServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckMethodDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccMethodConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckMethodExists(ctx, t, resourceName, &conf),
					resource.TestCheckResourceAttr(resourceName, "authorization", "NONE"),
					resource.TestCheckResourceAttr(resourceName, "http_method", "GET"),
					acctest.CheckResourceAttrFormat(ctx, resourceName, names.AttrID, "agm-{rest_api_id}-{resource_id}-{http_method}"),
					resource.TestCheckResourceAttr(resourceName, "request_models.%", "1"),
					resource.TestCheckResourceAttr(resourceName, "request_models.application/json", "Error"),
					resource.TestCheckResourceAttr(resourceName, "request_parameters.%", "2"),
					resource.TestCheckResourceAttr(resourceName, "request_parameters.method.request.header.Content-Type", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "request_parameters.method.request.querystring.page", acctest.CtTrue),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateIdFunc:       testAccMethodImportStateIdFunc(resourceName),
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"authorizer_id", "operation_name", "request_validator_id"},
			},
			{
				Config: testAccMethodConfig_update(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckMethodExists(ctx, t, resourceName, &conf),
					resource.TestCheckResourceAttr(resourceName, "authorization", "NONE"),
					resource.TestCheckResourceAttr(resourceName, "http_method", "GET"),
					resource.TestCheckResourceAttr(resourceName, "request_models.%", "1"),
					resource.TestCheckResourceAttr(resourceName, "request_models.application/json", "Error"),
					resource.TestCheckResourceAttr(resourceName, "request_parameters.%", "1"),
					resource.TestCheckResourceAttr(resourceName, "request_parameters.method.request.querystring.page", acctest.CtFalse),
				),
			},
		},
	})
}

func TestAccAPIGatewayMethod_customAuthorizer(t *testing.T) {
	ctx := acctest.Context(t)
	var conf apigateway.GetMethodOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_api_gateway_method.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); acctest.PreCheckAPIGatewayTypeEDGE(t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.APIGatewayServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckMethodDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccMethodConfig_customAuthorizer(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckMethodExists(ctx, t, resourceName, &conf),
					resource.TestCheckResourceAttr(resourceName, "authorization", "CUSTOM"),
					resource.TestCheckResourceAttrSet(resourceName, "authorizer_id"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateIdFunc:       testAccMethodImportStateIdFunc(resourceName),
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"operation_name", "request_validator_id"},
			},

			{
				Config: testAccMethodConfig_update(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckMethodExists(ctx, t, resourceName, &conf),
					resource.TestCheckResourceAttr(resourceName, "authorization", "NONE"),
					resource.TestCheckResourceAttr(resourceName, "authorizer_id", ""),
				),
			},
		},
	})
}

func TestAccAPIGatewayMethod_jwtAuthorizer(t *testing.T) {
	ctx := acctest.Context(t)
	var conf apigateway.GetMethodOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_api_gateway_method.test"
	authorizerResourceName := "aws_api_gateway_authorizer.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); acctest.PreCheckAPIGatewayTypeEDGE(t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.APIGatewayServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckMethodDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccMethodConfig_jwtAuthorizer(rName, `"test.read", "test.write"`),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckMethodExists(ctx, t, resourceName, &conf),
					resource.TestCheckResourceAttr(resourceName, "authorization", "JWT"),
					resource.TestCheckResourceAttrPair(resourceName, "authorizer_id", authorizerResourceName, names.AttrID),
					resource.TestCheckResourceAttr(resourceName, "authorization_scopes.#", "2"),
					resource.TestCheckTypeSetElemAttr(resourceName, "authorization_scopes.*", "test.read"),
					resource.TestCheckTypeSetElemAttr(resourceName, "authorization_scopes.*", "test.write"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateIdFunc:       testAccMethodImportStateIdFunc(resourceName),
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"operation_name", "request_validator_id"},
			},
			{
				Config: testAccMethodConfig_jwtAuthorizer(rName, `"test.read", "test.write", "test.delete"`),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckMethodExists(ctx, t, resourceName, &conf),
					resource.TestCheckResourceAttr(resourceName, "authorization", "JWT"),
					resource.TestCheckResourceAttr(resourceName, "authorization_scopes.#", "3"),
					resource.TestCheckTypeSetElemAttr(resourceName, "authorization_scopes.*", "test.delete"),
				),
			},
		},
	})
}

func TestAccAPIGatewayMethod_cognitoAuthorizer(t *testing.T) {
	ctx := acctest.Context(t)
	var conf apigateway.GetMethodOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_api_gateway_method.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); acctest.PreCheckAPIGatewayTypeEDGE(t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.APIGatewayServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckMethodDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccMethodConfig_cognitoAuthorizer(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckMethodExists(ctx, t, resourceName, &conf),
					resource.TestCheckResourceAttr(resourceName, "authorization", "COGNITO_USER_POOLS"),
					resource.TestCheckResourceAttrSet(resourceName, "authorizer_id"),
					resource.TestCheckResourceAttr(resourceName, "authorization_scopes.#", "2"),
				),
			},

			{
				Config: testAccMethodConfig_cognitoAuthorizerUpdate(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckMethodExists(ctx, t, resourceName, &conf),
					resource.TestCheckResourceAttr(resourceName, "authorization", "COGNITO_USER_POOLS"),
					resource.TestCheckResourceAttrSet(resourceName, "authorizer_id"),
					resource.TestCheckResourceAttr(resourceName, "authorization_scopes.#", "3"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateIdFunc: testAccMethodImportStateIdFunc(resourceName),
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAPIGatewayMethod_customRequestValidator(t *testing.T) {
	ctx := acctest.Context(t)
	var conf apigateway.GetMethodOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_api_gateway_method.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); acctest.PreCheckAPIGatewayTypeEDGE(t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.APIGatewayServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckMethodDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccMethodConfig_customRequestValidator(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckMethodExists(ctx, t, resourceName, &conf),
					resource.TestCheckResourceAttrSet(resourceName, "request_validator_id"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateIdFunc:       testAccMethodImportStateIdFunc(resourceName),
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"authorizer_id", "operation_name"},
			},

			{
				Config: testAccMethodConfig_customRequestValidatorUpdate(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckMethodExists(ctx, t, resourceName, &conf),
					resource.TestCheckResourceAttr(resourceName, "request_validator_id", ""),
				),
			},
		},
	})
}

func TestAccAPIGatewayMethod_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	var conf apigateway.GetMethodOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_api_gateway_method.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); acctest.PreCheckAPIGatewayTypeEDGE(t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.APIGatewayServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckMethodDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccMethodConfig_basic(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckMethodExists(ctx, t, resourceName, &conf),
					acctest.CheckSDKResourceDisappears(ctx, t, tfapigateway.ResourceMethod(), resourceName),
				),
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
			},
		},
	})
}

func TestAccAPIGatewayMethod_operationName(t *testing.T) {
	ctx := acctest.Context(t)
	var conf apigateway.GetMethodOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_api_gateway_method.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); acctest.PreCheckAPIGatewayTypeEDGE(t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.APIGatewayServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckMethodDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccMethodConfig_operationName(rName, "getTest"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckMethodExists(ctx, t, resourceName, &conf),
					resource.TestCheckResourceAttr(resourceName, "operation_name", "getTest"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateIdFunc:       testAccMethodImportStateIdFunc(resourceName),
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"authorizer_id", "request_validator_id"},
			},
			{
				Config: testAccMethodConfig_operationName(rName, "describeTest"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckMethodExists(ctx, t, resourceName, &conf),
					resource.TestCheckResourceAttr(resourceName, "operation_name", "describeTest"),
				),
			},
		},
	})
}

func testAccCheckMethodExists(ctx context.Context, t *testing.T, n string, v *apigateway.GetMethodOutput) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).APIGatewayClient(ctx)

		output, err := tfapigateway.FindMethodByThreePartKey(ctx, conn, rs.Primary.Attributes["http_method"], rs.Primary.Attributes[names.AttrResourceID], rs.Primary.Attributes["rest_api_id"])

		if err != nil {
			return err
		}

		*v = *output

		return nil
	}
}

func testAccCheckMethodDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).APIGatewayClient(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_api_gateway_method" {
				continue
			}

			_, err := tfapigateway.FindMethodByThreePartKey(ctx, conn, rs.Primary.Attributes["http_method"], rs.Primary.Attributes[names.AttrResourceID], rs.Primary.Attributes["rest_api_id"])

			if retry.NotFound(err) {
				continue
			}

			if err != nil {
				return err
			}

			return fmt.Errorf("API Gateway Method %s still exists", rs.Primary.ID)
		}

		return nil
	}
}

func testAccMethodImportStateIdFunc(resourceName string) resource.ImportStateIdFunc {
	return func(s *terraform.State) (string, error) {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return "", fmt.Errorf("Not found: %s", resourceName)
		}

		return tfapigateway.MethodCreateImportID(rs.Primary.Attributes["rest_api_id"], rs.Primary.Attributes[names.AttrResourceID], rs.Primary.Attributes["http_method"]), nil
	}
}

func testAccMethodConfig_customAuthorizer(rName string) string {
	return fmt.Sprintf(`
resource "aws_api_gateway_rest_api" "test" {
  name = %[1]q
}

resource "aws_iam_role" "invocation_role" {
  name = "%[1]s-invocation"
  path = "/"

  assume_role_policy = <<EOF
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Action": "sts:AssumeRole",
      "Principal": {
        "Service": "apigateway.amazonaws.com"
      },
      "Effect": "Allow",
      "Sid": ""
    }
  ]
}
EOF
}

resource "aws_iam_role_policy" "invocation_policy" {
  name = %[1]q
  role = aws_iam_role.invocation_role.id

  policy = <<EOF
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Action": "lambda:InvokeFunction",
      "Effect": "Allow",
      "Resource": "${aws_lambda_function.authorizer.arn}"
    }
  ]
}
EOF
}

resource "aws_iam_role" "iam_for_lambda" {
  name = "%[1]s-lambda"

  assume_role_policy = <<EOF
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Action": "sts:AssumeRole",
      "Principal": {
        "Service": "lambda.amazonaws.com"
      },
      "Effect": "Allow",
      "Sid": ""
    }
  ]
}
EOF
}

resource "aws_lambda_function" "authorizer" {
  filename         = "test-fixtures/lambdatest.zip"
  source_code_hash = filebase64sha256("test-fixtures/lambdatest.zip")
  function_name    = %[1]q
  role             = aws_iam_role.iam_for_lambda.arn
  handler          = "exports.example"
  runtime          = "nodejs24.x"
}

resource "aws_api_gateway_authorizer" "test" {
  name                   = %[1]q
  rest_api_id            = aws_api_gateway_rest_api.test.id
  authorizer_uri         = aws_lambda_function.authorizer.invoke_arn
  authorizer_credentials = aws_iam_role.invocation_role.arn
}

resource "aws_api_gateway_resource" "test" {
  rest_api_id = aws_api_gateway_rest_api.test.id
  parent_id   = aws_api_gateway_rest_api.test.root_resource_id
  path_part   = "test"
}

resource "aws_api_gateway_method" "test" {
  rest_api_id   = aws_api_gateway_rest_api.test.id
  resource_id   = aws_api_gateway_resource.test.id
  http_method   = "GET"
  authorization = "CUSTOM"
  authorizer_id = aws_api_gateway_authorizer.test.id

  request_models = {
    "application/json" = "Error"
  }

  request_parameters = {
    "method.request.header.Content-Type" = false
    "method.request.querystring.page"    = true
  }
}
`, rName)
}

func testAccMethodConfig_cognitoAuthorizerBase(rName string) string {
	return fmt.Sprintf(`
resource "aws_api_gateway_rest_api" "test" {
  name = %[1]q
}

resource "aws_iam_role" "invocation_role" {
  name = "%[1]s-invocation"
  path = "/"

  assume_role_policy = <<EOF
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Action": "sts:AssumeRole",
      "Principal": {
        "Service": "apigateway.amazonaws.com"
      },
      "Effect": "Allow",
      "Sid": ""
    }
  ]
}
EOF
}

resource "aws_iam_role" "iam_for_lambda" {
  name = "%[1]s-lambda"

  assume_role_policy = <<EOF
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Action": "sts:AssumeRole",
      "Principal": {
        "Service": "lambda.amazonaws.com"
      },
      "Effect": "Allow",
      "Sid": ""
    }
  ]
}
EOF
}

resource "aws_cognito_user_pool" "pool" {
  name = %[1]q
}

resource "aws_api_gateway_authorizer" "test" {
  name            = %[1]q
  rest_api_id     = aws_api_gateway_rest_api.test.id
  identity_source = "method.request.header.Authorization"
  provider_arns   = [aws_cognito_user_pool.pool.arn]
  type            = "COGNITO_USER_POOLS"
}

resource "aws_api_gateway_resource" "test" {
  rest_api_id = aws_api_gateway_rest_api.test.id
  parent_id   = aws_api_gateway_rest_api.test.root_resource_id
  path_part   = "test"
}
`, rName)
}

func testAccMethodConfig_cognitoAuthorizer(rName string) string {
	return acctest.ConfigCompose(testAccMethodConfig_cognitoAuthorizerBase(rName), `
resource "aws_api_gateway_method" "test" {
  rest_api_id          = aws_api_gateway_rest_api.test.id
  resource_id          = aws_api_gateway_resource.test.id
  http_method          = "GET"
  authorization        = "COGNITO_USER_POOLS"
  authorizer_id        = aws_api_gateway_authorizer.test.id
  authorization_scopes = ["test.read", "test.write"]

  request_models = {
    "application/json" = "Error"
  }

  request_parameters = {
    "method.request.header.Content-Type" = false
    "method.request.querystring.page"    = true
  }
}
`)
}

func testAccMethodConfig_cognitoAuthorizerUpdate(rName string) string {
	return acctest.ConfigCompose(testAccMethodConfig_cognitoAuthorizerBase(rName), `
resource "aws_api_gateway_method" "test" {
  rest_api_id          = aws_api_gateway_rest_api.test.id
  resource_id          = aws_api_gateway_resource.test.id
  http_method          = "GET"
  authorization        = "COGNITO_USER_POOLS"
  authorizer_id        = aws_api_gateway_authorizer.test.id
  authorization_scopes = ["test.read", "test.write", "test.delete"]

  request_models = {
    "application/json" = "Error"
  }

  request_parameters = {
    "method.request.querystring.page" = false
  }
}
`)
}

func testAccMethodConfig_basic(rName string) string {
	return fmt.Sprintf(`
resource "aws_api_gateway_rest_api" "test" {
  name = %[1]q
}

resource "aws_api_gateway_resource" "test" {
  rest_api_id = aws_api_gateway_rest_api.test.id
  parent_id   = aws_api_gateway_rest_api.test.root_resource_id
  path_part   = "test"
}

resource "aws_api_gateway_method" "test" {
  rest_api_id   = aws_api_gateway_rest_api.test.id
  resource_id   = aws_api_gateway_resource.test.id
  http_method   = "GET"
  authorization = "NONE"

  request_models = {
    "application/json" = "Error"
  }

  request_parameters = {
    "method.request.header.Content-Type" = false
    "method.request.querystring.page"    = true
  }
}
`, rName)
}

func testAccMethodConfig_update(rName string) string {
	return fmt.Sprintf(`
resource "aws_api_gateway_rest_api" "test" {
  name = %[1]q
}

resource "aws_api_gateway_resource" "test" {
  rest_api_id = aws_api_gateway_rest_api.test.id
  parent_id   = aws_api_gateway_rest_api.test.root_resource_id
  path_part   = "test"
}

resource "aws_api_gateway_method" "test" {
  rest_api_id   = aws_api_gateway_rest_api.test.id
  resource_id   = aws_api_gateway_resource.test.id
  http_method   = "GET"
  authorization = "NONE"

  request_models = {
    "application/json" = "Error"
  }

  request_parameters = {
    "method.request.querystring.page" = false
  }
}
`, rName)
}

func testAccMethodConfig_customRequestValidatorBase(rName string) string {
	return fmt.Sprintf(`
resource "aws_api_gateway_rest_api" "test" {
  name = %[1]q
}

resource "aws_api_gateway_resource" "test" {
  rest_api_id = aws_api_gateway_rest_api.test.id
  parent_id   = aws_api_gateway_rest_api.test.root_resource_id
  path_part   = "test"
}

resource "aws_api_gateway_request_validator" "validator" {
  rest_api_id                 = aws_api_gateway_rest_api.test.id
  name                        = "paramsValidator"
  validate_request_parameters = true
}
`, rName)
}

func testAccMethodConfig_customRequestValidator(rName string) string {
	return acctest.ConfigCompose(testAccMethodConfig_customRequestValidatorBase(rName), `
resource "aws_api_gateway_method" "test" {
  rest_api_id   = aws_api_gateway_rest_api.test.id
  resource_id   = aws_api_gateway_resource.test.id
  http_method   = "GET"
  authorization = "NONE"

  request_models = {
    "application/json" = "Error"
  }

  request_parameters = {
    "method.request.header.Content-Type" = false
    "method.request.querystring.page"    = true
  }

  request_validator_id = aws_api_gateway_request_validator.validator.id
}
`)
}

func testAccMethodConfig_customRequestValidatorUpdate(rName string) string {
	return acctest.ConfigCompose(testAccMethodConfig_customRequestValidatorBase(rName), `
resource "aws_api_gateway_method" "test" {
  rest_api_id   = aws_api_gateway_rest_api.test.id
  resource_id   = aws_api_gateway_resource.test.id
  http_method   = "GET"
  authorization = "NONE"

  request_models = {
    "application/json" = "Error"
  }

  request_parameters = {
    "method.request.querystring.page" = false
  }
}
`)
}

func testAccMethodConfig_operationName(rName, operationName string) string {
	return fmt.Sprintf(`
resource "aws_api_gateway_rest_api" "test" {
  name = %[1]q
}

resource "aws_api_gateway_resource" "test" {
  rest_api_id = aws_api_gateway_rest_api.test.id
  parent_id   = aws_api_gateway_rest_api.test.root_resource_id
  path_part   = "test"
}

resource "aws_api_gateway_method" "test" {
  authorization  = "NONE"
  http_method    = "GET"
  operation_name = %[2]q
  resource_id    = aws_api_gateway_resource.test.id
  rest_api_id    = aws_api_gateway_rest_api.test.id

  request_models = {
    "application/json" = "Error"
  }

  request_parameters = {
    "method.request.header.Content-Type" = false
    "method.request.querystring.page"    = true
  }
}
`, rName, operationName)
}

func testAccMethodConfig_jwtAuthorizer(rName, scopes string) string {
	return fmt.Sprintf(`
resource "aws_api_gateway_rest_api" "test" {
  name = %[1]q
}

resource "aws_api_gateway_resource" "test" {
  rest_api_id = aws_api_gateway_rest_api.test.id
  parent_id   = aws_api_gateway_rest_api.test.root_resource_id
  path_part   = "test"
}

resource "aws_cognito_user_pool" "test" {
  name = %[1]q
}

resource "aws_cognito_user_pool_client" "test" {
  name         = %[1]q
  user_pool_id = aws_cognito_user_pool.test.id
}

resource "aws_api_gateway_authorizer" "test" {
  name        = %[1]q
  rest_api_id = aws_api_gateway_rest_api.test.id
  type        = "JWT"

  jwt_configuration {
    default_algorithms = ["RS256"]

    issuer {
      issuer    = "https://${aws_cognito_user_pool.test.endpoint}"
      audiences = [aws_cognito_user_pool_client.test.id]
    }
  }
}

resource "aws_api_gateway_method" "test" {
  rest_api_id          = aws_api_gateway_rest_api.test.id
  resource_id          = aws_api_gateway_resource.test.id
  http_method          = "GET"
  authorization        = "JWT"
  authorizer_id        = aws_api_gateway_authorizer.test.id
  authorization_scopes = [%[2]s]
}
`, rName, scopes)
}

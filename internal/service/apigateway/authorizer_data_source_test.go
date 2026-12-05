// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package apigateway_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccAPIGatewayAuthorizerDataSource_basic(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_api_gateway_authorizer.test"
	dataSourceName := "data.aws_api_gateway_authorizer.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.APIGatewayServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccAuthorizerDataSourceConfig_basic(rName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(resourceName, names.AttrARN, dataSourceName, names.AttrARN),
					resource.TestCheckResourceAttrPair(resourceName, "authorizer_credentials", dataSourceName, "authorizer_credentials"),
					resource.TestCheckResourceAttrPair(resourceName, "authorizer_result_ttl_in_seconds", dataSourceName, "authorizer_result_ttl_in_seconds"),
					resource.TestCheckResourceAttrPair(resourceName, "authorizer_uri", dataSourceName, "authorizer_uri"),
					resource.TestCheckResourceAttrPair(resourceName, "identity_source", dataSourceName, "identity_source"),
					resource.TestCheckResourceAttrPair(resourceName, "identity_validation_expression", dataSourceName, "identity_validation_expression"),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrName, dataSourceName, names.AttrName),
					resource.TestCheckResourceAttrPair(resourceName, "provider_arns.#", dataSourceName, "provider_arns.#"),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrType, dataSourceName, names.AttrType),
				),
			},
		},
	})
}

func TestAccAPIGatewayAuthorizerDataSource_jwt(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_api_gateway_authorizer.test"
	dataSourceName := "data.aws_api_gateway_authorizer.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.APIGatewayServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccAuthorizerDataSourceConfig_jwt(rName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(resourceName, names.AttrType, dataSourceName, names.AttrType),
					resource.TestCheckResourceAttrPair(resourceName, "authorizer_result_ttl_in_seconds", dataSourceName, "authorizer_result_ttl_in_seconds"),
					resource.TestCheckResourceAttrPair(resourceName, "jwt_configuration.#", dataSourceName, "jwt_configuration.#"),
					resource.TestCheckResourceAttrPair(resourceName, "jwt_configuration.0.default_algorithms.#", dataSourceName, "jwt_configuration.0.default_algorithms.#"),
					resource.TestCheckResourceAttr(dataSourceName, "jwt_configuration.0.default_algorithms.0", "RS256"),
					resource.TestCheckResourceAttrPair(resourceName, "jwt_configuration.0.issuer.#", dataSourceName, "jwt_configuration.0.issuer.#"),
					resource.TestCheckResourceAttrPair(resourceName, "jwt_configuration.0.issuer.0.issuer", dataSourceName, "jwt_configuration.0.issuer.0.issuer"),
					resource.TestCheckResourceAttrPair(resourceName, "jwt_configuration.0.issuer.0.audiences.#", dataSourceName, "jwt_configuration.0.issuer.0.audiences.#"),
					resource.TestCheckResourceAttrPair(resourceName, "jwt_configuration.0.issuer.0.jwks_uri", dataSourceName, "jwt_configuration.0.issuer.0.jwks_uri"),
					resource.TestCheckResourceAttr(dataSourceName, "jwt_configuration.0.issuer.0.additional_claim.#", "0"),
				),
			},
		},
	})
}

func testAccAuthorizerDataSourceConfig_basic(rName string) string {
	return acctest.ConfigCompose(testAccAuthorizerConfig_lambda(rName), `
data "aws_api_gateway_authorizer" "test" {
  rest_api_id   = aws_api_gateway_rest_api.test.id
  authorizer_id = aws_api_gateway_authorizer.test.id
}
`)
}

func testAccAuthorizerDataSourceConfig_jwt(rName string) string {
	return acctest.ConfigCompose(testAccAuthorizerConfig_jwt(rName), `
data "aws_api_gateway_authorizer" "test" {
  rest_api_id   = aws_api_gateway_rest_api.test.id
  authorizer_id = aws_api_gateway_authorizer.test.id
}
`)
}

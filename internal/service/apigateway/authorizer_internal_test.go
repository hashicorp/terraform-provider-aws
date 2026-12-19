// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package apigateway

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	awstypes "github.com/aws/aws-sdk-go-v2/service/apigateway/types"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestJWTConfigurationPatchValue(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		input     *awstypes.JwtConfigurationInput
		expected  string
		expectErr bool
	}{
		"nil": {
			input:     nil,
			expectErr: true,
		},
		"issuer without additional claims": {
			input: &awstypes.JwtConfigurationInput{
				DefaultAlgorithms: []awstypes.JwtSigningAlgorithm{awstypes.JwtSigningAlgorithmRs256},
				Issuers: []awstypes.JwtIssuerInput{
					{
						Audiences: []string{"orders-api"},
						Issuer:    aws.String("https://idp.example.com"),
					},
				},
			},
			expected: `{"defaultAlgorithms":["RS256"],"issuers":[{"audiences":["orders-api"],"issuer":"https://idp.example.com"}]}`,
		},
		"issuers with additional claims": {
			input: &awstypes.JwtConfigurationInput{
				DefaultAlgorithms: []awstypes.JwtSigningAlgorithm{awstypes.JwtSigningAlgorithmRs256, awstypes.JwtSigningAlgorithmEs256},
				Issuers: []awstypes.JwtIssuerInput{
					{
						AdditionalClaims: []awstypes.JwtAdditionalClaim{
							{
								ClaimName:      aws.String("tenant"),
								ExpectedValues: []string{"example"},
								Format:         awstypes.JwtClaimFormatSingleString,
								Required:       true,
							},
							{
								ClaimName: aws.String("token_use"),
								Format:    awstypes.JwtClaimFormatSingleString,
							},
						},
						Audiences: []string{"orders-api", "billing-api"},
						Issuer:    aws.String("https://idp.example.com"),
					},
					{
						Audiences: []string{"orders-api"},
						Issuer:    aws.String("https://other.example.com/tenant"),
					},
				},
			},
			expected: `{"defaultAlgorithms":["RS256","ES256"],"issuers":[{"additionalClaims":[{"claimName":"tenant","expectedValues":["example"],"format":"SINGLE_STRING","required":true},{"claimName":"token_use","format":"SINGLE_STRING","required":false}],"audiences":["orders-api","billing-api"],"issuer":"https://idp.example.com"},{"audiences":["orders-api"],"issuer":"https://other.example.com/tenant"}]}`,
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := jwtConfigurationPatchValue(testCase.input)

			if testCase.expectErr {
				if err == nil {
					t.Fatalf("expected error, got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %s", err)
			}

			if got != testCase.expected {
				t.Errorf("got %s, expected %s", got, testCase.expected)
			}
		})
	}
}

func TestValidJWTIssuerURL(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		value     string
		expectErr bool
	}{
		"host only":      {value: "https://idp.example.com"},
		"with path":      {value: "https://cognito-idp.example.com/pool_id"},
		"user info":      {value: "https://user:pass@idp.example.com", expectErr: true},
		"query":          {value: "https://idp.example.com/?tenant=a", expectErr: true},
		"empty query":    {value: "https://idp.example.com/?", expectErr: true},
		"fragment":       {value: "https://idp.example.com/#a", expectErr: true},
		"empty fragment": {value: "https://idp.example.com/#", expectErr: true},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, errs := validJWTIssuerURL(testCase.value, names.AttrIssuer)

			if got := len(errs) > 0; got != testCase.expectErr {
				t.Errorf("validJWTIssuerURL(%q) errors = %v, expected error: %t", testCase.value, errs, testCase.expectErr)
			}
		})
	}
}

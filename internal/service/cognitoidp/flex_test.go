// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cognitoidp

import (
	"maps"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	awstypes "github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestUserPoolSchemaAttributeMatchesStandardAttribute(t *testing.T) {
	t.Parallel()

	cases := []struct {
		Name     string
		Input    *awstypes.SchemaAttributeType
		Expected bool
	}{
		{
			Name: "birthday standard",
			Input: &awstypes.SchemaAttributeType{
				AttributeDataType:      awstypes.AttributeDataTypeString,
				DeveloperOnlyAttribute: aws.Bool(false),
				Mutable:                aws.Bool(true),
				Name:                   aws.String("birthdate"),
				Required:               aws.Bool(false),
				StringAttributeConstraints: &awstypes.StringAttributeConstraintsType{
					MaxLength: aws.String("10"),
					MinLength: aws.String("10"),
				},
			},
			Expected: true,
		},
		{
			Name: "birthday non-standard DeveloperOnlyAttribute",
			Input: &awstypes.SchemaAttributeType{
				AttributeDataType:      awstypes.AttributeDataTypeString,
				DeveloperOnlyAttribute: aws.Bool(true),
				Mutable:                aws.Bool(true),
				Name:                   aws.String("birthdate"),
				Required:               aws.Bool(false),
				StringAttributeConstraints: &awstypes.StringAttributeConstraintsType{
					MaxLength: aws.String("10"),
					MinLength: aws.String("10"),
				},
			},
			Expected: false,
		},
		{
			Name: "birthday non-standard Mutable",
			Input: &awstypes.SchemaAttributeType{
				AttributeDataType:      awstypes.AttributeDataTypeString,
				DeveloperOnlyAttribute: aws.Bool(false),
				Mutable:                aws.Bool(false),
				Name:                   aws.String("birthdate"),
				Required:               aws.Bool(false),
				StringAttributeConstraints: &awstypes.StringAttributeConstraintsType{
					MaxLength: aws.String("10"),
					MinLength: aws.String("10"),
				},
			},
			Expected: false,
		},
		{
			Name: "non-standard Name",
			Input: &awstypes.SchemaAttributeType{
				AttributeDataType:      awstypes.AttributeDataTypeString,
				DeveloperOnlyAttribute: aws.Bool(false),
				Mutable:                aws.Bool(true),
				Name:                   aws.String("non-existent"),
				Required:               aws.Bool(false),
				StringAttributeConstraints: &awstypes.StringAttributeConstraintsType{
					MaxLength: aws.String("10"),
					MinLength: aws.String("10"),
				},
			},
			Expected: false,
		},
		{
			Name: "birthday non-standard Required",
			Input: &awstypes.SchemaAttributeType{
				AttributeDataType:      awstypes.AttributeDataTypeString,
				DeveloperOnlyAttribute: aws.Bool(false),
				Mutable:                aws.Bool(true),
				Name:                   aws.String("birthdate"),
				Required:               aws.Bool(true),
				StringAttributeConstraints: &awstypes.StringAttributeConstraintsType{
					MaxLength: aws.String("10"),
					MinLength: aws.String("10"),
				},
			},
			Expected: false,
		},
		{
			Name: "birthday non-standard StringAttributeConstraints.Max",
			Input: &awstypes.SchemaAttributeType{
				AttributeDataType:      awstypes.AttributeDataTypeString,
				DeveloperOnlyAttribute: aws.Bool(false),
				Mutable:                aws.Bool(true),
				Name:                   aws.String("birthdate"),
				Required:               aws.Bool(false),
				StringAttributeConstraints: &awstypes.StringAttributeConstraintsType{
					MaxLength: aws.String("999"),
					MinLength: aws.String("10"),
				},
			},
			Expected: false,
		},
		{
			Name: "birthday non-standard StringAttributeConstraints.Min",
			Input: &awstypes.SchemaAttributeType{
				AttributeDataType:      awstypes.AttributeDataTypeString,
				DeveloperOnlyAttribute: aws.Bool(false),
				Mutable:                aws.Bool(true),
				Name:                   aws.String("birthdate"),
				Required:               aws.Bool(false),
				StringAttributeConstraints: &awstypes.StringAttributeConstraintsType{
					MaxLength: aws.String("10"),
					MinLength: aws.String("999"),
				},
			},
			Expected: false,
		},
		{
			Name: "email_verified standard",
			Input: &awstypes.SchemaAttributeType{
				AttributeDataType:      awstypes.AttributeDataTypeBoolean,
				DeveloperOnlyAttribute: aws.Bool(false),
				Mutable:                aws.Bool(true),
				Name:                   aws.String("email_verified"),
				Required:               aws.Bool(false),
			},
			Expected: true,
		},
		{
			Name: "updated_at standard",
			Input: &awstypes.SchemaAttributeType{
				AttributeDataType:      awstypes.AttributeDataTypeNumber,
				DeveloperOnlyAttribute: aws.Bool(false),
				Mutable:                aws.Bool(true),
				Name:                   aws.String("updated_at"),
				NumberAttributeConstraints: &awstypes.NumberAttributeConstraintsType{
					MinValue: aws.String("0"),
				},
				Required: aws.Bool(false),
			},
			Expected: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()
			output := userPoolSchemaAttributeMatchesStandardAttribute(tc.Input)
			if output != tc.Expected {
				t.Fatalf("Expected %t match with standard attribute on input: \n\n%#v\n\n", tc.Expected, tc.Input)
			}
		})
	}
}

func TestSkipFlatteningStringAttributeContraints(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name       string
		configured []awstypes.SchemaAttributeType
		input      *awstypes.SchemaAttributeType
		want       bool
	}{
		{
			name: "config omitted",
			configured: []awstypes.SchemaAttributeType{
				{
					AttributeDataType:      awstypes.AttributeDataTypeString,
					DeveloperOnlyAttribute: aws.Bool(false),
					Mutable:                aws.Bool(false),
					Name:                   aws.String(names.AttrEmail),
					Required:               aws.Bool(true),
				},
			},
			input: &awstypes.SchemaAttributeType{
				AttributeDataType:      awstypes.AttributeDataTypeString,
				DeveloperOnlyAttribute: aws.Bool(false),
				Mutable:                aws.Bool(false),
				Name:                   aws.String(names.AttrEmail),
				Required:               aws.Bool(true),
				StringAttributeConstraints: &awstypes.StringAttributeConstraintsType{
					MaxLength: aws.String("2048"),
					MinLength: aws.String("0"),
				},
			},
			want: true,
		},
		{
			name: "config set",
			configured: []awstypes.SchemaAttributeType{
				{
					AttributeDataType:      awstypes.AttributeDataTypeString,
					DeveloperOnlyAttribute: aws.Bool(false),
					Mutable:                aws.Bool(false),
					Name:                   aws.String(names.AttrEmail),
					Required:               aws.Bool(true),
					StringAttributeConstraints: &awstypes.StringAttributeConstraintsType{
						MaxLength: aws.String("2048"),
						MinLength: aws.String("0"),
					},
				},
			},
			input: &awstypes.SchemaAttributeType{
				AttributeDataType:      awstypes.AttributeDataTypeString,
				DeveloperOnlyAttribute: aws.Bool(false),
				Mutable:                aws.Bool(false),
				Name:                   aws.String(names.AttrEmail),
				Required:               aws.Bool(true),
				StringAttributeConstraints: &awstypes.StringAttributeConstraintsType{
					MaxLength: aws.String("2048"),
					MinLength: aws.String("0"),
				},
			},
			want: false,
		},
		{
			name: "config set with diff",
			configured: []awstypes.SchemaAttributeType{
				{
					AttributeDataType:      awstypes.AttributeDataTypeString,
					DeveloperOnlyAttribute: aws.Bool(false),
					Mutable:                aws.Bool(false),
					Name:                   aws.String(names.AttrEmail),
					Required:               aws.Bool(true),
					StringAttributeConstraints: &awstypes.StringAttributeConstraintsType{
						MaxLength: aws.String("1024"),
						MinLength: aws.String("5"),
					},
				},
			},
			input: &awstypes.SchemaAttributeType{
				AttributeDataType:      awstypes.AttributeDataTypeString,
				DeveloperOnlyAttribute: aws.Bool(false),
				Mutable:                aws.Bool(false),
				Name:                   aws.String(names.AttrEmail),
				Required:               aws.Bool(true),
				StringAttributeConstraints: &awstypes.StringAttributeConstraintsType{
					MaxLength: aws.String("2048"),
					MinLength: aws.String("0"),
				},
			},
			want: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := skipFlatteningStringAttributeContraints(tc.configured, tc.input)
			if got != tc.want {
				t.Fatalf("skipFlatteningStringAttributeContraints() got %t, want %t\n\n%#v\n\n", got, tc.want, tc.input)
			}
		})
	}
}

func TestFlattenIdentityProviderDetails(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name         string
		providerType awstypes.IdentityProviderTypeType
		apiObject    map[string]string
		state        map[string]any
		want         map[string]string
	}{
		{
			name:         "SignInWithApple preserves private_key from state when omitted by API",
			providerType: awstypes.IdentityProviderTypeTypeSignInWithApple,
			apiObject: map[string]string{
				"authorize_scopes": "email",
				"client_id":        "com.example.app",
				"key_id":           "KEY1234567",
				"team_id":          "TEAM123456",
			},
			state: map[string]any{
				"authorize_scopes": "email",
				"client_id":        "com.example.app",
				"key_id":           "KEY1234567",
				"private_key":      "test-apple-private-key",
				"team_id":          "TEAM123456",
			},
			want: map[string]string{
				"authorize_scopes": "email",
				"client_id":        "com.example.app",
				"key_id":           "KEY1234567",
				"private_key":      "test-apple-private-key",
				"team_id":          "TEAM123456",
			},
		},
		{
			name:         "SignInWithApple preserves private_key when API map is nil",
			providerType: awstypes.IdentityProviderTypeTypeSignInWithApple,
			apiObject:    nil,
			state: map[string]any{
				"private_key": "test-apple-private-key",
			},
			want: map[string]string{
				"private_key": "test-apple-private-key",
			},
		},
		{
			name:         "SignInWithApple prefers API private_key if returned",
			providerType: awstypes.IdentityProviderTypeTypeSignInWithApple,
			apiObject: map[string]string{
				"client_id":   "com.example.app",
				"private_key": "api-private-key",
			},
			state: map[string]any{
				"private_key": "state-private-key",
			},
			want: map[string]string{
				"client_id":   "com.example.app",
				"private_key": "api-private-key",
			},
		},
		{
			name:         "SignInWithApple with no private_key in state (import)",
			providerType: awstypes.IdentityProviderTypeTypeSignInWithApple,
			apiObject: map[string]string{
				"client_id": "com.example.app",
				"team_id":   "TEAM123456",
			},
			state: map[string]any{},
			want: map[string]string{
				"client_id": "com.example.app",
				"team_id":   "TEAM123456",
			},
		},
		{
			name:         "SignInWithApple ignores empty private_key in state",
			providerType: awstypes.IdentityProviderTypeTypeSignInWithApple,
			apiObject: map[string]string{
				"client_id": "com.example.app",
			},
			state: map[string]any{
				"private_key": "",
			},
			want: map[string]string{
				"client_id": "com.example.app",
			},
		},
		{
			name:         "non-Apple provider does not preserve private_key from state",
			providerType: awstypes.IdentityProviderTypeTypeGoogle,
			apiObject: map[string]string{
				"client_id": "google-client-id",
			},
			state: map[string]any{
				"private_key": "should-not-be-copied",
			},
			want: map[string]string{
				"client_id": "google-client-id",
			},
		},
		{
			name:         "nil API map and empty state",
			providerType: awstypes.IdentityProviderTypeTypeSignInWithApple,
			apiObject:    nil,
			state:        nil,
			want:         nil,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			apiSnapshot := maps.Clone(tc.apiObject)
			got := flattenIdentityProviderDetails(tc.providerType, tc.apiObject, tc.state)
			if !maps.Equal(got, tc.want) {
				t.Fatalf("flattenIdentityProviderDetails() = %v, want %v", got, tc.want)
			}
			if !maps.Equal(tc.apiObject, apiSnapshot) {
				t.Fatalf("flattenIdentityProviderDetails() mutated apiObject: got %v, want %v", tc.apiObject, apiSnapshot)
			}
		})
	}
}

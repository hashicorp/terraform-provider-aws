// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package bedrockagentcore

import (
	"reflect"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/bedrockagentcorecontrol"
	awstypes "github.com/aws/aws-sdk-go-v2/service/bedrockagentcorecontrol/types"
)

// TestExpandUpdateGatewayFromGateway checks that the read-modify-write carries every
// UpdateGatewayInput field over from GetGatewayOutput. UpdateGateway is a full replacement,
// so a field missing here is cleared on the gateway whenever the WAF configuration changes.
// A field added to UpdateGatewayInput by a later SDK release is zero in the expanded input
// and fails this test until it is carried over.
func TestExpandUpdateGatewayFromGateway(t *testing.T) {
	t.Parallel()

	const gatewayID = "gw-123"
	gateway := &bedrockagentcorecontrol.GetGatewayOutput{
		AuthorizerConfiguration: &awstypes.AuthorizerConfigurationMemberCustomJWTAuthorizer{
			Value: awstypes.CustomJWTAuthorizerConfiguration{
				DiscoveryUrl: aws.String("https://example.com/.well-known/openid-configuration"),
			},
		},
		AuthorizerType: awstypes.AuthorizerTypeCustomJwt,
		CustomTransformConfiguration: &awstypes.CustomTransformConfiguration{
			Lambda: &awstypes.LambdaTransformConfiguration{},
		},
		Description: aws.String("test-description"),
		DomainOverride: &awstypes.DomainOverride{
			DefaultDomain:    aws.String("gateway.example.com"),
			AlternateDomains: []string{"alt.example.com"},
		},
		ExceptionLevel: awstypes.ExceptionLevelDebug,
		GatewayId:      aws.String(gatewayID),
		InterceptorConfigurations: []awstypes.GatewayInterceptorConfiguration{
			{InterceptionPoints: []awstypes.GatewayInterceptionPoint{awstypes.GatewayInterceptionPointRequest}},
		},
		KmsKeyArn: aws.String("kms-key"),
		Name:      aws.String("test-gateway"),
		PolicyEngineConfiguration: &awstypes.GatewayPolicyEngineConfiguration{
			Arn: aws.String("policy-engine"),
		},
		ProtocolConfiguration: &awstypes.GatewayProtocolConfigurationMemberMcp{
			Value: awstypes.MCPGatewayConfiguration{Instructions: aws.String("instructions")},
		},
		ProtocolType: awstypes.GatewayProtocolTypeMcp,
		RoleArn:      aws.String("test-role"),
		WafConfiguration: &awstypes.WafConfiguration{
			FailureMode: awstypes.WafFailureModeFailOpen,
		},
		WorkloadIdentityTemplateArn: aws.String("workload-identity-template"),
	}
	wafConfiguration := &awstypes.WafConfiguration{
		FailureMode: awstypes.WafFailureModeFailClose,
	}

	input := expandUpdateGatewayFromGateway(gatewayID, gateway, wafConfiguration)

	if got := aws.ToString(input.GatewayIdentifier); got != gatewayID {
		t.Errorf("GatewayIdentifier = %q, want %q", got, gatewayID)
	}
	if input.WafConfiguration != wafConfiguration {
		t.Errorf("WafConfiguration = %v, want the requested configuration %v", input.WafConfiguration, wafConfiguration)
	}

	source := reflect.ValueOf(*gateway)
	for field, value := range reflect.ValueOf(*input).Fields() {
		if !field.IsExported() || field.Name == "GatewayIdentifier" || field.Name == "WafConfiguration" {
			continue
		}

		if value.IsZero() {
			t.Errorf("UpdateGatewayInput.%s is not carried over from GetGatewayOutput", field.Name)
			continue
		}

		want := source.FieldByName(field.Name)
		if !want.IsValid() {
			t.Errorf("GetGatewayOutput has no field %s to carry over", field.Name)
			continue
		}
		if !reflect.DeepEqual(value.Interface(), want.Interface()) {
			t.Errorf("UpdateGatewayInput.%s = %v, want %v", field.Name, value.Interface(), want.Interface())
		}
	}
}

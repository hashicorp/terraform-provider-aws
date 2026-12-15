// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package devopsagent

import (
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/devopsagent"
	awstypes "github.com/aws/aws-sdk-go-v2/service/devopsagent/types"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/hashicorp/terraform-plugin-framework/types"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
)

func TestDiffOperatorApp(t *testing.T) {
	t.Parallel()

	const agentSpaceID = "space-1"

	iam := func(role string) *operatorAppIAMModel {
		return &operatorAppIAMModel{OperatorAppRoleARN: types.StringValue(role)}
	}
	idp := func(secret string) *operatorAppIDPModel {
		return &operatorAppIDPModel{
			ClientID:           types.StringValue("client"),
			ClientSecret:       types.StringValue(secret),
			IssuerURL:          types.StringValue("https://issuer.example.com"),
			OperatorAppRoleARN: types.StringValue("arn:aws:iam::123456789012:role/op"),
			Provider:           types.StringValue("Okta"),
		}
	}

	testCases := map[string]struct {
		old  operatorApp
		new  operatorApp
		want []operatorAppChange
	}{
		"no change": {
			old: operatorApp{iam: iam("role-a")},
			new: operatorApp{iam: iam("role-a")},
		},
		"enable iam": {
			new: operatorApp{iam: iam("role-a")},
			want: []operatorAppChange{{
				flow: awstypes.AuthFlowIam,
				enable: &devopsagent.EnableOperatorAppInput{
					AgentSpaceId:       aws.String(agentSpaceID),
					AuthFlow:           awstypes.AuthFlowIam,
					OperatorAppRoleArn: aws.String("role-a"),
				},
			}},
		},
		"disable iam": {
			old:  operatorApp{iam: iam("role-a")},
			want: []operatorAppChange{{flow: awstypes.AuthFlowIam, disable: true}},
		},
		"change iam role": {
			old: operatorApp{iam: iam("role-a")},
			new: operatorApp{iam: iam("role-b")},
			want: []operatorAppChange{{
				flow:    awstypes.AuthFlowIam,
				disable: true,
				enable: &devopsagent.EnableOperatorAppInput{
					AgentSpaceId:       aws.String(agentSpaceID),
					AuthFlow:           awstypes.AuthFlowIam,
					OperatorAppRoleArn: aws.String("role-b"),
				},
			}},
		},
		"rotate idp secret": {
			old: operatorApp{idp: idp("old")},
			new: operatorApp{idp: idp("new")},
			want: []operatorAppChange{{
				flow: awstypes.AuthFlowIdp,
				updateIdPSecret: &devopsagent.UpdateOperatorAppIdpConfigInput{
					AgentSpaceId:    aws.String(agentSpaceID),
					IdpClientSecret: aws.String("new"),
				},
			}},
		},
		"change idp client id": {
			old: operatorApp{idp: idp("secret")},
			new: func() operatorApp {
				v := idp("secret")
				v.ClientID = types.StringValue("other")
				return operatorApp{idp: v}
			}(),
			want: []operatorAppChange{{
				flow:    awstypes.AuthFlowIdp,
				disable: true,
				enable: &devopsagent.EnableOperatorAppInput{
					AgentSpaceId:       aws.String(agentSpaceID),
					AuthFlow:           awstypes.AuthFlowIdp,
					IdpClientId:        aws.String("other"),
					IdpClientSecret:    aws.String("secret"),
					IssuerUrl:          aws.String("https://issuer.example.com"),
					OperatorAppRoleArn: aws.String("arn:aws:iam::123456789012:role/op"),
					Provider:           aws.String("Okta"),
				},
			}},
		},
		"swap iam for idc": {
			old: operatorApp{iam: iam("role-a")},
			new: operatorApp{idc: &operatorAppIDCModel{
				IDCInstanceARN:     types.StringValue("arn:aws:sso:::instance/ssoins-1"),
				OperatorAppRoleARN: types.StringValue("role-a"),
			}},
			want: []operatorAppChange{
				{flow: awstypes.AuthFlowIam, disable: true},
				{
					flow: awstypes.AuthFlowIdc,
					enable: &devopsagent.EnableOperatorAppInput{
						AgentSpaceId:       aws.String(agentSpaceID),
						AuthFlow:           awstypes.AuthFlowIdc,
						IdcInstanceArn:     aws.String("arn:aws:sso:::instance/ssoins-1"),
						OperatorAppRoleArn: aws.String("role-a"),
					},
				},
			},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := diffOperatorApp(agentSpaceID, tc.old, tc.new)

			opts := cmp.Options{
				cmp.AllowUnexported(operatorAppChange{}),
				cmpopts.IgnoreUnexported(devopsagent.EnableOperatorAppInput{}, devopsagent.UpdateOperatorAppIdpConfigInput{}),
			}
			if diff := cmp.Diff(tc.want, got, opts); diff != "" {
				t.Errorf("unexpected diff (+wanted, -got): %s", diff)
			}
		})
	}
}

func TestFlattenOperatorApp(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	now := time.Now()

	testCases := map[string]struct {
		output     *devopsagent.GetOperatorAppOutput
		prior      operatorApp
		wantNull   bool
		wantSecret types.String
	}{
		"nil output": {
			wantNull: true,
		},
		"no flows": {
			output:   &devopsagent.GetOperatorAppOutput{OperatorAppUrl: aws.String("https://example.com")},
			wantNull: true,
		},
		"idp keeps prior secret": {
			output: &devopsagent.GetOperatorAppOutput{
				OperatorAppUrl: aws.String("https://example.com"),
				Idp: &awstypes.IdpAuthConfiguration{
					ClientId:           aws.String("client"),
					CreatedAt:          &now,
					IssuerUrl:          aws.String("https://issuer.example.com"),
					OperatorAppRoleArn: aws.String("role"),
					Provider:           aws.String("Okta"),
				},
			},
			prior:      operatorApp{idp: &operatorAppIDPModel{ClientSecret: types.StringValue("secret")}},
			wantSecret: types.StringValue("secret"),
		},
		"idp without prior has null secret": {
			output: &devopsagent.GetOperatorAppOutput{
				Idp: &awstypes.IdpAuthConfiguration{ClientId: aws.String("client")},
			},
			wantSecret: types.StringNull(),
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, diags := flattenOperatorApp(ctx, tc.output, tc.prior)
			if diags.HasError() {
				t.Fatalf("unexpected diagnostics: %v", diags)
			}

			if got.IsNull() != tc.wantNull {
				t.Fatalf("IsNull() = %t, want %t", got.IsNull(), tc.wantNull)
			}
			if tc.wantNull {
				return
			}

			model, diags := got.ToPtr(ctx)
			if diags.HasError() {
				t.Fatalf("unexpected diagnostics: %v", diags)
			}
			idp, diags := model.IDP.ToPtr(ctx)
			if diags.HasError() {
				t.Fatalf("unexpected diagnostics: %v", diags)
			}
			if diff := cmp.Diff(tc.wantSecret, idp.ClientSecret); diff != "" {
				t.Errorf("unexpected client_secret diff (+wanted, -got): %s", diff)
			}
			if !model.IAM.IsNull() || !model.IDC.IsNull() {
				t.Errorf("expected iam and idc to be null")
			}
		})
	}
}

func TestExpandOperatorApp_null(t *testing.T) {
	t.Parallel()

	got, diags := expandOperatorApp(t.Context(), fwtypes.NewListNestedObjectValueOfNull[operatorAppModel](t.Context()))
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if got.iam != nil || got.idc != nil || got.idp != nil {
		t.Errorf("expected no flows, got %+v", got)
	}
}

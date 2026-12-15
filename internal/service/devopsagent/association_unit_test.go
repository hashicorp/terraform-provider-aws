// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package devopsagent

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/devopsagent"
	awstypes "github.com/aws/aws-sdk-go-v2/service/devopsagent/types"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
)

const (
	testTargetAgentSpaceARN = "arn:aws:aidevops:us-east-1:123456789012:agentspace/target"
	testMonitorRoleARN      = "arn:aws:iam::123456789012:role/monitor"
	testSourceRoleARN       = "arn:aws:iam::210987654321:role/source"
	testElevatedRoleARN     = "arn:aws:iam::210987654321:role/elevated"
)

var ignoreUnexported = cmpopts.IgnoreUnexported(
	awstypes.AgentSpaceConfiguration{},
	awstypes.AWSConfiguration{},
	awstypes.SourceAwsConfiguration{},
	awstypes.ServiceConfigurationMemberAgentspace{},
	awstypes.ServiceConfigurationMemberAws{},
	awstypes.ServiceConfigurationMemberSourceAws{},
)

func TestAssociationConfiguration(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	want := &awstypes.ServiceConfigurationMemberAgentspace{Value: awstypes.AgentSpaceConfiguration{
		RelationshipType:    awstypes.AgentSpaceRelationshipTypeLead,
		TargetAgentSpaceArn: aws.String(testTargetAgentSpaceARN),
	}}

	var model associationResourceModel
	if diags := model.flatten(ctx, &awstypes.Association{
		AgentSpaceId:  aws.String("space"),
		AssociationId: aws.String("association"),
		Configuration: want,
		ServiceId:     aws.String("service"),
		Status:        awstypes.ValidationStatusValid,
	}); diags.HasError() {
		t.Fatal(diags)
	}
	if model.AssociationID.ValueString() != "association" || model.Status.ValueString() != string(awstypes.ValidationStatusValid) {
		t.Errorf("unexpected association ID or status: %v, %v", model.AssociationID, model.Status)
	}

	var input devopsagent.AssociateServiceInput
	if diags := flex.Expand(ctx, model, &input); diags.HasError() {
		t.Fatal(diags)
	}
	if diff := cmp.Diff(input.Configuration, awstypes.ServiceConfiguration(want), ignoreUnexported); diff != "" {
		t.Errorf("unexpected configuration diff (+want, -got): %s", diff)
	}
	if aws.ToString(input.AgentSpaceId) != "space" || aws.ToString(input.ServiceId) != "service" {
		t.Errorf("unexpected input: %+v", input)
	}
}

func TestAssociationUnsupportedConfiguration(t *testing.T) {
	t.Parallel()

	for name, association := range map[string]*awstypes.Association{
		"empty response":     nil,
		"other service type": {Configuration: &awstypes.ServiceConfigurationMemberSlack{}},
	} {
		var model associationResourceModel
		if diags := model.flatten(context.Background(), association); !diags.HasError() {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestAssociationConfigurationExpand(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	cases := map[string]struct {
		model   associationConfigurationModel
		want    awstypes.ServiceConfiguration
		wantErr bool
	}{
		"agentspace": {
			model: associationConfigurationModel{
				AgentSpace: fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &associationAgentSpaceModel{
					RelationshipType:    fwtypes.StringEnumValue(awstypes.AgentSpaceRelationshipTypeLead),
					TargetAgentSpaceARN: types.StringValue(testTargetAgentSpaceARN),
				}),
				AWS:       fwtypes.NewListNestedObjectValueOfNull[associationAWSModel](ctx),
				SourceAWS: fwtypes.NewListNestedObjectValueOfNull[associationSourceAWSModel](ctx),
			},
			want: &awstypes.ServiceConfigurationMemberAgentspace{Value: awstypes.AgentSpaceConfiguration{
				RelationshipType:    awstypes.AgentSpaceRelationshipTypeLead,
				TargetAgentSpaceArn: aws.String(testTargetAgentSpaceARN),
			}},
		},
		"aws": {
			model: associationConfigurationModel{
				AgentSpace: fwtypes.NewListNestedObjectValueOfNull[associationAgentSpaceModel](ctx),
				AWS: fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &associationAWSModel{
					AccountID:            types.StringValue("123456789012"),
					AccountType:          fwtypes.StringEnumValue(awstypes.MonitorAccountTypeMonitor),
					AgentElevatedRoleARN: fwtypes.ARNNull(),
					AssumableRoleARN:     fwtypes.ARNValue(testMonitorRoleARN),
				}),
				SourceAWS: fwtypes.NewListNestedObjectValueOfNull[associationSourceAWSModel](ctx),
			},
			want: &awstypes.ServiceConfigurationMemberAws{Value: awstypes.AWSConfiguration{
				AccountId:        aws.String("123456789012"),
				AccountType:      awstypes.MonitorAccountTypeMonitor,
				AssumableRoleArn: aws.String(testMonitorRoleARN),
			}},
		},
		"source aws with elevated role": {
			model: associationConfigurationModel{
				AgentSpace: fwtypes.NewListNestedObjectValueOfNull[associationAgentSpaceModel](ctx),
				AWS:        fwtypes.NewListNestedObjectValueOfNull[associationAWSModel](ctx),
				SourceAWS: fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &associationSourceAWSModel{
					AccountID:            types.StringValue("210987654321"),
					AccountType:          fwtypes.StringEnumValue(awstypes.SourceAccountTypeSource),
					AgentElevatedRoleARN: fwtypes.ARNValue(testElevatedRoleARN),
					AssumableRoleARN:     fwtypes.ARNValue(testSourceRoleARN),
				}),
			},
			want: &awstypes.ServiceConfigurationMemberSourceAws{Value: awstypes.SourceAwsConfiguration{
				AccountId:            aws.String("210987654321"),
				AccountType:          awstypes.SourceAccountTypeSource,
				AgentElevatedRoleArn: aws.String(testElevatedRoleARN),
				AssumableRoleArn:     aws.String(testSourceRoleARN),
			}},
		},
		"source aws with external id": {
			model: associationConfigurationModel{
				AgentSpace: fwtypes.NewListNestedObjectValueOfNull[associationAgentSpaceModel](ctx),
				AWS:        fwtypes.NewListNestedObjectValueOfNull[associationAWSModel](ctx),
				SourceAWS: fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &associationSourceAWSModel{
					AccountID:                  types.StringValue("210987654321"),
					AccountType:                fwtypes.StringEnumValue(awstypes.SourceAccountTypeSource),
					AgentElevatedRoleARN:       fwtypes.ARNNull(),
					AgentElevatedRoleARNStatus: fwtypes.StringEnumUnknown[awstypes.ValidationStatus](),
					AssumableRoleARN:           fwtypes.ARNValue(testSourceRoleARN),
					ExternalID:                 types.StringValue("external-id"),
				}),
			},
			want: &awstypes.ServiceConfigurationMemberSourceAws{Value: awstypes.SourceAwsConfiguration{
				AccountId:        aws.String("210987654321"),
				AccountType:      awstypes.SourceAccountTypeSource,
				AssumableRoleArn: aws.String(testSourceRoleARN),
				ExternalId:       aws.String("external-id"),
			}},
		},
		"no configuration": {
			model: associationConfigurationModel{
				AgentSpace: fwtypes.NewListNestedObjectValueOfNull[associationAgentSpaceModel](ctx),
				AWS:        fwtypes.NewListNestedObjectValueOfNull[associationAWSModel](ctx),
				SourceAWS:  fwtypes.NewListNestedObjectValueOfNull[associationSourceAWSModel](ctx),
			},
			wantErr: true,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, diags := tc.model.Expand(ctx)
			if diags.HasError() != tc.wantErr {
				t.Fatalf("Expand() error = %v, want error %t", diags, tc.wantErr)
			}
			if tc.wantErr {
				return
			}
			if diff := cmp.Diff(tc.want, got, ignoreUnexported); diff != "" {
				t.Errorf("Expand() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestAssociationConfigurationFlatten(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	cases := map[string]struct {
		input   awstypes.ServiceConfiguration
		want    associationConfigurationModel
		wantErr bool
	}{
		"agentspace": {
			input: &awstypes.ServiceConfigurationMemberAgentspace{Value: awstypes.AgentSpaceConfiguration{
				RelationshipType:    awstypes.AgentSpaceRelationshipTypeMember,
				TargetAgentSpaceArn: aws.String(testTargetAgentSpaceARN),
			}},
			want: associationConfigurationModel{
				AgentSpace: fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &associationAgentSpaceModel{
					RelationshipType:    fwtypes.StringEnumValue(awstypes.AgentSpaceRelationshipTypeMember),
					TargetAgentSpaceARN: types.StringValue(testTargetAgentSpaceARN),
				}),
				AWS:       fwtypes.NewListNestedObjectValueOfNull[associationAWSModel](ctx),
				SourceAWS: fwtypes.NewListNestedObjectValueOfNull[associationSourceAWSModel](ctx),
			},
		},
		"aws without elevated role": {
			input: &awstypes.ServiceConfigurationMemberAws{Value: awstypes.AWSConfiguration{
				AccountId:        aws.String("123456789012"),
				AccountType:      awstypes.MonitorAccountTypeMonitor,
				AssumableRoleArn: aws.String(testMonitorRoleARN),
			}},
			want: associationConfigurationModel{
				AgentSpace: fwtypes.NewListNestedObjectValueOfNull[associationAgentSpaceModel](ctx),
				AWS: fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &associationAWSModel{
					AccountID:            types.StringValue("123456789012"),
					AccountType:          fwtypes.StringEnumValue(awstypes.MonitorAccountTypeMonitor),
					AgentElevatedRoleARN: fwtypes.ARNNull(),
					AssumableRoleARN:     fwtypes.ARNValue(testMonitorRoleARN),
				}),
				SourceAWS: fwtypes.NewListNestedObjectValueOfNull[associationSourceAWSModel](ctx),
			},
		},
		"source aws": {
			input: &awstypes.ServiceConfigurationMemberSourceAws{Value: awstypes.SourceAwsConfiguration{
				AccountId:            aws.String("210987654321"),
				AccountType:          awstypes.SourceAccountTypeSource,
				AgentElevatedRoleArn: aws.String(testElevatedRoleARN),
				AssumableRoleArn:     aws.String(testSourceRoleARN),
			}},
			want: associationConfigurationModel{
				AgentSpace: fwtypes.NewListNestedObjectValueOfNull[associationAgentSpaceModel](ctx),
				AWS:        fwtypes.NewListNestedObjectValueOfNull[associationAWSModel](ctx),
				SourceAWS: fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &associationSourceAWSModel{
					AccountID:            types.StringValue("210987654321"),
					AccountType:          fwtypes.StringEnumValue(awstypes.SourceAccountTypeSource),
					AgentElevatedRoleARN: fwtypes.ARNValue(testElevatedRoleARN),
					AssumableRoleARN:     fwtypes.ARNValue(testSourceRoleARN),
				}),
			},
		},
		"aws with elevated role status": {
			input: &awstypes.ServiceConfigurationMemberAws{Value: awstypes.AWSConfiguration{
				AccountId:                  aws.String("123456789012"),
				AccountType:                awstypes.MonitorAccountTypeMonitor,
				AgentElevatedRoleArn:       aws.String(testElevatedRoleARN),
				AgentElevatedRoleArnStatus: awstypes.ValidationStatusPendingConfirmation,
				AssumableRoleArn:           aws.String(testMonitorRoleARN),
			}},
			want: associationConfigurationModel{
				AgentSpace: fwtypes.NewListNestedObjectValueOfNull[associationAgentSpaceModel](ctx),
				AWS: fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &associationAWSModel{
					AccountID:                  types.StringValue("123456789012"),
					AccountType:                fwtypes.StringEnumValue(awstypes.MonitorAccountTypeMonitor),
					AgentElevatedRoleARN:       fwtypes.ARNValue(testElevatedRoleARN),
					AgentElevatedRoleARNStatus: fwtypes.StringEnumValue(awstypes.ValidationStatusPendingConfirmation),
					AssumableRoleARN:           fwtypes.ARNValue(testMonitorRoleARN),
				}),
				SourceAWS: fwtypes.NewListNestedObjectValueOfNull[associationSourceAWSModel](ctx),
			},
		},
		"source aws with external id and elevated role status": {
			input: &awstypes.ServiceConfigurationMemberSourceAws{Value: awstypes.SourceAwsConfiguration{
				AccountId:                  aws.String("210987654321"),
				AccountType:                awstypes.SourceAccountTypeSource,
				AgentElevatedRoleArn:       aws.String(testElevatedRoleARN),
				AgentElevatedRoleArnStatus: awstypes.ValidationStatusValid,
				AssumableRoleArn:           aws.String(testSourceRoleARN),
				ExternalId:                 aws.String("external-id"),
			}},
			want: associationConfigurationModel{
				AgentSpace: fwtypes.NewListNestedObjectValueOfNull[associationAgentSpaceModel](ctx),
				AWS:        fwtypes.NewListNestedObjectValueOfNull[associationAWSModel](ctx),
				SourceAWS: fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &associationSourceAWSModel{
					AccountID:                  types.StringValue("210987654321"),
					AccountType:                fwtypes.StringEnumValue(awstypes.SourceAccountTypeSource),
					AgentElevatedRoleARN:       fwtypes.ARNValue(testElevatedRoleARN),
					AgentElevatedRoleARNStatus: fwtypes.StringEnumValue(awstypes.ValidationStatusValid),
					AssumableRoleARN:           fwtypes.ARNValue(testSourceRoleARN),
					ExternalID:                 types.StringValue("external-id"),
				}),
			},
		},
		"unsupported type": {
			input:   &awstypes.ServiceConfigurationMemberSlack{},
			wantErr: true,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var got associationConfigurationModel
			diags := got.Flatten(ctx, tc.input)
			if diags.HasError() != tc.wantErr {
				t.Fatalf("Flatten() error = %v, want error %t", diags, tc.wantErr)
			}
			if tc.wantErr {
				return
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("Flatten() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestAssociationConfigurationMatches(t *testing.T) {
	t.Parallel()

	agentSpace := func(arn string) awstypes.ServiceConfiguration {
		return &awstypes.ServiceConfigurationMemberAgentspace{Value: awstypes.AgentSpaceConfiguration{TargetAgentSpaceArn: aws.String(arn)}}
	}
	monitor := func(account string) awstypes.ServiceConfiguration {
		return &awstypes.ServiceConfigurationMemberAws{Value: awstypes.AWSConfiguration{AccountId: aws.String(account)}}
	}
	source := func(account string) awstypes.ServiceConfiguration {
		return &awstypes.ServiceConfigurationMemberSourceAws{Value: awstypes.SourceAwsConfiguration{AccountId: aws.String(account)}}
	}

	cases := map[string]struct {
		got, want awstypes.ServiceConfiguration
		expected  bool
	}{
		"same target agent space":     {got: agentSpace("a"), want: agentSpace("a"), expected: true},
		"other target agent space":    {got: agentSpace("a"), want: agentSpace("b")},
		"same monitor account":        {got: monitor("1"), want: monitor("1"), expected: true},
		"other monitor account":       {got: monitor("1"), want: monitor("2")},
		"same source account":         {got: source("1"), want: source("1"), expected: true},
		"other source account":        {got: source("1"), want: source("2")},
		"monitor and source account":  {got: monitor("1"), want: source("1")},
		"agentspace and monitor":      {got: agentSpace("a"), want: monitor("a")},
		"unsupported existing type":   {got: &awstypes.ServiceConfigurationMemberSlack{}, want: monitor("1")},
		"unsupported requested type":  {got: monitor("1"), want: &awstypes.ServiceConfigurationMemberSlack{}},
		"nil existing configuration":  {got: nil, want: monitor("1")},
		"nil requested configuration": {got: monitor("1"), want: nil},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if got := associationConfigurationMatches(tc.got, tc.want); got != tc.expected {
				t.Errorf("associationConfigurationMatches() = %t, want %t", got, tc.expected)
			}
		})
	}
}

func TestFindAssociationByConfiguration(t *testing.T) {
	t.Parallel()

	client := associationPages{
		{
			Associations: []awstypes.Association{
				{
					AssociationId: aws.String("other"),
					Configuration: &awstypes.ServiceConfigurationMemberAgentspace{
						Value: awstypes.AgentSpaceConfiguration{TargetAgentSpaceArn: aws.String(testTargetAgentSpaceARN + "-other")},
					},
				},
			},
			NextToken: aws.String("next"),
		},
		{
			Associations: []awstypes.Association{
				{
					AssociationId: aws.String("existing-constellation"),
					ServiceId:     aws.String("different-service"),
					Configuration: &awstypes.ServiceConfigurationMemberAgentspace{
						Value: awstypes.AgentSpaceConfiguration{
							TargetAgentSpaceArn: aws.String(testTargetAgentSpaceARN),
							RelationshipType:    awstypes.AgentSpaceRelationshipTypeDependency,
						},
					},
				},
				{
					AssociationId: aws.String("existing-monitor"),
					ServiceId:     aws.String("aws"),
					Configuration: &awstypes.ServiceConfigurationMemberAws{
						Value: awstypes.AWSConfiguration{AccountId: aws.String("123456789012")},
					},
				},
			},
		},
	}

	cases := map[string]struct {
		want   awstypes.ServiceConfiguration
		wantID string
	}{
		"constellation on the second page": {
			want:   &awstypes.ServiceConfigurationMemberAgentspace{Value: awstypes.AgentSpaceConfiguration{TargetAgentSpaceArn: aws.String(testTargetAgentSpaceARN)}},
			wantID: "existing-constellation",
		},
		"monitor account": {
			want:   &awstypes.ServiceConfigurationMemberAws{Value: awstypes.AWSConfiguration{AccountId: aws.String("123456789012")}},
			wantID: "existing-monitor",
		},
		"absent constellation": {
			want: &awstypes.ServiceConfigurationMemberAgentspace{Value: awstypes.AgentSpaceConfiguration{TargetAgentSpaceArn: aws.String(testTargetAgentSpaceARN + "-absent")}},
		},
		"absent source account": {
			want: &awstypes.ServiceConfigurationMemberSourceAws{Value: awstypes.SourceAwsConfiguration{AccountId: aws.String("123456789012")}},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := findAssociationByConfiguration(context.Background(), client, "source", tc.want)
			if err != nil {
				t.Fatal(err)
			}
			var gotID string
			if got != nil {
				gotID = aws.ToString(got.AssociationId)
			}
			if gotID != tc.wantID {
				t.Errorf("association ID = %q, want %q", gotID, tc.wantID)
			}
		})
	}
}

func TestAssociationImportID(t *testing.T) {
	t.Parallel()

	for _, id := range []string{"", "space", "space,", ",association", "space,association,extra"} {
		if _, _, err := (associationImportID{}).Parse(id); err == nil {
			t.Errorf("Parse(%q) unexpectedly succeeded", id)
		}
	}
	id, identity, err := (associationImportID{}).Parse("space,association")
	if err != nil {
		t.Fatal(err)
	}
	if id != "space,association" || identity["agent_space_id"] != "space" || identity["association_id"] != "association" {
		t.Errorf("unexpected import ID or identity: %q, %v", id, identity)
	}
}

type associationPages [2]devopsagent.ListAssociationsOutput

func (p associationPages) ListAssociations(_ context.Context, input *devopsagent.ListAssociationsInput, _ ...func(*devopsagent.Options)) (*devopsagent.ListAssociationsOutput, error) {
	if aws.ToString(input.NextToken) == "next" {
		return &p[1], nil
	}
	return &p[0], nil
}

func TestAssociationResourceModelAutoFlex(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	model := associationResourceModel{
		AgentSpaceID:  types.StringValue("space-1"),
		AssociationID: types.StringNull(),
		ServiceID:     types.StringValue("aws"),
		Status:        types.StringNull(),
		Configuration: fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &associationConfigurationModel{
			AgentSpace: fwtypes.NewListNestedObjectValueOfNull[associationAgentSpaceModel](ctx),
			AWS: fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &associationAWSModel{
				AccountID:            types.StringValue("123456789012"),
				AccountType:          fwtypes.StringEnumValue(awstypes.MonitorAccountTypeMonitor),
				AgentElevatedRoleARN: fwtypes.ARNNull(),
				AssumableRoleARN:     fwtypes.ARNValue(testMonitorRoleARN),
			}),
			SourceAWS: fwtypes.NewListNestedObjectValueOfNull[associationSourceAWSModel](ctx),
		}),
	}

	var input devopsagent.AssociateServiceInput
	if diags := flex.Expand(ctx, model, &input); diags.HasError() {
		t.Fatalf("Expand() error = %v", diags)
	}

	wantInput := devopsagent.AssociateServiceInput{
		AgentSpaceId: aws.String("space-1"),
		ServiceId:    aws.String("aws"),
		Configuration: &awstypes.ServiceConfigurationMemberAws{Value: awstypes.AWSConfiguration{
			AccountId:        aws.String("123456789012"),
			AccountType:      awstypes.MonitorAccountTypeMonitor,
			AssumableRoleArn: aws.String(testMonitorRoleARN),
		}},
	}
	if diff := cmp.Diff(wantInput, input, cmpopts.IgnoreUnexported(devopsagent.AssociateServiceInput{}), ignoreUnexported); diff != "" {
		t.Errorf("Expand() mismatch (-want +got):\n%s", diff)
	}

	association := awstypes.Association{
		AgentSpaceId:  aws.String("space-1"),
		AssociationId: aws.String("assoc-1"),
		ServiceId:     aws.String("aws"),
		Status:        awstypes.ValidationStatusValid,
		Configuration: input.Configuration,
	}

	var got associationResourceModel
	if diags := flex.Flatten(ctx, association, &got); diags.HasError() {
		t.Fatalf("Flatten() error = %v", diags)
	}

	if got.AssociationID.ValueString() != "assoc-1" || got.ServiceID.ValueString() != "aws" || got.Status.ValueString() != string(awstypes.ValidationStatusValid) {
		t.Errorf("Flatten() scalar attributes = %q, %q, %q", got.AssociationID.ValueString(), got.ServiceID.ValueString(), got.Status.ValueString())
	}
	if diff := cmp.Diff(model.Configuration, got.Configuration); diff != "" {
		t.Errorf("Flatten() configuration mismatch (-want +got):\n%s", diff)
	}
}

func TestKeepSourceAWSExternalID(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	model := func(externalID types.String) associationResourceModel {
		return associationResourceModel{
			Configuration: fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &associationConfigurationModel{
				AgentSpace: fwtypes.NewListNestedObjectValueOfNull[associationAgentSpaceModel](ctx),
				AWS:        fwtypes.NewListNestedObjectValueOfNull[associationAWSModel](ctx),
				SourceAWS: fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &associationSourceAWSModel{
					AccountID:        types.StringValue("210987654321"),
					AccountType:      fwtypes.StringEnumValue(awstypes.SourceAccountTypeSource),
					AssumableRoleARN: fwtypes.ARNValue(testSourceRoleARN),
					ExternalID:       externalID,
				}),
			}),
		}
	}
	awsModel := associationResourceModel{
		Configuration: fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &associationConfigurationModel{
			AgentSpace: fwtypes.NewListNestedObjectValueOfNull[associationAgentSpaceModel](ctx),
			AWS: fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &associationAWSModel{
				AccountID:        types.StringValue("123456789012"),
				AccountType:      fwtypes.StringEnumValue(awstypes.MonitorAccountTypeMonitor),
				AssumableRoleARN: fwtypes.ARNValue(testMonitorRoleARN),
			}),
			SourceAWS: fwtypes.NewListNestedObjectValueOfNull[associationSourceAWSModel](ctx),
		}),
	}

	cases := map[string]struct {
		prior associationResourceModel
		got   associationResourceModel
		want  associationResourceModel
	}{
		"service omits the external id": {
			prior: model(types.StringValue("configured")),
			got:   model(types.StringNull()),
			want:  model(types.StringValue("configured")),
		},
		"service returns the external id": {
			prior: model(types.StringValue("configured")),
			got:   model(types.StringValue("returned")),
			want:  model(types.StringValue("returned")),
		},
		"external id not configured": {
			prior: model(types.StringNull()),
			got:   model(types.StringNull()),
			want:  model(types.StringNull()),
		},
		"external id unknown in the plan": {
			prior: model(types.StringUnknown()),
			got:   model(types.StringNull()),
			want:  model(types.StringNull()),
		},
		"other configuration type": {
			prior: awsModel,
			got:   awsModel,
			want:  awsModel,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := tc.got
			if diags := keepSourceAWSExternalID(ctx, tc.prior, &got); diags.HasError() {
				t.Fatalf("keepSourceAWSExternalID() error = %v", diags)
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("keepSourceAWSExternalID() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

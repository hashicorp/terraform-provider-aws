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
	"github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
)

func TestAssociationConfiguration(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	want := &awstypes.ServiceConfigurationMemberAgentspace{Value: awstypes.AgentSpaceConfiguration{
		RelationshipType:    awstypes.AgentSpaceRelationshipTypeLead,
		TargetAgentSpaceArn: aws.String("arn:aws:aidevops:us-east-1:123456789012:agentspace/target"),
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
	if diff := cmp.Diff(input.Configuration, awstypes.ServiceConfiguration(want), cmpopts.IgnoreUnexported(awstypes.ServiceConfigurationMemberAgentspace{}, awstypes.AgentSpaceConfiguration{})); diff != "" {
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
		"other service type": {Configuration: &awstypes.ServiceConfigurationMemberAws{}},
	} {
		var model associationResourceModel
		if diags := model.flatten(context.Background(), association); !diags.HasError() {
			t.Errorf("%s: expected an error", name)
		}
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

func TestAssociationExistingTarget(t *testing.T) {
	t.Parallel()

	const target = "arn:aws:aidevops:us-east-1:123456789012:agentspace/target"
	client := associationPages{
		{
			Associations: []awstypes.Association{
				{
					AssociationId: aws.String("other"),
					Configuration: &awstypes.ServiceConfigurationMemberAgentspace{
						Value: awstypes.AgentSpaceConfiguration{TargetAgentSpaceArn: aws.String(target + "-other")},
					},
				},
			},
			NextToken: aws.String("next"),
		},
		{
			Associations: []awstypes.Association{
				{
					AssociationId: aws.String("existing"),
					ServiceId:     aws.String("different-service"),
					Configuration: &awstypes.ServiceConfigurationMemberAgentspace{
						Value: awstypes.AgentSpaceConfiguration{
							TargetAgentSpaceArn: aws.String(target),
							RelationshipType:    awstypes.AgentSpaceRelationshipTypeDependency,
						},
					},
				},
			},
		},
	}

	existing, err := findAssociationByTargetARN(context.Background(), client, "source", target)
	if err != nil {
		t.Fatal(err)
	}
	if existing == nil || aws.ToString(existing.AssociationId) != "existing" {
		t.Fatalf("got %v, want the existing association on the second page", existing)
	}

	existing, err = findAssociationByTargetARN(context.Background(), client, "source", target+"-absent")
	if err != nil || existing != nil {
		t.Fatalf("got %v, %v, want no matching association", existing, err)
	}
}

type associationPages [2]devopsagent.ListAssociationsOutput

func (p associationPages) ListAssociations(_ context.Context, input *devopsagent.ListAssociationsInput, _ ...func(*devopsagent.Options)) (*devopsagent.ListAssociationsOutput, error) {
	if aws.ToString(input.NextToken) == "next" {
		return &p[1], nil
	}
	return &p[0], nil
}

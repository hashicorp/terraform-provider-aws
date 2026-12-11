// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package devopsagent

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/devopsagent"
	awstypes "github.com/aws/aws-sdk-go-v2/service/devopsagent/types"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestAssociationAgentSpaceConfiguration(t *testing.T) {
	const target = "arn:aws:aidevops:us-east-1:123456789012:agentspace/target"
	model := associationResourceModel{
		TargetAgentSpaceARN: types.StringValue(target),
		RelationshipType:    types.StringValue("lead"),
	}
	configuration := model.configuration()
	if got := aws.ToString(configuration.Value.TargetAgentSpaceArn); got != target {
		t.Errorf("target Agent Space ARN = %q, want %q", got, target)
	}
	if got := configuration.Value.RelationshipType; got != awstypes.AgentSpaceRelationshipTypeLead {
		t.Errorf("relationship type = %q, want lead", got)
	}
}

func TestAssociationImportID(t *testing.T) {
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

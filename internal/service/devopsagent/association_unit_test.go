// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package devopsagent

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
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

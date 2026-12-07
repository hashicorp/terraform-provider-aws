// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package securityagent_test

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/securityagent"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
)

// Only one Security Agent application can exist per Region, and an application's default KMS key is
// inherited by every new agent space in the account. Application and agent space tests therefore run serially.
func TestAccSecurityAgent_serial(t *testing.T) {
	t.Parallel()

	testCases := map[string]map[string]func(t *testing.T){
		"AgentSpace": {
			"awsResources":        testAccAgentSpace_awsResources,
			acctest.CtBasic:       testAccAgentSpace_basic,
			"codeReviewSettings":  testAccAgentSpace_codeReviewSettings,
			acctest.CtDisappears:  testAccAgentSpace_disappears,
			"identity":            testAccSecurityAgentAgentSpace_identitySerial,
			"kmsKeyID":            testAccAgentSpace_kmsKeyID,
			"list":                testAccAgentSpace_list,
			"listIncludeResource": testAccAgentSpace_listIncludeResource,
			"listRegionOverride":  testAccAgentSpace_listRegionOverride,
			"tags":                testAccSecurityAgentAgentSpace_tagsSerial,
			"targetDomainIDs":     testAccAgentSpace_targetDomainIDs,
			"update":              testAccAgentSpace_update,
		},
		"Application": {
			acctest.CtBasic:       testAccApplication_basic,
			acctest.CtDisappears:  testAccApplication_disappears,
			"idcConfiguration":    testAccApplication_idcConfiguration,
			"identity":            testAccSecurityAgentApplication_identitySerial,
			"list":                testAccApplication_list,
			"listIncludeResource": testAccApplication_listIncludeResource,
			"listRegionOverride":  testAccApplication_listRegionOverride,
			"tags":                testAccSecurityAgentApplication_tagsSerial,
			"update":              testAccApplication_update,
		},
	}

	acctest.RunSerialTests2Levels(t, testCases, 0)
}

func testAccPreCheck(ctx context.Context, t *testing.T) {
	acctest.PreCheck(ctx, t)

	conn := acctest.ProviderMeta(ctx, t).SecurityAgentClient(ctx)

	input := securityagent.ListAgentSpacesInput{}

	_, err := conn.ListAgentSpaces(ctx, &input)

	if acctest.PreCheckSkipError(err) {
		t.Skipf("skipping acceptance testing: %s", err)
	}

	if err != nil {
		t.Fatalf("unexpected PreCheck error: %s", err)
	}
}

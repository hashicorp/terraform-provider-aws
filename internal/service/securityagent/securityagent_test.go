// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package securityagent_test

import (
	"testing"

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
			"description":         testAccAgentSpace_description,
			acctest.CtDisappears:  testAccAgentSpace_disappears,
			"identity":            testAccSecurityAgentAgentSpace_identitySerial,
			"kmsKeyID":            testAccAgentSpace_kmsKeyID,
			"list":                testAccAgentSpace_list,
			"listIncludeResource": testAccAgentSpace_listIncludeResource,
			"listRegionOverride":  testAccAgentSpace_listRegionOverride,
			"name":                testAccAgentSpace_name,
			"tags":                testAccSecurityAgentAgentSpace_tagsSerial,
			"targetDomainIDs":     testAccAgentSpace_targetDomainIDs,
		},
		"Application": {
			acctest.CtBasic:       testAccApplication_basic,
			acctest.CtDisappears:  testAccApplication_disappears,
			"idcConfiguration":    testAccApplication_idcConfiguration,
			"defaultKMSKeyID":     testAccApplication_defaultKMSKeyID,
			"identity":            testAccSecurityAgentApplication_identitySerial,
			"list":                testAccApplication_list,
			"listIncludeResource": testAccApplication_listIncludeResource,
			"listRegionOverride":  testAccApplication_listRegionOverride,
			"roleARN":             testAccApplication_roleARN,
			"tags":                testAccSecurityAgentApplication_tagsSerial,
		},
	}

	acctest.RunSerialTests2Levels(t, testCases, 0)
}

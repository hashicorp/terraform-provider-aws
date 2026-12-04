// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package securityagent_test

import (
	"testing"

	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
)

// Only one Security Agent application can exist per account, so application tests must run serially.
func TestAccSecurityAgent_serial(t *testing.T) {
	t.Parallel()

	testCases := map[string]map[string]func(t *testing.T){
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

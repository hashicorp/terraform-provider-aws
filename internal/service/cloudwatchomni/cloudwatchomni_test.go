// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cloudwatchomni_test

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatchomni"
	awstypes "github.com/aws/aws-sdk-go-v2/service/cloudwatchomni/types"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
)

// Tests are serialized because an account can have at most one CloudWatch Omni domain.
func TestAccCloudWatchOmni_serial(t *testing.T) {
	t.Parallel()

	testCases := map[string]map[string]func(t *testing.T){
		"AccessGrant": {
			acctest.CtBasic:          testAccAccessGrant_basic,
			acctest.CtDisappears:     testAccAccessGrant_disappears,
			acctest.CtName:           testAccAccessGrant_name,
			"permission":             testAccAccessGrant_permission,
			"principal":              testAccAccessGrant_principal,
			"principalAccessProfile": testAccAccessGrant_principalAccessProfile,
			"scopedAction":           testAccAccessGrant_scopedAction,
			"validation":             testAccAccessGrant_validation,
			"tags":                   testAccCloudWatchOmniAccessGrant_tagsSerial,
			"Identity":               testAccCloudWatchOmniAccessGrant_identitySerial,
			"List_basic":             testAccAccessGrant_List_basic,
			"List_includeResource":   testAccAccessGrant_List_includeResource,
			"List_regionOverride":    testAccAccessGrant_List_regionOverride,
		},
		"AccessProfile": {
			acctest.CtBasic:        testAccAccessProfile_basic,
			acctest.CtDisappears:   testAccAccessProfile_disappears,
			acctest.CtName:         testAccAccessProfile_name,
			"description":          testAccAccessProfile_description,
			"Identity":             testAccCloudWatchOmniAccessProfile_identitySerial,
			"List_basic":           testAccAccessProfile_List_basic,
			"List_includeResource": testAccAccessProfile_List_includeResource,
			"List_regionOverride":  testAccAccessProfile_List_regionOverride,
		},
		"Alert": {
			acctest.CtBasic:        testAccAlert_basic,
			acctest.CtDisappears:   testAccAlert_disappears,
			"disappearsSpace":      testAccAlert_disappearsSpace,
			"update":               testAccAlert_update,
			"sloRule":              testAccAlert_sloRule,
			"sloRuleSwitch":        testAccAlert_sloRuleSwitch,
			"validation":           testAccAlert_validation,
			"Identity":             testAccCloudWatchOmniAlert_identitySerial,
			"tags":                 testAccCloudWatchOmniAlert_tagsSerial,
			"List_basic":           testAccAlert_List_basic,
			"List_includeResource": testAccAlert_List_includeResource,
			"List_regionOverride":  testAccAlert_List_regionOverride,
		},
		"Dashboard": {
			acctest.CtBasic:        testAccDashboard_basic,
			acctest.CtDisappears:   testAccDashboard_disappears,
			"disappearsSpace":      testAccDashboard_disappearsSpace,
			"update":               testAccDashboard_update,
			"Identity":             testAccCloudWatchOmniDashboard_identitySerial,
			"tags":                 testAccCloudWatchOmniDashboard_tagsSerial,
			"List_basic":           testAccDashboard_List_basic,
			"List_includeResource": testAccDashboard_List_includeResource,
			"List_regionOverride":  testAccDashboard_List_regionOverride,
		},
		"Domain": {
			acctest.CtBasic:        testAccDomain_basic,
			acctest.CtDisappears:   testAccDomain_disappears,
			acctest.CtName:         testAccDomain_name,
			"identityCenter":       testAccDomain_identityCenter,
			"Identity":             testAccCloudWatchOmniDomain_identitySerial,
			"List_basic":           testAccDomain_List_basic,
			"List_includeResource": testAccDomain_List_includeResource,
			"List_regionOverride":  testAccDomain_List_regionOverride,
		},
		"OrganizationAccessGrant": {
			acctest.CtBasic:        testAccOrganizationAccessGrant_basic,
			acctest.CtDisappears:   testAccOrganizationAccessGrant_disappears,
			acctest.CtName:         testAccOrganizationAccessGrant_name,
			"principal":            testAccOrganizationAccessGrant_principal,
			"tags":                 testAccCloudWatchOmniOrganizationAccessGrant_tagsSerial,
			"Identity":             testAccCloudWatchOmniOrganizationAccessGrant_identitySerial,
			"List_basic":           testAccOrganizationAccessGrant_List_basic,
			"List_includeResource": testAccOrganizationAccessGrant_List_includeResource,
			"List_regionOverride":  testAccOrganizationAccessGrant_List_regionOverride,
			"List_crossRegion":     testAccOrganizationAccessGrant_List_crossRegion,
		},
		"OrganizationDomain": {
			acctest.CtBasic:        testAccOrganizationDomain_basic,
			acctest.CtDisappears:   testAccOrganizationDomain_disappears,
			acctest.CtName:         testAccOrganizationDomain_name,
			"domainAccessRoleARN":  testAccOrganizationDomain_domainAccessRoleARN,
			"identityCenter":       testAccOrganizationDomain_identityCenter,
			"tags":                 testAccCloudWatchOmniOrganizationDomain_tagsSerial,
			"Identity":             testAccCloudWatchOmniOrganizationDomain_identitySerial,
			"List_basic":           testAccOrganizationDomain_List_basic,
			"List_includeResource": testAccOrganizationDomain_List_includeResource,
			"List_regionOverride":  testAccOrganizationDomain_List_regionOverride,
		},
		"SLO": {
			acctest.CtBasic:      testAccSLO_basic,
			acctest.CtDisappears: testAccSLO_disappears,
			"update":             testAccSLO_update,
			"updateDefaults":     testAccSLO_updateDefaults,
			"Identity":           testAccCloudWatchOmniSLO_identitySerial,
			"tags":               testAccCloudWatchOmniSLO_tagsSerial,
		},
		"Space": {
			acctest.CtBasic:               testAccSpace_basic,
			acctest.CtDisappears:          testAccSpace_disappears,
			"agentCore":                   testAccSpace_agentCore,
			acctest.CtName:                testAccSpace_name,
			"encryption.AWS_OWNED":        testAccSpace_encryptionCreateAWS_OWNED,
			"encryption.CUSTOMER_MANAGED": testAccSpace_encryptionCreateCUSTOMER_MANAGED,
			"Identity":                    testAccCloudWatchOmniSpace_identitySerial,
			"List_basic":                  testAccSpace_List_basic,
			"List_includeResource":        testAccSpace_List_includeResource,
			"List_regionOverride":         testAccSpace_List_regionOverride,
		},
	}

	acctest.RunSerialTests2Levels(t, testCases, 0)
}

func testAccPreCheck(ctx context.Context, t *testing.T) {
	conn := acctest.ProviderMeta(ctx, t).CloudWatchOmniClient(ctx)

	// ListDomains keeps returning a deleted domain for a while after GetDomain reports it gone,
	// so wait for domains left by previous tests to disappear before giving up.
	const (
		leftoverDomainTimeout = 5 * time.Minute
		pollInterval          = 15 * time.Second
	)
	deadline := time.Now().Add(leftoverDomainTimeout)
	for {
		var input cloudwatchomni.ListDomainsInput
		out, err := conn.ListDomains(ctx, &input)

		if acctest.PreCheckSkipError(err) {
			t.Skipf("skipping acceptance testing: %s", err)
		}
		if err != nil {
			t.Fatalf("unexpected PreCheck error: %s", err)
		}

		if len(out.Items) == 0 {
			return
		}

		// Creating a domain fails if the account already has one.
		leftover := !slices.ContainsFunc(out.Items, func(v awstypes.DomainSummary) bool {
			return !strings.HasPrefix(aws.ToString(v.Name), acctest.ResourcePrefix)
		})
		if !leftover || time.Now().After(deadline) {
			t.Skip("skipping acceptance testing: account already has a CloudWatch Omni domain")
		}

		time.Sleep(pollInterval)
	}
}

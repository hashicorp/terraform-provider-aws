// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package agentregistry

import (
	"testing"
)

func TestValidateRegistryRecordIdentifiers(t *testing.T) {
	t.Parallel()

	const (
		ownerAccountID = "111122223333"
		otherAccountID = "444455556666"
	)

	for name, testCase := range map[string]struct {
		registryID      string
		recordID        string
		callerAccountID string
		wantError       bool
	}{
		"IDs":                                      {registryID: "reg123", recordID: "rec456", callerAccountID: ownerAccountID},
		"registry ARN and record ID":               {registryID: testARN(ownerAccountID, "registry/reg123"), recordID: "rec456", callerAccountID: otherAccountID},
		"registry ID and record ARN":               {registryID: "reg123", recordID: testRecordARN, callerAccountID: ownerAccountID},
		"registry ARN and record ARN":              {registryID: testARN(ownerAccountID, "registry/reg123"), recordID: testRecordARN, callerAccountID: otherAccountID},
		"record ARN in another registry":           {registryID: "reg999", recordID: testRecordARN, callerAccountID: ownerAccountID, wantError: true},
		"record ARN in another registry ARN":       {registryID: testARN(ownerAccountID, "registry/reg999"), recordID: testRecordARN, callerAccountID: ownerAccountID, wantError: true},
		"record ARN in another account's registry": {registryID: testARN(otherAccountID, "registry/reg123"), recordID: testRecordARN, callerAccountID: otherAccountID, wantError: true},
		"shared record with registry ID":           {registryID: "reg123", recordID: testRecordARN, callerAccountID: otherAccountID, wantError: true},
		"malformed record ARN":                     {registryID: "reg123", recordID: testARN(ownerAccountID, "registry/reg123"), callerAccountID: ownerAccountID, wantError: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			diags := validateRegistryRecordIdentifiers(testCase.registryID, testCase.recordID, testCase.callerAccountID)
			if got := diags.HasError(); got != testCase.wantError {
				t.Errorf("HasError() = %t, want %t: %v", got, testCase.wantError, diags)
			}
		})
	}
}

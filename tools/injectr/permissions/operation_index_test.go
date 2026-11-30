// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package permissions

import (
	"testing"

	"github.com/hashicorp/terraform-provider-aws/tools/injectr/serviceref"
)

// TestBoto3ClientAliasesExist catches aliases made stale by service reference
// data changes.
func TestBoto3ClientAliasesExist(t *testing.T) {
	t.Parallel()
	skipWithoutRealData(t)

	refs, err := serviceref.LoadServiceRefs(realServiceDataDir)
	if err != nil {
		t.Fatal(err)
	}
	idx := NewOperationIndex(refs)

	for goSDKPackage, alias := range boto3ClientAliases {
		if _, ok := idx.clients[normalizeClient(alias)]; !ok {
			t.Errorf("alias %s -> %s: no operations for client %q", goSDKPackage, alias, alias)
		}
	}
}

func BenchmarkNewOperationIndex(b *testing.B) {
	skipWithoutRealData(b)

	refs, err := serviceref.LoadServiceRefs(realServiceDataDir)
	if err != nil {
		b.Fatal(err)
	}

	for b.Loop() {
		NewOperationIndex(refs)
	}
}

// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package sdkv2

import (
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestSchemaOnFirstUse(t *testing.T) { //nolint:paralleltest // readingEverySchema is process-wide
	var builds int
	f := schemaOnFirstUse(func() map[string]*schema.Schema {
		builds++
		return map[string]*schema.Schema{}
	})
	call := func(wantBuilds int) uintptr {
		t.Helper()

		s := f()
		if builds != wantBuilds {
			t.Errorf("builds = %d, want %d", builds, wantBuilds)
		}

		return reflect.ValueOf(s).Pointer()
	}

	done := readingEverySchema()
	call(1)
	call(2) // Not kept while every schema is being read.
	done()

	kept := call(3)
	if call(3) != kept {
		t.Error("schema was not kept after first use")
	}

	done = readingEverySchema()
	defer done()

	if call(3) != kept {
		t.Error("kept schema was not returned while every schema is being read")
	}
}

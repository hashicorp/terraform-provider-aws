// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package sdkv2

import (
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestSchemaOnFirstUse(t *testing.T) {
	t.Parallel()

	p := &sdkProvider{}

	var builds int
	f := p.schemaOnFirstUse(func() map[string]*schema.Schema {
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

	done := p.readingEverySchema()
	call(1)
	call(2) // Not kept while every schema is being read.
	done()

	kept := call(3)
	if call(3) != kept {
		t.Error("schema was not kept after first use")
	}

	done = p.readingEverySchema()
	defer done()

	if call(3) != kept {
		t.Error("kept schema was not returned while every schema is being read")
	}
}

func TestSchemaOnFirstUse_providerIsolation(t *testing.T) {
	t.Parallel()

	p1, p2 := &sdkProvider{}, &sdkProvider{}

	done := p1.readingEverySchema()
	defer done()

	var builds int
	f := p2.schemaOnFirstUse(func() map[string]*schema.Schema {
		builds++
		return map[string]*schema.Schema{}
	})

	f()
	f()

	if builds != 1 {
		t.Errorf("builds = %d, want 1", builds)
	}
}

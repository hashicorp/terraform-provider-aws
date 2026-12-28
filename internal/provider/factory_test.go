// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package provider_test

import (
	"context"
	"reflect"
	"runtime"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-aws/internal/provider"
)

func TestProtoV5ProviderServerFactory_schemaKeptOnFirstUse(t *testing.T) { //nolint:paralleltest // counts allocations
	ctx := t.Context()

	factory, p, err := provider.ProtoV5ProviderServerFactory(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := factory().GetProviderSchema(ctx, &tfprotov5.GetProviderSchemaRequest{}); err != nil {
		t.Fatal(err)
	}

	for name, r := range map[string]*schema.Resource{
		"resource":    p.ResourcesMap["aws_vpc"],
		"data source": p.DataSourcesMap["aws_vpc"],
	} {
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		first := r.SchemaMap()
		runtime.ReadMemStats(&after)

		// Building the schema takes far more allocations than this, returning a kept one takes none.
		if n := after.Mallocs - before.Mallocs; n < 10 {
			t.Errorf("%s: schema was kept during the full schema read (%d allocations on first use)", name, n)
		}
		if reflect.ValueOf(first).Pointer() != reflect.ValueOf(r.SchemaMap()).Pointer() {
			t.Errorf("%s: schema was not kept after first use", name)
		}
	}
}

// To run this benchmark:
// go test -bench=BenchmarkProtoV5ProviderServerFactory -benchtime 1x -benchmem -run=^$ -v ./internal/provider
func BenchmarkProtoV5ProviderServerFactory(b *testing.B) {
	_, p, err := provider.ProtoV5ProviderServerFactory(context.Background())

	if err != nil {
		b.Fatal(err)
	}

	if b.N == 1 {
		b.Logf("%d resources, %d data sources", len(p.ResourcesMap), len(p.DataSourcesMap))
	}
}

// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package provider_test

import (
	"context"
	"reflect"
	"runtime"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-aws/internal/provider"
	"github.com/hashicorp/terraform-provider-aws/names"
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

// Run with -race: kept schemas are shared by all callers, so nothing may write to one after it is built.
func TestProtoV5ProviderServerFactory_schemaConcurrentUse(t *testing.T) {
	t.Parallel()

	ctx := t.Context()

	factory, p, err := provider.ProtoV5ProviderServerFactory(ctx)
	if err != nil {
		t.Fatal(err)
	}
	server := factory()

	for _, m := range []map[string]*schema.Resource{p.ResourcesMap, p.DataSourcesMap} {
		for _, r := range m {
			_ = r.SchemaMap()
		}
	}

	var wg sync.WaitGroup
	wg.Go(func() {
		if _, err := server.GetProviderSchema(ctx, &tfprotov5.GetProviderSchemaRequest{}); err != nil {
			t.Error(err)
		}
	})
	for range 4 {
		wg.Go(func() {
			for _, m := range []map[string]*schema.Resource{p.ResourcesMap, p.DataSourcesMap} {
				for _, r := range m {
					_ = r.SchemaMap()[names.AttrRegion]
				}
			}
		})
	}
	wg.Wait()
}

// BenchmarkProviderResourceRequests measures requests Terraform repeats for each resource instance,
// where a kept schema saves rebuilding it. Compare branches with benchstat:
//
//	go test -bench=BenchmarkProviderResourceRequests -benchmem -count=6 -run=^$ ./internal/provider
func BenchmarkProviderResourceRequests(b *testing.B) {
	ctx := b.Context()

	factory, _, err := provider.ProtoV5ProviderServerFactory(ctx)
	if err != nil {
		b.Fatal(err)
	}
	server := factory()

	schemas, err := server.GetProviderSchema(ctx, &tfprotov5.GetProviderSchemaRequest{})
	if err != nil {
		b.Fatal(err)
	}

	checkResponse := func(b *testing.B, diags []*tfprotov5.Diagnostic, err error) {
		b.Helper()

		if err != nil {
			b.Fatal(err)
		}
		for _, d := range diags {
			if d.Severity == tfprotov5.DiagnosticSeverityError {
				b.Fatalf("%s: %s", d.Summary, d.Detail)
			}
		}
	}

	for _, tc := range []struct {
		typeName  string
		arguments map[string]string
	}{
		{typeName: "aws_instance", arguments: map[string]string{"ami": "ami-12345678", names.AttrInstanceType: "t3.micro"}},
		{typeName: "aws_lambda_function", arguments: map[string]string{"filename": "test.zip", "function_name": "test", names.AttrRole: "arn:aws:iam::123456789012:role/test"}},
		{typeName: "aws_s3_bucket"},
		{typeName: "aws_vpc"},
	} {
		s := schemas.ResourceSchemas[tc.typeName]
		config := minimalConfig(b, s, tc.arguments)

		b.Run("Validate/"+tc.typeName, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				resp, err := server.ValidateResourceTypeConfig(ctx, &tfprotov5.ValidateResourceTypeConfigRequest{
					TypeName: tc.typeName,
					Config:   config,
				})
				checkResponse(b, resp.Diagnostics, err)
			}
		})
		b.Run("UpgradeState/"+tc.typeName, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				resp, err := server.UpgradeResourceState(ctx, &tfprotov5.UpgradeResourceStateRequest{
					TypeName: tc.typeName,
					Version:  s.Version,
					RawState: &tfprotov5.RawState{JSON: []byte(`{"id":"test"}`)},
				})
				checkResponse(b, resp.Diagnostics, err)
			}
		})
	}
}

// minimalConfig returns a configuration with no blocks and only the given string arguments set.
func minimalConfig(tb testing.TB, s *tfprotov5.Schema, arguments map[string]string) *tfprotov5.DynamicValue {
	tb.Helper()

	typ, ok := s.ValueType().(tftypes.Object)
	if !ok {
		tb.Fatalf("unexpected schema type: %s", s.ValueType())
	}

	values := make(map[string]tftypes.Value, len(typ.AttributeTypes))
	for name, t := range typ.AttributeTypes {
		values[name] = tftypes.NewValue(t, nil)
	}
	for _, block := range s.Block.BlockTypes {
		if t := typ.AttributeTypes[block.TypeName]; block.Nesting != tfprotov5.SchemaNestedBlockNestingModeSingle {
			values[block.TypeName] = tftypes.NewValue(t, []tftypes.Value{})
		}
	}
	for name, v := range arguments {
		values[name] = tftypes.NewValue(tftypes.String, v)
	}

	config, err := tfprotov5.NewDynamicValue(typ, tftypes.NewValue(typ, values))
	if err != nil {
		tb.Fatal(err)
	}

	return &config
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

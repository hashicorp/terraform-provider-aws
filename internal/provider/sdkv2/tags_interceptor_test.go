// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package sdkv2

import (
	"context"
	"errors"
	"testing"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/go-cty/cty/msgpack"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	inttypes "github.com/hashicorp/terraform-provider-aws/internal/types"
	"github.com/hashicorp/terraform-provider-aws/internal/types/option"
	"github.com/hashicorp/terraform-provider-aws/names"
)

type mockService struct{}

var (
	_ tftags.ServiceTagLister  = &mockService{}
	_ tftags.ServiceTagUpdater = &mockService{}
)

func (t *mockService) FrameworkDataSources(ctx context.Context) []*inttypes.ServicePackageFrameworkDataSource {
	return []*inttypes.ServicePackageFrameworkDataSource{}
}

func (t *mockService) FrameworkResources(ctx context.Context) []*inttypes.ServicePackageFrameworkResource {
	return []*inttypes.ServicePackageFrameworkResource{}
}

func (t *mockService) SDKDataSources(ctx context.Context) []*inttypes.ServicePackageSDKDataSource {
	return []*inttypes.ServicePackageSDKDataSource{}
}

func (t *mockService) SDKResources(ctx context.Context) []*inttypes.ServicePackageSDKResource {
	return []*inttypes.ServicePackageSDKResource{}
}

func (t *mockService) ServicePackageName() string {
	return "TestService"
}

func (t *mockService) ListTags(ctx context.Context, meta any, identifier string) error {
	tags := tftags.New(ctx, map[string]string{
		"tag1": "value1",
	})
	if inContext, ok := tftags.FromContext(ctx); ok {
		inContext.TagsOut = option.Some(tags)
	}

	return errors.New("test error")
}

func (t *mockService) UpdateTags(context.Context, any, string, any, any) error {
	return nil
}

func TestTagsResourceInterceptor(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	var interceptors interceptorInvocations
	sp := inttypes.ResourceTagsAttribute("id")
	tags := resourceTransparentTagging(sp)
	interceptors = append(interceptors, interceptorInvocation{
		when:        Finally,
		why:         Update,
		interceptor: tags,
	})

	conn := &conns.AWSClient{}
	conn.SetServicePackages(ctx, map[string]conns.ServicePackage{
		"Test": &mockService{},
	})
	conns.SetDefaultTagsConfig(conn, expandDefaultTags(ctx, map[string]any{
		"tag": "",
	}))
	conns.SetIgnoreTagsConfig(conn, expandIgnoreTags(ctx, map[string]any{
		"tag2": "tag",
	}))

	bootstrapContext := func(ctx context.Context, meta any) context.Context {
		ctx = conns.NewResourceContext(ctx, "Test", "test", "aws_test", "")
		if v, ok := meta.(*conns.AWSClient); ok {
			ctx = tftags.NewContext(ctx, v.DefaultTagsConfig(ctx), v.IgnoreTagsConfig(ctx), v.TagPolicyConfig(ctx))
		}

		return ctx
	}

	ctx = bootstrapContext(ctx, conn)
	d := &resourceData{}

	for _, v := range interceptors {
		opts := crudInterceptorOptions{
			c:    conn,
			d:    d,
			when: v.when,
			why:  v.why,
		}
		diags := v.interceptor.(crudInterceptor).run(ctx, opts)
		if got, want := len(diags), 1; got != want {
			t.Errorf("length of diags = %v, want %v", got, want)
		}
	}
}

type resourceData struct{}

func (d *resourceData) GetRawConfig() cty.Value {
	return cty.ObjectVal(map[string]cty.Value{
		"tags": cty.MapVal(map[string]cty.Value{
			"tag1": cty.StringVal("value1"),
		}),
	})
}

func (d *resourceData) GetRawPlan() cty.Value {
	return cty.ObjectVal(map[string]cty.Value{
		// `tags` is set from the user's configuration, while `tags_all` is
		// computed (unknown) in the plan when, for example, an empty string
		// tag value forces tags_all to be re-computed.
		"tags": cty.MapVal(map[string]cty.Value{
			"tag1": cty.StringVal("value1"),
		}),
		"tags_all": cty.MapVal(map[string]cty.Value{
			"tag1": cty.UnknownVal(cty.String),
		}),
	})
}

func (d *resourceData) GetRawState() cty.Value {
	return cty.Value{}
}

func (d *resourceData) Get(key string) any {
	return nil
}

func (d *resourceData) GetOk(key string) (any, bool) {
	return nil, false
}

func (d *resourceData) Id() string {
	return "id"
}

func (d *resourceData) Set(string, any) error {
	return nil
}

func (d *resourceData) GetChange(key string) (any, any) {
	return nil, nil
}

func (d *resourceData) HasChange(key string) bool {
	return false
}

func (d *resourceData) HasChanges(keys ...string) bool {
	return false
}

func (d *resourceData) Identity() (*schema.IdentityData, error) {
	return nil, nil
}

func TestSetTagsAll(t *testing.T) {
	t.Parallel()

	schemas := []struct {
		name   string
		schema func() *schema.Schema
	}{
		{
			name:   "optional_computed",
			schema: tftags.TagsSchemaOptionalComputedWarnShouldBeComputedOnly,
		},
		{
			name:   "computed_only",
			schema: tftags.TagsSchemaComputedOnly,
		},
	}

	testCases := []struct {
		name           string
		priorTagsAll   map[string]string
		newDefaultTags map[string]any
		wantTagsAll    cty.Value
	}{
		{
			name:           "remove all default tags clears tags_all without refresh",
			priorTagsAll:   map[string]string{"env": "prod"},
			newDefaultTags: nil,
			wantTagsAll:    cty.MapValEmpty(cty.String),
		},
		{
			name:           "remove all empty-string default tags clears tags_all without refresh",
			priorTagsAll:   map[string]string{"env": ""},
			newDefaultTags: nil,
			wantTagsAll:    cty.MapValEmpty(cty.String),
		},
		{
			name:           "update default tag updates tags_all without refresh",
			priorTagsAll:   map[string]string{"env": "prod"},
			newDefaultTags: map[string]any{"env": "staging"},
			wantTagsAll:    cty.MapVal(map[string]cty.Value{"env": cty.StringVal("staging")}),
		},
		{
			name:           "untagged resource stays no-op without spurious diff",
			priorTagsAll:   map[string]string{},
			newDefaultTags: nil,
			wantTagsAll:    cty.MapValEmpty(cty.String),
		},
	}

	for _, sc := range schemas {
		for _, tc := range testCases {
			t.Run(sc.name+"/"+tc.name, func(t *testing.T) {
				t.Parallel()

				ctx := t.Context()
				conn := &conns.AWSClient{}
				if tc.newDefaultTags != nil {
					conns.SetDefaultTagsConfig(conn, expandDefaultTags(ctx, map[string]any{
						names.AttrTags: tc.newDefaultTags,
					}))
				}

				r := &schema.Resource{
					Schema: map[string]*schema.Schema{
						names.AttrTags:    tftags.TagsSchema(),
						names.AttrTagsAll: sc.schema(),
					},
					CustomizeDiff: func(ctx context.Context, d *schema.ResourceDiff, meta any) error {
						return setTagsAll().run(ctx, customizeDiffInterceptorOptions{
							c:    meta.(*conns.AWSClient),
							d:    d,
							when: Before,
							why:  CustomizeDiff,
						})
					},
				}
				p := &schema.Provider{
					ResourcesMap: map[string]*schema.Resource{
						"aws_test_tags": r,
					},
				}
				p.SetMeta(conn)

				impliedType := r.CoreConfigSchema().ImpliedType()

				priorTagsAllVal := cty.MapValEmpty(cty.String)
				if len(tc.priorTagsAll) > 0 {
					elems := make(map[string]cty.Value, len(tc.priorTagsAll))
					for k, v := range tc.priorTagsAll {
						elems[k] = cty.StringVal(v)
					}
					priorTagsAllVal = cty.MapVal(elems)
				}

				priorStateVal := cty.ObjectVal(map[string]cty.Value{
					"id":              cty.StringVal("test-id"),
					names.AttrTags:    cty.NullVal(cty.Map(cty.String)),
					names.AttrTagsAll: priorTagsAllVal,
				})
				proposedVal := cty.ObjectVal(map[string]cty.Value{
					"id":              cty.StringVal("test-id"),
					names.AttrTags:    cty.NullVal(cty.Map(cty.String)),
					names.AttrTagsAll: priorTagsAllVal,
				})
				configVal := cty.ObjectVal(map[string]cty.Value{
					"id":              cty.NullVal(cty.String),
					names.AttrTags:    cty.NullVal(cty.Map(cty.String)),
					names.AttrTagsAll: cty.NullVal(cty.Map(cty.String)),
				})

				marshal := func(v cty.Value) *tfprotov5.DynamicValue {
					b, err := msgpack.Marshal(v, impliedType)
					if err != nil {
						t.Fatalf("marshaling cty value: %s", err)
					}
					return &tfprotov5.DynamicValue{MsgPack: b}
				}

				resp, err := p.GRPCProvider().PlanResourceChange(ctx, &tfprotov5.PlanResourceChangeRequest{
					TypeName:         "aws_test_tags",
					PriorState:       marshal(priorStateVal),
					ProposedNewState: marshal(proposedVal),
					Config:           marshal(configVal),
				})
				if err != nil {
					t.Fatalf("PlanResourceChange error: %s", err)
				}
				if len(resp.Diagnostics) > 0 {
					t.Fatalf("unexpected diagnostics: %+v", resp.Diagnostics)
				}

				planned, err := msgpack.Unmarshal(resp.PlannedState.MsgPack, impliedType)
				if err != nil {
					t.Fatalf("unmarshaling PlannedState: %s", err)
				}
				gotTagsAll := planned.GetAttr(names.AttrTagsAll)
				if !gotTagsAll.RawEquals(tc.wantTagsAll) {
					t.Fatalf("got planned tags_all = %#v, want %#v", gotTagsAll, tc.wantTagsAll)
				}
			})
		}
	}
}

// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cloudfront

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	awstypes "github.com/aws/aws-sdk-go-v2/service/cloudfront/types"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	dsschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestDistributionTenantDomainSchema(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	var r resource.SchemaResponse
	(&distributionTenantResource{}).Schema(ctx, resource.SchemaRequest{}, &r)
	if r.Diagnostics.HasError() {
		t.Fatal(r.Diagnostics)
	}
	block, ok := r.Schema.Blocks[names.AttrDomain].(schema.SetNestedBlock)
	if !ok {
		t.Fatal("expected domain to be a set block")
	}

	var d datasource.SchemaResponse
	(&distributionTenantDataSource{}).Schema(ctx, datasource.SchemaRequest{}, &d)
	if d.Diagnostics.HasError() {
		t.Fatal(d.Diagnostics)
	}
	list, ok := d.Schema.Attributes["domains"].(dsschema.ListAttribute)
	if !ok || !list.Computed {
		t.Fatal("expected domains to be a computed list")
	}
	obj, ok := list.ElementType.(types.ObjectType)
	if !ok {
		t.Fatal("expected domains to contain objects")
	}

	for name, want := range map[string]attr.Type{
		"status_reason":      types.StringType,
		"status_reason_code": fwtypes.StringEnumType[awstypes.StatusReasonCode](),
	} {
		a, ok := block.NestedObject.Attributes[name].(schema.StringAttribute)
		if !ok || !a.Computed || a.Optional || a.Required || !want.Equal(a.GetType()) {
			t.Errorf("expected domain.%s to be computed only with type %s", name, want)
		}
		if !want.Equal(obj.AttrTypes[name]) {
			t.Errorf("expected domains element attribute %s to have type %s", name, want)
		}
	}
}

func TestDistributionTenantDomainFlatten(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	const reason = "The tenant certificate covers this domain."
	const code = "https-tenant-certificate"
	tenant := &awstypes.DistributionTenant{
		Domains: []awstypes.DomainResult{
			{Domain: aws.String("z.example.com"), Status: "active", StatusReason: aws.String(reason), StatusReasonCode: code},
			{Domain: aws.String("a.example.com"), Status: "inactive"},
		},
	}
	populated := domainResultModel{
		Domain:           types.StringValue("z.example.com"),
		Status:           types.StringValue("active"),
		StatusReason:     types.StringValue(reason),
		StatusReasonCode: fwtypes.StringEnumValue[awstypes.StatusReasonCode](code),
	}
	absent := domainResultModel{
		Domain:           types.StringValue("a.example.com"),
		Status:           types.StringValue("inactive"),
		StatusReason:     types.StringNull(),
		StatusReasonCode: fwtypes.StringEnumNull[awstypes.StatusReasonCode](),
	}

	var r distributionTenantResourceModel
	if diags := fwflex.Flatten(ctx, tenant, &r); diags.HasError() {
		t.Fatal(diags)
	}
	wantSet := fwtypes.NewSetNestedObjectValueOfValueSliceMust(ctx, []domainResultModel{absent, populated})
	if !r.Domains.Equal(wantSet) {
		t.Errorf("domain = %s, want %s", r.Domains, wantSet)
	}

	var d distributionTenantDataSourceModel
	if diags := fwflex.Flatten(ctx, tenant, &d); diags.HasError() {
		t.Fatal(diags)
	}
	wantList := fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []domainResultModel{populated, absent})
	if !d.Domains.Equal(wantList) {
		t.Errorf("domains = %s, want %s", d.Domains, wantList)
	}
}

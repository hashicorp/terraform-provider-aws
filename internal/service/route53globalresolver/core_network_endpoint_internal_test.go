// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package route53globalresolver

import (
	"context"
	"testing"

	awstypes "github.com/aws/aws-sdk-go-v2/service/route53globalresolver/types"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/hashicorp/terraform-plugin-framework/types"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
)

func TestExpandUpdateIPAddressEntries(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	ip := func(ipv4, ipv6, label string, scope awstypes.RegionScopeType, regions ...string) coreNetworkEndpointIPAddressModel {
		v := coreNetworkEndpointIPAddressModel{
			DNSLabel:    types.StringValue(label),
			DNSName:     types.StringUnknown(),
			IPv4Address: fwflex.StringValueToFramework(ctx, ipv4),
			IPv6Address: fwflex.StringValueToFramework(ctx, ipv6),
			RegionScope: fwtypes.StringEnumValue(scope),
			Regions:     fwtypes.NewSetValueOfNull[types.String](ctx),
		}
		if len(regions) > 0 {
			v.Regions = fwflex.FlattenFrameworkStringValueSetOfString(ctx, regions)
		}
		return v
	}
	set := func(v ...coreNetworkEndpointIPAddressModel) fwtypes.SetNestedObjectValueOf[coreNetworkEndpointIPAddressModel] {
		return fwtypes.NewSetNestedObjectValueOfValueSliceMust(ctx, v)
	}

	a := ip("10.0.0.1", "", "a", awstypes.RegionScopeTypeAll)
	b := ip("10.0.0.2", "", "b", awstypes.RegionScopeTypeAll)
	bRegional := ip("10.0.0.2", "", "b", awstypes.RegionScopeTypeRegional, "us-east-1", "us-west-2")
	v6 := ip("", "fd00:0::53", "c", awstypes.RegionScopeTypeAll)
	v6Canonical := ip("", "fd00::53", "c", awstypes.RegionScopeTypeAll)

	testCases := map[string]struct {
		old, new fwtypes.SetNestedObjectValueOf[coreNetworkEndpointIPAddressModel]
		want     []awstypes.UpdateIpAddressEntry
	}{
		"no change": {
			old: set(a, b),
			new: set(a, b),
		},
		"add": {
			old: set(a),
			new: set(a, b),
			want: []awstypes.UpdateIpAddressEntry{
				{Operation: awstypes.UpdateIpAddressOperationAdd, Ipv4Address: new("10.0.0.2"), DnsLabel: new("b"), RegionScope: awstypes.RegionScopeTypeAll},
			},
		},
		"remove": {
			old: set(a, b),
			new: set(b),
			want: []awstypes.UpdateIpAddressEntry{
				{Operation: awstypes.UpdateIpAddressOperationRemove, Ipv4Address: new("10.0.0.1")},
			},
		},
		"update omits label": {
			old: set(a, b),
			new: set(a, bRegional),
			want: []awstypes.UpdateIpAddressEntry{
				{Operation: awstypes.UpdateIpAddressOperationUpdate, Ipv4Address: new("10.0.0.2"), RegionScope: awstypes.RegionScopeTypeRegional, Regions: []string{"us-east-1", "us-west-2"}},
			},
		},
		"replace only address": {
			old: set(a),
			new: set(b),
			want: []awstypes.UpdateIpAddressEntry{
				{Operation: awstypes.UpdateIpAddressOperationAdd, Ipv4Address: new("10.0.0.2"), DnsLabel: new("b"), RegionScope: awstypes.RegionScopeTypeAll},
				{Operation: awstypes.UpdateIpAddressOperationRemove, Ipv4Address: new("10.0.0.1")},
			},
		},
		"IPv6 compared in canonical form": {
			old: set(v6),
			new: set(v6Canonical),
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, diags := expandUpdateIPAddressEntries(ctx, tc.old, tc.new)
			if diags.HasError() {
				t.Fatalf("unexpected diagnostics: %v", diags)
			}

			opts := []cmp.Option{
				cmpopts.IgnoreUnexported(awstypes.UpdateIpAddressEntry{}),
				cmpopts.EquateEmpty(),
				cmpopts.SortSlices(func(a, b string) bool { return a < b }),
			}
			if diff := cmp.Diff(tc.want, got, opts...); diff != "" {
				t.Errorf("unexpected diff (-want +got):\n%s", diff)
			}
		})
	}
}

func TestCoreNetworkIDFromARN(t *testing.T) {
	t.Parallel()

	got, err := coreNetworkIDFromARN("arn:aws:networkmanager::123456789012:core-network/core-network-0123456789abcdef0")
	if err != nil {
		t.Fatal(err)
	}
	if want := "core-network-0123456789abcdef0"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}

	if _, err := coreNetworkIDFromARN("arn:aws:networkmanager::123456789012:global-network/global-network-01"); err == nil {
		t.Error("expected error")
	}
}

// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ec2

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestBuildNetworkInterfaceOpts_secondaryInterfaces(t *testing.T) {
	t.Parallel()

	raw := map[string]any{
		names.AttrSubnetID: "subnet-12345678",
		"secondary_network_interface": []any{
			map[string]any{
				"secondary_subnet_id": "ss-12345678",
				"network_card_index":  1,
			},
		},
	}
	d := schema.TestResourceDataRaw(t, resourceInstanceSchema(), raw)

	got := buildNetworkInterfaceOpts(d, []string{"sg-12345678"}, nil, nil)

	if len(got) != 1 {
		t.Fatalf("got %d network interfaces, want 1", len(got))
	}
	ni := got[0]
	if aws.ToString(ni.SubnetId) != "subnet-12345678" || aws.ToInt32(ni.DeviceIndex) != 0 || ni.NetworkCardIndex == nil || aws.ToInt32(ni.NetworkCardIndex) != 0 {
		t.Errorf("unexpected primary interface: subnet=%q device=%v card=%v", aws.ToString(ni.SubnetId), ni.DeviceIndex, ni.NetworkCardIndex)
	}
	if len(ni.Groups) != 1 || ni.Groups[0] != "sg-12345678" {
		t.Errorf("groups = %v", ni.Groups)
	}
}

func TestBuildNetworkInterfaceOpts_noSecondaryInterfaces(t *testing.T) {
	t.Parallel()

	d := schema.TestResourceDataRaw(t, resourceInstanceSchema(), map[string]any{names.AttrSubnetID: "subnet-12345678"})

	got := buildNetworkInterfaceOpts(d, nil, nil, nil)

	if len(got) != 1 || got[0].NetworkCardIndex != nil {
		t.Errorf("NetworkCardIndex should be left unset without secondary interfaces: %+v", got)
	}
}

func TestExpandSecondaryNetworkInterfaces_privateIPAddresses(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		tfMap     map[string]any
		wantCount *int32
		wantAddrs []string
	}{
		"count only": {
			tfMap:     map[string]any{"private_ip_address_count": 2},
			wantCount: aws.Int32(2),
		},
		"addresses only": {
			tfMap:     map[string]any{"private_ip_addresses": []any{"10.0.0.5", "10.0.0.6"}},
			wantAddrs: []string{"10.0.0.5", "10.0.0.6"},
		},
		"addresses win over the default count": {
			tfMap:     map[string]any{"private_ip_address_count": 1, "private_ip_addresses": []any{"10.0.0.5"}},
			wantAddrs: []string{"10.0.0.5"},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := expandSecondaryNetworkInterfaces([]any{tc.tfMap})

			if len(got) != 1 {
				t.Fatalf("got %d interfaces, want 1", len(got))
			}
			if tc.wantCount == nil {
				if got[0].PrivateIpAddressCount != nil {
					t.Errorf("PrivateIpAddressCount = %d, want unset", aws.ToInt32(got[0].PrivateIpAddressCount))
				}
			} else if aws.ToInt32(got[0].PrivateIpAddressCount) != aws.ToInt32(tc.wantCount) {
				t.Errorf("PrivateIpAddressCount = %d, want %d", aws.ToInt32(got[0].PrivateIpAddressCount), aws.ToInt32(tc.wantCount))
			}
			var addrs []string
			for _, a := range got[0].PrivateIpAddresses {
				addrs = append(addrs, aws.ToString(a.PrivateIpAddress))
			}
			if len(addrs) != len(tc.wantAddrs) {
				t.Fatalf("addresses = %v, want %v", addrs, tc.wantAddrs)
			}
			for i := range addrs {
				if addrs[i] != tc.wantAddrs[i] {
					t.Errorf("addresses = %v, want %v", addrs, tc.wantAddrs)
				}
			}
		})
	}
}

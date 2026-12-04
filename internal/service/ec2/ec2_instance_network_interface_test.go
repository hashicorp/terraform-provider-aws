// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ec2

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestBuildNetworkInterfaceOpts_secondaryInterfaces(t *testing.T) {
	t.Parallel()

	raw := map[string]any{
		"subnet_id": "subnet-12345678",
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

	d := schema.TestResourceDataRaw(t, resourceInstanceSchema(), map[string]any{"subnet_id": "subnet-12345678"})

	got := buildNetworkInterfaceOpts(d, nil, nil, nil)

	if len(got) != 1 || got[0].NetworkCardIndex != nil {
		t.Errorf("NetworkCardIndex should be left unset without secondary interfaces: %+v", got)
	}
}

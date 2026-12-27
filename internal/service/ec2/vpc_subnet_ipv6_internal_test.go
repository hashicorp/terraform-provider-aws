// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ec2

import "testing"

func TestShouldModifySubnetIPv6CIDRBlock(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		hasChange    bool
		currentIPv6  string
		ipv6InConfig bool
		hasIPv6IPAM  bool
		isIPv6Native bool
		want         bool
	}{
		"explicit ipv6 changed": {
			hasChange:    true,
			currentIPv6:  "2001:db8::/64",
			ipv6InConfig: true,
			want:         true,
		},
		"explicit ipv6 removed from config": {
			hasChange:    false,
			currentIPv6:  "2001:db8::/64",
			ipv6InConfig: false,
			want:         true,
		},
		"ipam computed ipv6 preserved on unrelated update": {
			hasChange:    false,
			currentIPv6:  "2001:db8::/64",
			ipv6InConfig: false,
			hasIPv6IPAM:  true,
			want:         false,
		},
		"ipv6_native computed ipv6 preserved on unrelated update": {
			hasChange:    false,
			currentIPv6:  "2001:db8::/64",
			ipv6InConfig: false,
			isIPv6Native: true,
			want:         false,
		},
		"ipv4 only subnet unchanged": {
			hasChange:    false,
			currentIPv6:  "",
			ipv6InConfig: false,
			want:         false,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := shouldModifySubnetIPv6CIDRBlock(tc.hasChange, tc.currentIPv6, tc.ipv6InConfig, tc.hasIPv6IPAM, tc.isIPv6Native)
			if got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

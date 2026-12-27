// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ec2

func shouldModifySubnetIPv6CIDRBlock(hasChange bool, currentIPv6 string, ipv6InConfig, hasIPv6IPAM, isIPv6Native bool) bool {
	computedIPv6 := !ipv6InConfig && (hasIPv6IPAM || isIPv6Native)
	return hasChange || (currentIPv6 != "" && !ipv6InConfig && !computedIPv6)
}

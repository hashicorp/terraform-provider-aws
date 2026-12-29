// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package route53globalresolver

// Exports for use in tests only.
var (
	ResourceDNSView        = newDNSViewResource
	ResourceGlobalResolver = newGlobalResolverResource

	FindDNSViewByID        = findDNSViewByID
	FindGlobalResolverByID = findGlobalResolverByID
)

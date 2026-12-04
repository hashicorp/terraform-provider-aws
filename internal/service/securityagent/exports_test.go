// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package securityagent

// Exports for use in tests only.
var (
	ResourceApplication  = newApplicationResource
	ResourceTargetDomain = newTargetDomainResource

	FindApplicationByID  = findApplicationByID
	FindTargetDomainByID = findTargetDomainByID
)

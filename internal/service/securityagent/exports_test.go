// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package securityagent

// Exports for use in tests only.
var (
	ResourceAgentSpace   = newAgentSpaceResource
	ResourceApplication  = newApplicationResource
	ResourceTargetDomain = newTargetDomainResource

	AllTargetDomainsRemoved = allTargetDomainsRemoved

	FindAgentSpaceByID   = findAgentSpaceByID
	FindApplicationByID  = findApplicationByID
	FindTargetDomainByID = findTargetDomainByID
)

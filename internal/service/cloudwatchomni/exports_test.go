// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cloudwatchomni

// Exports for use in tests only.
var (
	ResourceAccessGrant             = newAccessGrantResource
	ResourceAccessProfile           = newAccessProfileResource
	ResourceAlert                   = newAlertResource
	ResourceDashboard               = newDashboardResource
	ResourceDomain                  = newDomainResource
	ResourceSLO                     = newSLOResource
	ResourceOrganizationAccessGrant = newOrganizationAccessGrantResource
	ResourceOrganizationDomain      = newOrganizationDomainResource
	ResourceSpace                   = newSpaceResource
	ResourceView                    = newViewResource

	FindAccessGrantByID             = findAccessGrantByID
	FindAccessProfileByTwoPartKey   = findAccessProfileByTwoPartKey
	FindAlertByTwoPartKey           = findAlertByTwoPartKey
	FindSLOByTwoPartKey             = findSLOByTwoPartKey
	FindDashboardByTwoPartKey       = findDashboardByTwoPartKey
	FindDomainByID                  = findDomainByID
	FindOrganizationAccessGrantByID = findOrganizationAccessGrantByID
	FindOrganizationDomainByID      = findOrganizationDomainByID
	FindSpaceByID                   = findSpaceByID
	FindViewByName                  = findViewByName
)

// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package route53globalresolver

// Exports for use in tests only.
var (
	ResourceAccessSource          = newAccessSourceResource
	ResourceAccessToken           = newAccessTokenResource
	ResourceCoreNetworkEndpoint   = newCoreNetworkEndpointResource
	ResourceDNSView               = newDNSViewResource
	ResourceGlobalResolver        = newGlobalResolverResource
	ResourceHostedZoneAssociation = newHostedZoneAssociationResource

	FindAccessSourceByID          = findAccessSourceByID
	FindAccessTokenByID           = findAccessTokenByID
	FindCoreNetworkEndpointByID   = findCoreNetworkEndpointByID
	FindDNSViewByID               = findDNSViewByID
	FindGlobalResolverByID        = findGlobalResolverByID
	FindHostedZoneAssociationByID = findHostedZoneAssociationByID
)

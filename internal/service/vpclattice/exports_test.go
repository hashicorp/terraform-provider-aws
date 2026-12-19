// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package vpclattice

// Exports for use in tests only.
var (
	ResourceAccessLogSubscription             = resourceAccessLogSubscription
	ResourceAuthPolicy                        = resourceAuthPolicy
	ResourceDomainVerification                = newDomainVerificationResource
	ResourceListener                          = resourceListener
	ResourceListenerRule                      = resourceListenerRule
	ResourceResourceConfiguration             = newResourceConfigurationResource
	ResourceResourceGateway                   = newResourceGatewayResource
	ResourceResourcePolicy                    = resourceResourcePolicy
	ResourceService                           = resourceService
	ResourceServiceNetwork                    = resourceServiceNetwork
	ResourceServiceNetworkResourceAssociation = newServiceNetworkResourceAssociationResource
	ResourceServiceNetworkServiceAssociation  = resourceServiceNetworkServiceAssociation
	ResourceServiceNetworkVPCAssociation      = resourceServiceNetworkVPCAssociation
	ResourceTargetGroup                       = resourceTargetGroup
	ResourceTargetGroupAttachment             = resourceTargetGroupAttachment

	FindAccessLogSubscriptionByID             = findAccessLogSubscriptionByID
	FindAuthPolicyByID                        = findAuthPolicyByID
	FindDomainVerificationByID                = findDomainVerificationByID
	FindListenerByTwoPartKey                  = findListenerByTwoPartKey
	FindListenerRuleByThreePartKey            = findListenerRuleByThreePartKey
	FindResourceConfigurationByID             = findResourceConfigurationByID
	FindResourceGatewayByID                   = findResourceGatewayByID
	FindResourcePolicyByID                    = findResourcePolicyByID
	FindServiceByID                           = findServiceByID
	FindServiceNetworkByID                    = findServiceNetworkByID
	FindServiceNetworkResourceAssociationByID = findServiceNetworkResourceAssociationByID
	FindServiceNetworkServiceAssociationByID  = findServiceNetworkServiceAssociationByID
	FindServiceNetworkVPCAssociationByID      = findServiceNetworkVPCAssociationByID
	FindTargetByThreePartKey                  = findTargetByThreePartKey
	FindTargetGroupByID                       = findTargetGroupByID

	ExpandWeightedTargetGroup = expandWeightedTargetGroup
	IDFromIDOrARN             = idFromIDOrARN
	SuppressEquivalentIDOrARN = suppressEquivalentIDOrARN
)

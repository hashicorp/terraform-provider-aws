// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ec2

import (
	"errors"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	awstypes "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
)

const (
	errCodeAnalysisExistsForNetworkInsightsPath                            = "AnalysisExistsForNetworkInsightsPath"
	errCodeAuthFailure                                                     = "AuthFailure"
	errCodeCapacityManagerDisabled                                         = "CapacityManager.Disabled"
	errCodeClientInvalidHostIDNotFound                                     = "Client.InvalidHostID.NotFound"
	errCodeConcurrentMutationLimitExceeded                                 = "ConcurrentMutationLimitExceeded"
	errCodeCopyVolumesLimitExceeded                                        = "CopyVolumesLimitExceeded"
	errCodeDefaultSubnetAlreadyExistsInAvailabilityZone                    = "DefaultSubnetAlreadyExistsInAvailabilityZone"
	errCodeDependencyViolation                                             = "DependencyViolation"
	errCodeGatewayNotAttached                                              = "Gateway.NotAttached"
	errCodeIPAMOrganizationAccountNotRegistered                            = "IpamOrganizationAccountNotRegistered"
	errCodeIncorrectState                                                  = "IncorrectState"
	errCodeInsufficientInstanceCapacity                                    = "InsufficientInstanceCapacity"
	errCodeInvalidAMIIDNotFound                                            = "InvalidAMIID.NotFound"
	errCodeInvalidAMIIDUnavailable                                         = "InvalidAMIID.Unavailable"
	errCodeInvalidAddressNotFound                                          = "InvalidAddress.NotFound"
	errCodeInvalidAllocationIDNotFound                                     = "InvalidAllocationID.NotFound"
	errCodeInvalidAssociationIDNotFound                                    = "InvalidAssociationID.NotFound"
	errCodeInvalidAssociationNotFound                                      = "InvalidAssociation.NotFound"
	errCodeInvalidAttachmentIDNotFound                                     = "InvalidAttachmentID.NotFound"
	errCodeInvalidCapacityReservationIdNotFound                            = "InvalidCapacityReservationId.NotFound"
	errCodeInvalidCarrierGatewayIDNotFound                                 = "InvalidCarrierGatewayID.NotFound"
	errCodeInvalidClientVPNActiveAssociationNotFound                       = "InvalidClientVpnActiveAssociationNotFound"
	errCodeInvalidClientVPNAssociationIdNotFound                           = "InvalidClientVpnAssociationIdNotFound"
	errCodeInvalidClientVPNAuthorizationRuleNotFound                       = "InvalidClientVpnEndpointAuthorizationRuleNotFound"
	errCodeInvalidClientVPNEndpointIdNotFound                              = "InvalidClientVpnEndpointId.NotFound"
	errCodeInvalidClientVPNRouteNotFound                                   = "InvalidClientVpnRouteNotFound"
	errCodeInvalidConnectionNotification                                   = "InvalidConnectionNotification"
	errCodeInvalidConversionTaskIdMalformed                                = "InvalidConversionTaskId.Malformed"
	errCodeInvalidCustomerGatewayIDNotFound                                = "InvalidCustomerGatewayID.NotFound"
	errCodeInvalidDHCPOptionIDNotFound                                     = "InvalidDhcpOptionID.NotFound"
	errCodeInvalidDHCPOptionsIDNotFound                                    = "InvalidDhcpOptionsID.NotFound"
	errCodeInvalidFleetIdNotFound                                          = "InvalidFleetId.NotFound"
	errCodeInvalidFlowLogIdNotFound                                        = "InvalidFlowLogId.NotFound"
	errCodeInvalidGatewayIDNotFound                                        = "InvalidGatewayID.NotFound"
	errCodeInvalidGroupInUse                                               = "InvalidGroup.InUse"
	errCodeInvalidGroupNotFound                                            = "InvalidGroup.NotFound"
	errCodeInvalidHostIDNotFound                                           = "InvalidHostID.NotFound"
	errCodeInvalidIPAMIdNotFound                                           = "InvalidIpamId.NotFound"
	errCodeInvalidIPAMPoolAllocationIdNotFound                             = "InvalidIpamPoolAllocationId.NotFound"
	errCodeInvalidIPAMPoolIdNotFound                                       = "InvalidIpamPoolId.NotFound"
	errCodeInvalidIPAMResourceDiscoveryAssociationIdNotFound               = "InvalidIpamResourceDiscoveryAssociationId.NotFound"
	errCodeInvalidIPAMResourceDiscoveryIdNotFound                          = "InvalidIpamResourceDiscoveryId.NotFound"
	errCodeInvalidIPAMScopeIdNotFound                                      = "InvalidIpamScopeId.NotFound"
	errCodeInvalidInstanceConnectEndpointIdNotFound                        = "InvalidInstanceConnectEndpointId.NotFound"
	errCodeInvalidInstanceID                                               = "InvalidInstanceID"
	errCodeInvalidInstanceIDNotFound                                       = "InvalidInstanceID.NotFound"
	errCodeInvalidInternetGatewayIDNotFound                                = "InvalidInternetGatewayID.NotFound"
	errCodeInvalidKeyPairNotFound                                          = "InvalidKeyPair.NotFound"
	errCodeInvalidLaunchTemplateIdMalformed                                = "InvalidLaunchTemplateId.Malformed"
	errCodeInvalidLaunchTemplateIdNotFound                                 = "InvalidLaunchTemplateId.NotFound"
	errCodeInvalidLaunchTemplateIdVersionNotFound                          = "InvalidLaunchTemplateId.VersionNotFound"
	errCodeInvalidLaunchTemplateNameNotFoundException                      = "InvalidLaunchTemplateName.NotFoundException"
	errCodeInvalidLocalGatewayRouteTableIDNotFound                         = "InvalidLocalGatewayRouteTableID.NotFound"
	errCodeInvalidLocalGatewayRouteTableVIFGroupAssociationIDNotFound      = "InvalidLocalGatewayRouteTableVirtualInterfaceGroupAssociationId.NotFound"
	errCodeInvalidLocalGatewayRouteTableVPCAssociationIDNotFound           = "InvalidLocalGatewayRouteTableVpcAssociationID.NotFound"
	errCodeInvalidNetworkACLEntryNotFound                                  = "InvalidNetworkAclEntry.NotFound"
	errCodeInvalidNetworkACLIDNotFound                                     = "InvalidNetworkAclID.NotFound"
	errCodeInvalidNetworkInsightsAccessScopeIdNotFound                     = "InvalidNetworkInsightsAccessScopeId.NotFound"
	errCodeInvalidNetworkInsightsAnalysisIdNotFound                        = "InvalidNetworkInsightsAnalysisId.NotFound"
	errCodeInvalidNetworkInsightsPathIdNotFound                            = "InvalidNetworkInsightsPathId.NotFound"
	errCodeInvalidNetworkInterfaceIDNotFound                               = "InvalidNetworkInterfaceID.NotFound"
	errCodeInvalidParameter                                                = "InvalidParameter"
	errCodeInvalidParameterCombination                                     = "InvalidParameterCombination"
	errCodeInvalidParameterException                                       = "InvalidParameterException"
	errCodeInvalidParameterValue                                           = "InvalidParameterValue"
	errCodeInvalidPermissionDuplicate                                      = "InvalidPermission.Duplicate"
	errCodeInvalidPermissionNotFound                                       = "InvalidPermission.NotFound"
	errCodeInvalidPermissionIDNotFound                                     = "InvalidPermissionID.NotFound"
	errCodeInvalidPlacementGroupUnknown                                    = "InvalidPlacementGroup.Unknown"
	errCodeInvalidPoolIDNotFound                                           = "InvalidPoolID.NotFound"
	errCodeInvalidPrefixListIDNotFound                                     = "InvalidPrefixListID.NotFound"
	errCodeInvalidPrefixListIdNotFound                                     = "InvalidPrefixListId.NotFound"
	errCodeInvalidPrefixListModification                                   = "InvalidPrefixListModification"
	errCodeInvalidPublicIpv4PoolIDNotFound                                 = "InvalidPublicIpv4PoolID.NotFound" // nosemgrep:ci.caps5-in-const-name,ci.caps5-in-var-name
	errCodeInvalidReservationNotFound                                      = "InvalidReservationID.NotFound"
	errCodeInvalidRouteNotFound                                            = "InvalidRoute.NotFound"
	errCodeInvalidRouteServerEndpointIdNotFound                            = "InvalidRouteServerEndpointId.NotFound"
	errCodeInvalidRouteServerIdNotAssociated                               = "InvalidRouteServerId.NotAssociated"
	errCodeInvalidRouteServerIdNotFound                                    = "InvalidRouteServerId.NotFound"
	errCodeInvalidRouteServerIdNotPropagated                               = "InvalidRouteServerId.NotPropagated"
	errCodeInvalidRouteServerPeerIdNotFound                                = "InvalidRouteServerPeerId.NotFound"
	errCodeInvalidRouteTableIDNotFound                                     = "InvalidRouteTableID.NotFound"
	errCodeInvalidRouteTableIdNotFound                                     = "InvalidRouteTableId.NotFound"
	errCodeInvalidSecondaryNetworkAclIdNotFound                            = "InvalidSecondaryNetworkAclId.NotFound"
	errCodeSecondaryNetworkAclEntryAlreadyExists                           = "SecondaryNetworkAclEntryAlreadyExists"
	errCodeInvalidSecondaryNetworkAclAssociationIdNotFound                 = "InvalidSecondaryNetworkAclAssociationId.NotFound"
	errCodeInvalidVirtualEdgeNetworkGatewayAllowedAdvertisementNotFound    = "InvalidVirtualEdgeNetworkGatewayAllowedAdvertisement.NotFound"
	errCodeInvalidVirtualEdgeNetworkGatewayIdNotFound                      = "InvalidVirtualEdgeNetworkGatewayId.NotFound"
	errCodeInvalidVirtualEdgeNetworkGatewayRouteTableIdNotFound            = "InvalidVirtualEdgeNetworkGatewayRouteTableId.NotFound"
	errCodeInvalidVirtualEdgeNetworkGatewayRouteTableAssociationIdNotFound = "InvalidVirtualEdgeNetworkGatewayRouteTableAssociationId.NotFound"
	errCodeInvalidVirtualEdgeNetworkRouteServerPeerIdNotFound              = "InvalidVirtualEdgeNetworkRouteServerPeerId.NotFound"
	errCodeInvalidSecondaryNetworkIdNotFound                               = "InvalidSecondaryNetworkId.NotFound"
	errCodeInvalidSecondarySubnetIdNotFound                                = "InvalidSecondarySubnetId.NotFound"
	errCodeInvalidSecurityGroupIDNotFound                                  = "InvalidSecurityGroupID.NotFound"
	errCodeInvalidSecurityGroupRuleIdNotFound                              = "InvalidSecurityGroupRuleId.NotFound"
	errCodeInvalidServiceName                                              = "InvalidServiceName"
	errCodeInvalidSnapshotInUse                                            = "InvalidSnapshot.InUse"
	errCodeInvalidSnapshotNotFound                                         = "InvalidSnapshot.NotFound"
	errCodeInvalidSpotDatafeedNotFound                                     = "InvalidSpotDatafeed.NotFound"
	errCodeInvalidSpotFleetRequestConfig                                   = "InvalidSpotFleetRequestConfig"
	errCodeInvalidSpotFleetRequestIdNotFound                               = "InvalidSpotFleetRequestId.NotFound"
	errCodeInvalidSpotInstanceRequestIDNotFound                            = "InvalidSpotInstanceRequestID.NotFound"
	errCodeInvalidState                                                    = "InvalidState"
	errCodeInvalidSubnetCIDRReservationIDNotFound                          = "InvalidSubnetCidrReservationID.NotFound"
	errCodeInvalidSubnetIDNotFound                                         = "InvalidSubnetID.NotFound"
	errCodeInvalidSubnetIdNotFound                                         = "InvalidSubnetId.NotFound"
	errCodeInvalidTrafficMirrorFilterIdNotFound                            = "InvalidTrafficMirrorFilterId.NotFound"
	errCodeInvalidTrafficMirrorFilterRuleIdNotFound                        = "InvalidTrafficMirrorFilterRuleId.NotFound"
	errCodeInvalidTrafficMirrorSessionIdNotFound                           = "InvalidTrafficMirrorSessionId.NotFound"
	errCodeInvalidTrafficMirrorTargetIdNotFound                            = "InvalidTrafficMirrorTargetId.NotFound"
	errCodeInvalidTransitGatewayAttachmentIDNotFound                       = "InvalidTransitGatewayAttachmentID.NotFound"
	errCodeInvalidTransitGatewayConnectPeerIDNotFound                      = "InvalidTransitGatewayConnectPeerID.NotFound"
	errCodeInvalidTransitGatewayIDNotFound                                 = "InvalidTransitGatewayID.NotFound"
	errCodeInvalidTransitGatewayMulticastDomainAssociationNotFound         = "InvalidTransitGatewayMulticastDomainAssociation.NotFound"
	errCodeInvalidTransitGatewayMulticastDomainIdNotFound                  = "InvalidTransitGatewayMulticastDomainId.NotFound"
	errCodeInvalidTransitGatewayMeteringPolicyEntryNotFound                = "InvalidTransitGatewayMeteringPolicyEntry.NotFound"
	errCodeInvalidTransitGatewayMeteringPolicyIdNotFound                   = "InvalidTransitGatewayMeteringPolicyId.NotFound"
	errCodeInvalidTransitGatewayPolicyTableAssociationNotFound             = "InvalidTransitGatewayPolicyTableAssociation.NotFound"
	errCodeInvalidTransitGatewayPolicyTableEntryNotFound                   = "InvalidTransitGatewayPolicyTableEntry.NotFound"
	errCodeInvalidTransitGatewayPolicyTableIdNotFound                      = "InvalidTransitGatewayPolicyTableId.NotFound"
	errCodeInvalidVPCBlockPublicAccessExclusionIdNotFound                  = "InvalidVpcBlockPublicAccessExclusionId.NotFound"
	errCodeInvalidVPCCIDRBlockAssociationIDNotFound                        = "InvalidVpcCidrBlockAssociationID.NotFound"
	errCodeInvalidVPCEncryptionControlIdNotFound                           = "InvalidVpcEncryptionControlId.NotFound"
	errCodeInvalidVPCEndpointIdNotFound                                    = "InvalidVpcEndpointId.NotFound"
	errCodeInvalidVPCEndpointNotFound                                      = "InvalidVpcEndpoint.NotFound"
	errCodeInvalidVPCEndpointServiceIdNotFound                             = "InvalidVpcEndpointServiceId.NotFound"
	errCodeInvalidVPCEndpointServiceNotFound                               = "InvalidVpcEndpointService.NotFound"
	errCodeInvalidVPCIDNotFound                                            = "InvalidVpcID.NotFound"
	errCodeInvalidVPCPeeringConnectionIDNotFound                           = "InvalidVpcPeeringConnectionID.NotFound"
	errCodeInvalidVPNConcentratorIDNotFound                                = "InvalidVpnConcentratorID.NotFound"
	errCodeInvalidVPNConcentratorIdNotFound                                = "InvalidVpnConcentratorId.NotFound"
	errCodeInvalidVPNConnectionIDNotFound                                  = "InvalidVpnConnectionID.NotFound"
	errCodeInvalidVPNGatewayAttachmentNotFound                             = "InvalidVpnGatewayAttachment.NotFound"
	errCodeInvalidVPNGatewayIDNotFound                                     = "InvalidVpnGatewayID.NotFound"
	errCodeInvalidVerifiedAccessEndpointIdNotFound                         = "InvalidVerifiedAccessEndpointId.NotFound"
	errCodeInvalidVerifiedAccessGroupIdNotFound                            = "InvalidVerifiedAccessGroupId.NotFound"
	errCodeInvalidVerifiedAccessInstanceIdNotFound                         = "InvalidVerifiedAccessInstanceId.NotFound"
	errCodeInvalidVerifiedAccessTrustProviderIdNotFound                    = "InvalidVerifiedAccessTrustProviderId.NotFound"
	errCodeInvalidVolumeNotFound                                           = "InvalidVolume.NotFound"
	errCodeNatGatewayNotFound                                              = "NatGatewayNotFound"
	errCodeNetworkACLEntryAlreadyExists                                    = "NetworkAclEntryAlreadyExists"
	errCodeOperationNotPermitted                                           = "OperationNotPermitted"
	errCodeOperationInProgress                                             = "OperationInProgress"
	errCodePrefixListVersionMismatch                                       = "PrefixListVersionMismatch"
	errCodeResourceNotReady                                                = "ResourceNotReady"
	errCodeRouteAlreadyExists                                              = "RouteAlreadyExists"
	errCodeSnapshotCreationPerVolumeRateExceeded                           = "SnapshotCreationPerVolumeRateExceeded"
	errCodeTransitGatewayMulticastGroupMemberNotFound                      = "TransitGatewayMulticastGroupMember.NotFound"
	errCodeTransitGatewayMulticastGroupSourceNotFound                      = "TransitGatewayMulticastGroupSource.NotFound"
	errCodeTransitGatewayRouteTablePropagationNotFound                     = "TransitGatewayRouteTablePropagation.NotFound"
	errCodeUnauthorizedOperation                                           = "UnauthorizedOperation"
	errCodeUnsupportedOperation                                            = "UnsupportedOperation"
	errCodeVPNConcentratorLimitExceeded                                    = "VpnConcentratorLimitExceeded"
	errCodeVPNConnectionLimitExceeded                                      = "VpnConnectionLimitExceeded"
	errCodeVPNGatewayLimitExceeded                                         = "VpnGatewayLimitExceeded"
	errCodeVolumeInUse                                                     = "VolumeInUse"
)

func cancelSpotFleetRequestError(apiObject *awstypes.CancelSpotFleetRequestsError) error {
	if apiObject == nil {
		return nil
	}

	return errs.APIError(apiObject.Code, aws.ToString(apiObject.Message))
}

func cancelSpotFleetRequestsError(apiObjects []awstypes.CancelSpotFleetRequestsErrorItem) error {
	var errs []error

	for _, apiObject := range apiObjects {
		if err := cancelSpotFleetRequestError(apiObject.Error); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", aws.ToString(apiObject.SpotFleetRequestId), err))
		}
	}

	return errors.Join(errs...)
}

func deleteFleetError(apiObject *awstypes.DeleteFleetError) error {
	if apiObject == nil {
		return nil
	}

	return errs.APIError(apiObject.Code, aws.ToString(apiObject.Message))
}

func deleteFleetsError(apiObjects []awstypes.DeleteFleetErrorItem) error {
	var errs []error

	for _, apiObject := range apiObjects {
		if err := deleteFleetError(apiObject.Error); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", aws.ToString(apiObject.FleetId), err))
		}
	}

	return errors.Join(errs...)
}

func unsuccessfulItemError(apiObject *awstypes.UnsuccessfulItemError) error {
	if apiObject == nil {
		return nil
	}

	return errs.APIError(aws.ToString(apiObject.Code), aws.ToString(apiObject.Message))
}

func unsuccessfulItemsError(apiObjects []awstypes.UnsuccessfulItem) error {
	var errs []error

	for _, apiObject := range apiObjects {
		if err := unsuccessfulItemError(apiObject.Error); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", aws.ToString(apiObject.ResourceId), err))
		}
	}

	return errors.Join(errs...)
}

func enableFastSnapshotRestoreStateItemError(apiObject *awstypes.EnableFastSnapshotRestoreStateError) error {
	if apiObject == nil {
		return nil
	}

	return errs.APIError(aws.ToString(apiObject.Code), aws.ToString(apiObject.Message))
}

func enableFastSnapshotRestoreStateItemsError(apiObjects []awstypes.EnableFastSnapshotRestoreStateErrorItem) error {
	var errs []error

	for _, apiObject := range apiObjects {
		if err := enableFastSnapshotRestoreStateItemError(apiObject.Error); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", aws.ToString(apiObject.AvailabilityZone), err))
		}
	}

	return errors.Join(errs...)
}

func enableFastSnapshotRestoreItemsError(apiObjects []awstypes.EnableFastSnapshotRestoreErrorItem) error {
	var errs []error

	for _, apiObject := range apiObjects {
		if err := enableFastSnapshotRestoreStateItemsError(apiObject.FastSnapshotRestoreStateErrors); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", aws.ToString(apiObject.SnapshotId), err))
		}
	}

	return errors.Join(errs...)
}

func networkACLEntryAlreadyExistsError(naclID string, egress bool, ruleNumber int) error {
	return errs.APIError(errCodeNetworkACLEntryAlreadyExists, fmt.Sprintf("EC2 Network ACL (%s) Rule (egress: %t)(%d) already exists", naclID, egress, ruleNumber))
}

func routeAlreadyExistsError(routeTableID, destination string) error {
	return errs.APIError(errCodeRouteAlreadyExists, fmt.Sprintf("Route in Route Table (%s) with destination (%s) already exists", routeTableID, destination))
}

// isNotModifiableStateError reports whether err says the resource is not in a state that can be modified,
// which the service returns when deleting a resource that is already being deleted.
func isNotModifiableStateError(err error) bool {
	return err != nil && strings.Contains(err.Error(), "is not in a modifiable state")
}

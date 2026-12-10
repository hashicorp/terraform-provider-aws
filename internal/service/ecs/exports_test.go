// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ecs

// Exports for use in tests only.
var (
	ResourceAccountSettingDefault    = resourceAccountSettingDefault
	ResourceCapacityProvider         = resourceCapacityProvider
	ResourceCluster                  = resourceCluster
	ResourceClusterCapacityProviders = resourceClusterCapacityProviders
	ResourceDaemon                   = newDaemonResource
	ResourceDaemonTaskDefinition     = newDaemonTaskDefinitionResource
	ResourceExpressGatewayService    = newExpressGatewayServiceResource
	ResourceService                  = resourceService
	ResourceTag                      = resourceTag
	ResourceTaskDefinition           = resourceTaskDefinition
	ResourceTaskSet                  = resourceTaskSet

	ClusterNameFromARN                      = clusterNameFromARN
	DaemonNameFromARN                       = daemonNameFromARN
	ExpandGatewayConnectors                 = expandGatewayConnectors
	FindCapacityProviderByARN               = findCapacityProviderByARN
	FindClusterByNameOrARN                  = findClusterByNameOrARN
	FindDaemonByARN                         = findDaemonByARN
	FindDaemonTaskDefinitionByARN           = findDaemonTaskDefinitionByARN
	FindEffectiveAccountSettingByName       = findEffectiveAccountSettingByName
	FindExpressGatewayServiceByARN          = findExpressGatewayServiceByARN
	FindServiceGatewayConnectors            = findServiceGatewayConnectors
	FindServiceNoTagsByTwoPartKey           = findServiceNoTagsByTwoPartKey
	FindTag                                 = findTag
	FindTaskDefinitionByFamilyOrARN         = findTaskDefinitionByFamilyOrARN
	FindTaskSetNoTagsByThreePartKey         = findTaskSetNoTagsByThreePartKey
	FlattenGatewayConnectors                = flattenGatewayConnectors
	FlattenServiceVolumeConfigurations      = flattenServiceVolumeConfigurations
	NewestServiceRevisionGatewayConnectors  = newestServiceRevisionGatewayConnectors
	RoleNameFromARN                         = roleNameFromARN
	ServiceNameFromARN                      = serviceNameFromARN
	TaskDefinitionARNStripRevision          = taskDefinitionARNStripRevision
	ValidTaskDefinitionContainerDefinitions = validTaskDefinitionContainerDefinitions
)

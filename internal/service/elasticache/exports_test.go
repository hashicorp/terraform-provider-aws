// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package elasticache

// Exports for use in tests only.
var (
	ResourceCluster                = resourceCluster
	ResourceGlobalReplicationGroup = resourceGlobalReplicationGroup
	ResourceParameterGroup         = resourceParameterGroup
	ResourceReplicationGroup       = resourceReplicationGroup
	ResourceServerlessCache        = newServerlessCacheResource
	ResourceSubnetGroup            = resourceSubnetGroup
	ResourceUser                   = resourceUser
	ResourceUserGroup              = resourceUserGroup
	ResourceUserGroupAssociation   = resourceUserGroupAssociation

	FindCacheClusterByID                  = findCacheClusterByID
	FindCacheParameterGroup               = findCacheParameterGroup
	FindCacheParameterGroupByName         = findCacheParameterGroupByName
	FindCacheSubnetGroupByName            = findCacheSubnetGroupByName
	FindGlobalReplicationGroupByID        = findGlobalReplicationGroupByID
	FindReplicationGroupByID              = findReplicationGroupByID
	FindReservedCacheNodeByID             = findReservedCacheNodeByID
	FindServerlessCacheByID               = findServerlessCacheByID
	FindUserByID                          = findUserByID
	FindUserGroupByID                     = findUserGroupByID
	FindUserGroupAssociationByTwoPartKey  = findUserGroupAssociationByTwoPartKey
	ParameterChanges                      = parameterChanges
	ParameterHash                         = parameterHash
	WaitCacheClusterDeleted               = waitCacheClusterDeleted
	WaitCacheClusterAvailable             = waitCacheClusterAvailable
	WaitReplicationGroupAvailable         = waitReplicationGroupAvailable
	WaitReplicationGroupDurabilityUpdated = waitReplicationGroupDurabilityUpdated

	DeleteCacheCluster                                = deleteCacheCluster
	DiffVersion                                       = diffVersion
	EmptyDescription                                  = emptyDescription
	EngineMemcached                                   = engineMemcached
	EngineRedis                                       = engineRedis
	EngineValkey                                      = engineValkey
	EngineVersionForceNewOnDowngrade                  = engineVersionForceNewOnDowngrade
	EngineVersionIsDowngrade                          = engineVersionIsDowngrade
	FlattenReplicationGroupDurability                 = flattenReplicationGroupDurability
	GlobalReplicationGroupRegionPrefixFormat          = globalReplicationGroupRegionPrefixFormat
	NormalizeEngineVersion                            = normalizeEngineVersion
	ParamGroupNameRequiresEngineOrMajorVersionUpgrade = paramGroupNameRequiresEngineOrMajorVersionUpgrade
	ReplicationGroupDurabilityStatus                  = replicationGroupDurabilityStatus
	ReplicationGroupStatusDurabilityPending           = replicationGroupStatusDurabilityPending
	DurabilityCollidesWithDeferredChange              = durabilityCollidesWithDeferredChange
	DurabilityModeChanged                             = durabilityModeChanged
	SuppressDurabilityDefaultAlias                    = suppressDurabilityDefaultAlias
	ValidateClusterEngineVersion                      = validateClusterEngineVersion
	ValidMemcachedVersionString                       = validMemcachedVersionString
	ValidRedisVersionString                           = validRedisVersionString
	ValidValkeyVersionString                          = validValkeyVersionString

	ValidReplicationGroupAuthToken = validReplicationGroupAuthToken
)

type (
	VersionDiff = versionDiff
)

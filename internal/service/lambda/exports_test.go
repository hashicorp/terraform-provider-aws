// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package lambda

// Exports for use in tests only.
var (
	ResourceAlias                        = resourceAlias
	ResourceCapacityProvider             = newResourceCapacityProvider
	ResourceCodeSigningConfig            = resourceCodeSigningConfig
	ResourceEventSourceMapping           = resourceEventSourceMapping
	ResourceFunction                     = resourceFunction
	ResourceFunctionEventInvokeConfig    = resourceFunctionEventInvokeConfig
	ResourceFunctionScalingConfig        = newFunctionScalingConfigResource
	ResourceFunctionURL                  = resourceFunctionURL
	ResourceInvocation                   = resourceInvocation
	ResourceLayerVersion                 = resourceLayerVersion
	ResourceLayerVersionPermission       = resourceLayerVersionPermission
	ResourcePermission                   = resourcePermission
	ResourcePolicy                       = newResourcePolicyResource
	ResourceProvisionedConcurrencyConfig = resourceProvisionedConcurrencyConfig

	FindAliasByTwoPartKey                        = findAliasByTwoPartKey
	FindCapacityProviderByName                   = findCapacityProviderByName
	FindCodeSigningConfigByARN                   = findCodeSigningConfigByARN
	FindEventSourceMappingByID                   = findEventSourceMappingByID
	FindFunctionByName                           = findFunctionByName
	FindFunctionEventInvokeConfigByTwoPartKey    = findFunctionEventInvokeConfigByTwoPartKey
	FindFunctionRecursionConfigByName            = findFunctionRecursionConfigByName
	FindFunctionScalingConfigByTwoPartKey        = findFunctionScalingConfigByTwoPartKey
	FindFunctionURLByTwoPartKey                  = findFunctionURLByTwoPartKey
	FindLayerVersionByTwoPartKey                 = findLayerVersionByTwoPartKey
	FindLayerVersionPolicyByTwoPartKey           = findLayerVersionPolicyByTwoPartKey
	FindPolicyStatementByTwoPartKey              = findPolicyStatementByTwoPartKey
	FindProvisionedConcurrencyConfigByTwoPartKey = findProvisionedConcurrencyConfigByTwoPartKey
	FindResourcePolicyByARN                      = findResourcePolicyByARN
	FindRuntimeManagementConfigByTwoPartKey      = findRuntimeManagementConfigByTwoPartKey
	FunctionEventInvokeConfigParseResourceID     = functionEventInvokeConfigParseResourceID
	GetFunctionNameFromARN                       = getFunctionNameFromARN
	GetQualifierFromAliasOrVersionARN            = getQualifierFromAliasOrVersionARN
	LayerNameFromARN                             = layerNameFromARN
	LayerVersionParseResourceID                  = layerVersionParseResourceID
	LayerVersionPermissionParseResourceID        = layerVersionPermissionParseResourceID
	ParseLayerVersionARN                         = parseLayerVersionARN
	SignerServiceIsAvailable                     = signerServiceIsAvailable
	SuppressRuntimeConfigRuntimeNameARN          = suppressRuntimeConfigRuntimeNameARN
	InvocationParseResourceID                    = invocationParseResourceID

	ValidFunctionName               = validFunctionName
	FunctionNameValidator           = functionNameValidator
	KafkaOrARNPattern               = kafkaOrARNPattern
	FunctionRegexpPattern           = functionRegexp
	ValidPermissionAction           = validPermissionAction
	ValidPermissionEventSourceToken = validPermissionEventSourceToken
	ValidQualifier                  = validQualifier
	ValidPolicyStatementID          = validPolicyStatementID

	BuildInput = buildInput

	InvocationActionCreate = invocationActionCreate
	InvocationActionDelete = invocationActionDelete
	InvocationActionUpdate = invocationActionUpdate
)

type (
	InvocationAction = invocationAction
	Policy           = policy
	PolicyStatement  = policyStatement
)

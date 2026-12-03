// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package arcregionswitch

// Exports for use in tests only.
var (
	ResourcePlan = newResourcePlan

	FindPlanByARN = findPlanByARN
)

type (
	ParallelStepModel = parallelStepModel
	StepModel         = stepModel

	RDSSwitchoverReadReplicaConfigModel     = rdsSwitchoverReadReplicaConfigModel
	RDSSwitchoverUngracefulModel            = rdsSwitchoverUngracefulModel
	SSMRegionDocumentModel                  = ssmRegionDocumentModel
	SSMRegionDocumentUniqueRegionsValidator = ssmRegionDocumentUniqueRegionsValidator
	SSMSendCommandConfigModel               = ssmSendCommandConfigModel
	SSMSendCommandUngracefulModel           = ssmSendCommandUngracefulModel
	SSMTargetModel                          = ssmTargetModel
)

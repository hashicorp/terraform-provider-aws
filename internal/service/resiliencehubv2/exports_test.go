// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package resiliencehubv2

// Exports for use in tests only.
var (
	ResourceAssertion            = newAssertionResource
	ResourceInputSource          = newInputSourceResource
	ResourcePolicy               = newPolicyResource
	ResourceScoringConfiguration = newScoringConfigurationResource
	ResourceService              = newServiceResource
	ResourceServiceFunction      = newServiceFunctionResource
	ResourceSystem               = newSystemResource
	ResourceUserJourney          = newUserJourneyResource

	FindAssertionByTwoPartKey       = findAssertionByTwoPartKey
	FindInputSourceByTwoPartKey     = findInputSourceByTwoPartKey
	FindPolicyByARN                 = findPolicyByARN
	FindScoringConfiguration        = findScoringConfiguration
	FindServiceByARN                = findServiceByARN
	FindServiceFunctionByTwoPartKey = findServiceFunctionByTwoPartKey
	FindSystemByARN                 = findSystemByARN
	FindUserJourneyByTwoPartKey     = findUserJourneyByTwoPartKey
)

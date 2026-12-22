// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package agentregistry

// Exports for use in tests only.
var (
	ResourceRegistry       = newRegistryResource
	ResourceRegistryRecord = newRegistryRecordResource

	FindRegistryByID         = findRegistryByID
	FindRegistryRecordByARN  = findRegistryRecordByARN
	RegistryIDFromIdentifier = registryIDFromIdentifier
	ParseRecordARN           = parseRecordARN
)

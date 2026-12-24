// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package pipes

// Exports for use in tests only.
var (
	ResourcePipe = resourcePipe

	FindPipeByName           = findPipeByName
	SMKOrARNPattern          = smkOrARNPattern
	SecretsManagerARNPattern = secretsManagerARNPattern

	ExpandSourceSelfManagedKafkaParameters       = expandPipeSourceSelfManagedKafkaParameters
	ExpandUpdateSourceSelfManagedKafkaParameters = expandUpdatePipeSourceSelfManagedKafkaParameters

	ExpandUpdateSourceDynamoDBStreamParameters = expandUpdatePipeSourceDynamoDBStreamParameters
	ExpandUpdateSourceKinesisStreamParameters  = expandUpdatePipeSourceKinesisStreamParameters
)

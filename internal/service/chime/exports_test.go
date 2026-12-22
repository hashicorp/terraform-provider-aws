// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package chime

// Exports for use in tests only.
var (
	ResourceVoiceConnector                       = resourceVoiceConnector
	ResourceVoiceConnectorGroup                  = resourceVoiceConnectorGroup
	ResourceVoiceConnectorLogging                = resourceVoiceConnectorLogging
	ResourceVoiceConnectorOrigination            = resourceVoiceConnectorOrigination
	ResourceVoiceConnectorStreaming              = resourceVoiceConnectorStreaming
	ResourceVoiceConnectorTermination            = resourceVoiceConnectorTermination
	ResourceVoiceConnectorTerminationCredentials = resourceVoiceConnectorTerminationCredentials

	FindVoiceConnectorByID                       = findVoiceConnectorByID
	FindVoiceConnectorGroupByID                  = findVoiceConnectorGroupByID
	FindVoiceConnectorLoggingConfigurationByID   = findVoiceConnectorLoggingConfigurationByID
	FindVoiceConnectorOriginationByID            = findVoiceConnectorOriginationByID
	FindVoiceConnectorStreamingConfigurationByID = findVoiceConnectorStreamingConfigurationByID
	FindVoiceConnectorTerminationByID            = findVoiceConnectorTerminationByID
	FindVoiceConnectorTerminationCredentialsByID = findVoiceConnectorTerminationCredentialsByID
)

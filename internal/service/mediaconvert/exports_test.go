// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mediaconvert

// Exports for use in tests only.
var (
	ResourceJobTemplate = newJobTemplateResource
	ResourcePreset      = newPresetResource
	ResourceQueue       = resourceQueue

	FindJobTemplateByName = findJobTemplateByName
	FindPresetByName      = findPresetByName
	FindQueueByName       = findQueueByName
)

// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package errs

const (
	// ShouldBeComputedOnlySummary is the summary of the warning for an Optional+Computed attribute that
	// should be Computed only and has been configured. SDKv2 and Framework attributes share it.
	ShouldBeComputedOnlySummary = "Argument is computed"

	// ShouldBeComputedOnlyDetail is the detail of the warning for an Optional+Computed attribute that
	// should be Computed only and has been configured. SDKv2 and Framework attributes share it.
	ShouldBeComputedOnlyDetail = "This attribute is meant to be set only by the provider. The provider accepted a configured value by mistake, and configuring it isn't supported. Remove it from your configuration. A future version of the provider will reject it."
)

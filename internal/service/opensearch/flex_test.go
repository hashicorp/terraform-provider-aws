// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package opensearch

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
)

func TestExpandSoftwareUpdateOptions_useLatestServiceSoftwareForBlueGreen(t *testing.T) {
	t.Parallel()

	block := func(autoUpdate, useLatest bool) []any {
		return []any{map[string]any{
			"auto_software_update_enabled":               autoUpdate,
			"use_latest_service_software_for_blue_green": useLatest,
		}}
	}

	testCases := map[string]struct {
		in                  []any
		useLatestConfigured bool
		wantNil             bool
		wantAutoUpdate      bool
		wantUseLatestNil    bool
		wantUseLatest       bool
	}{
		"empty block": {
			in:      nil,
			wantNil: true,
		},
		// An unset bool arrives as false. It must NOT be sent, otherwise it
		// would override the AWS service default.
		"not configured is omitted": {
			in:                  block(true, false),
			useLatestConfigured: false,
			wantAutoUpdate:      true,
			wantUseLatestNil:    true,
		},
		"configured true": {
			in:                  block(false, true),
			useLatestConfigured: true,
			wantUseLatest:       true,
		},
		"configured false is sent": {
			in:                  block(true, false),
			useLatestConfigured: true,
			wantAutoUpdate:      true,
			wantUseLatest:       false,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := expandSoftwareUpdateOptions(tc.in, tc.useLatestConfigured)

			if tc.wantNil {
				if got != nil {
					t.Fatalf("expected nil, got %+v", got)
				}
				return
			}
			if got == nil {
				t.Fatal("expected non-nil result")
			}

			if aws.ToBool(got.AutoSoftwareUpdateEnabled) != tc.wantAutoUpdate {
				t.Errorf("AutoSoftwareUpdateEnabled = %v, want %v", aws.ToBool(got.AutoSoftwareUpdateEnabled), tc.wantAutoUpdate)
			}

			if tc.wantUseLatestNil {
				if got.UseLatestServiceSoftwareForBlueGreen != nil {
					t.Errorf("UseLatestServiceSoftwareForBlueGreen = %v, want nil (omitted)", *got.UseLatestServiceSoftwareForBlueGreen)
				}
				return
			}
			if got.UseLatestServiceSoftwareForBlueGreen == nil {
				t.Fatal("UseLatestServiceSoftwareForBlueGreen is nil, want it sent")
			}
			if *got.UseLatestServiceSoftwareForBlueGreen != tc.wantUseLatest {
				t.Errorf("UseLatestServiceSoftwareForBlueGreen = %v, want %v", *got.UseLatestServiceSoftwareForBlueGreen, tc.wantUseLatest)
			}
		})
	}
}

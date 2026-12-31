// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package appstream

import (
	"testing"

	awstypes "github.com/aws/aws-sdk-go-v2/service/appstream/types"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestNetworkOptimizerConfiguration(t *testing.T) {
	t.Parallel()

	if expandNetworkOptimizerConfiguration(nil) != nil || flattenNetworkOptimizerConfiguration(nil) != nil {
		t.Fatal("absent configuration should remain unset")
	}

	for _, status := range []awstypes.NetworkOptimizerStatus{awstypes.NetworkOptimizerStatusEnabled, awstypes.NetworkOptimizerStatusDisabled} {
		block := flattenNetworkOptimizerConfiguration(&awstypes.NetworkOptimizerConfiguration{Status: status})
		if len(block) != 1 || block[0].(map[string]any)[names.AttrStatus] != string(status) {
			t.Fatalf("flattening %q: got %#v", status, block)
		}
		if got := expandNetworkOptimizerConfiguration(block); got == nil || got.Status != status {
			t.Errorf("expanding %q: got %#v", status, got)
		}
	}
}

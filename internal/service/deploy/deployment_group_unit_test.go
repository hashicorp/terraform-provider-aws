// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package deploy

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/codedeploy/types"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestDeploymentQueue(t *testing.T) {
	t.Parallel()

	if expandDeploymentQueue(nil) != nil || flattenDeploymentQueue(nil, true) != nil {
		t.Fatal("absent configuration should remain unset")
	}
	if got := flattenDeploymentQueue(&types.DeploymentQueue{Status: types.DeploymentQueueStatusDisabled}, false); got != nil {
		t.Errorf("unexpected default queue: %#v", got)
	}
	if got := flattenDeploymentQueue(&types.DeploymentQueue{Status: types.DeploymentQueueStatusEnabled}, false); len(got) != 1 {
		t.Errorf("missing enabled queue on import: %#v", got)
	}

	for _, status := range []types.DeploymentQueueStatus{types.DeploymentQueueStatusEnabled, types.DeploymentQueueStatusDisabled} {
		block := flattenDeploymentQueue(&types.DeploymentQueue{Status: status}, true)
		if len(block) != 1 || block[0].(map[string]any)[names.AttrStatus] != string(status) {
			t.Fatalf("flattening %q: got %#v", status, block)
		}
		if got := expandDeploymentQueue(block); got == nil || got.Status != status {
			t.Errorf("expanding %q: got %#v", status, got)
		}
	}
}

// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package timestreaminfluxdb

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestRetainAutomatedBackupsDeleteInputs(t *testing.T) {
	t.Parallel()

	for name, value := range map[string]types.Bool{
		"omitted": types.BoolNull(),
		"unknown": types.BoolUnknown(),
		"retain":  types.BoolValue(true),
		"delete":  types.BoolValue(false),
	} {
		t.Run(name, func(t *testing.T) {
			id := types.StringValue("test")
			cluster := dbClusterResourceModel{ID: id, RetainAutomatedBackups: value}
			instance := dbInstanceResourceModel{ID: id, RetainAutomatedBackups: value}
			c := cluster.deleteInput(t.Context())
			i := instance.deleteInput(t.Context())
			if aws.ToString(c.DbClusterId) != "test" || aws.ToString(i.Identifier) != "test" {
				t.Fatal("missing delete identifier")
			}
			for resource, got := range map[string]*bool{"cluster": c.RetainAutomatedBackups, "instance": i.RetainAutomatedBackups} {
				if value.IsNull() || value.IsUnknown() {
					if got != nil {
						t.Errorf("%s: expected omitted retention, got %t", resource, *got)
					}
				} else if got == nil || *got != value.ValueBool() {
					t.Errorf("%s: expected explicit retention %t", resource, value.ValueBool())
				}
			}
		})
	}
}

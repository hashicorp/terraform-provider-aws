// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ec2

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/ec2/imds"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	awstypes "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/hashicorp/aws-sdk-go-base/v2/servicemocks"
	"github.com/hashicorp/aws-sdk-go-base/v2/tfawserr"
	"github.com/hashicorp/go-cty/cty"
	ctymsgpack "github.com/hashicorp/go-cty/cty/msgpack"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/sdkdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestMultiAvailabilityZoneSpotInstanceSchema(t *testing.T) {
	t.Parallel()

	instanceSchema := resourceInstanceSchema()
	spotSchema := resourceSpotInstanceRequest().SchemaFunc()
	for _, blockName := range []string{"ebs_block_device", "root_block_device"} {
		if _, ok := spotSchema[blockName].Elem.(*schema.Resource).Schema[multiAvailabilityZoneConfiguration]; ok {
			t.Errorf("legacy Spot %s unexpectedly supports Multi-AZ configuration", blockName)
		}
		for _, instanceSchema := range []map[string]*schema.Schema{instanceSchema, resourceInstanceSchema()} {
			blockSchema, ok := instanceSchema[blockName].Elem.(*schema.Resource).Schema[multiAvailabilityZoneConfiguration]
			if !ok {
				t.Errorf("legacy Spot schema removes Multi-AZ support from instance %s", blockName)
				continue
			}
			if !blockSchema.ForceNew {
				t.Errorf("instance %s Multi-AZ configuration does not require replacement", blockName)
			}
		}
	}
	if _, ok := spotSchema["instance_market_options"]; ok {
		t.Error("legacy Spot schema unexpectedly supports instance_market_options")
	}
	if _, ok := instanceSchema["instance_market_options"]; !ok {
		t.Error("legacy Spot schema removes instance_market_options from instance schema")
	}
}

func TestSetInstanceBlockDeviceMultiAvailabilityZoneConfiguration(t *testing.T) {
	t.Parallel()

	volume := &awstypes.Volume{
		AvailabilityZone: aws.String("test-zone-c"),
		MultiAvailabilityZoneConfiguration: &awstypes.MultiAvailabilityZoneVolumeConfiguration{
			ConfigurationType: awstypes.MultiAzConfigurationTypeMultiAz1,
			StandbyAvailabilityZones: []awstypes.StandbyVolumeAvailabilityZone{{
				AvailabilityZone: aws.String("test-zone-d"),
			}},
		},
	}

	spotBlockDevice := make(map[string]any)
	setInstanceBlockDeviceMultiAvailabilityZoneConfiguration(spotBlockDevice, volume, false)
	if _, ok := spotBlockDevice[multiAvailabilityZoneConfiguration]; ok {
		t.Error("spot block device contains Multi-AZ configuration")
	}

	instanceBlockDevice := make(map[string]any)
	setInstanceBlockDeviceMultiAvailabilityZoneConfiguration(instanceBlockDevice, volume, true)
	if _, ok := instanceBlockDevice[multiAvailabilityZoneConfiguration]; !ok {
		t.Error("instance block device does not contain Multi-AZ configuration")
	}
}

func TestCloneRootBlockDeviceForEBSOmitsMultiAvailabilityZoneConfiguration(t *testing.T) {
	t.Parallel()

	root := map[string]any{
		names.AttrDeviceName:               "/dev/sda1",
		names.AttrVolumeSize:               8,
		multiAvailabilityZoneConfiguration: []any{map[string]any{}},
	}

	clone := cloneRootBlockDeviceForEBS(root, false)
	if _, ok := clone[multiAvailabilityZoneConfiguration]; ok {
		t.Error("cloned root block device contains Multi-AZ configuration")
	}
	if got := clone[names.AttrDeviceName]; got != root[names.AttrDeviceName] {
		t.Errorf("device name = %v, want %v", got, root[names.AttrDeviceName])
	}
	if _, ok := root[multiAvailabilityZoneConfiguration]; !ok {
		t.Error("source root block device was modified")
	}
}

func TestMultiAvailabilityZoneInstanceEBSBlockDeviceSetHash(t *testing.T) {
	t.Parallel()

	setFunc := resourceInstanceSchema()["ebs_block_device"].Set
	withoutConfiguration := map[string]any{
		names.AttrDeviceName: "/dev/sdh",
		names.AttrSnapshotID: "",
	}
	withConfiguration := map[string]any{
		names.AttrDeviceName:               "/dev/sdh",
		names.AttrSnapshotID:               "",
		multiAvailabilityZoneConfiguration: []any{},
	}

	if got, want := setFunc(withConfiguration), setFunc(withoutConfiguration); got != want {
		t.Errorf("EBS block device hash with Multi-AZ schema = %d, want %d", got, want)
	}
}

func TestMultiAvailabilityZoneInstanceSchemaRequiresReplacement(t *testing.T) {
	t.Parallel()

	for _, blockName := range []string{"ebs_block_device", "root_block_device"} {
		blockSchema := resourceInstanceSchema()[blockName].Elem.(*schema.Resource).Schema[multiAvailabilityZoneConfiguration]
		if !blockSchema.ForceNew {
			t.Errorf("%s %s does not require replacement", blockName, multiAvailabilityZoneConfiguration)
		}
	}
}

func TestExpandMultiAvailabilityZoneConfiguration(t *testing.T) {
	t.Parallel()

	tfList := []any{map[string]any{
		multiAvailabilityZoneConfigurationType:         string(awstypes.MultiAzConfigurationTypeMultiAz1),
		multiAvailabilityZoneStandbyAvailabilityZone:   "test-zone-d",
		multiAvailabilityZoneStandbyAvailabilityZoneID: "use1-az6",
	}}

	got := expandMultiAvailabilityZoneConfiguration(tfList, multiAvailabilityZoneStandbyAvailabilityZoneID)
	want := &awstypes.MultiAvailabilityZoneVolumeConfigurationRequest{
		ConfigurationType: awstypes.MultiAzConfigurationTypeMultiAz1,
		StandbyAvailabilityZones: []awstypes.StandbyVolumeAvailabilityZoneRequest{{
			AvailabilityZoneId: aws.String("use1-az6"),
		}},
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("expandMultiAvailabilityZoneConfiguration() = %#v, want %#v", got, want)
	}
}

func TestRunInstancesMultiAvailabilityZoneRequestSerialization(t *testing.T) {
	t.Parallel()

	var requestValues url.Values
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parsing request form: %v", err)
		}
		requestValues = r.PostForm
		w.WriteHeader(http.StatusBadRequest)
	}))
	t.Cleanup(server.Close)

	client := ec2.New(ec2.Options{
		BaseEndpoint: aws.String(server.URL),
		Credentials:  aws.AnonymousCredentials{},
		HTTPClient:   server.Client(),
		Region:       "test-region",
		Retryer:      aws.NopRetryer{},
	})
	_, _ = client.RunInstances(t.Context(), &ec2.RunInstancesInput{
		BlockDeviceMappings: []awstypes.BlockDeviceMapping{{
			DeviceName: aws.String("/dev/sdh"),
			Ebs: &awstypes.EbsBlockDevice{
				MultiAvailabilityZoneConfiguration: expandMultiAvailabilityZoneConfigurationForBlockDevice([]any{map[string]any{
					multiAvailabilityZoneConfigurationType:         string(awstypes.MultiAzConfigurationTypeMultiAz1),
					multiAvailabilityZoneStandbyAvailabilityZone:   "test-zone-d",
					multiAvailabilityZoneStandbyAvailabilityZoneID: "use1-az6",
				}}, multiAvailabilityZoneStandbyAvailabilityZone),
				VolumeSize: aws.Int32(1),
				VolumeType: awstypes.VolumeTypeGp3,
			},
		}},
		ImageId:  aws.String("test-ami"),
		MaxCount: aws.Int32(1),
		MinCount: aws.Int32(1),
	})

	tests := map[string]string{
		"BlockDeviceMapping.1.Ebs.MultiAvailabilityZoneConfiguration.ConfigurationType":                          string(awstypes.MultiAzConfigurationTypeMultiAz1),
		"BlockDeviceMapping.1.Ebs.MultiAvailabilityZoneConfiguration.StandbyAvailabilityZone.1.AvailabilityZone": "test-zone-d",
	}
	for key, want := range tests {
		if got := requestValues.Get(key); got != want {
			t.Errorf("RunInstances request %q = %q, want %q", key, got, want)
		}
	}
	if got := requestValues.Get("BlockDeviceMapping.1.Ebs.MultiAvailabilityZoneConfiguration.StandbyAvailabilityZoneSet.1.AvailabilityZone"); got != "" {
		t.Errorf("RunInstances request contains response field name with value %q", got)
	}
	if got := requestValues.Get("BlockDeviceMapping.1.Ebs.MultiAvailabilityZoneConfiguration.StandbyAvailabilityZone.1.AvailabilityZoneId"); got != "" {
		t.Errorf("RunInstances request contains unconfigured Availability Zone ID %q", got)
	}
}

func TestExpandMultiAvailabilityZoneConfigurationForModify(t *testing.T) {
	t.Parallel()

	tfList := []any{map[string]any{
		multiAvailabilityZoneConfigurationType:         string(awstypes.MultiAzConfigurationTypeMultiAz1),
		multiAvailabilityZoneStandbyAvailabilityZone:   "test-zone-d",
		multiAvailabilityZoneStandbyAvailabilityZoneID: "use1-az6",
	}}

	got := expandMultiAvailabilityZoneConfigurationForModify(tfList, multiAvailabilityZoneStandbyAvailabilityZoneID)
	want := &awstypes.MultiAvailabilityZoneVolumeConfigurationModifyRequest{
		ConfigurationType: awstypes.MultiAzConfigurationTypeMultiAz1,
		StandbyAvailabilityZones: []awstypes.StandbyVolumeAvailabilityZoneRequest{{
			AvailabilityZoneId: aws.String("use1-az6"),
		}},
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("expandMultiAvailabilityZoneConfigurationForModify() = %#v, want %#v", got, want)
	}
}

func TestFlattenMultiAvailabilityZoneConfiguration(t *testing.T) {
	t.Parallel()

	volume := &awstypes.Volume{
		AvailabilityZone:   aws.String("test-zone-c"),
		AvailabilityZoneId: aws.String("use1-az4"),
		MultiAvailabilityZoneConfiguration: &awstypes.MultiAvailabilityZoneVolumeConfiguration{
			ConfigurationType: awstypes.MultiAzConfigurationTypeMultiAz1,
			StandbyAvailabilityZones: []awstypes.StandbyVolumeAvailabilityZone{{
				AvailabilityZone:   aws.String("test-zone-d"),
				AvailabilityZoneId: aws.String("use1-az6"),
			}},
		},
	}

	got := flattenMultiAvailabilityZoneConfiguration(volume)
	want := []any{map[string]any{
		multiAvailabilityZoneActiveAvailabilityZone:    "test-zone-c",
		multiAvailabilityZoneActiveAvailabilityZoneID:  "use1-az4",
		multiAvailabilityZoneConfigurationType:         string(awstypes.MultiAzConfigurationTypeMultiAz1),
		multiAvailabilityZoneStandbyAvailabilityZone:   "test-zone-d",
		multiAvailabilityZoneStandbyAvailabilityZoneID: "use1-az6",
	}}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("flattenMultiAvailabilityZoneConfiguration() = %#v, want %#v", got, want)
	}
	if got := flattenMultiAvailabilityZoneConfiguration(&awstypes.Volume{}); got != nil {
		t.Errorf("flattenMultiAvailabilityZoneConfiguration() = %#v, want nil", got)
	}
}

func TestValidateMultiAvailabilityZoneConfiguration(t *testing.T) {
	t.Parallel()

	validConfiguration := []any{map[string]any{
		multiAvailabilityZoneConfigurationType:       string(awstypes.MultiAzConfigurationTypeMultiAz1),
		multiAvailabilityZoneStandbyAvailabilityZone: "test-zone-d",
	}}

	tests := map[string]struct {
		volumeType         awstypes.VolumeType
		multiAttachEnabled bool
		outpostARN         string
		wantErr            bool
	}{
		"valid gp3": {
			volumeType: awstypes.VolumeTypeGp3,
		},
		"valid io2": {
			volumeType: awstypes.VolumeTypeIo2,
		},
		"unsupported volume type": {
			volumeType: awstypes.VolumeTypeGp2,
			wantErr:    true,
		},
		"multi attach": {
			volumeType:         awstypes.VolumeTypeIo2,
			multiAttachEnabled: true,
			wantErr:            true,
		},
		"outpost": {
			volumeType: awstypes.VolumeTypeGp3,
			outpostARN: "test-outpost-arn",
			wantErr:    true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			err := validateMultiAvailabilityZoneConfiguration(
				test.multiAttachEnabled,
				test.outpostARN,
				validConfiguration,
			)
			if err == nil {
				err = validateMultiAvailabilityZoneVolumeType(test.volumeType)
			}
			if (err != nil) != test.wantErr {
				t.Errorf("validateMultiAvailabilityZoneConfiguration() error = %v, wantErr %t", err, test.wantErr)
			}
		})
	}
}

func TestValidateRawMultiAvailabilityZoneConfiguration(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		standbyAvailabilityZone   cty.Value
		standbyAvailabilityZoneID cty.Value
		wantErr                   bool
	}{
		"Availability Zone name": {
			standbyAvailabilityZone:   cty.StringVal("test-zone-d"),
			standbyAvailabilityZoneID: cty.NullVal(cty.String),
		},
		"Availability Zone ID": {
			standbyAvailabilityZone:   cty.NullVal(cty.String),
			standbyAvailabilityZoneID: cty.StringVal("use1-az6"),
		},
		"missing": {
			standbyAvailabilityZone:   cty.NullVal(cty.String),
			standbyAvailabilityZoneID: cty.NullVal(cty.String),
			wantErr:                   true,
		},
		"both": {
			standbyAvailabilityZone:   cty.StringVal("test-zone-d"),
			standbyAvailabilityZoneID: cty.StringVal("use1-az6"),
			wantErr:                   true,
		},
		"unknown": {
			standbyAvailabilityZone:   cty.UnknownVal(cty.String),
			standbyAvailabilityZoneID: cty.NullVal(cty.String),
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			tfList := cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{
				multiAvailabilityZoneStandbyAvailabilityZone:   test.standbyAvailabilityZone,
				multiAvailabilityZoneStandbyAvailabilityZoneID: test.standbyAvailabilityZoneID,
			})})
			err := validateRawMultiAvailabilityZoneConfiguration(tfList)
			if (err != nil) != test.wantErr {
				t.Errorf("validateRawMultiAvailabilityZoneConfiguration() error = %v, wantErr %t", err, test.wantErr)
			}
		})
	}
}

func TestValidateRawMultiAvailabilityZoneVolumeType(t *testing.T) {
	t.Parallel()

	configuration := cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{
		multiAvailabilityZoneConfigurationType:         cty.StringVal(string(awstypes.MultiAzConfigurationTypeMultiAz1)),
		multiAvailabilityZoneStandbyAvailabilityZone:   cty.StringVal("test-zone-d"),
		multiAvailabilityZoneStandbyAvailabilityZoneID: cty.NullVal(cty.String),
	})})
	tests := map[string]struct {
		volumeType         cty.Value
		fallbackVolumeType awstypes.VolumeType
		wantErr            bool
	}{
		"gp3": {
			volumeType: cty.StringVal(string(awstypes.VolumeTypeGp3)),
		},
		"io2": {
			volumeType: cty.StringVal(string(awstypes.VolumeTypeIo2)),
		},
		"unsupported": {
			volumeType: cty.StringVal(string(awstypes.VolumeTypeGp2)),
			wantErr:    true,
		},
		"omitted": {
			volumeType: cty.NullVal(cty.String),
			wantErr:    true,
		},
		"omitted from existing gp3 volume": {
			volumeType:         cty.NullVal(cty.String),
			fallbackVolumeType: awstypes.VolumeTypeGp3,
		},
		"unknown": {
			volumeType: cty.UnknownVal(cty.String),
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			err := validateRawMultiAvailabilityZoneVolumeType(test.volumeType, configuration, test.fallbackVolumeType)
			if (err != nil) != test.wantErr {
				t.Errorf("validateRawMultiAvailabilityZoneVolumeType() error = %v, wantErr %t", err, test.wantErr)
			}
		})
	}
}

func TestConfiguredMultiAvailabilityZoneStandbySelector(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		standbyAvailabilityZone   cty.Value
		standbyAvailabilityZoneID cty.Value
		want                      string
	}{
		"Availability Zone name": {
			standbyAvailabilityZone:   cty.StringVal("test-zone-d"),
			standbyAvailabilityZoneID: cty.NullVal(cty.String),
			want:                      multiAvailabilityZoneStandbyAvailabilityZone,
		},
		"Availability Zone ID": {
			standbyAvailabilityZone:   cty.NullVal(cty.String),
			standbyAvailabilityZoneID: cty.StringVal("use1-az6"),
			want:                      multiAvailabilityZoneStandbyAvailabilityZoneID,
		},
		"unknown": {
			standbyAvailabilityZone:   cty.UnknownVal(cty.String),
			standbyAvailabilityZoneID: cty.NullVal(cty.String),
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			tfList := cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{
				multiAvailabilityZoneStandbyAvailabilityZone:   test.standbyAvailabilityZone,
				multiAvailabilityZoneStandbyAvailabilityZoneID: test.standbyAvailabilityZoneID,
			})})
			if got := configuredMultiAvailabilityZoneStandbySelector(tfList); got != test.want {
				t.Errorf("configuredMultiAvailabilityZoneStandbySelector() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestPlannedMultiAvailabilityZoneConfiguration(t *testing.T) {
	t.Parallel()

	prior := []any{map[string]any{
		multiAvailabilityZoneStandbyAvailabilityZone:   "test-zone-a",
		multiAvailabilityZoneStandbyAvailabilityZoneID: "use1-az1",
	}}
	tests := map[string]struct {
		name, id  string
		want      string
		wantError bool
	}{
		"both ignored": {"test-zone-a", "use1-az1", "", false},
		"ignored ID":   {"test-zone-b", "use1-az1", multiAvailabilityZoneStandbyAvailabilityZone, false},
		"ignored name": {"test-zone-a", "use1-az2", multiAvailabilityZoneStandbyAvailabilityZoneID, false},
		"ambiguous":    {"test-zone-b", "use1-az2", "", true},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			configuration := cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{
				multiAvailabilityZoneStandbyAvailabilityZone:   cty.StringVal(test.name),
				multiAvailabilityZoneStandbyAvailabilityZoneID: cty.StringVal(test.id),
			})})
			planned, err := plannedMultiAvailabilityZoneConfiguration(configuration, prior)
			if (err != nil) != test.wantError {
				t.Fatalf("planning standby selectors: %v", err)
			}
			if err == nil && configuredMultiAvailabilityZoneStandbySelector(planned) != test.want {
				t.Errorf("planned standby selector = %q, want %q", configuredMultiAvailabilityZoneStandbySelector(planned), test.want)
			}
		})
	}
}

func TestConfiguredBlockDeviceMultiAvailabilityZoneStandbySelector(t *testing.T) {
	t.Parallel()

	configuration := func(availabilityZone, availabilityZoneID cty.Value) cty.Value {
		return cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{
			multiAvailabilityZoneConfigurationType:         cty.StringVal(string(awstypes.MultiAzConfigurationTypeMultiAz1)),
			multiAvailabilityZoneStandbyAvailabilityZone:   availabilityZone,
			multiAvailabilityZoneStandbyAvailabilityZoneID: availabilityZoneID,
		})})
	}
	blockDevices := cty.SetVal([]cty.Value{
		cty.ObjectVal(map[string]cty.Value{
			names.AttrDeviceName:               cty.StringVal("/dev/sdf"),
			multiAvailabilityZoneConfiguration: configuration(cty.StringVal("test-zone-d"), cty.NullVal(cty.String)),
		}),
		cty.ObjectVal(map[string]cty.Value{
			names.AttrDeviceName:               cty.StringVal("/dev/sdg"),
			multiAvailabilityZoneConfiguration: configuration(cty.NullVal(cty.String), cty.StringVal("use1-az6")),
		}),
	})

	if got := configuredBlockDeviceMultiAvailabilityZoneStandbySelector(blockDevices, "/dev/sdg"); got != multiAvailabilityZoneStandbyAvailabilityZoneID {
		t.Errorf("configuredBlockDeviceMultiAvailabilityZoneStandbySelector() = %q, want %q", got, multiAvailabilityZoneStandbyAvailabilityZoneID)
	}
	if got := configuredBlockDeviceMultiAvailabilityZoneStandbySelector(blockDevices, "/dev/sdh"); got != "" {
		t.Errorf("configuredBlockDeviceMultiAvailabilityZoneStandbySelector() = %q, want empty", got)
	}
}

func TestMultiAvailabilityZoneRoleSwapEquivalent(t *testing.T) {
	t.Parallel()

	currentConfiguration := map[string]any{
		multiAvailabilityZoneActiveAvailabilityZone:    "test-zone-d",
		multiAvailabilityZoneActiveAvailabilityZoneID:  "use1-az6",
		multiAvailabilityZoneStandbyAvailabilityZone:   "test-zone-c",
		multiAvailabilityZoneStandbyAvailabilityZoneID: "use1-az4",
	}

	if !multiAvailabilityZoneStandbyRoleSwapEquivalent(currentConfiguration, "test-zone-c", "test-zone-c", false, "test-zone-d") {
		t.Error("Availability Zone name role swap is not equivalent")
	}
	if !multiAvailabilityZoneStandbyRoleSwapEquivalent(currentConfiguration, "test-zone-c", "test-zone-c", true, "use1-az6") {
		t.Error("Availability Zone ID role swap is not equivalent")
	}
	if multiAvailabilityZoneStandbyRoleSwapEquivalent(currentConfiguration, "test-zone-c", "test-zone-c", false, "test-zone-a") {
		t.Error("unrelated topology is equivalent")
	}
	if multiAvailabilityZoneStandbyRoleSwapEquivalent(currentConfiguration, "test-zone-d", "test-zone-d", false, "test-zone-d") {
		t.Error("duplicate primary and standby Availability Zones are equivalent")
	}
	if multiAvailabilityZoneStandbyRoleSwapEquivalent(currentConfiguration, "test-zone-d", "test-zone-d", true, "use1-az6") {
		t.Error("duplicate primary and standby Availability Zone IDs are equivalent")
	}
	if multiAvailabilityZoneStandbyRoleSwapEquivalent(currentConfiguration, "test-zone-a", "test-zone-b", false, "test-zone-d") {
		t.Error("changed configuration anchor outside the current topology is equivalent")
	}
	if !multiAvailabilityZoneStandbyRoleSwapEquivalent(currentConfiguration, "test-zone-a", "test-zone-a", false, "test-zone-d") {
		t.Error("unchanged configuration anchor after relocation is not equivalent")
	}
}

func TestMultiAvailabilityZoneStandbyResourceDiff(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		primaryAvailabilityZone          string
		activeAvailabilityZone           string
		activeAvailabilityZoneID         string
		standbyAvailabilityZone          string
		standbyAvailabilityZoneID        string
		desiredStandbyAvailabilityZone   string
		desiredStandbyAvailabilityZoneID string
		wantChange                       bool
		wantErr                          bool
	}{
		"duplicate primary and standby": {

			primaryAvailabilityZone:          "test-zone-c",
			activeAvailabilityZone:           "test-zone-c",
			activeAvailabilityZoneID:         "use1-az4",
			standbyAvailabilityZone:          "test-zone-d",
			standbyAvailabilityZoneID:        "use1-az6",
			desiredStandbyAvailabilityZone:   "test-zone-c",
			desiredStandbyAvailabilityZoneID: "use1-az4",
			wantErr:                          true,
		},
		"duplicate primary and standby after failover": {

			primaryAvailabilityZone:          "test-zone-c",
			activeAvailabilityZone:           "test-zone-d",
			activeAvailabilityZoneID:         "use1-az6",
			standbyAvailabilityZone:          "test-zone-c",
			standbyAvailabilityZoneID:        "use1-az4",
			desiredStandbyAvailabilityZone:   "test-zone-c",
			desiredStandbyAvailabilityZoneID: "use1-az4",
			wantErr:                          true,
		},
		"role swap": {

			primaryAvailabilityZone:          "test-zone-c",
			activeAvailabilityZone:           "test-zone-d",
			activeAvailabilityZoneID:         "use1-az6",
			standbyAvailabilityZone:          "test-zone-c",
			standbyAvailabilityZoneID:        "use1-az4",
			desiredStandbyAvailabilityZone:   "test-zone-d",
			desiredStandbyAvailabilityZoneID: "use1-az6",
		},
		"role swap after import": {

			primaryAvailabilityZone:          "test-zone-c",
			activeAvailabilityZone:           "test-zone-d",
			activeAvailabilityZoneID:         "use1-az6",
			standbyAvailabilityZone:          "test-zone-c",
			standbyAvailabilityZoneID:        "use1-az4",
			desiredStandbyAvailabilityZone:   "test-zone-d",
			desiredStandbyAvailabilityZoneID: "use1-az6",
		},
		"current active creation AZ with standby relocation": {

			primaryAvailabilityZone:          "test-zone-d",
			activeAvailabilityZone:           "test-zone-d",
			activeAvailabilityZoneID:         "use1-az6",
			standbyAvailabilityZone:          "test-zone-a",
			standbyAvailabilityZoneID:        "use1-az2",
			desiredStandbyAvailabilityZone:   "test-zone-c",
			desiredStandbyAvailabilityZoneID: "use1-az4",
			wantChange:                       true,
		},
		"current standby creation AZ with standby relocation": {

			primaryAvailabilityZone:          "test-zone-c",
			activeAvailabilityZone:           "test-zone-d",
			activeAvailabilityZoneID:         "use1-az6",
			standbyAvailabilityZone:          "test-zone-c",
			standbyAvailabilityZoneID:        "use1-az4",
			desiredStandbyAvailabilityZone:   "test-zone-a",
			desiredStandbyAvailabilityZoneID: "use1-az2",
			wantChange:                       true,
		},
		"standby relocation": {

			primaryAvailabilityZone:          "test-zone-c",
			activeAvailabilityZone:           "test-zone-c",
			activeAvailabilityZoneID:         "use1-az4",
			standbyAvailabilityZone:          "test-zone-d",
			standbyAvailabilityZoneID:        "use1-az6",
			desiredStandbyAvailabilityZone:   "test-zone-a",
			desiredStandbyAvailabilityZoneID: "use1-az2",
			wantChange:                       true,
		},
		"standby relocation after failover": {

			primaryAvailabilityZone:          "test-zone-c",
			activeAvailabilityZone:           "test-zone-d",
			activeAvailabilityZoneID:         "use1-az6",
			standbyAvailabilityZone:          "test-zone-c",
			standbyAvailabilityZoneID:        "use1-az4",
			desiredStandbyAvailabilityZone:   "test-zone-a",
			desiredStandbyAvailabilityZoneID: "use1-az2",
			wantChange:                       true,
		},
		"role swap after relocation": {

			primaryAvailabilityZone:          "test-zone-c",
			activeAvailabilityZone:           "test-zone-a",
			activeAvailabilityZoneID:         "use1-az2",
			standbyAvailabilityZone:          "test-zone-d",
			standbyAvailabilityZoneID:        "use1-az6",
			desiredStandbyAvailabilityZone:   "test-zone-a",
			desiredStandbyAvailabilityZoneID: "use1-az2",
		},
		"changed creation AZ outside topology with role swap": {

			primaryAvailabilityZone:          "test-zone-b",
			activeAvailabilityZone:           "test-zone-d",
			activeAvailabilityZoneID:         "use1-az6",
			standbyAvailabilityZone:          "test-zone-c",
			standbyAvailabilityZoneID:        "use1-az4",
			desiredStandbyAvailabilityZone:   "test-zone-d",
			desiredStandbyAvailabilityZoneID: "use1-az6",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			for _, standbySelector := range []string{multiAvailabilityZoneStandbyAvailabilityZone, multiAvailabilityZoneStandbyAvailabilityZoneID} {
				t.Run(standbySelector, func(t *testing.T) {
					t.Parallel()

					standbyValue := test.desiredStandbyAvailabilityZone
					if standbySelector == multiAvailabilityZoneStandbyAvailabilityZoneID {
						standbyValue = test.desiredStandbyAvailabilityZoneID
					}
					// acctest constants cause an import cycle in same-package tests.
					state := &terraform.InstanceState{
						ID: "vol-1234567890abcdef0",
						Attributes: map[string]string{
							names.AttrAvailabilityZone:                test.activeAvailabilityZone,
							names.AttrEncrypted:                       "false", // nosemgrep:ci.literal-False-string-test-constant
							"final_snapshot":                          "false", // nosemgrep:ci.literal-False-string-test-constant
							names.AttrIOPS:                            "3000",
							names.AttrKMSKeyID:                        "",
							"multi_attach_enabled":                    "false", // nosemgrep:ci.literal-False-string-test-constant
							names.AttrOutpostARN:                      "",
							names.AttrSize:                            "1",
							names.AttrSnapshotID:                      "",
							names.AttrThroughput:                      "125",
							names.AttrType:                            string(awstypes.VolumeTypeGp3),
							"volume_initialization_rate":              "0",
							multiAvailabilityZoneConfiguration + ".#": "1",
							multiAvailabilityZoneConfiguration + ".0." + multiAvailabilityZoneConfigurationType:         string(awstypes.MultiAzConfigurationTypeMultiAz1),
							multiAvailabilityZoneConfiguration + ".0." + multiAvailabilityZoneActiveAvailabilityZone:    test.activeAvailabilityZone,
							multiAvailabilityZoneConfiguration + ".0." + multiAvailabilityZoneActiveAvailabilityZoneID:  test.activeAvailabilityZoneID,
							multiAvailabilityZoneConfiguration + ".0." + multiAvailabilityZoneStandbyAvailabilityZone:   test.standbyAvailabilityZone,
							multiAvailabilityZoneConfiguration + ".0." + multiAvailabilityZoneStandbyAvailabilityZoneID: test.standbyAvailabilityZoneID,
						},
					}
					config := terraform.NewResourceConfigRaw(map[string]any{
						names.AttrAvailabilityZone: test.primaryAvailabilityZone,
						names.AttrSize:             1,
						names.AttrType:             string(awstypes.VolumeTypeGp3),
						multiAvailabilityZoneConfiguration: []any{map[string]any{
							multiAvailabilityZoneConfigurationType: string(awstypes.MultiAzConfigurationTypeMultiAz1),
							standbySelector:                        standbyValue,
						}},
					})
					volumeResource := resourceEBSVolume()
					rawConfig, err := volumeResource.CoreConfigSchema().CoerceValue(cty.ObjectVal(map[string]cty.Value{
						names.AttrAvailabilityZone: cty.StringVal(test.primaryAvailabilityZone),
						names.AttrSize:             cty.NumberIntVal(1),
						names.AttrType:             cty.StringVal(string(awstypes.VolumeTypeGp3)),
						multiAvailabilityZoneConfiguration: cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{
							multiAvailabilityZoneConfigurationType: cty.StringVal(string(awstypes.MultiAzConfigurationTypeMultiAz1)),
							standbySelector:                        cty.StringVal(standbyValue),
						})}),
					}))
					if err != nil {
						t.Fatalf("coercing EBS Volume raw configuration: %v", err)
					}
					state.RawConfig = rawConfig
					config.CtyValue = rawConfig

					diff, err := volumeResource.Diff(t.Context(), state, config, nil)
					if test.wantErr {
						if err == nil {
							t.Fatal("diff validation succeeded, want an error")
						}
						if !strings.Contains(err.Error(), "must differ from") {
							t.Fatalf("diff validation error = %v, want duplicate Availability Zones", err)
						}
						return
					}
					if err != nil {
						t.Fatalf("computing EBS Volume diff: %v", err)
					}
					if diff == nil {
						if test.wantChange {
							t.Fatal("diff is empty, want a change")
						}
						return
					}
					if diff.RequiresNew() {
						t.Error("unexpected replacement")
					}
					if diff.Attributes[names.AttrAvailabilityZone] != nil {
						t.Error("unexpected Availability Zone change")
					}
					path := multiAvailabilityZoneConfiguration + ".0." + standbySelector
					attributeDiff := diff.Attributes[path]
					if got := attributeDiff != nil; got != test.wantChange {
						t.Fatalf("standby change = %t, want %t; diff: %#v", got, test.wantChange, diff.Attributes)
					}
					if attributeDiff != nil && attributeDiff.New != standbyValue {
						t.Errorf("standby value = %q, want %q", attributeDiff.New, standbyValue)
					}
				})
			}
		})
	}
}

func TestEBSVolumeMultiAvailabilityZoneConfigurationKnownnessDiff(t *testing.T) {
	t.Parallel()

	volumeResource := resourceEBSVolume()
	blockType := volumeResource.CoreConfigSchema().ImpliedType().AttributeType(multiAvailabilityZoneConfiguration)
	knownConfiguration := cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{
		multiAvailabilityZoneConfigurationType:       cty.StringVal("multi-az-1"),
		multiAvailabilityZoneStandbyAvailabilityZone: cty.StringVal("test-zone-d"),
	})})
	unknownStandbyConfiguration := cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{
		multiAvailabilityZoneConfigurationType:       cty.StringVal("multi-az-1"),
		multiAvailabilityZoneStandbyAvailabilityZone: cty.UnknownVal(cty.String),
	})})
	tests := map[string]struct {
		previousMultiAZ         bool
		configuration           cty.Value
		availabilityZone        string
		unknownAvailabilityZone bool
		wantReplace             bool
		wantComputed            bool
	}{
		"unknown existing SAZ": {configuration: cty.UnknownVal(blockType), wantReplace: true, wantComputed: true},
		"unknown existing MAZ": {previousMultiAZ: true, configuration: cty.UnknownVal(blockType), wantReplace: true, wantComputed: true},
		"null removes MAZ":     {previousMultiAZ: true, configuration: cty.NullVal(blockType), wantReplace: true},
		"empty removes MAZ":    {previousMultiAZ: true, configuration: cty.ListValEmpty(blockType.ElementType()), wantReplace: true},
		"known adds MAZ":       {configuration: knownConfiguration, wantReplace: true},
		"known unchanged MAZ":  {previousMultiAZ: true, configuration: knownConfiguration},
		"unknown standby":      {previousMultiAZ: true, configuration: unknownStandbyConfiguration},
		"unchanged SAZ":        {configuration: cty.NullVal(blockType)},
		"changed SAZ AZ":       {configuration: cty.NullVal(blockType), availabilityZone: "test-zone-a", wantReplace: true},
		"unknown SAZ AZ":       {configuration: cty.NullVal(blockType), unknownAvailabilityZone: true, wantReplace: true},
		"unknown MAZ AZ":       {previousMultiAZ: true, configuration: knownConfiguration, unknownAvailabilityZone: true},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			resource := resourceEBSVolume()
			data := schema.TestResourceDataRaw(t, resource.SchemaMap(), map[string]any{
				names.AttrAvailabilityZone: "test-zone-c",
				names.AttrSize:             1,
				names.AttrType:             "gp3",
				names.AttrIOPS:             3000,
				names.AttrThroughput:       125,
				names.AttrTags:             map[string]any{},
				names.AttrTagsAll:          map[string]any{},
			})
			if test.previousMultiAZ {
				if err := data.Set(multiAvailabilityZoneConfiguration, []any{map[string]any{
					multiAvailabilityZoneConfigurationType:         "multi-az-1",
					multiAvailabilityZoneActiveAvailabilityZone:    "test-zone-c",
					multiAvailabilityZoneActiveAvailabilityZoneID:  "use1-az4",
					multiAvailabilityZoneStandbyAvailabilityZone:   "test-zone-d",
					multiAvailabilityZoneStandbyAvailabilityZoneID: "use1-az6",
				}}); err != nil {
					t.Fatal(err)
				}
			} else if err := data.Set(multiAvailabilityZoneConfiguration, []any{}); err != nil {
				t.Fatal(err)
			}
			data.SetId("vol-1234567890abcdef0")
			state := data.State()
			availabilityZone := "test-zone-c"
			if test.availabilityZone != "" {
				availabilityZone = test.availabilityZone
			}
			rawAvailabilityZone := cty.StringVal(availabilityZone)
			if test.unknownAvailabilityZone {
				rawAvailabilityZone = cty.UnknownVal(cty.String)
			}
			rawConfig, err := resource.CoreConfigSchema().CoerceValue(cty.ObjectVal(map[string]cty.Value{
				names.AttrAvailabilityZone:         rawAvailabilityZone,
				names.AttrSize:                     cty.NumberIntVal(1),
				names.AttrType:                     cty.StringVal("gp3"),
				multiAvailabilityZoneConfiguration: test.configuration,
			}))
			if err != nil {
				t.Fatal(err)
			}
			state.RawConfig = rawConfig
			config := terraform.NewResourceConfigShimmed(rawConfig, resource.CoreConfigSchema())
			config.CtyValue = rawConfig
			diff, err := resource.Diff(t.Context(), state, config, nil)
			if err != nil {
				t.Fatalf("computing EBS Volume diff: %v", err)
			}
			if got := diff != nil && diff.RequiresNew(); got != test.wantReplace {
				t.Errorf("replacement = %t, want %t; diff: %#v", got, test.wantReplace, diff)
			}
			if test.unknownAvailabilityZone && !test.previousMultiAZ {
				if diff == nil {
					t.Fatal("unknown Availability Zone produces no diff")
				}
				availabilityZoneDiff := diff.Attributes[names.AttrAvailabilityZone]
				if availabilityZoneDiff == nil || !availabilityZoneDiff.NewComputed || !availabilityZoneDiff.RequiresNew {
					t.Errorf("unknown Availability Zone diff = %#v, want computed and replacement", availabilityZoneDiff)
				}
			}
			if test.wantComputed {
				if diff == nil {
					t.Fatal("unknown MAZ configuration produces no diff")
				}
				wantOldCount := "0"
				if test.previousMultiAZ {
					wantOldCount = "1"
				}
				count := diff.Attributes[multiAvailabilityZoneConfiguration+".#"]
				if count == nil || count.Old != wantOldCount || !count.NewComputed || count.RequiresNew != test.wantReplace {
					t.Errorf("unknown MAZ count diff = %#v, want old count %q and computed with replacement = %t", count, wantOldCount, test.wantReplace)
				}
			}
		})
	}
}

func TestEBSVolumeMultiAvailabilityZonePresenceSDKLifecycle(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		previousMultiAZ bool
		resolvedMultiAZ bool
		unknownChild    bool
		unknownPrimary  bool
	}{
		"SAZ resolves absent":  {},
		"SAZ resolves present": {resolvedMultiAZ: true},
		"MAZ resolves absent":  {previousMultiAZ: true},
		"MAZ resolves present": {previousMultiAZ: true, resolvedMultiAZ: true},
		"MAZ unknown child":    {previousMultiAZ: true, resolvedMultiAZ: true, unknownChild: true},
		"SAZ unknown primary":  {unknownPrimary: true},
		"MAZ unknown primary":  {previousMultiAZ: true, resolvedMultiAZ: true, unknownPrimary: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			resource := resourceEBSVolume()
			var creates, updates, deletes int
			resource.CreateWithoutTimeout = func(_ context.Context, d *schema.ResourceData, _ any) diag.Diagnostics {
				creates++
				d.SetId("vol-new")
				return nil
			}
			resource.UpdateWithoutTimeout = func(_ context.Context, d *schema.ResourceData, _ any) diag.Diagnostics {
				updates++
				oldConfiguration, newConfiguration := d.GetChange(multiAvailabilityZoneConfiguration)
				if (len(oldConfiguration.([]any)) == 0) != (len(newConfiguration.([]any)) == 0) {
					return sdkdiag.AppendErrorf(nil, "MAZ presence cannot change in-place")
				}
				return nil
			}
			resource.DeleteWithoutTimeout = func(context.Context, *schema.ResourceData, any) diag.Diagnostics {
				deletes++
				return nil
			}
			resource.ReadWithoutTimeout = func(context.Context, *schema.ResourceData, any) diag.Diagnostics {
				return nil
			}
			data := schema.TestResourceDataRaw(t, resource.SchemaMap(), map[string]any{
				names.AttrAvailabilityZone: "test-zone-c",
				names.AttrSize:             1,
				names.AttrType:             "gp3",
				names.AttrIOPS:             3000,
				names.AttrThroughput:       125,
				names.AttrTags:             map[string]any{},
				names.AttrTagsAll:          map[string]any{},
			})
			if test.previousMultiAZ {
				if err := data.Set(multiAvailabilityZoneConfiguration, []any{map[string]any{
					multiAvailabilityZoneConfigurationType:       "multi-az-1",
					multiAvailabilityZoneActiveAvailabilityZone:  "test-zone-c",
					multiAvailabilityZoneStandbyAvailabilityZone: "test-zone-d",
				}}); err != nil {
					t.Fatal(err)
				}
			}
			data.SetId("vol-existing")
			stateType := resource.CoreConfigSchema().ImpliedType()
			blockType := stateType.AttributeType(multiAvailabilityZoneConfiguration)
			prior, err := data.State().AttrsAsObjectValue(stateType)
			if err != nil {
				t.Fatal(err)
			}
			encode := func(value cty.Value) *tfprotov5.DynamicValue {
				bytes, err := ctymsgpack.Marshal(value, stateType)
				if err != nil {
					t.Fatal(err)
				}
				return &tfprotov5.DynamicValue{MsgPack: bytes}
			}
			decode := func(value *tfprotov5.DynamicValue) cty.Value {
				result, err := ctymsgpack.Unmarshal(value.MsgPack, stateType)
				if err != nil {
					t.Fatal(err)
				}
				return result
			}
			checkDiagnostics := func(diagnostics []*tfprotov5.Diagnostic) {
				t.Helper()
				for _, diagnostic := range diagnostics {
					if diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
						t.Fatalf("SDK lifecycle error: %s: %s", diagnostic.Summary, diagnostic.Detail)
					}
				}
			}
			rawAvailabilityZone := cty.StringVal("test-zone-c")
			if test.unknownPrimary {
				rawAvailabilityZone = cty.UnknownVal(cty.String)
			}
			config := func(configuration cty.Value) cty.Value {
				value, err := resource.CoreConfigSchema().CoerceValue(cty.ObjectVal(map[string]cty.Value{
					names.AttrAvailabilityZone:         rawAvailabilityZone,
					names.AttrSize:                     cty.NumberIntVal(1),
					names.AttrType:                     cty.StringVal("gp3"),
					multiAvailabilityZoneConfiguration: configuration,
				}))
				if err != nil {
					t.Fatal(err)
				}
				return value
			}
			configuration := cty.UnknownVal(blockType)
			if test.unknownChild {
				configuration = cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{
					multiAvailabilityZoneConfigurationType:       cty.StringVal("multi-az-1"),
					multiAvailabilityZoneStandbyAvailabilityZone: cty.UnknownVal(cty.String),
				})})
			}
			if test.unknownPrimary {
				configuration = cty.ListValEmpty(blockType.ElementType())
				if test.previousMultiAZ {
					configuration = cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{
						multiAvailabilityZoneConfigurationType:       cty.StringVal("multi-az-1"),
						multiAvailabilityZoneStandbyAvailabilityZone: cty.StringVal("test-zone-d"),
					})})
				}
			}
			rawConfig := config(configuration)
			proposed := prior.AsValueMap()
			proposed[names.AttrAvailabilityZone] = rawAvailabilityZone
			proposed[multiAvailabilityZoneConfiguration] = rawConfig.GetAttr(multiAvailabilityZoneConfiguration)
			server := schema.NewGRPCProviderServer(&schema.Provider{
				ResourcesMap: map[string]*schema.Resource{"aws_ebs_volume": resource},
			})
			planned, err := server.PlanResourceChange(t.Context(), &tfprotov5.PlanResourceChangeRequest{
				TypeName: "aws_ebs_volume", PriorState: encode(prior),
				Config: encode(rawConfig), ProposedNewState: encode(cty.ObjectVal(proposed)),
			})
			if err != nil {
				t.Fatal(err)
			}
			checkDiagnostics(planned.Diagnostics)
			wantReplace := !test.unknownChild && (!test.unknownPrimary || !test.previousMultiAZ)
			if got := len(planned.RequiresReplace) != 0; got != wantReplace {
				t.Fatalf("initial SDK replacement = %t, want %t; paths: %v", got, wantReplace, planned.RequiresReplace)
			}
			t.Logf("initial replacement paths: %v", planned.RequiresReplace)
			if test.unknownPrimary && !test.previousMultiAZ {
				var replacesAvailabilityZone bool
				for _, path := range planned.RequiresReplace {
					if path.String() == fmt.Sprintf("AttributeName(%q)", names.AttrAvailabilityZone) {
						replacesAvailabilityZone = true
					}
				}
				if !replacesAvailabilityZone || decode(planned.PlannedState).GetAttr(names.AttrAvailabilityZone).IsKnown() {
					t.Fatal("unknown primary does not produce an unknown replacement Availability Zone")
				}
			}
			applyPrior := prior
			if wantReplace {
				destroyed, err := server.ApplyResourceChange(t.Context(), &tfprotov5.ApplyResourceChangeRequest{
					TypeName: "aws_ebs_volume", PriorState: encode(prior),
					Config: encode(rawConfig), PlannedState: encode(cty.NullVal(stateType)),
				})
				if err != nil {
					t.Fatal(err)
				}
				checkDiagnostics(destroyed.Diagnostics)
				applyPrior = decode(destroyed.NewState)
				if !applyPrior.IsNull() {
					t.Fatal("replacement destroy retains the old instance")
				}
			}
			configuration = cty.ListValEmpty(blockType.ElementType())
			if test.resolvedMultiAZ {
				configuration = cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{
					multiAvailabilityZoneConfigurationType:       cty.StringVal("multi-az-1"),
					multiAvailabilityZoneStandbyAvailabilityZone: cty.StringVal("test-zone-d"),
				})})
			}
			rawAvailabilityZone = cty.StringVal("test-zone-c")
			rawConfig = config(configuration)
			resolved, err := server.PlanResourceChange(t.Context(), &tfprotov5.PlanResourceChangeRequest{
				TypeName: "aws_ebs_volume", PriorState: encode(applyPrior),
				Config: encode(rawConfig), ProposedNewState: encode(rawConfig),
			})
			if err != nil {
				t.Fatal(err)
			}
			checkDiagnostics(resolved.Diagnostics)
			if !wantReplace && len(resolved.RequiresReplace) != 0 {
				t.Fatalf("unknown child refinement introduces replacement: %v", resolved.RequiresReplace)
			}
			applied, err := server.ApplyResourceChange(t.Context(), &tfprotov5.ApplyResourceChangeRequest{
				TypeName: "aws_ebs_volume", PriorState: encode(applyPrior),
				Config: encode(rawConfig), PlannedState: resolved.PlannedState, PlannedPrivate: resolved.PlannedPrivate,
			})
			if err != nil {
				t.Fatal(err)
			}
			checkDiagnostics(applied.Diagnostics)
			final := decode(applied.NewState)
			wantID, wantCreates, wantUpdates, wantDeletes := "vol-existing", 0, 1, 0
			if wantReplace {
				wantID, wantCreates, wantUpdates, wantDeletes = "vol-new", 1, 0, 1
			}
			if got := final.GetAttr(names.AttrID).AsString(); got != wantID {
				t.Errorf("final ID = %q, want %q", got, wantID)
			}
			if creates != wantCreates || updates != wantUpdates || deletes != wantDeletes {
				t.Errorf("CRUD calls = %d/%d/%d, want %d/%d/%d", creates, updates, deletes, wantCreates, wantUpdates, wantDeletes)
			}
			finalConfiguration := final.GetAttr(multiAvailabilityZoneConfiguration)
			if got := finalConfiguration.LengthInt() != 0; got != test.resolvedMultiAZ {
				t.Errorf("final MAZ presence = %t, want %t", got, test.resolvedMultiAZ)
			}
			if test.resolvedMultiAZ && finalConfiguration.Index(cty.NumberIntVal(0)).GetAttr(multiAvailabilityZoneStandbyAvailabilityZone).AsString() != "test-zone-d" {
				t.Error("final standby does not match the resolved plan")
			}
		})
	}
}

func TestEBSVolumeMultiAvailabilityZoneRelocationSDKLifecycle(t *testing.T) {
	t.Parallel()

	for _, imported := range []bool{false, true} {
		name := "create failover relocation"
		if imported {
			name = "import after failover"
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			for _, selector := range []string{multiAvailabilityZoneStandbyAvailabilityZone, multiAvailabilityZoneStandbyAvailabilityZoneID} {
				t.Run(selector, func(t *testing.T) {
					t.Parallel()

					const zoneA, zoneB, zoneC = "test-zone-c", "test-zone-d", "test-zone-a"
					const volumeID = "vol-1234567890abcdef0"
					var lock sync.Mutex
					active, standby := zoneA, zoneB
					if imported {
						active, standby = zoneB, zoneA
					}
					var createdIn []string
					var modifiedStandbys []string
					startTime := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
					configurationXML := func() string {
						return fmt.Sprintf(`<configurationType>multi-az-1</configurationType><standbyAvailabilityZoneSet><item><availabilityZone>%s</availabilityZone><availabilityZoneId>%s-id</availabilityZoneId></item></standbyAvailabilityZoneSet>`, standby, standby)
					}
					volumeXML := func() string {
						return fmt.Sprintf(`<volumeId>%s</volumeId><status>available</status><size>1</size><availabilityZone>%s</availabilityZone><availabilityZoneId>%s-id</availabilityZoneId><createTime>%s</createTime><encrypted>false</encrypted><iops>3000</iops><throughput>125</throughput><volumeType>gp3</volumeType><multiAttachEnabled>false</multiAttachEnabled><multiAvailabilityZoneConfiguration>%s</multiAvailabilityZoneConfiguration>`,
							volumeID, active, active, startTime.Format(time.RFC3339), configurationXML())
					}
					modificationXML := func() string {
						return fmt.Sprintf(`<volumeId>%s</volumeId><modificationState>completed</modificationState><startTime>%s</startTime><targetMultiAvailabilityZoneConfiguration>%s</targetMultiAvailabilityZoneConfiguration>`,
							volumeID, startTime.Add(time.Duration(len(modifiedStandbys))*time.Second).Format(time.RFC3339), configurationXML())
					}
					endpoint := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						if err := r.ParseForm(); err != nil {
							t.Errorf("parsing EC2 mock request: %v", err)
							http.Error(w, err.Error(), http.StatusBadRequest)
							return
						}
						lock.Lock()
						defer lock.Unlock()
						w.Header().Set("Content-Type", "text/xml")
						var response string
						switch r.Form.Get("Action") {
						case "CreateVolume", "ModifyVolume":
							value := r.Form.Get("MultiAvailabilityZoneConfiguration.StandbyAvailabilityZone.1.AvailabilityZone")
							id := r.Form.Get("MultiAvailabilityZoneConfiguration.StandbyAvailabilityZone.1.AvailabilityZoneId")
							if selector == multiAvailabilityZoneStandbyAvailabilityZoneID {
								if value != "" || id == "" {
									t.Error("request does not use only the declared standby ID")
								}
								value = strings.TrimSuffix(id, "-id")
							} else if value == "" || id != "" {
								t.Error("request does not use only the declared standby name")
							}
							if r.Form.Get("Action") == "CreateVolume" {
								active, standby = r.Form.Get("AvailabilityZone"), value
								createdIn = append(createdIn, active)
								response = "<CreateVolumeResponse>" + volumeXML() + "</CreateVolumeResponse>"
							} else {
								if r.Form.Get("AvailabilityZone") != "" || r.Form.Get("Size") != "" || r.Form.Get("Iops") != "" || r.Form.Get("VolumeType") != "" || r.Form.Get("Throughput") != "125" {
									t.Error("standby relocation changes another volume property")
								}
								standby = value
								modifiedStandbys = append(modifiedStandbys, value)
								response = "<ModifyVolumeResponse><volumeModification>" + modificationXML() + "</volumeModification></ModifyVolumeResponse>"
							}
						case "DescribeVolumes":
							response = "<DescribeVolumesResponse><volumeSet><item>" + volumeXML() + "</item></volumeSet></DescribeVolumesResponse>"
						case "DescribeAvailabilityZones":
							zone := r.Form.Get("ZoneName.1")
							response = fmt.Sprintf("<DescribeAvailabilityZonesResponse><availabilityZoneInfo><item><zoneName>%s</zoneName><zoneId>%s-id</zoneId></item></availabilityZoneInfo></DescribeAvailabilityZonesResponse>", zone, zone)
						case "DescribeVolumesModifications":
							if len(modifiedStandbys) == 0 {
								w.WriteHeader(http.StatusBadRequest)
								response = fmt.Sprintf("<Response><Errors><Error><Code>%s</Code><Message>modification does not exist</Message></Error></Errors></Response>", errCodeInvalidVolumeModificationNotFound)
							} else {
								response = "<DescribeVolumesModificationsResponse><volumeModificationSet><item>" + modificationXML() + "</item></volumeModificationSet></DescribeVolumesModificationsResponse>"
							}
						default:
							t.Errorf("unexpected EC2 mock action: %s", r.Form.Get("Action"))
							http.Error(w, "unexpected EC2 mock action", http.StatusBadRequest)
							return
						}
						if _, err := fmt.Fprint(w, response); err != nil {
							t.Errorf("writing EC2 mock response: %v", err)
						}
					}))
					t.Cleanup(endpoint.Close)

					meta := &conns.AWSClient{}
					meta.SetHTTPClient(t.Context(), endpoint.Client())
					meta.SetServicePackages(t.Context(), map[string]conns.ServicePackage{names.EC2: &servicePackage{}})
					config := conns.Config{
						AccessKey: servicemocks.MockStaticAccessKey, SecretKey: servicemocks.MockStaticSecretKey,
						Region: "test-region", SkipCredsValidation: true, SkipRegionValidation: true, SkipRequestingAccountId: true,
						EC2MetadataServiceEnableState: imds.ClientDisabled,
						SharedConfigFiles:             []string{filepath.Join(t.TempDir(), "config")},
						SharedCredentialsFiles:        []string{filepath.Join(t.TempDir(), "credentials")},
						Endpoints: map[string]string{
							names.EC2: endpoint.URL, names.IAM: endpoint.URL, names.SSO: endpoint.URL, names.STS: endpoint.URL,
						},
						SuppressDebugLog: true,
					}
					meta, diagnostics := config.ConfigureProvider(t.Context(), meta)
					if diagnostics.HasError() {
						t.Fatalf("configuring local EC2 mock: %v", diagnostics)
					}
					resource := resourceEBSVolume()
					resource.Importer = &schema.ResourceImporter{StateContext: schema.ImportStatePassthroughContext}
					resource.ReadWithoutTimeout = func(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
						diagnostics := resourceEBSVolumeRead(ctx, d, meta)
						if diagnostics.HasError() {
							return diagnostics
						}
						for _, name := range []string{names.AttrTags, names.AttrTagsAll} {
							if err := d.Set(name, map[string]any{}); err != nil {
								return sdkdiag.AppendFromErr(diagnostics, err)
							}
						}
						return diagnostics
					}
					provider := &schema.Provider{
						ResourcesMap: map[string]*schema.Resource{"aws_ebs_volume": resource},
						ConfigureContextFunc: func(context.Context, *schema.ResourceData) (any, diag.Diagnostics) {
							return meta, nil
						},
					}
					if diagnostics := provider.Configure(t.Context(), terraform.NewResourceConfigRaw(nil)); diagnostics.HasError() {
						t.Fatalf("configuring SDK provider: %v", diagnostics)
					}
					server := schema.NewGRPCProviderServer(provider)
					stateType := resource.CoreConfigSchema().ImpliedType()
					encode := func(value cty.Value) *tfprotov5.DynamicValue {
						bytes, err := ctymsgpack.Marshal(value, stateType)
						if err != nil {
							t.Fatal(err)
						}
						return &tfprotov5.DynamicValue{MsgPack: bytes}
					}
					decode := func(value *tfprotov5.DynamicValue) cty.Value {
						result, err := ctymsgpack.Unmarshal(value.MsgPack, stateType)
						if err != nil {
							t.Fatal(err)
						}
						return result
					}
					checkDiagnostics := func(diagnostics []*tfprotov5.Diagnostic) {
						t.Helper()
						for _, diagnostic := range diagnostics {
							if diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
								t.Fatalf("SDK lifecycle error: %s: %s", diagnostic.Summary, diagnostic.Detail)
							}
						}
					}
					rawConfig := func(primary, desiredStandby string) cty.Value {
						value := desiredStandby
						if selector == multiAvailabilityZoneStandbyAvailabilityZoneID {
							value += "-id"
						}
						raw, err := resource.CoreConfigSchema().CoerceValue(cty.ObjectVal(map[string]cty.Value{
							names.AttrAvailabilityZone: cty.StringVal(primary), names.AttrSize: cty.NumberIntVal(1),
							names.AttrType: cty.StringVal("gp3"), names.AttrIOPS: cty.NumberIntVal(3000), names.AttrThroughput: cty.NumberIntVal(125),
							"final_snapshot": cty.False, names.AttrTags: cty.MapValEmpty(cty.String),
							multiAvailabilityZoneConfiguration: cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{
								multiAvailabilityZoneConfigurationType: cty.StringVal("multi-az-1"), selector: cty.StringVal(value),
							})}),
						}))
						if err != nil {
							t.Fatal(err)
						}
						return raw
					}
					plan := func(prior, raw cty.Value) *tfprotov5.PlanResourceChangeResponse {
						t.Helper()
						proposed := raw
						if !prior.IsNull() {
							values := prior.AsValueMap()
							for name, value := range raw.AsValueMap() {
								if !value.IsNull() {
									values[name] = value
								}
							}
							proposed = cty.ObjectVal(values)
						}
						response, err := server.PlanResourceChange(t.Context(), &tfprotov5.PlanResourceChangeRequest{
							TypeName: "aws_ebs_volume", PriorState: encode(prior), Config: encode(raw), ProposedNewState: encode(proposed),
						})
						if err != nil {
							t.Fatal(err)
						}
						checkDiagnostics(response.Diagnostics)
						return response
					}
					read := func(state cty.Value) cty.Value {
						t.Helper()
						response, err := server.ReadResource(t.Context(), &tfprotov5.ReadResourceRequest{
							TypeName: "aws_ebs_volume", CurrentState: encode(state),
						})
						if err != nil {
							t.Fatal(err)
						}
						checkDiagnostics(response.Diagnostics)
						return decode(response.NewState)
					}
					apply := func(prior, raw cty.Value, planned *tfprotov5.PlanResourceChangeResponse) cty.Value {
						t.Helper()
						if !prior.IsNull() && len(planned.RequiresReplace) != 0 {
							t.Fatalf("unexpected replacement paths: %v", planned.RequiresReplace)
						}
						response, err := server.ApplyResourceChange(t.Context(), &tfprotov5.ApplyResourceChangeRequest{
							TypeName: "aws_ebs_volume", PriorState: encode(prior), Config: encode(raw),
							PlannedState: planned.PlannedState, PlannedPrivate: planned.PlannedPrivate,
						})
						if err != nil {
							t.Fatal(err)
						}
						checkDiagnostics(response.Diagnostics)
						state := read(decode(response.NewState))
						if got := state.GetAttr(names.AttrAvailabilityZone); !got.RawEquals(decode(planned.PlannedState).GetAttr(names.AttrAvailabilityZone)) {
							t.Fatalf("final Availability Zone = %s, does not match plan", got.GoString())
						}
						if got := state.GetAttr(names.AttrID).AsString(); got != volumeID {
							t.Fatalf("final volume ID = %q, want %q", got, volumeID)
						}
						return state
					}
					assertNoOp := func(state, raw cty.Value) {
						t.Helper()
						response := plan(state, raw)
						plannedState := decode(response.PlannedState)
						if len(response.RequiresReplace) != 0 || !plannedState.RawEquals(state) {
							for name, value := range state.AsValueMap() {
								if plannedValue := plannedState.GetAttr(name); !value.RawEquals(plannedValue) {
									t.Logf("planned %s: %s -> %s", name, value.GoString(), plannedValue.GoString())
								}
							}
							t.Fatalf("unchanged configuration is not a no-op; replacement paths: %v", response.RequiresReplace)
						}
					}

					state := cty.NullVal(stateType)
					raw := rawConfig(zoneA, zoneB)
					if imported {
						response, err := server.ImportResourceState(t.Context(), &tfprotov5.ImportResourceStateRequest{
							TypeName: "aws_ebs_volume", ID: volumeID,
						})
						if err != nil {
							t.Fatal(err)
						}
						checkDiagnostics(response.Diagnostics)
						if len(response.ImportedResources) != 1 {
							t.Fatalf("imported resource count = %d, want 1", len(response.ImportedResources))
						}
						state = read(decode(response.ImportedResources[0].State))
					} else {
						state = apply(state, raw, plan(state, raw))
						lock.Lock()
						active, standby = zoneB, zoneA
						lock.Unlock()
						state = read(state)
					}
					if got := state.GetAttr(names.AttrAvailabilityZone).AsString(); got != zoneB {
						t.Fatalf("active Availability Zone after failover = %q, want %q", got, zoneB)
					}
					assertNoOp(state, raw)
					raw = rawConfig(zoneA, zoneC)
					state = apply(state, raw, plan(state, raw))
					if got := state.GetAttr(names.AttrAvailabilityZone).AsString(); got != zoneB {
						t.Fatalf("active Availability Zone after standby relocation = %q, want %q", got, zoneB)
					}
					assertNoOp(state, raw)
					lock.Lock()
					if active != zoneB || standby != zoneC || !reflect.DeepEqual(modifiedStandbys, []string{zoneC}) {
						t.Errorf("relocation topology = %s/%s, requests = %v", active, standby, modifiedStandbys)
					}
					lock.Unlock()
					if !imported {
						raw = rawConfig(zoneB, zoneA)
						state = apply(state, raw, plan(state, raw))
						assertNoOp(state, raw)
						lock.Lock()
						if active != zoneB || standby != zoneA || !reflect.DeepEqual(modifiedStandbys, []string{zoneC, zoneA}) {
							t.Errorf("return topology = %s/%s, requests = %v", active, standby, modifiedStandbys)
						}
						lock.Unlock()

						// Terraform plans the create side of an explicit replacement without prior state.
						replacementConfig := rawConfig(zoneC, zoneA)
						apply(cty.NullVal(stateType), replacementConfig, plan(cty.NullVal(stateType), replacementConfig))
						lock.Lock()
						if !reflect.DeepEqual(createdIn, []string{zoneA, zoneC}) {
							t.Errorf("creation AZs = %v, want %v", createdIn, []string{zoneA, zoneC})
						}
						lock.Unlock()
					}
				})
			}
		})
	}
}

func TestInstanceBlockDeviceMultiAvailabilityZoneChanged(t *testing.T) {
	t.Parallel()

	configuration := func(availabilityZone, availabilityZoneID cty.Value) cty.Value {
		return cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{
			multiAvailabilityZoneConfigurationType:         cty.StringVal(string(awstypes.MultiAzConfigurationTypeMultiAz1)),
			multiAvailabilityZoneStandbyAvailabilityZone:   availabilityZone,
			multiAvailabilityZoneStandbyAvailabilityZoneID: availabilityZoneID,
		})})
	}
	nameConfiguration := configuration(cty.StringVal("test-zone-d"), cty.NullVal(cty.String))
	idConfiguration := configuration(cty.NullVal(cty.String), cty.StringVal("use1-az6"))
	emptyConfiguration := cty.ListValEmpty(nameConfiguration.Type().ElementType())
	currentConfiguration := []any{map[string]any{
		multiAvailabilityZoneConfigurationType:         string(awstypes.MultiAzConfigurationTypeMultiAz1),
		multiAvailabilityZoneActiveAvailabilityZone:    "test-zone-c",
		multiAvailabilityZoneActiveAvailabilityZoneID:  "use1-az4",
		multiAvailabilityZoneStandbyAvailabilityZone:   "test-zone-d",
		multiAvailabilityZoneStandbyAvailabilityZoneID: "use1-az6",
	}}
	failedOverConfiguration := []any{map[string]any{
		multiAvailabilityZoneConfigurationType:         string(awstypes.MultiAzConfigurationTypeMultiAz1),
		multiAvailabilityZoneActiveAvailabilityZone:    "test-zone-d",
		multiAvailabilityZoneActiveAvailabilityZoneID:  "use1-az6",
		multiAvailabilityZoneStandbyAvailabilityZone:   "test-zone-c",
		multiAvailabilityZoneStandbyAvailabilityZoneID: "use1-az4",
	}}
	tests := map[string]struct {
		configuration    cty.Value
		oldConfiguration []any
		want             bool
	}{
		"unchanged SAZ": {
			configuration:    emptyConfiguration,
			oldConfiguration: []any{},
		},
		"unchanged MAZ name": {
			configuration:    nameConfiguration,
			oldConfiguration: currentConfiguration,
		},
		"unchanged MAZ ID": {
			configuration:    idConfiguration,
			oldConfiguration: currentConfiguration,
		},
		"add MAZ": {
			configuration: nameConfiguration,
			want:          true,
		},
		"remove MAZ": {
			configuration:    emptyConfiguration,
			oldConfiguration: currentConfiguration,
			want:             true,
		},
		"inherit observed MAZ": {
			configuration:    cty.NullVal(nameConfiguration.Type()),
			oldConfiguration: currentConfiguration,
		},
		"changed standby name": {
			configuration:    configuration(cty.StringVal("test-zone-a"), cty.NullVal(cty.String)),
			oldConfiguration: currentConfiguration,
			want:             true,
		},
		"changed standby ID": {
			configuration:    configuration(cty.NullVal(cty.String), cty.StringVal("use1-az2")),
			oldConfiguration: currentConfiguration,
			want:             true,
		},
		"role swap name": {
			configuration:    nameConfiguration,
			oldConfiguration: failedOverConfiguration,
		},
		"role swap ID": {
			configuration:    idConfiguration,
			oldConfiguration: failedOverConfiguration,
		},
		"unknown list": {
			configuration:    cty.UnknownVal(nameConfiguration.Type()),
			oldConfiguration: currentConfiguration,
			want:             true,
		},
		"unknown standby name": {
			configuration:    configuration(cty.UnknownVal(cty.String), cty.NullVal(cty.String)),
			oldConfiguration: currentConfiguration,
			want:             true,
		},
		"unknown standby ID": {
			configuration:    configuration(cty.NullVal(cty.String), cty.UnknownVal(cty.String)),
			oldConfiguration: currentConfiguration,
			want:             true,
		},
		"nil old configuration": {
			configuration: cty.NullVal(nameConfiguration.Type()),
		},
		"nil old configuration element": {
			configuration:    nameConfiguration,
			oldConfiguration: []any{nil},
			want:             true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if got := instanceBlockDeviceMultiAvailabilityZoneChanged(cty.StringVal("test-zone-c"), test.configuration, test.oldConfiguration); got != test.want {
				t.Errorf("instanceBlockDeviceMultiAvailabilityZoneChanged() = %t, want %t", got, test.want)
			}
		})
	}
}

func TestInstanceMultiAvailabilityZoneTopologyResourceDiff(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		activeAvailabilityZone           string
		activeAvailabilityZoneID         string
		standbyAvailabilityZone          string
		standbyAvailabilityZoneID        string
		desiredStandbyAvailabilityZone   string
		desiredStandbyAvailabilityZoneID string
		omitConfiguration                bool
		clearConfiguration               bool
		ignoreConfiguration              bool
		dataBlockChange                  string
		changeSubnet                     bool
		wantReplace                      bool
		wantErr                          bool
	}{
		"duplicate primary and standby": {
			activeAvailabilityZone:           "test-zone-c",
			activeAvailabilityZoneID:         "use1-az4",
			standbyAvailabilityZone:          "test-zone-d",
			standbyAvailabilityZoneID:        "use1-az6",
			desiredStandbyAvailabilityZone:   "test-zone-c",
			desiredStandbyAvailabilityZoneID: "use1-az4",
			wantErr:                          true,
		},
		"duplicate primary and standby after failover": {
			activeAvailabilityZone:           "test-zone-d",
			activeAvailabilityZoneID:         "use1-az6",
			standbyAvailabilityZone:          "test-zone-c",
			standbyAvailabilityZoneID:        "use1-az4",
			desiredStandbyAvailabilityZone:   "test-zone-c",
			desiredStandbyAvailabilityZoneID: "use1-az4",
			wantErr:                          true,
		},
		"role swap": {
			activeAvailabilityZone:           "test-zone-d",
			activeAvailabilityZoneID:         "use1-az6",
			standbyAvailabilityZone:          "test-zone-c",
			standbyAvailabilityZoneID:        "use1-az4",
			desiredStandbyAvailabilityZone:   "test-zone-d",
			desiredStandbyAvailabilityZoneID: "use1-az6",
		},
		"replacement subnet with unknown primary": {
			activeAvailabilityZone:           "test-zone-d",
			activeAvailabilityZoneID:         "use1-az6",
			standbyAvailabilityZone:          "test-zone-c",
			standbyAvailabilityZoneID:        "use1-az4",
			desiredStandbyAvailabilityZone:   "test-zone-c",
			desiredStandbyAvailabilityZoneID: "use1-az4",
			changeSubnet:                     true,
		},
		"unchanged topology": {
			activeAvailabilityZone:           "test-zone-c",
			activeAvailabilityZoneID:         "use1-az4",
			standbyAvailabilityZone:          "test-zone-d",
			standbyAvailabilityZoneID:        "use1-az6",
			desiredStandbyAvailabilityZone:   "test-zone-d",
			desiredStandbyAvailabilityZoneID: "use1-az6",
		},
		"inherit observed topology": {
			activeAvailabilityZone:    "test-zone-c",
			activeAvailabilityZoneID:  "use1-az4",
			standbyAvailabilityZone:   "test-zone-d",
			standbyAvailabilityZoneID: "use1-az6",
			omitConfiguration:         true,
		},
		"clear observed topology": {
			activeAvailabilityZone:    "test-zone-c",
			activeAvailabilityZoneID:  "use1-az4",
			standbyAvailabilityZone:   "test-zone-d",
			standbyAvailabilityZoneID: "use1-az6",
			clearConfiguration:        true,
			wantReplace:               true,
		},
		"ignore topology after failover": {
			activeAvailabilityZone:           "test-zone-d",
			activeAvailabilityZoneID:         "use1-az6",
			standbyAvailabilityZone:          "test-zone-c",
			standbyAvailabilityZoneID:        "use1-az4",
			desiredStandbyAvailabilityZone:   "test-zone-c",
			desiredStandbyAvailabilityZoneID: "use1-az4",
			ignoreConfiguration:              true,
		},
		"standby relocation": {
			activeAvailabilityZone:           "test-zone-c",
			activeAvailabilityZoneID:         "use1-az4",
			standbyAvailabilityZone:          "test-zone-d",
			standbyAvailabilityZoneID:        "use1-az6",
			desiredStandbyAvailabilityZone:   "test-zone-a",
			desiredStandbyAvailabilityZoneID: "use1-az2",
			wantReplace:                      true,
		},
		"first data block": {
			desiredStandbyAvailabilityZone:   "test-zone-d",
			desiredStandbyAvailabilityZoneID: "use1-az6",
			dataBlockChange:                  "first",
			wantReplace:                      true,
		},
		"renamed data block": {
			activeAvailabilityZone:           "test-zone-c",
			activeAvailabilityZoneID:         "use1-az4",
			standbyAvailabilityZone:          "test-zone-d",
			standbyAvailabilityZoneID:        "use1-az6",
			desiredStandbyAvailabilityZone:   "test-zone-d",
			desiredStandbyAvailabilityZoneID: "use1-az6",
			dataBlockChange:                  "rename",
			wantReplace:                      true,
		},
		"sibling data block": {
			activeAvailabilityZone:           "test-zone-c",
			activeAvailabilityZoneID:         "use1-az4",
			standbyAvailabilityZone:          "test-zone-d",
			standbyAvailabilityZoneID:        "use1-az6",
			desiredStandbyAvailabilityZone:   "test-zone-d",
			desiredStandbyAvailabilityZoneID: "use1-az6",
			dataBlockChange:                  "sibling",
			wantReplace:                      true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			for _, blockName := range []string{"root_block_device", "ebs_block_device"} {
				if test.dataBlockChange != "" && blockName != "ebs_block_device" {
					continue
				}
				t.Run(blockName, func(t *testing.T) {
					t.Parallel()

					for _, standbySelector := range []string{multiAvailabilityZoneStandbyAvailabilityZone, multiAvailabilityZoneStandbyAvailabilityZoneID} {
						t.Run(standbySelector, func(t *testing.T) {
							t.Parallel()

							for _, configuredPrimary := range []bool{false, true} {
								if test.changeSubnet && configuredPrimary {
									continue
								}
								t.Run(fmt.Sprintf("configured_primary_%t", configuredPrimary), func(t *testing.T) {
									t.Parallel()

									instanceSchema := resourceInstanceSchema()
									instanceResource := &schema.Resource{
										Schema: map[string]*schema.Schema{
											names.AttrAvailabilityZone: instanceSchema[names.AttrAvailabilityZone],
											names.AttrSubnetID:         instanceSchema[names.AttrSubnetID],
											"root_block_device":        instanceSchema["root_block_device"],
											"ebs_block_device":         instanceSchema["ebs_block_device"],
										},
										CustomizeDiff: validateInstanceMultiAvailabilityZoneConfigurations,
									}
									stateData := schema.TestResourceDataRaw(t, instanceResource.SchemaMap(), map[string]any{
										names.AttrAvailabilityZone: "test-zone-c",
										names.AttrSubnetID:         "subnet-00000000000000001",
									})
									oldBlockDevice := map[string]any{
										names.AttrDeviceName:          "/dev/sdf",
										names.AttrVolumeSize:          1,
										names.AttrVolumeType:          string(awstypes.VolumeTypeGp3),
										names.AttrDeleteOnTermination: true,
										multiAvailabilityZoneConfiguration: []any{map[string]any{
											multiAvailabilityZoneConfigurationType:         string(awstypes.MultiAzConfigurationTypeMultiAz1),
											multiAvailabilityZoneActiveAvailabilityZone:    test.activeAvailabilityZone,
											multiAvailabilityZoneActiveAvailabilityZoneID:  test.activeAvailabilityZoneID,
											multiAvailabilityZoneStandbyAvailabilityZone:   test.standbyAvailabilityZone,
											multiAvailabilityZoneStandbyAvailabilityZoneID: test.standbyAvailabilityZoneID,
										}},
									}
									if blockName == "ebs_block_device" {
										oldBlockDevice[names.AttrSnapshotID] = ""
									}
									if test.dataBlockChange != "first" {
										if err := stateData.Set(blockName, []any{oldBlockDevice}); err != nil {
											t.Fatalf("setting instance block device state: %v", err)
										}
									}
									if blockName == "ebs_block_device" {
										rootBlockDevice := maps.Clone(oldBlockDevice)
										rootBlockDevice[names.AttrDeviceName] = "/dev/xvda"
										delete(rootBlockDevice, multiAvailabilityZoneConfiguration)
										delete(rootBlockDevice, names.AttrSnapshotID)
										if err := stateData.Set("root_block_device", []any{rootBlockDevice}); err != nil {
											t.Fatalf("setting instance root block device state: %v", err)
										}
									}
									stateData.SetId("i-1234567890abcdef0")
									state := stateData.State()

									standbyValue := test.desiredStandbyAvailabilityZone
									if standbySelector == multiAvailabilityZoneStandbyAvailabilityZoneID {
										standbyValue = test.desiredStandbyAvailabilityZoneID
									}
									topology := map[string]cty.Value{
										multiAvailabilityZoneConfigurationType:         cty.StringVal(string(awstypes.MultiAzConfigurationTypeMultiAz1)),
										multiAvailabilityZoneActiveAvailabilityZone:    cty.NullVal(cty.String),
										multiAvailabilityZoneActiveAvailabilityZoneID:  cty.NullVal(cty.String),
										multiAvailabilityZoneStandbyAvailabilityZone:   cty.NullVal(cty.String),
										multiAvailabilityZoneStandbyAvailabilityZoneID: cty.NullVal(cty.String),
									}
									topology[standbySelector] = cty.StringVal(standbyValue)
									if test.ignoreConfiguration {
										topology[multiAvailabilityZoneStandbyAvailabilityZone] = cty.StringVal(test.standbyAvailabilityZone)
										topology[multiAvailabilityZoneStandbyAvailabilityZoneID] = cty.StringVal(test.standbyAvailabilityZoneID)
									}
									blockDevice := map[string]cty.Value{
										names.AttrVolumeSize:               cty.NumberIntVal(1),
										names.AttrVolumeType:               cty.StringVal(string(awstypes.VolumeTypeGp3)),
										multiAvailabilityZoneConfiguration: cty.ListVal([]cty.Value{cty.ObjectVal(topology)}),
									}
									if test.omitConfiguration {
										delete(blockDevice, multiAvailabilityZoneConfiguration)
									}
									if test.clearConfiguration {
										blockDevice[multiAvailabilityZoneConfiguration] = cty.ListValEmpty(blockDevice[multiAvailabilityZoneConfiguration].Type().ElementType())
									}
									if blockName == "ebs_block_device" {
										blockDevice[names.AttrDeviceName] = cty.StringVal("/dev/sdf")
										blockDevice[names.AttrSnapshotID] = cty.StringVal("")
									}
									if test.dataBlockChange == "rename" {
										blockDevice[names.AttrDeviceName] = cty.StringVal("/dev/sdg")
									}
									blockDevices := []cty.Value{cty.ObjectVal(blockDevice)}
									if test.dataBlockChange == "sibling" {
										siblingBlock := maps.Clone(blockDevice)
										siblingBlock[names.AttrDeviceName] = cty.StringVal("/dev/sdg")
										blockDevices = append(blockDevices, cty.ObjectVal(siblingBlock))
									}
									subnetID := "subnet-00000000000000001"
									if test.changeSubnet {
										subnetID = "subnet-00000000000000002"
									}
									rawAttributes := map[string]cty.Value{
										names.AttrSubnetID: cty.StringVal(subnetID),
										blockName:          cty.ListVal(blockDevices),
									}
									if configuredPrimary {
										rawAttributes[names.AttrAvailabilityZone] = cty.StringVal("test-zone-c")
									}
									rawConfig, err := instanceResource.CoreConfigSchema().CoerceValue(cty.ObjectVal(rawAttributes))
									if err != nil {
										t.Fatalf("coercing instance raw configuration: %v", err)
									}
									state.RawConfig = rawConfig
									config := terraform.NewResourceConfigShimmed(rawConfig, instanceResource.CoreConfigSchema())
									config.CtyValue = rawConfig

									diff, err := instanceResource.Diff(t.Context(), state, config, nil)
									if test.wantErr {
										if err == nil || !strings.Contains(err.Error(), "must differ from") {
											t.Fatalf("diff validation error = %v, want duplicate Availability Zones", err)
										}
										return
									}
									if err != nil {
										t.Fatalf("computing instance diff: %v", err)
									}
									wantReplace := test.changeSubnet || test.wantReplace
									if got := diff != nil && diff.RequiresNew(); got != wantReplace {
										t.Errorf("replacement = %t, want %t; diff: %#v", got, wantReplace, diff)
									}
									if test.wantReplace {
										var replacesBlockDevice bool
										if diff != nil {
											for key, attribute := range diff.Attributes {
												if strings.HasPrefix(key, blockName+".") && attribute.RequiresNew {
													replacesBlockDevice = true
												}
											}
										}
										if !replacesBlockDevice {
											t.Errorf("%s change does not require replacement: %#v", blockName, diff)
										}
										if diff != nil {
											if count := diff.Attributes[blockName+".#"]; count == nil || count.NewComputed || count.New != fmt.Sprint(len(blockDevices)) {
												t.Errorf("%s replacement count = %#v, want %d known configured blocks", blockName, count, len(blockDevices))
											}
											var retainedStandbys int
											for key, attribute := range diff.Attributes {
												deviceKey, matches := strings.CutSuffix(key, "."+multiAvailabilityZoneConfiguration+".0."+standbySelector)
												if !matches || !strings.HasPrefix(deviceKey, blockName+".") || attribute.NewComputed || attribute.New != standbyValue {
													continue
												}
												if device := diff.Attributes[deviceKey+"."+names.AttrDeviceName]; device != nil && device.NewRemoved {
													continue
												}
												if count := diff.Attributes[deviceKey+"."+multiAvailabilityZoneConfiguration+".#"]; count != nil && !count.NewComputed && count.New == "1" {
													retainedStandbys++
												}
											}
											if !test.clearConfiguration && retainedStandbys != len(blockDevices) {
												t.Errorf("%s replacement retains %d configured standbys %q, want %d: %#v", blockName, retainedStandbys, standbyValue, len(blockDevices), diff.Attributes)
											}
										}
									}
									if !wantReplace && diff != nil && !diff.Empty() {
										t.Errorf("unchanged configuration produces a diff: %#v", diff.Attributes)
									}
								})
							}
						})
					}
				})
			}
		})
	}
}

func TestMultiAvailabilityZoneConfigurationMatches(t *testing.T) {
	t.Parallel()

	configuration := &awstypes.MultiAvailabilityZoneVolumeConfiguration{
		StandbyAvailabilityZones: []awstypes.StandbyVolumeAvailabilityZone{{
			AvailabilityZone:   aws.String("test-zone-d"),
			AvailabilityZoneId: aws.String("use1-az6"),
		}},
	}

	if !multiAvailabilityZoneConfigurationMatches(configuration, multiAvailabilityZoneStandbyAvailabilityZone, "test-zone-d") {
		t.Error("expected Availability Zone name to match")
	}
	if !multiAvailabilityZoneConfigurationMatches(configuration, multiAvailabilityZoneStandbyAvailabilityZoneID, "use1-az6") {
		t.Error("expected Availability Zone ID to match")
	}
	if multiAvailabilityZoneConfigurationMatches(configuration, multiAvailabilityZoneStandbyAvailabilityZone, "test-zone-c") {
		t.Error("unexpected Availability Zone name match")
	}
}

func TestEBSVolumeMultiAvailabilityZoneModificationMatches(t *testing.T) {
	t.Parallel()

	startTime := time.Date(2026, time.October, 1, 12, 0, 0, 0, time.UTC)
	previousStartTime := startTime.Add(-time.Hour)
	configuration := &awstypes.MultiAvailabilityZoneVolumeConfiguration{
		StandbyAvailabilityZones: []awstypes.StandbyVolumeAvailabilityZone{{
			AvailabilityZone:   aws.String("test-zone-d"),
			AvailabilityZoneId: aws.String("use1-az6"),
		}},
	}
	modification := func(startTime *time.Time) *awstypes.VolumeModification {
		return &awstypes.VolumeModification{
			StartTime:                                startTime,
			TargetMultiAvailabilityZoneConfiguration: configuration,
		}
	}
	tests := map[string]struct {
		modification         *awstypes.VolumeModification
		expectedModification *awstypes.VolumeModification
		previousModification *awstypes.VolumeModification
		want                 bool
	}{
		"service start time matches": {
			modification:         modification(aws.Time(startTime.In(time.FixedZone("offset", 3600)))),
			expectedModification: modification(&startTime),
			want:                 true,
		},
		"stale start time": {
			modification:         modification(&previousStartTime),
			expectedModification: modification(&startTime),
		},
		"later unrelated operation": {
			modification:         modification(aws.Time(startTime.Add(time.Hour))),
			expectedModification: modification(&startTime),
		},
		"missing observed start time": {
			modification:         modification(nil),
			expectedModification: modification(&startTime),
			previousModification: modification(&previousStartTime),
		},
		"missing accepted modification": {
			modification:         modification(&startTime),
			previousModification: modification(&previousStartTime),
			want:                 true,
		},
		"unchanged baseline start time": {
			modification:         modification(&previousStartTime),
			previousModification: modification(&previousStartTime),
		},
		"older than baseline": {
			modification:         modification(aws.Time(previousStartTime.Add(-time.Hour))),
			previousModification: modification(&previousStartTime),
		},
		"no baseline": {
			modification: modification(&startTime),
		},
		"missing baseline start time and same target": {
			modification:         modification(&startTime),
			previousModification: modification(nil),
		},
		"missing modification": {
			expectedModification: modification(&startTime),
			previousModification: modification(&previousStartTime),
		},
		"new timestamp but unknown target": {
			modification:         &awstypes.VolumeModification{StartTime: &startTime},
			previousModification: modification(&previousStartTime),
		},
		"missing timestamps and unknown baseline target": {
			modification:         modification(nil),
			previousModification: &awstypes.VolumeModification{},
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			for _, selector := range []string{multiAvailabilityZoneStandbyAvailabilityZone, multiAvailabilityZoneStandbyAvailabilityZoneID} {
				value := "test-zone-d"
				if selector == multiAvailabilityZoneStandbyAvailabilityZoneID {
					value = "use1-az6"
				}
				if got := ebsVolumeMultiAvailabilityZoneModificationMatches(test.modification, test.expectedModification, test.previousModification, selector, value); got != test.want {
					t.Errorf("operation match by %s = %t, want %t", selector, got, test.want)
				}
			}
		})
	}
}

func TestFindVolumeModificationByIDNotFound(t *testing.T) {
	t.Parallel()

	for _, code := range []string{"", errCodeInvalidVolumeNotFound, errCodeInvalidVolumeModificationNotFound, errCodeUnauthorizedOperation} {
		t.Run(code, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "text/xml")
				response := "<DescribeVolumesModificationsResponse><volumeModificationSet></volumeModificationSet></DescribeVolumesModificationsResponse>"
				if code != "" {
					w.WriteHeader(http.StatusBadRequest)
					response = fmt.Sprintf("<Response><Errors><Error><Code>%s</Code><Message>operation failed</Message></Error></Errors></Response>", code)
				}
				if _, err := fmt.Fprint(w, response); err != nil {
					t.Errorf("writing response: %v", err)
				}
			}))
			t.Cleanup(server.Close)
			client := ec2.New(ec2.Options{
				BaseEndpoint: aws.String(server.URL),
				Credentials:  aws.AnonymousCredentials{},
				HTTPClient:   server.Client(),
				Region:       "test-region",
				Retryer:      aws.NopRetryer{},
			})
			output, err := findVolumeModificationByID(t.Context(), client, "vol-12345678")
			if output != nil {
				t.Fatalf("modification = %v, want nil", output)
			}
			if code == errCodeUnauthorizedOperation {
				if retry.NotFound(err) || !tfawserr.ErrCodeEquals(err, code) {
					t.Fatalf("error = %v, want original permission error", err)
				}
				return
			}
			if !retry.NotFound(err) {
				t.Fatalf("error = %v, want not found", err)
			}
			if code != "" {
				var notFound *retry.NotFoundError
				if !errors.As(err, &notFound) || !tfawserr.ErrCodeEquals(notFound.LastError, code) {
					t.Errorf("error = %v, want original %s error retained", err, code)
				}
			}
		})
	}
}

func TestWaitEBSVolumeMultiAvailabilityZoneConfigurationUpdated(t *testing.T) {
	t.Parallel()

	startTime := time.Date(2026, time.October, 1, 12, 0, 0, 0, time.UTC)
	previousStartTime := startTime.Add(-time.Hour)
	configuration := func(standby string) *awstypes.MultiAvailabilityZoneVolumeConfiguration {
		standbyID := "use1-az6"
		if standby == "test-zone-b" {
			standbyID = "use1-az2"
		}
		return &awstypes.MultiAvailabilityZoneVolumeConfiguration{
			ConfigurationType: awstypes.MultiAzConfigurationTypeMultiAz1,
			StandbyAvailabilityZones: []awstypes.StandbyVolumeAvailabilityZone{{
				AvailabilityZone:   aws.String(standby),
				AvailabilityZoneId: aws.String(standbyID),
			}},
		}
	}
	modification := func(state awstypes.VolumeModificationState, startTime *time.Time, standby string) *awstypes.VolumeModification {
		return &awstypes.VolumeModification{
			ModificationState:                        state,
			StartTime:                                startTime,
			StatusMessage:                            aws.String("standby placement failed"),
			TargetMultiAvailabilityZoneConfiguration: configuration(standby),
		}
	}
	current := modification(awstypes.VolumeModificationStateModifying, &startTime, "test-zone-d")
	completed := modification(awstypes.VolumeModificationStateCompleted, &startTime, "test-zone-d")
	previousCompleted := modification(awstypes.VolumeModificationStateCompleted, &previousStartTime, "test-zone-d")
	previousFailed := modification(awstypes.VolumeModificationStateFailed, &previousStartTime, "test-zone-d")
	tests := map[string]struct {
		expectedModification     *awstypes.VolumeModification
		previousModification     *awstypes.VolumeModification
		modifications            []*awstypes.VolumeModification
		standbys                 []string
		standbyUsesID            bool
		missingModificationError bool
		cancel                   bool
		wantError                string
	}{
		"stale completed then current failed": {
			expectedModification: current,
			previousModification: previousCompleted,
			modifications: []*awstypes.VolumeModification{
				previousCompleted,
				modification(awstypes.VolumeModificationStateFailed, &startTime, "test-zone-d"),
			},
			wantError: "standby placement failed",
		},
		"stale failed then optimizing and updated": {
			expectedModification: current,
			previousModification: previousFailed,
			modifications: []*awstypes.VolumeModification{
				previousFailed,
				modification(awstypes.VolumeModificationStateOptimizing, &startTime, "test-zone-d"),
			},
			standbys:      []string{"test-zone-d"},
			standbyUsesID: true,
		},
		"completion then delayed topology": {
			expectedModification: current,
			previousModification: previousCompleted,
			modifications:        []*awstypes.VolumeModification{current, completed, completed},
			standbys:             []string{"test-zone-b", "test-zone-d"},
		},
		"missing output uses later service timestamp": {
			previousModification: previousFailed,
			modifications:        []*awstypes.VolumeModification{previousFailed, completed},
			standbys:             []string{"test-zone-d"},
			standbyUsesID:        true,
		},
		"missing accepted timestamp then current failed": {
			expectedModification: modification(awstypes.VolumeModificationStateModifying, nil, "test-zone-d"),
			previousModification: previousCompleted,
			modifications: []*awstypes.VolumeModification{
				previousCompleted,
				modification(awstypes.VolumeModificationStateFailed, &startTime, "test-zone-d"),
			},
			wantError: "standby placement failed",
		},
		"missing timestamps and changed target remain ambiguous": {
			expectedModification: modification(awstypes.VolumeModificationStateModifying, nil, "test-zone-d"),
			previousModification: modification(awstypes.VolumeModificationStateFailed, nil, "test-zone-b"),
			modifications: []*awstypes.VolumeModification{
				modification(awstypes.VolumeModificationStateFailed, nil, "test-zone-d"),
			},
			standbyUsesID: true,
			cancel:        true,
		},
		"missing observed timestamp does not attribute failure": {
			expectedModification: current,
			previousModification: previousFailed,
			modifications:        []*awstypes.VolumeModification{modification(awstypes.VolumeModificationStateFailed, nil, "test-zone-d")},
			cancel:               true,
		},
		"missing timestamps and same target remain ambiguous": {
			expectedModification: modification(awstypes.VolumeModificationStateModifying, nil, "test-zone-d"),
			previousModification: modification(awstypes.VolumeModificationStateFailed, nil, "test-zone-d"),
			modifications:        []*awstypes.VolumeModification{modification(awstypes.VolumeModificationStateFailed, nil, "test-zone-d")},
			cancel:               true,
		},
		"missing output and baseline remain ambiguous": {
			modifications: []*awstypes.VolumeModification{previousFailed},
			cancel:        true,
		},
		"missing output and history confirm successful topology": {
			modifications: []*awstypes.VolumeModification{
				modification(awstypes.VolumeModificationStateCompleted, nil, "test-zone-d"),
			},
			standbys: []string{"test-zone-d"},
		},
		"missing accepted timestamp and history confirm optimizing topology": {
			expectedModification: modification(awstypes.VolumeModificationStateModifying, nil, "test-zone-d"),
			modifications: []*awstypes.VolumeModification{
				modification(awstypes.VolumeModificationStateOptimizing, nil, "test-zone-d"),
			},
			standbys:      []string{"test-zone-d"},
			standbyUsesID: true,
		},
		"missing output and history ignore failed then confirm successful topology": {
			modifications: []*awstypes.VolumeModification{
				previousFailed,
				modification(awstypes.VolumeModificationStateCompleted, nil, "test-zone-d"),
			},
			standbys: []string{"test-zone-d"},
		},
		"missing output and history still require matching target": {
			modifications: []*awstypes.VolumeModification{
				modification(awstypes.VolumeModificationStateCompleted, nil, "test-zone-b"),
			},
			cancel: true,
		},
		"missing output and history still require updated topology": {
			modifications: []*awstypes.VolumeModification{
				modification(awstypes.VolumeModificationStateCompleted, nil, "test-zone-d"),
			},
			standbys: []string{"test-zone-b"},
			cancel:   true,
		},
		"missing modification then current completion": {
			expectedModification: current,
			modifications:        []*awstypes.VolumeModification{nil, completed},
			standbys:             []string{"test-zone-d"},
		},
		"missing modification error then current completion": {
			expectedModification:     current,
			modifications:            []*awstypes.VolumeModification{nil, completed},
			standbys:                 []string{"test-zone-d"},
			missingModificationError: true,
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			var modificationCalls, volumeCalls atomic.Int32
			configurationXML := func(configuration *awstypes.MultiAvailabilityZoneVolumeConfiguration) string {
				standby := configuration.StandbyAvailabilityZones[0]
				return fmt.Sprintf(`<configurationType>multi-az-1</configurationType><standbyAvailabilityZoneSet><item><availabilityZone>%s</availabilityZone><availabilityZoneId>%s</availabilityZoneId></item></standbyAvailabilityZoneSet>`,
					aws.ToString(standby.AvailabilityZone), aws.ToString(standby.AvailabilityZoneId))
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parsing request: %v", err)
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
				w.Header().Set("Content-Type", "text/xml")
				var response string
				switch r.Form.Get("Action") {
				case "DescribeVolumesModifications":
					call := int(modificationCalls.Add(1))
					modification := test.modifications[min(call-1, len(test.modifications)-1)]
					item := ""
					if modification != nil {
						startTimeXML := ""
						if modification.StartTime != nil {
							startTimeXML = "<startTime>" + modification.StartTime.Format(time.RFC3339) + "</startTime>"
						}
						item = fmt.Sprintf(`<item><volumeId>vol-12345678</volumeId><modificationState>%s</modificationState>%s<statusMessage>%s</statusMessage><targetMultiAvailabilityZoneConfiguration>%s</targetMultiAvailabilityZoneConfiguration></item>`,
							modification.ModificationState, startTimeXML, aws.ToString(modification.StatusMessage), configurationXML(modification.TargetMultiAvailabilityZoneConfiguration))
					}
					if modification == nil && test.missingModificationError {
						w.WriteHeader(http.StatusBadRequest)
						response = fmt.Sprintf("<Response><Errors><Error><Code>%s</Code><Message>modification does not exist</Message></Error></Errors></Response>", errCodeInvalidVolumeModificationNotFound)
					} else {
						response = "<DescribeVolumesModificationsResponse><volumeModificationSet>" + item + "</volumeModificationSet></DescribeVolumesModificationsResponse>"
					}
					if test.cancel && call == 1 {
						timer := time.AfterFunc(100*time.Millisecond, cancel)
						t.Cleanup(func() { timer.Stop() })
					}
				case "DescribeVolumes":
					call := int(volumeCalls.Add(1))
					if len(test.standbys) == 0 {
						t.Error("read volume topology before matching a successful modification")
						http.Error(w, "unexpected volume read", http.StatusBadRequest)
						return
					}
					standby := test.standbys[min(call-1, len(test.standbys)-1)]
					response = fmt.Sprintf(`<DescribeVolumesResponse><volumeSet><item><volumeId>vol-12345678</volumeId><status>available</status><multiAvailabilityZoneConfiguration>%s</multiAvailabilityZoneConfiguration></item></volumeSet></DescribeVolumesResponse>`,
						configurationXML(configuration(standby)))
				default:
					t.Errorf("unexpected API action: %s", r.Form.Get("Action"))
					http.Error(w, "unexpected API action", http.StatusBadRequest)
					return
				}
				if _, err := fmt.Fprint(w, response); err != nil {
					t.Errorf("writing response: %v", err)
				}
			}))
			t.Cleanup(server.Close)
			client := ec2.New(ec2.Options{
				BaseEndpoint: aws.String(server.URL),
				Credentials:  aws.AnonymousCredentials{},
				HTTPClient:   server.Client(),
				Region:       "test-region",
				Retryer:      aws.NopRetryer{},
			})
			selector, value := multiAvailabilityZoneStandbyAvailabilityZone, "test-zone-d"
			if test.standbyUsesID {
				selector, value = multiAvailabilityZoneStandbyAvailabilityZoneID, "use1-az6"
			}
			output, err := waitEBSVolumeMultiAvailabilityZoneConfigurationUpdated(ctx, client, "vol-12345678", selector, value, test.expectedModification, test.previousModification, time.Minute)
			switch {
			case test.cancel:
				if !errors.Is(err, context.Canceled) {
					t.Errorf("wait error = %v, want context cancellation", err)
				}
			case test.wantError != "":
				if err == nil || !strings.Contains(err.Error(), test.wantError) {
					t.Errorf("wait error = %v, want %q", err, test.wantError)
				}
			default:
				if err != nil {
					t.Fatalf("waiting for topology: %v", err)
				}
				if output == nil || !multiAvailabilityZoneConfigurationMatches(output.MultiAvailabilityZoneConfiguration, selector, value) {
					t.Errorf("unexpected final volume: %#v", output)
				}
			}
			if got := modificationCalls.Load(); int(got) != len(test.modifications) {
				t.Errorf("modification reads = %d, want %d", got, len(test.modifications))
			}
			if got := volumeCalls.Load(); int(got) != len(test.standbys) {
				t.Errorf("volume reads = %d, want %d", got, len(test.standbys))
			}
		})
	}
	t.Run("cancel before initial delay", func(t *testing.T) {
		t.Parallel()

		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		client := ec2.New(ec2.Options{
			BaseEndpoint: aws.String("http://127.0.0.1:1"),
			Credentials:  aws.AnonymousCredentials{},
			Region:       "test-region",
			Retryer:      aws.NopRetryer{},
		})
		if _, err := waitEBSVolumeMultiAvailabilityZoneConfigurationUpdated(ctx, client, "vol-12345678", multiAvailabilityZoneStandbyAvailabilityZone, "test-zone-d", current, previousCompleted, time.Minute); !errors.Is(err, context.Canceled) {
			t.Errorf("wait error = %v, want context cancellation", err)
		}
	})
}

func TestRootBlockDeviceMultiAvailabilityZoneFallback(t *testing.T) {
	t.Parallel()

	const rootDeviceName = "/dev/sda1"

	configuration := func(standbyAvailabilityZone, standbyAvailabilityZoneID cty.Value) cty.Value {
		return cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{
			multiAvailabilityZoneConfigurationType:         cty.StringVal("multi-az-1"),
			multiAvailabilityZoneStandbyAvailabilityZone:   standbyAvailabilityZone,
			multiAvailabilityZoneStandbyAvailabilityZoneID: standbyAvailabilityZoneID,
		})})
	}
	nameConfiguration := configuration(cty.StringVal("test-zone-d"), cty.NullVal(cty.String))
	idConfiguration := configuration(cty.NullVal(cty.String), cty.StringVal("use1-az6"))
	unknownStandbyConfiguration := configuration(cty.UnknownVal(cty.String), cty.NullVal(cty.String))
	emptyConfiguration := cty.ListValEmpty(nameConfiguration.Type().ElementType())

	blockDevice := func(deviceName, configuration cty.Value) cty.Value {
		return cty.ObjectVal(map[string]cty.Value{
			names.AttrDeviceName:               deviceName,
			multiAvailabilityZoneConfiguration: configuration,
		})
	}
	rootBlockDevice := blockDevice(cty.StringVal(rootDeviceName), nameConfiguration)
	blockDeviceType := rootBlockDevice.Type()
	rawConfig := func(blockDevices cty.Value) cty.Value {
		return cty.ObjectVal(map[string]cty.Value{
			"ebs_block_device": blockDevices,
		})
	}
	rootRawConfig := rawConfig(cty.SetVal([]cty.Value{rootBlockDevice}))

	tests := []struct {
		name           string
		rawConfig      cty.Value
		rootDeviceName string
		include        bool
		want           bool
	}{
		{"explicit root AZ name", rootRawConfig, rootDeviceName, true, true},
		{"explicit root AZ ID", rawConfig(cty.SetVal([]cty.Value{blockDevice(cty.StringVal(rootDeviceName), idConfiguration)})), rootDeviceName, true, true},
		{"explicit root with unknown standby", rawConfig(cty.SetVal([]cty.Value{blockDevice(cty.StringVal(rootDeviceName), unknownStandbyConfiguration)})), rootDeviceName, true, true},
		{"unrelated MAZ device", rawConfig(cty.SetVal([]cty.Value{blockDevice(cty.StringVal("/dev/sdh"), nameConfiguration)})), rootDeviceName, true, false},
		{"root without MAZ", rawConfig(cty.SetVal([]cty.Value{blockDevice(cty.StringVal(rootDeviceName), emptyConfiguration)})), rootDeviceName, true, false},
		{"root with null MAZ", rawConfig(cty.SetVal([]cty.Value{blockDevice(cty.StringVal(rootDeviceName), cty.NullVal(nameConfiguration.Type()))})), rootDeviceName, true, false},
		{"root with unknown MAZ", rawConfig(cty.SetVal([]cty.Value{blockDevice(cty.StringVal(rootDeviceName), cty.UnknownVal(nameConfiguration.Type()))})), rootDeviceName, true, false},
		{"mixed MAZ root and SAZ data", rawConfig(cty.SetVal([]cty.Value{rootBlockDevice, blockDevice(cty.StringVal("/dev/sdh"), emptyConfiguration)})), rootDeviceName, true, true},
		{"mixed SAZ root and MAZ data", rawConfig(cty.SetVal([]cty.Value{blockDevice(cty.StringVal(rootDeviceName), emptyConfiguration), blockDevice(cty.StringVal("/dev/sdh"), nameConfiguration)})), rootDeviceName, true, false},
		{"unknown device name", rawConfig(cty.SetVal([]cty.Value{blockDevice(cty.UnknownVal(cty.String), nameConfiguration)})), rootDeviceName, true, false},
		{"null device name", rawConfig(cty.SetVal([]cty.Value{blockDevice(cty.NullVal(cty.String), nameConfiguration)})), rootDeviceName, true, false},
		{"unknown device", rawConfig(cty.SetVal([]cty.Value{cty.UnknownVal(blockDeviceType)})), rootDeviceName, true, false},
		{"null device", rawConfig(cty.SetVal([]cty.Value{cty.NullVal(blockDeviceType)})), rootDeviceName, true, false},
		{"empty devices", rawConfig(cty.SetValEmpty(blockDeviceType)), rootDeviceName, true, false},
		{"unknown devices", rawConfig(cty.UnknownVal(cty.Set(blockDeviceType))), rootDeviceName, true, false},
		{"null devices", rawConfig(cty.NullVal(cty.Set(blockDeviceType))), rootDeviceName, true, false},
		{"unknown raw config", cty.UnknownVal(rootRawConfig.Type()), rootDeviceName, true, false},
		{"null raw config", cty.NullVal(rootRawConfig.Type()), rootDeviceName, true, false},
		{"raw object without EBS devices", cty.EmptyObjectVal, rootDeviceName, true, false},
		{"root object without MAZ", rawConfig(cty.SetVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{names.AttrDeviceName: cty.StringVal(rootDeviceName)})})), rootDeviceName, true, false},
		{"empty root device name", rootRawConfig, "", true, false},
		{"Spot exclusion", rootRawConfig, rootDeviceName, false, false},
		{"Spot schema without MAZ", rawConfig(cty.SetVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{names.AttrDeviceName: cty.StringVal(rootDeviceName)})})), rootDeviceName, false, false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			root := map[string]any{
				names.AttrDeviceName: rootDeviceName,
				names.AttrVolumeSize: 8,
				multiAvailabilityZoneConfiguration: []any{map[string]any{
					multiAvailabilityZoneConfigurationType:       "multi-az-1",
					multiAvailabilityZoneStandbyAvailabilityZone: "test-zone-d",
				}},
			}
			include := test.include &&
				rootBlockDeviceMultiAvailabilityZoneConfigurationConfigured(test.rawConfig, test.rootDeviceName)
			clone := cloneRootBlockDeviceForEBS(root, include)

			gotConfiguration, got := clone[multiAvailabilityZoneConfiguration]
			if got != test.want {
				t.Errorf("cloned MAZ presence = %t, want %t", got, test.want)
			}
			if got && !reflect.DeepEqual(gotConfiguration, root[multiAvailabilityZoneConfiguration]) {
				t.Errorf("cloned MAZ configuration = %#v, want %#v", gotConfiguration, root[multiAvailabilityZoneConfiguration])
			}
			if got := clone[names.AttrDeviceName]; got != rootDeviceName {
				t.Errorf("cloned device name = %v, want %q", got, rootDeviceName)
			}
			if got := clone[names.AttrVolumeSize]; got != 8 {
				t.Errorf("cloned volume size = %v, want 8", got)
			}

			delete(clone, multiAvailabilityZoneConfiguration)
			delete(clone, names.AttrDeviceName)
			if _, ok := root[multiAvailabilityZoneConfiguration]; !ok {
				t.Error("source root block device lost MAZ configuration")
			}
			if got := root[names.AttrDeviceName]; got != rootDeviceName {
				t.Errorf("source device name = %v, want %q", got, rootDeviceName)
			}
		})
	}
}

func TestRootBlockDeviceMultiAvailabilityZoneDataSourceConfig(t *testing.T) {
	t.Parallel()

	rawConfig, err := dataSourceInstance().CoreConfigSchema().CoerceValue(cty.ObjectVal(map[string]cty.Value{
		names.AttrInstanceID: cty.StringVal("i-1234567890abcdef0"),
	}))
	if err != nil {
		t.Fatalf("coercing instance data source raw configuration: %v", err)
	}
	if !rawConfig.Type().HasAttribute("ebs_block_device") {
		t.Fatal("instance data source raw configuration has no computed EBS attribute")
	}
	if !rawConfig.GetAttr("ebs_block_device").IsNull() {
		t.Fatal("instance data source raw configuration has a non-null computed EBS attribute")
	}
	if rootBlockDeviceMultiAvailabilityZoneConfigurationConfigured(rawConfig, "/dev/xvda") {
		t.Error("instance data source raw configuration enables a root EBS fallback")
	}
}

func TestInstanceBlockDeviceConfigOrState(t *testing.T) {
	t.Parallel()

	configuration := cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{
		multiAvailabilityZoneConfigurationType:       cty.StringVal("multi-az-1"),
		multiAvailabilityZoneStandbyAvailabilityZone: cty.StringVal("test-zone-c"),
	})})
	blockDevice := func(deviceName, snapshotID string, multiAZ bool) cty.Value {
		attributes := map[string]cty.Value{
			names.AttrDeviceName:               cty.StringVal(deviceName),
			names.AttrSnapshotID:               cty.StringVal(snapshotID),
			multiAvailabilityZoneConfiguration: cty.ListValEmpty(configuration.Type().ElementType()),
		}
		if multiAZ {
			attributes[multiAvailabilityZoneConfiguration] = configuration
		}
		return cty.ObjectVal(attributes)
	}
	rawValue := func(rootInEBS, rootMultiAZ, rootSnapshot bool) cty.Value {
		blockDevices := []cty.Value{blockDevice("/dev/sdh", "", true)}
		if rootInEBS {
			snapshotID := ""
			if rootSnapshot {
				snapshotID = "snap-1234567890abcdef0"
			}
			blockDevices = append(blockDevices, blockDevice("/dev/xvda", snapshotID, rootMultiAZ))
		}
		return cty.ObjectVal(map[string]cty.Value{
			"ebs_block_device": cty.SetVal(blockDevices),
			"root_block_device": cty.ListVal([]cty.Value{
				blockDevice("/dev/xvda", "", true),
			}),
		})
	}
	mazState := rawValue(true, true, false)
	nullConfig := cty.NullVal(mazState.Type())
	tests := []struct {
		name         string
		rawConfig    cty.Value
		rawState     cty.Value
		wantMAZ      bool
		wantSnapshot bool
	}{
		{"read explicit root with inherited snapshot", nullConfig, mazState, true, false},
		{"read explicit root with configured snapshot", nullConfig, rawValue(true, true, true), true, true},
		{"read SAZ root with MAZ data", nullConfig, rawValue(true, false, false), false, false},
		{"read root configured through root block", nullConfig, rawValue(false, true, false), false, false},
		{"read broken state without root EBS entry", nullConfig, rawValue(false, true, false), false, false},
		{"import without EBS state", nullConfig, nullConfig, false, false},
		{"config overrides prior MAZ root", rawValue(true, false, false), mazState, false, false},
		{"config has no root EBS entry", rawValue(false, true, false), mazState, false, false},
		{"config adds root MAZ", mazState, rawValue(false, true, false), true, false},
		{"unknown config does not use state", cty.UnknownVal(mazState.Type()), mazState, false, false},
		{"config omits EBS attribute", cty.EmptyObjectVal, mazState, false, false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			instanceSchema := resourceInstanceSchema()
			instanceResource := &schema.Resource{
				Schema: map[string]*schema.Schema{
					"ebs_block_device":  instanceSchema["ebs_block_device"],
					"root_block_device": instanceSchema["root_block_device"],
				},
			}
			d := instanceResource.Data(&terraform.InstanceState{
				ID:        "i-1234567890abcdef0",
				RawConfig: test.rawConfig,
				RawState:  test.rawState,
			})
			value := instanceBlockDeviceConfigOrState(d)
			if got := rootBlockDeviceMultiAvailabilityZoneConfigurationConfigured(value, "/dev/xvda"); got != test.wantMAZ {
				t.Errorf("root MAZ configured = %t, want %t", got, test.wantMAZ)
			}
			if got := rootBlockDeviceSnapshotIDConfigured(value, "/dev/xvda"); got != test.wantSnapshot {
				t.Errorf("root snapshot configured = %t, want %t", got, test.wantSnapshot)
			}
		})
	}
}

func TestAppendRootBlockDeviceForEBS(t *testing.T) {
	t.Parallel()

	root := map[string]any{
		names.AttrDeviceName: "/dev/xvda",
		names.AttrVolumeSize: 8,
		"volume_id":          "vol-1234567890abcdef0",
		multiAvailabilityZoneConfiguration: []any{map[string]any{
			multiAvailabilityZoneConfigurationType:       "multi-az-1",
			multiAvailabilityZoneStandbyAvailabilityZone: "test-zone-c",
		}},
	}
	rootWithSnapshot := maps.Clone(root)
	rootWithSnapshot[names.AttrSnapshotID] = "snap-1234567890abcdef0"
	rootWithoutMAZ := maps.Clone(root)
	delete(rootWithoutMAZ, multiAvailabilityZoneConfiguration)
	rootWithoutMAZWithSnapshot := maps.Clone(rootWithoutMAZ)
	rootWithoutMAZWithSnapshot[names.AttrSnapshotID] = "snap-1234567890abcdef0"
	data := map[string]any{
		names.AttrDeviceName: "/dev/sdh",
		names.AttrVolumeSize: 15,
		"volume_id":          "vol-1234567890abcdef1",
	}
	mazData := maps.Clone(data)
	mazData[multiAvailabilityZoneConfiguration] = root[multiAvailabilityZoneConfiguration]

	tests := []struct {
		name         string
		blockDevices []map[string]any
		root         map[string]any
		snapshotID   string
		keepRoot     bool
		include      bool
		want         []map[string]any
	}{
		{"explicit MAZ root only", nil, root, "snap-1234567890abcdef0", true, true, []map[string]any{rootWithSnapshot}},
		{"explicit MAZ root with SAZ data", []map[string]any{data}, root, "snap-1234567890abcdef0", true, true, []map[string]any{data, rootWithSnapshot}},
		{"explicit MAZ root with MAZ data", []map[string]any{mazData}, root, "snap-1234567890abcdef0", true, true, []map[string]any{mazData, rootWithSnapshot}},
		{"explicit MAZ root without snapshot", []map[string]any{mazData}, root, "", true, true, []map[string]any{mazData, root}},
		{"legacy root-only fallback", nil, root, "", false, false, []map[string]any{rootWithoutMAZ}},
		{"legacy root-only fallback with snapshot", nil, root, "snap-1234567890abcdef0", false, false, []map[string]any{rootWithoutMAZWithSnapshot}},
		{"unconfigured MAZ root with data", []map[string]any{mazData}, root, "", false, false, []map[string]any{mazData}},
		{"unconfigured SAZ root with MAZ data", []map[string]any{mazData}, rootWithoutMAZ, "", false, false, []map[string]any{mazData}},
		{"explicit SAZ root with MAZ data", []map[string]any{mazData}, rootWithoutMAZ, "snap-1234567890abcdef0", true, false, []map[string]any{mazData, rootWithoutMAZWithSnapshot}},
		{"Spot root with data", []map[string]any{data}, root, "", false, false, []map[string]any{data}},
		{"root already included after data", []map[string]any{mazData, rootWithSnapshot}, root, "snap-1234567890abcdef0", true, true, []map[string]any{mazData, rootWithSnapshot}},
		{"root already included before data", []map[string]any{rootWithSnapshot, mazData}, root, "snap-1234567890abcdef0", true, true, []map[string]any{rootWithSnapshot, mazData}},
		{"missing root", nil, nil, "", true, true, nil},
		{"missing root with data", []map[string]any{mazData}, nil, "", true, true, []map[string]any{mazData}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			rootBefore := maps.Clone(test.root)
			got := appendRootBlockDeviceForEBS(test.blockDevices, test.root, test.snapshotID, test.keepRoot, test.include)
			if !reflect.DeepEqual(got, test.want) {
				t.Errorf("EBS block devices = %#v, want %#v", got, test.want)
			}
			if !reflect.DeepEqual(test.root, rootBefore) {
				t.Errorf("source root block device = %#v, want %#v", test.root, rootBefore)
			}
			repeated := appendRootBlockDeviceForEBS(got, test.root, test.snapshotID, test.keepRoot, test.include)
			if !reflect.DeepEqual(repeated, got) {
				t.Errorf("repeated EBS block devices = %#v, want %#v", repeated, got)
			}
		})
	}
}

func TestRootBlockDeviceMultiAvailabilityZoneEBSSetNoOp(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name               string
		snapshotConfigured bool
		failedOver         bool
	}{
		{"inherited snapshot", false, false},
		{"configured snapshot", true, false},
		{"inherited snapshot after failover", false, true},
		{"configured snapshot after failover", true, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			instanceSchema := resourceInstanceSchema()
			instanceResource := &schema.Resource{
				Schema: map[string]*schema.Schema{
					names.AttrAvailabilityZone: instanceSchema[names.AttrAvailabilityZone],
					names.AttrSubnetID:         instanceSchema[names.AttrSubnetID],
					"ebs_block_device":         instanceSchema["ebs_block_device"],
					"root_block_device":        instanceSchema["root_block_device"],
				},
				CustomizeDiff: validateInstanceMultiAvailabilityZoneConfigurations,
			}
			activeAvailabilityZone, activeAvailabilityZoneID := "test-zone-d", "use1-az6"
			standbyAvailabilityZone, standbyAvailabilityZoneID := "test-zone-c", "use1-az4"
			if test.failedOver {
				activeAvailabilityZone, standbyAvailabilityZone = standbyAvailabilityZone, activeAvailabilityZone
				activeAvailabilityZoneID, standbyAvailabilityZoneID = standbyAvailabilityZoneID, activeAvailabilityZoneID
			}
			configuration := []any{map[string]any{
				multiAvailabilityZoneConfigurationType:         "multi-az-1",
				multiAvailabilityZoneActiveAvailabilityZone:    activeAvailabilityZone,
				multiAvailabilityZoneActiveAvailabilityZoneID:  activeAvailabilityZoneID,
				multiAvailabilityZoneStandbyAvailabilityZone:   standbyAvailabilityZone,
				multiAvailabilityZoneStandbyAvailabilityZoneID: standbyAvailabilityZoneID,
			}}
			root := map[string]any{
				names.AttrDeviceName:               "/dev/xvda",
				names.AttrDeleteOnTermination:      true,
				names.AttrEncrypted:                true,
				names.AttrIOPS:                     3000,
				names.AttrThroughput:               125,
				names.AttrVolumeSize:               8,
				names.AttrVolumeType:               "gp3",
				"volume_id":                        "vol-1234567890abcdef0",
				multiAvailabilityZoneConfiguration: configuration,
			}
			data := maps.Clone(root)
			data[names.AttrDeviceName] = "/dev/sdh"
			data[names.AttrVolumeSize] = 15
			data["volume_id"] = "vol-1234567890abcdef1"
			snapshotID := ""
			if test.snapshotConfigured {
				snapshotID = "snap-1234567890abcdef0"
			}
			blockDevices := appendRootBlockDeviceForEBS([]map[string]any{data}, root, snapshotID, true, true)
			stateData := schema.TestResourceDataRaw(t, instanceResource.Schema, map[string]any{
				names.AttrAvailabilityZone: "test-zone-d",
			})
			if err := stateData.Set("ebs_block_device", blockDevices); err != nil {
				t.Fatalf("setting instance EBS block device state: %v", err)
			}
			if err := stateData.Set("root_block_device", []any{root}); err != nil {
				t.Fatalf("setting instance root block device state: %v", err)
			}
			stateData.SetId("i-1234567890abcdef0")
			state := stateData.State()

			instanceResource.ReadContext = func(_ context.Context, d *schema.ResourceData, _ any) diag.Diagnostics {
				var diags diag.Diagnostics

				if !d.GetRawConfig().IsNull() {
					t.Fatal("ReadResource unexpectedly provides raw config")
				}
				value := instanceBlockDeviceConfigOrState(d)
				include := rootBlockDeviceMultiAvailabilityZoneConfigurationConfigured(value, "/dev/xvda")
				if !include {
					t.Error("ReadResource drops the existing MAZ root EBS mapping")
				}
				snapshotID := ""
				if rootBlockDeviceSnapshotIDConfigured(value, "/dev/xvda") {
					snapshotID = "snap-1234567890abcdef0"
				}
				if err := d.Set("ebs_block_device", appendRootBlockDeviceForEBS([]map[string]any{data}, root, snapshotID, include, include)); err != nil {
					return sdkdiag.AppendFromErr(diags, err)
				}
				return diags
			}
			stateType := instanceResource.CoreConfigSchema().ImpliedType()
			rawState, err := state.AttrsAsObjectValue(stateType)
			if err != nil {
				t.Fatalf("encoding instance state: %v", err)
			}
			stateMsgPack, err := ctymsgpack.Marshal(rawState, stateType)
			if err != nil {
				t.Fatalf("marshalling instance state: %v", err)
			}
			server := schema.NewGRPCProviderServer(&schema.Provider{
				ResourcesMap: map[string]*schema.Resource{
					"aws_instance": instanceResource,
				},
			})
			for range 2 {
				response, err := server.ReadResource(t.Context(), &tfprotov5.ReadResourceRequest{
					TypeName: "aws_instance",
					CurrentState: &tfprotov5.DynamicValue{
						MsgPack: stateMsgPack,
					},
				})
				if err != nil {
					t.Fatalf("reading instance through SDK ReadResource: %v", err)
				}
				for _, diagnostic := range response.Diagnostics {
					if diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
						t.Fatalf("SDK ReadResource error: %s: %s", diagnostic.Summary, diagnostic.Detail)
					}
				}
				if response.NewState == nil {
					t.Fatal("SDK ReadResource returned no instance state")
				}
				stateMsgPack = response.NewState.MsgPack
			}
			rawState, err = ctymsgpack.Unmarshal(stateMsgPack, stateType)
			if err != nil {
				t.Fatalf("unmarshalling refreshed instance state: %v", err)
			}
			state, err = instanceResource.ShimInstanceStateFromValue(rawState)
			if err != nil {
				t.Fatalf("decoding refreshed instance state: %v", err)
			}

			blockConfiguration := func(deviceName string, size int64, standbySelector string) cty.Value {
				topology := map[string]cty.Value{
					multiAvailabilityZoneConfigurationType:         cty.StringVal("multi-az-1"),
					multiAvailabilityZoneActiveAvailabilityZone:    cty.NullVal(cty.String),
					multiAvailabilityZoneActiveAvailabilityZoneID:  cty.NullVal(cty.String),
					multiAvailabilityZoneStandbyAvailabilityZone:   cty.NullVal(cty.String),
					multiAvailabilityZoneStandbyAvailabilityZoneID: cty.NullVal(cty.String),
				}
				topology[standbySelector] = cty.StringVal(map[string]string{
					multiAvailabilityZoneStandbyAvailabilityZone:   "test-zone-c",
					multiAvailabilityZoneStandbyAvailabilityZoneID: "use1-az4",
				}[standbySelector])
				attributes := map[string]cty.Value{
					names.AttrDeviceName:          cty.StringVal(deviceName),
					names.AttrDeleteOnTermination: cty.True,
					names.AttrEncrypted:           cty.True,
					names.AttrVolumeSize:          cty.NumberIntVal(size),
					names.AttrVolumeType:          cty.StringVal("gp3"),
					multiAvailabilityZoneConfiguration: cty.ListVal([]cty.Value{
						cty.ObjectVal(topology),
					}),
				}
				if test.snapshotConfigured && deviceName == "/dev/xvda" {
					attributes[names.AttrSnapshotID] = cty.StringVal("snap-1234567890abcdef0")
				}
				return cty.ObjectVal(attributes)
			}
			rawConfig, err := instanceResource.CoreConfigSchema().CoerceValue(cty.ObjectVal(map[string]cty.Value{
				names.AttrAvailabilityZone: cty.StringVal("test-zone-d"),
				"ebs_block_device": cty.TupleVal([]cty.Value{
					blockConfiguration("/dev/xvda", 8, multiAvailabilityZoneStandbyAvailabilityZone),
					blockConfiguration("/dev/sdh", 15, multiAvailabilityZoneStandbyAvailabilityZoneID),
				}),
			}))
			if err != nil {
				t.Fatalf("coercing instance raw configuration: %v", err)
			}
			if got := rootBlockDeviceSnapshotIDConfigured(rawConfig, "/dev/xvda"); got != test.snapshotConfigured {
				t.Errorf("root snapshot configured = %t, want %t", got, test.snapshotConfigured)
			}
			state.RawConfig = rawConfig
			config := terraform.NewResourceConfigShimmed(rawConfig, instanceResource.CoreConfigSchema())
			config.CtyValue = rawConfig

			diff, err := instanceResource.Diff(t.Context(), state, config, nil)
			if err != nil {
				t.Fatalf("computing instance diff: %v", err)
			}
			if diff != nil && !diff.Empty() {
				t.Errorf("unchanged root and data EBS mappings produce a diff: %#v", diff.Attributes)
			}
		})
	}
}

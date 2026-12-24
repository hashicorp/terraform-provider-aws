// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ec2_test

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"testing"

	"github.com/YakDriver/regexache"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	awstypes "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/hashicorp/aws-sdk-go-base/v2/endpoints"
	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	tfjson "github.com/hashicorp/terraform-json"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/names"
)

type testAccEBSMultiAZZone struct {
	name string
	id   string
}

func testAccEBSMultiAZZones(ctx context.Context, t *testing.T, count int) []testAccEBSMultiAZZone {
	t.Helper()
	acctest.SkipIfNotRunningAcceptanceTests(t)
	acctest.PreCheckPartition(t, endpoints.AwsPartitionID)
	acctest.PreCheckRegionNot(t, endpoints.UsWest1RegionID, endpoints.MeSouth1RegionID, endpoints.MeCentral1RegionID)
	acctest.PreCheck(ctx, t)

	conn := acctest.ProviderMeta(ctx, t).EC2Client(ctx)
	out, err := conn.DescribeAvailabilityZones(ctx, &ec2.DescribeAvailabilityZonesInput{
		Filters: []awstypes.Filter{
			{Name: aws.String("zone-type"), Values: []string{"availability-zone"}},
			{Name: aws.String(names.AttrState), Values: []string{"available"}},
		},
	})
	if acctest.PreCheckSkipError(err) {
		t.Skipf("skipping test: %s", err)
	}
	if err != nil {
		t.Fatalf("reading Availability Zones: %s", err)
	}

	zones := make([]testAccEBSMultiAZZone, 0, len(out.AvailabilityZones))
	for _, zone := range out.AvailabilityZones {
		if name, id := aws.ToString(zone.ZoneName), aws.ToString(zone.ZoneId); name != "" && id != "" {
			zones = append(zones, testAccEBSMultiAZZone{name: name, id: id})
		}
	}
	if len(zones) < count {
		t.Skipf("test requires %d Availability Zones, found %d", count, len(zones))
	}
	slices.SortFunc(zones, func(a, b testAccEBSMultiAZZone) int { return cmp.Compare(a.name, b.name) })

	return zones[:count]
}

func TestAccEC2EBSInstance_multiAvailabilityZoneEBSBlockDevice(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}
	zones := testAccEBSMultiAZZones(ctx, t, 2)

	var instance awstypes.Instance
	var instanceID, rootVolumeID, dataVolumeID string
	resourceName := "aws_instance.test"
	dataSourceName := "data.aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	config := testAccInstanceConfig_multiAvailabilityZoneDataBlockDevice(rName, zones, "data.aws_ec2_instance_type_offering.available.instance_type")
	resizeConfig := testAccInstanceConfig_multiAvailabilityZoneDataBlockDevice(rName, zones, `"t3.xlarge"`)
	failoverConfig := acctest.ConfigCompose(config, testAccEBSMAZFailoverActionConfig(
		"one(aws_instance.test.ebs_block_device).volume_id",
		"aws_instance.test.availability_zone",
		"failover",
	))
	failbackConfig := acctest.ConfigCompose(config, testAccEBSMAZFailoverActionConfig(
		"one(aws_instance.test.ebs_block_device).volume_id",
		fmt.Sprintf("%q", zones[1].name),
		"failback",
	))
	checkIDs := resource.ComposeTestCheckFunc(
		testAccCheckEBSMAZResourceAttrUnchanged(resourceName, names.AttrID, &instanceID),
		testAccCheckEBSMAZResourceAttrUnchanged(resourceName, "root_block_device.0.volume_id", &rootVolumeID),
		testAccCheckEBSMAZResourceAttrUnchanged(resourceName, "ebs_block_device.0.volume_id", &dataVolumeID),
		resource.TestCheckResourceAttr(resourceName, names.AttrAvailabilityZone, zones[0].name),
		resource.TestCheckResourceAttr(resourceName, "root_block_device.0."+multiAvailabilityZoneConfigurationPath(".#"), "0"),
	)
	topologyPath := tfjsonpath.New("ebs_block_device").AtSliceIndex(0).AtMapKey("multi_availability_zone_configuration").AtSliceIndex(0)
	initialPlanChecks := testAccEBSMAZNoOpPlanChecks(resourceName, topologyPath, zones[0].name, zones[0].id, zones[1].name, zones[1].id)
	initialPlanChecks = append(initialPlanChecks, plancheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrAvailabilityZone), knownvalue.StringExact(zones[0].name)))
	failoverPlanChecks := testAccEBSMAZNoOpPlanChecks(resourceName, topologyPath, zones[1].name, zones[1].id, zones[0].name, zones[0].id)
	failoverPlanChecks = append(failoverPlanChecks, plancheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrAvailabilityZone), knownvalue.StringExact(zones[0].name)))

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckPartitionHasService(t, names.EC2)

			testAccPreCheckHasDefaultVPCDefaultSubnets(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &instance),
					checkIDs,
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0."+multiAvailabilityZoneConfigurationPath(".#"), "0"),
					resource.TestCheckResourceAttr(resourceName, "ebs_block_device.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "ebs_block_device.0.volume_type", string(awstypes.VolumeTypeGp3)),
					resource.TestCheckResourceAttr(resourceName, "ebs_block_device.0."+multiAvailabilityZoneConfigurationPath(".#"), "1"),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrAvailabilityZone, resourceName, "ebs_block_device.0."+multiAvailabilityZoneConfigurationPath(".0.active_availability_zone")),
					resource.TestCheckResourceAttr(resourceName, "ebs_block_device.0."+multiAvailabilityZoneConfigurationPath(".0.active_availability_zone_id"), zones[0].id),
					resource.TestCheckResourceAttr(resourceName, "ebs_block_device.0."+multiAvailabilityZoneConfigurationPath(".0.standby_availability_zone_id"), zones[1].id),
					resource.TestCheckResourceAttrPair(resourceName, "ebs_block_device.0."+multiAvailabilityZoneConfigurationPath(".0.standby_availability_zone"), dataSourceName, "ebs_block_device.0."+multiAvailabilityZoneConfigurationPath(".0.standby_availability_zone")),
					resource.TestCheckResourceAttr(dataSourceName, "root_block_device.0."+multiAvailabilityZoneConfigurationPath(".#"), "0"),
					resource.TestCheckResourceAttr(dataSourceName, "ebs_block_device.0."+multiAvailabilityZoneConfigurationPath(".0.configuration_type"), "multi-az-1"),
					resource.TestCheckResourceAttrSet(dataSourceName, "ebs_block_device.0."+multiAvailabilityZoneConfigurationPath(".0.active_availability_zone_id")),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"user_data_replace_on_change"},
			},
			{
				Config:      resizeConfig,
				ExpectError: regexache.MustCompile(`cannot change the type of EC2 Instance`),
			},
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					checkIDs,
					resource.TestCheckResourceAttr(resourceName, "instance_state", "running"),
					testAccCheckEBSMAZTopologyState(resourceName, "ebs_block_device.0.multi_availability_zone_configuration", zones[0].name, zones[0].id, zones[1].name, zones[1].id),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply:             initialPlanChecks,
					PostApplyPostRefresh: initialPlanChecks,
				},
			},
			{
				Config: failoverConfig,
				Check:  checkIDs,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: failoverPlanChecks,
				},
			},
			{
				RefreshState: true,
				Check: resource.ComposeTestCheckFunc(
					checkIDs,
					testAccCheckEBSMAZTopologyState(resourceName, "ebs_block_device.0.multi_availability_zone_configuration", zones[1].name, zones[1].id, zones[0].name, zones[0].id),
					testAccCheckEBSMAZTopologyState(dataSourceName, "ebs_block_device.0.multi_availability_zone_configuration", zones[1].name, zones[1].id, zones[0].name, zones[0].id),
					resource.TestCheckResourceAttrPair(resourceName, "ebs_block_device.0."+multiAvailabilityZoneConfigurationPath(".0.active_availability_zone"), dataSourceName, "ebs_block_device.0."+multiAvailabilityZoneConfigurationPath(".0.active_availability_zone")),
					resource.TestCheckResourceAttrPair(resourceName, "ebs_block_device.0."+multiAvailabilityZoneConfigurationPath(".0.standby_availability_zone"), dataSourceName, "ebs_block_device.0."+multiAvailabilityZoneConfigurationPath(".0.standby_availability_zone")),
				),
				RefreshPlanChecks: resource.RefreshPlanChecks{
					PostRefresh: failoverPlanChecks,
				},
			},
			{
				Config: failbackConfig,
				Check:  checkIDs,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: initialPlanChecks,
				},
			},
			{
				RefreshState: true,
				Check: resource.ComposeTestCheckFunc(
					checkIDs,
					testAccCheckEBSMAZTopologyState(resourceName, "ebs_block_device.0.multi_availability_zone_configuration", zones[0].name, zones[0].id, zones[1].name, zones[1].id),
					testAccCheckEBSMAZTopologyState(dataSourceName, "ebs_block_device.0.multi_availability_zone_configuration", zones[0].name, zones[0].id, zones[1].name, zones[1].id),
				),
				RefreshPlanChecks: resource.RefreshPlanChecks{
					PostRefresh: initialPlanChecks,
				},
			},
			{
				Config: failbackConfig,
				Check:  checkIDs,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply:             initialPlanChecks,
					PostApplyPostRefresh: initialPlanChecks,
				},
			},
		},
	})
}

func TestAccEC2EBSInstance_multiAvailabilityZoneRootBlockDevice(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}
	zones := testAccEBSMultiAZZones(ctx, t, 2)

	var instance awstypes.Instance
	var instanceID, rootVolumeID, dataVolumeID string
	resourceName := "aws_instance.test"
	dataSourceName := "data.aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	config := testAccInstanceConfig_multiAvailabilityZoneBlockDevices(rName, zones, true)
	duplicateZoneConfig := testAccInstanceConfig_multiAvailabilityZoneBlockDevices(rName, []testAccEBSMultiAZZone{zones[0], zones[0]}, false)
	checkIDs := resource.ComposeTestCheckFunc(
		testAccCheckEBSMAZResourceAttrUnchanged(resourceName, names.AttrID, &instanceID),
		testAccCheckEBSMAZResourceAttrUnchanged(resourceName, "root_block_device.0.volume_id", &rootVolumeID),
		testAccCheckEBSMAZResourceAttrUnchanged(resourceName, "ebs_block_device.0.volume_id", &dataVolumeID),
	)
	checkTopology := resource.ComposeTestCheckFunc(
		checkIDs,
		resource.TestCheckResourceAttr(resourceName, names.AttrAvailabilityZone, zones[0].name),
		testAccCheckEBSMAZTopologyState(resourceName, "root_block_device.0.multi_availability_zone_configuration", zones[0].name, zones[0].id, zones[1].name, zones[1].id),
		testAccCheckEBSMAZTopologyState(resourceName, "ebs_block_device.0.multi_availability_zone_configuration", zones[0].name, zones[0].id, zones[1].name, zones[1].id),
		testAccCheckEBSMAZTopologyState(dataSourceName, "root_block_device.0.multi_availability_zone_configuration", zones[0].name, zones[0].id, zones[1].name, zones[1].id),
		testAccCheckEBSMAZTopologyState(dataSourceName, "ebs_block_device.0.multi_availability_zone_configuration", zones[0].name, zones[0].id, zones[1].name, zones[1].id),
	)
	initialPlanChecks := append(
		testAccEBSMAZNoOpPlanChecks(resourceName, tfjsonpath.New("root_block_device").AtSliceIndex(0).AtMapKey("multi_availability_zone_configuration").AtSliceIndex(0), zones[0].name, zones[0].id, zones[1].name, zones[1].id),
		testAccEBSMAZNoOpPlanChecks(resourceName, tfjsonpath.New("ebs_block_device").AtSliceIndex(0).AtMapKey("multi_availability_zone_configuration").AtSliceIndex(0), zones[0].name, zones[0].id, zones[1].name, zones[1].id)...,
	)
	initialPlanChecks = append(initialPlanChecks, plancheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrAvailabilityZone), knownvalue.StringExact(zones[0].name)))

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckPartitionHasService(t, names.EC2)

			testAccPreCheckHasDefaultVPCDefaultSubnets(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config:      duplicateZoneConfig,
				ExpectError: regexache.MustCompile(`"standby_availability_zone_id" must differ from "availability_zone"`),
			},
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &instance),
					checkIDs,
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.encrypted", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.volume_type", string(awstypes.VolumeTypeGp3)),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0."+multiAvailabilityZoneConfigurationPath(".#"), "1"),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0."+multiAvailabilityZoneConfigurationPath(".0.configuration_type"), "multi-az-1"),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrAvailabilityZone, resourceName, "root_block_device.0."+multiAvailabilityZoneConfigurationPath(".0.active_availability_zone")),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0."+multiAvailabilityZoneConfigurationPath(".0.active_availability_zone_id"), zones[0].id),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0."+multiAvailabilityZoneConfigurationPath(".0.standby_availability_zone_id"), zones[1].id),
					resource.TestCheckResourceAttrPair(resourceName, "root_block_device.0."+multiAvailabilityZoneConfigurationPath(".0.standby_availability_zone"), dataSourceName, "root_block_device.0."+multiAvailabilityZoneConfigurationPath(".0.standby_availability_zone")),
					resource.TestCheckResourceAttr(dataSourceName, "root_block_device.0."+multiAvailabilityZoneConfigurationPath(".0.configuration_type"), "multi-az-1"),
					resource.TestCheckResourceAttrSet(dataSourceName, "root_block_device.0."+multiAvailabilityZoneConfigurationPath(".0.active_availability_zone_id")),
					resource.TestCheckResourceAttr(resourceName, "ebs_block_device.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "ebs_block_device.0."+multiAvailabilityZoneConfigurationPath(".0.configuration_type"), "multi-az-1"),
					resource.TestCheckResourceAttrPair(resourceName, "root_block_device.0."+multiAvailabilityZoneConfigurationPath(".0.active_availability_zone_id"), resourceName, "ebs_block_device.0."+multiAvailabilityZoneConfigurationPath(".0.active_availability_zone_id")),
					resource.TestCheckResourceAttrPair(resourceName, "root_block_device.0."+multiAvailabilityZoneConfigurationPath(".0.standby_availability_zone_id"), resourceName, "ebs_block_device.0."+multiAvailabilityZoneConfigurationPath(".0.standby_availability_zone_id")),
					resource.TestCheckResourceAttrPair(resourceName, "ebs_block_device.0."+multiAvailabilityZoneConfigurationPath(".0.configuration_type"), dataSourceName, "ebs_block_device.0."+multiAvailabilityZoneConfigurationPath(".0.configuration_type")),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"user_data_replace_on_change"},
			},
			{
				RefreshState: true,
				Check:        checkTopology,
				RefreshPlanChecks: resource.RefreshPlanChecks{
					PostRefresh: initialPlanChecks,
				},
			},
			{
				Config: config,
				Check:  checkTopology,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply:             initialPlanChecks,
					PostApplyPostRefresh: initialPlanChecks,
				},
			},
		},
	})
}

func TestAccEC2EBSInstance_multiAvailabilityZoneEBSRootBlockDeviceWithSingleAZData(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}
	zones := testAccEBSMultiAZZones(ctx, t, 2)

	var instance awstypes.Instance
	var instanceID, rootVolumeID, dataVolumeID, rootDeviceName, subnetID string
	resourceName := "aws_instance.test"
	dataSourceName := "data.aws_instance.test"
	rootVolumeDataSourceName := "data.aws_ebs_volume.root"
	dataVolumeDataSourceName := "data.aws_ebs_volume.data"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	config := testAccInstanceConfig_multiAvailabilityZoneEBSRootBlockDeviceWithSingleAZData(rName, zones)
	check := resource.ComposeTestCheckFunc(
		testAccCheckEBSMAZResourceAttrUnchanged(resourceName, names.AttrID, &instanceID),
		testAccCheckEBSMAZResourceAttrUnchanged(resourceName, "root_block_device.0.volume_id", &rootVolumeID),
		testAccCheckEBSMAZResourceAttrUnchanged(dataVolumeDataSourceName, names.AttrID, &dataVolumeID),
		testAccCheckEBSMAZResourceAttrUnchanged(resourceName, "root_block_device.0.device_name", &rootDeviceName),
		testAccCheckEBSMAZResourceAttrUnchanged(resourceName, names.AttrSubnetID, &subnetID),
		resource.TestCheckResourceAttrPair(resourceName, names.AttrID, dataSourceName, names.AttrID),
		resource.TestCheckResourceAttrPair(resourceName, names.AttrSubnetID, dataSourceName, names.AttrSubnetID),
		resource.TestCheckResourceAttrPair(resourceName, "root_block_device.0.volume_id", rootVolumeDataSourceName, names.AttrID),
		resource.TestCheckResourceAttrPair(resourceName, "root_block_device.0.device_name", "data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64", "root_device_name"),
		resource.TestCheckResourceAttr(resourceName, names.AttrAvailabilityZone, zones[0].name),
		resource.TestCheckResourceAttr(dataSourceName, names.AttrAvailabilityZone, zones[0].name),
		resource.TestCheckResourceAttr(dataVolumeDataSourceName, names.AttrAvailabilityZone, zones[0].name),
		resource.TestCheckResourceAttr(resourceName, "root_block_device.0.encrypted", acctest.CtTrue),
		resource.TestCheckResourceAttr(resourceName, "ebs_block_device.#", "2"),
		resource.TestCheckResourceAttr(dataSourceName, "ebs_block_device.#", "1"),
		resource.TestCheckResourceAttr(dataVolumeDataSourceName, "multi_availability_zone_configuration.#", "0"),
		testAccCheckEBSMAZTopologyState(resourceName, "root_block_device.0.multi_availability_zone_configuration", zones[0].name, zones[0].id, zones[1].name, zones[1].id),
		testAccCheckEBSMAZTopologyState(dataSourceName, "root_block_device.0.multi_availability_zone_configuration", zones[0].name, zones[0].id, zones[1].name, zones[1].id),
		testAccCheckEBSMAZTopologyState(rootVolumeDataSourceName, "multi_availability_zone_configuration", zones[0].name, zones[0].id, zones[1].name, zones[1].id),
		func(s *terraform.State) error {
			return resource.ComposeTestCheckFunc(
				resource.TestCheckTypeSetElemNestedAttrs(resourceName, "ebs_block_device.*", map[string]string{
					names.AttrDeviceName: rootDeviceName,
					"volume_id":          rootVolumeID,
					names.AttrSnapshotID: "",
					"multi_availability_zone_configuration.#":                              "1",
					"multi_availability_zone_configuration.0.configuration_type":           "multi-az-1",
					"multi_availability_zone_configuration.0.active_availability_zone":     zones[0].name,
					"multi_availability_zone_configuration.0.active_availability_zone_id":  zones[0].id,
					"multi_availability_zone_configuration.0.standby_availability_zone":    zones[1].name,
					"multi_availability_zone_configuration.0.standby_availability_zone_id": zones[1].id,
				}),
				resource.TestCheckTypeSetElemNestedAttrs(resourceName, "ebs_block_device.*", map[string]string{
					names.AttrDeviceName: "/dev/sdh",
					"volume_id":          dataVolumeID,
					"multi_availability_zone_configuration.#": "0",
				}),
				resource.TestCheckTypeSetElemNestedAttrs(dataSourceName, "ebs_block_device.*", map[string]string{
					names.AttrDeviceName: "/dev/sdh",
					"volume_id":          dataVolumeID,
					"multi_availability_zone_configuration.#": "0",
				}),
			)(s)
		},
	)
	planChecks := testAccEBSMAZNoOpPlanChecks(resourceName, tfjsonpath.New("root_block_device").AtSliceIndex(0).AtMapKey("multi_availability_zone_configuration").AtSliceIndex(0), zones[0].name, zones[0].id, zones[1].name, zones[1].id)
	planChecks = append(planChecks,
		plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
		plancheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrAvailabilityZone), knownvalue.StringExact(zones[0].name)),
		plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("ebs_block_device"), knownvalue.SetExact([]knownvalue.Check{
			knownvalue.ObjectPartial(map[string]knownvalue.Check{
				names.AttrSnapshotID: knownvalue.StringExact(""),
				"multi_availability_zone_configuration": knownvalue.ListExact([]knownvalue.Check{
					knownvalue.ObjectPartial(map[string]knownvalue.Check{
						"configuration_type":           knownvalue.StringExact("multi-az-1"),
						"active_availability_zone":     knownvalue.StringExact(zones[0].name),
						"active_availability_zone_id":  knownvalue.StringExact(zones[0].id),
						"standby_availability_zone":    knownvalue.StringExact(zones[1].name),
						"standby_availability_zone_id": knownvalue.StringExact(zones[1].id),
					}),
				}),
			}),
			knownvalue.ObjectPartial(map[string]knownvalue.Check{
				names.AttrDeviceName:                    knownvalue.StringExact("/dev/sdh"),
				"multi_availability_zone_configuration": knownvalue.ListExact([]knownvalue.Check{}),
			}),
		})),
	)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckPartitionHasService(t, names.EC2)

			testAccPreCheckHasDefaultVPCDefaultSubnets(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &instance),
					check,
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: planChecks,
				},
			},
			{
				RefreshState: true,
				Check:        check,
				RefreshPlanChecks: resource.RefreshPlanChecks{
					PostRefresh: planChecks,
				},
			},
			{
				RefreshState: true,
				Check:        check,
				RefreshPlanChecks: resource.RefreshPlanChecks{
					PostRefresh: planChecks,
				},
			},
			{
				Config: config,
				Check:  check,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply:             planChecks,
					PostApplyPostRefresh: planChecks,
				},
			},
		},
	})
}

func TestAccEC2EBSInstance_multiAvailabilityZoneRootBlockDeviceLifecycle(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}
	zones := testAccEBSMultiAZZones(ctx, t, 2)

	var instance awstypes.Instance
	var volumeBefore, volume awstypes.Volume
	var instanceID, rootVolumeID string
	var initialActiveAvailabilityZone, initialStandbyAvailabilityZone string
	resourceName := "aws_instance.test"
	dataSourceName := "data.aws_instance.test"
	rootVolumeDataSourceName := "data.aws_ebs_volume.root"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	config := testAccInstanceConfig_multiAvailabilityZoneBlockDevices(rName, zones, false)
	failoverConfig := acctest.ConfigCompose(config, testAccEBSMAZFailoverActionConfig(
		"aws_instance.test.root_block_device[0].volume_id",
		"aws_instance.test.availability_zone",
		"failover",
	))
	failbackConfig := acctest.ConfigCompose(config, testAccEBSMAZFailoverActionConfig(
		"aws_instance.test.root_block_device[0].volume_id",
		fmt.Sprintf("%q", zones[1].name),
		"failback",
	))
	checkIDs := resource.ComposeTestCheckFunc(
		testAccCheckEBSMAZResourceAttrUnchanged(resourceName, names.AttrID, &instanceID),
		testAccCheckEBSMAZResourceAttrUnchanged(resourceName, "root_block_device.0.volume_id", &rootVolumeID),
		resource.TestCheckResourceAttrPair(resourceName, "root_block_device.0.volume_id", rootVolumeDataSourceName, names.AttrID),
		resource.TestCheckResourceAttr(resourceName, names.AttrAvailabilityZone, zones[0].name),
		resource.TestCheckResourceAttr(resourceName, "root_block_device.0.encrypted", acctest.CtTrue),
		resource.TestCheckResourceAttr(resourceName, "ebs_block_device.#", "0"),
		resource.TestCheckResourceAttr(dataSourceName, "ebs_block_device.#", "0"),
	)
	checkInitialTopology := resource.ComposeTestCheckFunc(
		checkIDs,
		testAccCheckEBSMAZTopologyState(resourceName, "root_block_device.0.multi_availability_zone_configuration", zones[0].name, zones[0].id, zones[1].name, zones[1].id),
		testAccCheckEBSMAZTopologyState(dataSourceName, "root_block_device.0.multi_availability_zone_configuration", zones[0].name, zones[0].id, zones[1].name, zones[1].id),
		testAccCheckEBSMAZTopologyState(rootVolumeDataSourceName, "multi_availability_zone_configuration", zones[0].name, zones[0].id, zones[1].name, zones[1].id),
	)
	topologyPath := tfjsonpath.New("root_block_device").AtSliceIndex(0).AtMapKey("multi_availability_zone_configuration").AtSliceIndex(0)
	initialPlanChecks := testAccEBSMAZNoOpPlanChecks(resourceName, topologyPath, zones[0].name, zones[0].id, zones[1].name, zones[1].id)
	initialPlanChecks = append(initialPlanChecks, plancheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrAvailabilityZone), knownvalue.StringExact(zones[0].name)))
	failoverPlanChecks := testAccEBSMAZNoOpPlanChecks(resourceName, topologyPath, zones[1].name, zones[1].id, zones[0].name, zones[0].id)
	failoverPlanChecks = append(failoverPlanChecks, plancheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrAvailabilityZone), knownvalue.StringExact(zones[0].name)))
	checkFailedOverAPI := resource.ComposeTestCheckFunc(
		checkIDs,
		testAccCheckVolumeExists(ctx, t, rootVolumeDataSourceName, &volume),
		testAccCheckVolumeNotRecreated(&volumeBefore, &volume),
		testAccCheckVolumeTopologyMatches(&volume, &initialStandbyAvailabilityZone, &initialActiveAvailabilityZone, zones[1].id, zones[0].id),
	)
	checkRestoredAPI := resource.ComposeTestCheckFunc(
		checkIDs,
		testAccCheckVolumeExists(ctx, t, rootVolumeDataSourceName, &volume),
		testAccCheckVolumeNotRecreated(&volumeBefore, &volume),
		testAccCheckVolumeTopologyMatches(&volume, &initialActiveAvailabilityZone, &initialStandbyAvailabilityZone, zones[0].id, zones[1].id),
	)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckPartitionHasService(t, names.EC2)

			testAccPreCheckHasDefaultVPCDefaultSubnets(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &instance),
					checkInitialTopology,
					testAccCheckVolumeExists(ctx, t, rootVolumeDataSourceName, &volumeBefore),
					testAccCheckVolumeTopology(&volumeBefore, &initialActiveAvailabilityZone, &initialStandbyAvailabilityZone),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"user_data_replace_on_change"},
			},
			{
				RefreshState: true,
				Check:        checkInitialTopology,
				RefreshPlanChecks: resource.RefreshPlanChecks{
					PostRefresh: initialPlanChecks,
				},
			},
			{
				Config: config,
				Check:  checkInitialTopology,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply:             initialPlanChecks,
					PostApplyPostRefresh: initialPlanChecks,
				},
			},
			{
				Config: failoverConfig,
				Check:  checkFailedOverAPI,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: failoverPlanChecks,
				},
			},
			{
				RefreshState: true,
				Check: resource.ComposeTestCheckFunc(
					checkFailedOverAPI,
					testAccCheckEBSMAZTopologyState(resourceName, "root_block_device.0.multi_availability_zone_configuration", zones[1].name, zones[1].id, zones[0].name, zones[0].id),
					testAccCheckEBSMAZTopologyState(dataSourceName, "root_block_device.0.multi_availability_zone_configuration", zones[1].name, zones[1].id, zones[0].name, zones[0].id),
					testAccCheckEBSMAZTopologyState(rootVolumeDataSourceName, "multi_availability_zone_configuration", zones[1].name, zones[1].id, zones[0].name, zones[0].id),
				),
				RefreshPlanChecks: resource.RefreshPlanChecks{
					PostRefresh: failoverPlanChecks,
				},
			},
			{
				Config: failbackConfig,
				Check:  checkRestoredAPI,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: initialPlanChecks,
				},
			},
			{
				RefreshState: true,
				Check: resource.ComposeTestCheckFunc(
					checkRestoredAPI,
					checkInitialTopology,
				),
				RefreshPlanChecks: resource.RefreshPlanChecks{
					PostRefresh: initialPlanChecks,
				},
			},
			{
				Config: failbackConfig,
				Check: resource.ComposeTestCheckFunc(
					checkRestoredAPI,
					checkInitialTopology,
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply:             initialPlanChecks,
					PostApplyPostRefresh: initialPlanChecks,
				},
			},
		},
	})
}

type testAccEBSMAZNoActionInvocations struct{}

func (testAccEBSMAZNoActionInvocations) CheckPlan(_ context.Context, request plancheck.CheckPlanRequest, response *plancheck.CheckPlanResponse) {
	if request.Plan == nil {
		response.Error = fmt.Errorf("plan is nil")
		return
	}
	if len(request.Plan.ActionInvocations) != 0 {
		response.Error = fmt.Errorf("expected no action invocations, got %d", len(request.Plan.ActionInvocations))
	}
}

func testAccEBSMAZNoOpPlanChecks(resourceName string, path tfjsonpath.Path, activeAZ, activeAZID, standbyAZ, standbyAZID string) []plancheck.PlanCheck {
	return []plancheck.PlanCheck{
		plancheck.ExpectEmptyPlan(),
		testAccEBSMAZNoActionInvocations{},
		plancheck.ExpectKnownValue(resourceName, path.AtMapKey("configuration_type"), knownvalue.StringExact("multi-az-1")),
		plancheck.ExpectKnownValue(resourceName, path.AtMapKey("active_availability_zone"), knownvalue.StringExact(activeAZ)),
		plancheck.ExpectKnownValue(resourceName, path.AtMapKey("active_availability_zone_id"), knownvalue.StringExact(activeAZID)),
		plancheck.ExpectKnownValue(resourceName, path.AtMapKey("standby_availability_zone"), knownvalue.StringExact(standbyAZ)),
		plancheck.ExpectKnownValue(resourceName, path.AtMapKey("standby_availability_zone_id"), knownvalue.StringExact(standbyAZID)),
	}
}

func TestEBSMAZNoActionInvocations(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		plan    *tfjson.Plan
		wantErr bool
	}{
		"nil plan": {
			wantErr: true,
		},
		"no invocations": {
			plan: &tfjson.Plan{},
		},
		"invocation": {
			plan: &tfjson.Plan{
				ActionInvocations: []*tfjson.ActionInvocation{{
					Address: "action.aws_ec2_failover_volumes.test",
				}},
			},
			wantErr: true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var response plancheck.CheckPlanResponse
			testAccEBSMAZNoActionInvocations{}.CheckPlan(t.Context(), plancheck.CheckPlanRequest{Plan: test.plan}, &response)
			if (response.Error != nil) != test.wantErr {
				t.Fatalf("plan check error = %v, want error %t", response.Error, test.wantErr)
			}
		})
	}
}

func TestEBSMAZRootBlockDeviceConfig(t *testing.T) {
	t.Parallel()

	zones := []testAccEBSMultiAZZone{{name: "test-zone-a", id: "test-az1"}, {name: "test-zone-b", id: "test-az2"}}
	tests := map[string]struct {
		config       string
		rootCount    int
		dataCount    int
		mazDataCount int
	}{
		"root only": {
			config:    testAccInstanceConfig_multiAvailabilityZoneBlockDevices("test", zones, false),
			rootCount: 1,
		},
		"root and data": {
			config:       testAccInstanceConfig_multiAvailabilityZoneBlockDevices("test", zones, true),
			rootCount:    1,
			dataCount:    1,
			mazDataCount: 1,
		},
		"ebs root and single az data": {
			config:       testAccInstanceConfig_multiAvailabilityZoneEBSRootBlockDeviceWithSingleAZData("test", zones),
			dataCount:    2,
			mazDataCount: 1,
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			file, diagnostics := hclsyntax.ParseConfig([]byte(test.config), "test.tf", hcl.InitialPos)
			if diagnostics.HasErrors() {
				t.Fatalf("parsing root device config: %s", diagnostics)
			}
			var rootCount, dataCount, mazDataCount int
			for _, block := range file.Body.(*hclsyntax.Body).Blocks {
				if block.Type != "resource" || len(block.Labels) != 2 || block.Labels[0] != "aws_instance" || block.Labels[1] != "test" {
					continue
				}
				for _, device := range block.Body.Blocks {
					switch device.Type {
					case "root_block_device":
						rootCount++
					case "ebs_block_device":
						dataCount++
						for _, configuration := range device.Body.Blocks {
							if configuration.Type == "multi_availability_zone_configuration" {
								mazDataCount++
							}
						}
					}
				}
			}
			if rootCount != test.rootCount {
				t.Errorf("root device block count = %d, want %d", rootCount, test.rootCount)
			}
			if dataCount != test.dataCount {
				t.Errorf("data device block count = %d, want %d", dataCount, test.dataCount)
			}
			if mazDataCount != test.mazDataCount {
				t.Errorf("MAZ data device block count = %d, want %d", mazDataCount, test.mazDataCount)
			}
		})
	}
}

func TestEBSMAZFailoverActionConfig(t *testing.T) {
	t.Parallel()

	tests := map[string]string{
		"volume": "aws_ebs_volume.test.id",
		"data":   "one(aws_instance.test.ebs_block_device).volume_id",
		"root":   "aws_instance.test.root_block_device[0].volume_id",
	}
	for name, volumeID := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			config := testAccEBSMAZFailoverActionConfig(volumeID, `"test-zone-a"`, "failback")
			_, diagnostics := hclsyntax.ParseConfig([]byte(config), "test.tf", hcl.InitialPos)
			if diagnostics.HasErrors() {
				t.Fatalf("parsing failover action config: %s", diagnostics)
			}
		})
	}
}

func testAccCheckEBSMAZResourceAttrUnchanged(resourceName, attribute string, initialValue *string) resource.TestCheckFunc {
	return resource.TestCheckResourceAttrWith(resourceName, attribute, func(value string) error {
		if value == "" {
			return fmt.Errorf("%s: expected non-empty %s", resourceName, attribute)
		}
		if *initialValue == "" {
			*initialValue = value
			return nil
		}
		if value != *initialValue {
			return fmt.Errorf("%s: %s changed from %q to %q", resourceName, attribute, *initialValue, value)
		}

		return nil
	})
}

func testAccCheckVolumeNotRecreated(before, after *awstypes.Volume) resource.TestCheckFunc {
	return func(*terraform.State) error {
		if aws.ToString(before.VolumeId) != aws.ToString(after.VolumeId) {
			return fmt.Errorf("EBS volume was recreated")
		}

		return nil
	}
}

func testAccCheckVolumeRecreated(before, after *awstypes.Volume) resource.TestCheckFunc {
	return func(*terraform.State) error {
		if aws.ToString(before.VolumeId) == aws.ToString(after.VolumeId) {
			return fmt.Errorf("EBS volume was not recreated")
		}

		return nil
	}
}

func testAccCheckVolumeTopology(volume *awstypes.Volume, activeAvailabilityZone, standbyAvailabilityZone *string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		if volume.MultiAvailabilityZoneConfiguration == nil || len(volume.MultiAvailabilityZoneConfiguration.StandbyAvailabilityZones) != 1 {
			return fmt.Errorf("expected one standby Availability Zone")
		}

		*activeAvailabilityZone = aws.ToString(volume.AvailabilityZone)
		*standbyAvailabilityZone = aws.ToString(volume.MultiAvailabilityZoneConfiguration.StandbyAvailabilityZones[0].AvailabilityZone)
		if *activeAvailabilityZone == "" || *standbyAvailabilityZone == "" {
			return fmt.Errorf("expected active and standby Availability Zones")
		}

		return nil
	}
}

func testAccCheckVolumeTopologyMatches(volume *awstypes.Volume, expectedActiveAvailabilityZone, expectedStandbyAvailabilityZone *string, expectedActiveAvailabilityZoneID, expectedStandbyAvailabilityZoneID string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		if volume.State != awstypes.VolumeStateAvailable && volume.State != awstypes.VolumeStateInUse {
			return fmt.Errorf("expected an available or in-use volume, got %q", volume.State)
		}
		if volume.MultiAvailabilityZoneConfiguration == nil || len(volume.MultiAvailabilityZoneConfiguration.StandbyAvailabilityZones) != 1 {
			return fmt.Errorf("expected one standby Availability Zone")
		}

		activeAvailabilityZone := aws.ToString(volume.AvailabilityZone)
		standbyAvailabilityZone := aws.ToString(volume.MultiAvailabilityZoneConfiguration.StandbyAvailabilityZones[0].AvailabilityZone)
		if activeAvailabilityZone != *expectedActiveAvailabilityZone {
			return fmt.Errorf("expected active Availability Zone %q, got %q", *expectedActiveAvailabilityZone, activeAvailabilityZone)
		}
		activeAvailabilityZoneID := aws.ToString(volume.AvailabilityZoneId)
		if activeAvailabilityZoneID != expectedActiveAvailabilityZoneID {
			return fmt.Errorf("expected active Availability Zone ID %q, got %q", expectedActiveAvailabilityZoneID, activeAvailabilityZoneID)
		}
		if standbyAvailabilityZone != *expectedStandbyAvailabilityZone {
			return fmt.Errorf("expected standby Availability Zone %q, got %q", *expectedStandbyAvailabilityZone, standbyAvailabilityZone)
		}
		standbyAvailabilityZoneID := aws.ToString(volume.MultiAvailabilityZoneConfiguration.StandbyAvailabilityZones[0].AvailabilityZoneId)
		if standbyAvailabilityZoneID != expectedStandbyAvailabilityZoneID {
			return fmt.Errorf("expected standby Availability Zone ID %q, got %q", expectedStandbyAvailabilityZoneID, standbyAvailabilityZoneID)
		}

		return nil
	}
}

func testAccCheckEBSMAZTopologyState(resourceName, prefix, activeAZ, activeAZID, standbyAZ, standbyAZID string) resource.TestCheckFunc {
	return resource.ComposeTestCheckFunc(
		resource.TestCheckResourceAttr(resourceName, prefix+".#", "1"),
		resource.TestCheckResourceAttr(resourceName, prefix+".0.configuration_type", "multi-az-1"),
		resource.TestCheckResourceAttr(resourceName, prefix+".0.active_availability_zone", activeAZ),
		resource.TestCheckResourceAttr(resourceName, prefix+".0.active_availability_zone_id", activeAZID),
		resource.TestCheckResourceAttr(resourceName, prefix+".0.standby_availability_zone", standbyAZ),
		resource.TestCheckResourceAttr(resourceName, prefix+".0.standby_availability_zone_id", standbyAZID),
	)
}

func multiAvailabilityZoneConfigurationPath(suffix string) string {
	return "multi_availability_zone_configuration" + suffix
}

func testAccEBSVolumeConfig_multiAvailabilityZone(rName string, zones []testAccEBSMultiAZZone) string {
	return fmt.Sprintf(`
resource "aws_ebs_volume" "test" {
  availability_zone = %[1]q
  size              = 1
  type              = "gp3"

  tags = {
    Name = %[3]q
  }

  multi_availability_zone_configuration {
    configuration_type           = "multi-az-1"
    standby_availability_zone_id = %[2]q
  }
}

data "aws_ebs_volume" "test" {
  filter {
    name   = "volume-id"
    values = [aws_ebs_volume.test.id]
  }
}
`, zones[0].name, zones[1].id, rName)
}

func testAccEBSVolumeConfig_singleAvailabilityZone(rName string, zones []testAccEBSMultiAZZone) string {
	return fmt.Sprintf(`
resource "aws_ebs_volume" "test" {
  availability_zone = %[1]q
  size              = 1
  type              = "gp3"

  tags = {
    Name = %[2]q
  }
}
`, zones[0].name, rName)
}

func testAccEBSVolumeConfig_multiAvailabilityZoneUpdate(rName string, active, standby testAccEBSMultiAZZone, useAvailabilityZoneID bool) string {
	standbySelector := fmt.Sprintf("standby_availability_zone_id = %q", standby.id)
	if !useAvailabilityZoneID {
		standbySelector = fmt.Sprintf("standby_availability_zone = %q", standby.name)
	}
	return fmt.Sprintf(`
resource "aws_ebs_volume" "test" {
  availability_zone = %[3]q
  size              = 1
  throughput        = 250
  type              = "gp3"

  tags = {
    Name = %[1]q
  }

  timeouts {
    update = "30m"
  }

  multi_availability_zone_configuration {
    configuration_type = "multi-az-1"
    %[2]s
  }
}
`, rName, standbySelector, active.name)
}

func testAccEBSVolumeConfig_multiAvailabilityZoneFailover(rName string, zones []testAccEBSMultiAZZone, request, sourceAvailabilityZone string) string {
	return acctest.ConfigCompose(
		testAccEBSVolumeConfig_multiAvailabilityZone(rName, zones),
		testAccEBSMAZFailoverActionConfig("aws_ebs_volume.test.id", sourceAvailabilityZone, request),
	)
}

func testAccEBSMAZFailoverActionConfig(volumeID, sourceAvailabilityZone, request string) string {
	return fmt.Sprintf(`
action "aws_ec2_failover_volumes" "test" {
  config {
    volume_id                       = %[1]s
    source_active_availability_zone = %[2]s

    timeouts {
      invoke = "10m"
    }
  }
}

resource "terraform_data" "test" {
  input = format("%%s-%%s", %[1]s, %[3]q)

  lifecycle {
    action_trigger {
      events  = [before_create, before_update]
      actions = [action.aws_ec2_failover_volumes.test]
    }
  }
}
`, volumeID, sourceAvailabilityZone, request)
}

func testAccInstanceConfig_multiAvailabilityZoneDataBlockDevice(rName string, zones []testAccEBSMultiAZZone, instanceType string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		acctest.AvailableEC2InstanceTypeForAvailabilityZone(zones[0].name, "t3.2xlarge"),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami               = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  availability_zone = %[2]q
  instance_type     = %[4]s

  ebs_block_device {
    device_name           = "/dev/sdh"
    delete_on_termination = true
    volume_size           = 15
    volume_type           = "gp3"

    multi_availability_zone_configuration {
      configuration_type        = "multi-az-1"
      standby_availability_zone = %[3]q
    }
  }

  tags = {
    Name = %[1]q
  }
}

data "aws_ebs_volume" "data" {
  filter {
    name   = "volume-id"
    values = [one(aws_instance.test.ebs_block_device).volume_id]
  }
}

data "aws_instance" "test" {
  instance_id = aws_instance.test.id
}
`, rName, zones[0].name, zones[1].name, instanceType))
}

func testAccFailoverVolumesActionInstanceConfig(rName string, zones []testAccEBSMultiAZZone) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		acctest.AvailableEC2InstanceTypeForAvailabilityZone(zones[0].name, "t3.2xlarge"),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami               = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  availability_zone = %[2]q
  instance_type     = data.aws_ec2_instance_type_offering.available.instance_type

  tags = {
    Name = %[1]q
  }
}

resource "aws_ebs_volume" "test" {
  availability_zone = %[2]q
  size              = 15
  type              = "gp3"

  multi_availability_zone_configuration {
    configuration_type        = "multi-az-1"
    standby_availability_zone = %[3]q
  }

  tags = {
    Name = %[1]q
  }
}

resource "aws_ebs_volume" "test2" {
  availability_zone = %[2]q
  size              = 15
  type              = "gp3"

  multi_availability_zone_configuration {
    configuration_type        = "multi-az-1"
    standby_availability_zone = %[3]q
  }

  tags = {
    Name = "%[1]s-2"
  }
}

resource "aws_volume_attachment" "test" {
  device_name = "/dev/sdh"
  instance_id = aws_instance.test.id
  volume_id   = aws_ebs_volume.test.id
}

resource "aws_volume_attachment" "test2" {
  device_name = "/dev/sdi"
  instance_id = aws_instance.test.id
  volume_id   = aws_ebs_volume.test2.id
}

data "aws_ebs_volume" "data" {
  filter {
    name   = "volume-id"
    values = [aws_ebs_volume.test.id]
  }
}

data "aws_ebs_volume" "data2" {
  filter {
    name   = "volume-id"
    values = [aws_ebs_volume.test2.id]
  }
}
`, rName, zones[0].name, zones[1].name))
}

func testAccFailoverVolumesActionInstanceConfigFailover(rName string, zones []testAccEBSMultiAZZone) string {
	return acctest.ConfigCompose(
		testAccFailoverVolumesActionInstanceConfig(rName, zones),
		fmt.Sprintf(`
action "aws_ec2_failover_volumes" "test" {
  config {
    instance_id                        = aws_instance.test.id
    source_active_availability_zone_id = %[1]q

    timeouts {
      invoke = "10m"
    }
  }
}

resource "terraform_data" "test" {
  input = [
    aws_volume_attachment.test.id,
    aws_volume_attachment.test2.id,
  ]

  lifecycle {
    action_trigger {
      events  = [before_create]
      actions = [action.aws_ec2_failover_volumes.test]
    }
  }
}
`, zones[0].id))
}

func testAccInstanceConfig_multiAvailabilityZoneBlockDevices(rName string, zones []testAccEBSMultiAZZone, includeDataBlockDevice bool) string {
	dataBlockDevice := ""
	if includeDataBlockDevice {
		dataBlockDevice = fmt.Sprintf(`
  ebs_block_device {
    device_name = "/dev/sdh"
    volume_size = 1
    volume_type = "gp3"

    multi_availability_zone_configuration {
      configuration_type        = "multi-az-1"
      standby_availability_zone = %q
    }
  }
`, zones[1].name)
	}

	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		acctest.AvailableEC2InstanceTypeForAvailabilityZone(zones[0].name, "t3.2xlarge"),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami               = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  availability_zone = %[2]q
  instance_type     = data.aws_ec2_instance_type_offering.available.instance_type

  root_block_device {
    delete_on_termination = true
    encrypted             = true
    volume_type           = "gp3"

    multi_availability_zone_configuration {
      configuration_type           = "multi-az-1"
      standby_availability_zone_id = %[3]q
    }
  }

%[4]s

  tags = {
    Name = %[1]q
  }
}

data "aws_instance" "test" {
  instance_id = aws_instance.test.id
}

data "aws_ebs_volume" "root" {
  filter {
    name   = "volume-id"
    values = [aws_instance.test.root_block_device[0].volume_id]
  }
}
`, rName, zones[0].name, zones[1].id, dataBlockDevice))
}

func testAccInstanceConfig_multiAvailabilityZoneEBSRootBlockDeviceWithSingleAZData(rName string, zones []testAccEBSMultiAZZone) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		acctest.AvailableEC2InstanceTypeForAvailabilityZone(zones[0].name, "t3.2xlarge"),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami               = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  availability_zone = %[2]q
  instance_type     = data.aws_ec2_instance_type_offering.available.instance_type

  ebs_block_device {
    device_name           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.root_device_name
    delete_on_termination = true
    encrypted             = true
    volume_size           = 15
    volume_type           = "gp3"

    multi_availability_zone_configuration {
      configuration_type           = "multi-az-1"
      standby_availability_zone_id = %[3]q
    }
  }

  ebs_block_device {
    device_name           = "/dev/sdh"
    delete_on_termination = true
    volume_size           = 1
    volume_type           = "gp3"
  }

  tags = {
    Name = %[1]q
  }
}

data "aws_instance" "test" {
  instance_id = aws_instance.test.id
}

data "aws_ebs_volume" "root" {
  filter {
    name   = "volume-id"
    values = [aws_instance.test.root_block_device[0].volume_id]
  }
}

data "aws_ebs_volume" "data" {
  filter {
    name   = "volume-id"
    values = [for device in aws_instance.test.ebs_block_device : device.volume_id if device.device_name == "/dev/sdh"]
  }
}
`, rName, zones[0].name, zones[1].id))
}

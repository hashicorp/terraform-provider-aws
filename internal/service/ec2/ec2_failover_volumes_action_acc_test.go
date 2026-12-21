// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ec2_test

import (
	"fmt"
	"testing"

	awstypes "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccEC2EBSFailoverVolumesAction_instance(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}
	zones := testAccEBSMultiAZZones(ctx, t, 2)

	var initialDataActiveAvailabilityZone string
	var initialDataStandbyAvailabilityZone string
	var initialData2ActiveAvailabilityZone string
	var initialData2StandbyAvailabilityZone string
	var instanceID, rootVolumeID, dataVolumeID, dataVolume2ID string
	var volumeBefore, volume, volume2Before, volume2 awstypes.Volume
	resourceName := "aws_instance.test"
	dataVolumeResourceName := "aws_ebs_volume.test"
	dataVolume2ResourceName := "aws_ebs_volume.test2"
	dataVolumeDataSourceName := "data.aws_ebs_volume.data"
	dataVolume2DataSourceName := "data.aws_ebs_volume.data2"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	failoverConfig := testAccFailoverVolumesActionInstanceConfigFailover(rName, zones)
	checkIDs := resource.ComposeTestCheckFunc(
		testAccCheckEBSMAZResourceAttrUnchanged(resourceName, names.AttrID, &instanceID),
		testAccCheckEBSMAZResourceAttrUnchanged(resourceName, "root_block_device.0.volume_id", &rootVolumeID),
		testAccCheckEBSMAZResourceAttrUnchanged(dataVolumeResourceName, names.AttrID, &dataVolumeID),
		testAccCheckEBSMAZResourceAttrUnchanged(dataVolume2ResourceName, names.AttrID, &dataVolume2ID),
		resource.TestCheckResourceAttr(resourceName, names.AttrAvailabilityZone, zones[0].name),
		resource.TestCheckResourceAttr(resourceName, "root_block_device.0."+multiAvailabilityZoneConfigurationPath(".#"), "0"),
	)
	checkFailedOverAPI := resource.ComposeTestCheckFunc(
		checkIDs,
		testAccCheckVolumeExists(ctx, t, dataVolumeResourceName, &volume),
		testAccCheckVolumeNotRecreated(&volumeBefore, &volume),
		testAccCheckVolumeTopologyMatches(&volume, &initialDataStandbyAvailabilityZone, &initialDataActiveAvailabilityZone, zones[1].id, zones[0].id),
		testAccCheckVolumeExists(ctx, t, dataVolume2ResourceName, &volume2),
		testAccCheckVolumeNotRecreated(&volume2Before, &volume2),
		testAccCheckVolumeTopologyMatches(&volume2, &initialData2StandbyAvailabilityZone, &initialData2ActiveAvailabilityZone, zones[1].id, zones[0].id),
	)
	failoverPlanChecks := append(
		testAccEBSMAZNoOpPlanChecks(dataVolumeResourceName, tfjsonpath.New("multi_availability_zone_configuration").AtSliceIndex(0), zones[1].name, zones[1].id, zones[0].name, zones[0].id),
		testAccEBSMAZNoOpPlanChecks(dataVolume2ResourceName, tfjsonpath.New("multi_availability_zone_configuration").AtSliceIndex(0), zones[1].name, zones[1].id, zones[0].name, zones[0].id)...,
	)
	failoverPlanChecks = append(failoverPlanChecks, plancheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrAvailabilityZone), knownvalue.StringExact(zones[0].name)))

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckPartitionHasService(t, names.EC2)

			testAccPreCheckHasDefaultVPCDefaultSubnets(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy: resource.ComposeTestCheckFunc(
			testAccCheckInstanceDestroy(ctx, t),
			testAccCheckVolumeDestroy(ctx, t),
		),
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		Steps: []resource.TestStep{
			{
				Config: testAccFailoverVolumesActionInstanceConfig(rName, zones),
				Check: resource.ComposeTestCheckFunc(
					checkIDs,
					testAccCheckVolumeExists(ctx, t, dataVolumeResourceName, &volumeBefore),
					testAccCheckVolumeTopology(&volumeBefore, &initialDataActiveAvailabilityZone, &initialDataStandbyAvailabilityZone),
					testAccCheckVolumeExists(ctx, t, dataVolume2ResourceName, &volume2Before),
					testAccCheckVolumeTopology(&volume2Before, &initialData2ActiveAvailabilityZone, &initialData2StandbyAvailabilityZone),
					testAccCheckEBSMAZTopologyState(dataVolumeResourceName, "multi_availability_zone_configuration", zones[0].name, zones[0].id, zones[1].name, zones[1].id),
					testAccCheckEBSMAZTopologyState(dataVolume2ResourceName, "multi_availability_zone_configuration", zones[0].name, zones[0].id, zones[1].name, zones[1].id),
					testAccCheckEBSMAZTopologyState(dataVolumeDataSourceName, "multi_availability_zone_configuration", zones[0].name, zones[0].id, zones[1].name, zones[1].id),
					testAccCheckEBSMAZTopologyState(dataVolume2DataSourceName, "multi_availability_zone_configuration", zones[0].name, zones[0].id, zones[1].name, zones[1].id),
				),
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
					testAccCheckEBSMAZTopologyState(dataVolumeResourceName, "multi_availability_zone_configuration", zones[1].name, zones[1].id, zones[0].name, zones[0].id),
					testAccCheckEBSMAZTopologyState(dataVolume2ResourceName, "multi_availability_zone_configuration", zones[1].name, zones[1].id, zones[0].name, zones[0].id),
					testAccCheckEBSMAZTopologyState(dataVolumeDataSourceName, "multi_availability_zone_configuration", zones[1].name, zones[1].id, zones[0].name, zones[0].id),
					testAccCheckEBSMAZTopologyState(dataVolume2DataSourceName, "multi_availability_zone_configuration", zones[1].name, zones[1].id, zones[0].name, zones[0].id),
				),
				RefreshPlanChecks: resource.RefreshPlanChecks{
					PostRefresh: failoverPlanChecks,
				},
			},
			{
				Config: failoverConfig,
				Check:  checkFailedOverAPI,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply:             failoverPlanChecks,
					PostApplyPostRefresh: failoverPlanChecks,
				},
			},
		},
	})
}

func TestAccEC2EBSFailoverVolumesAction_basic(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}
	zones := testAccEBSMultiAZZones(ctx, t, 2)

	var volumeBefore, volume awstypes.Volume
	var initialActiveAvailabilityZone string
	var initialStandbyAvailabilityZone string
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_ebs_volume.test"
	failbackConfig := testAccEBSVolumeConfig_multiAvailabilityZoneFailover(rName, zones, "failback", fmt.Sprintf("%q", zones[1].name))
	topologyPath := tfjsonpath.New("multi_availability_zone_configuration").AtSliceIndex(0)
	initialPlanChecks := testAccEBSMAZNoOpPlanChecks(resourceName, topologyPath, zones[0].name, zones[0].id, zones[1].name, zones[1].id)
	failoverPlanChecks := testAccEBSMAZNoOpPlanChecks(resourceName, topologyPath, zones[1].name, zones[1].id, zones[0].name, zones[0].id)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckPartitionHasService(t, names.EC2)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVolumeDestroy(ctx, t),
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		Steps: []resource.TestStep{
			{
				Config: testAccEBSVolumeConfig_multiAvailabilityZone(rName, zones),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVolumeExists(ctx, t, resourceName, &volumeBefore),
					testAccCheckVolumeTopology(&volumeBefore, &initialActiveAvailabilityZone, &initialStandbyAvailabilityZone),
					testAccCheckEBSMAZTopologyState(resourceName, "multi_availability_zone_configuration", zones[0].name, zones[0].id, zones[1].name, zones[1].id),
				),
			},
			{
				Config: testAccEBSVolumeConfig_multiAvailabilityZoneFailover(rName, zones, "first", fmt.Sprintf("%q", zones[0].name)),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVolumeExists(ctx, t, resourceName, &volume),
					testAccCheckVolumeNotRecreated(&volumeBefore, &volume),
					testAccCheckVolumeTopologyMatches(&volume, &initialStandbyAvailabilityZone, &initialActiveAvailabilityZone, zones[1].id, zones[0].id),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: failoverPlanChecks,
				},
			},
			{
				RefreshState: true,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVolumeExists(ctx, t, resourceName, &volume),
					testAccCheckVolumeNotRecreated(&volumeBefore, &volume),
					testAccCheckEBSMAZTopologyState(resourceName, "multi_availability_zone_configuration", zones[1].name, zones[1].id, zones[0].name, zones[0].id),
					resource.TestCheckResourceAttr(resourceName, names.AttrAvailabilityZone, zones[1].name),
				),
				RefreshPlanChecks: resource.RefreshPlanChecks{
					PostRefresh: failoverPlanChecks,
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"final_snapshot"},
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					return acctest.ImportCheckResourceAttr(names.AttrAvailabilityZone, initialStandbyAvailabilityZone)(states)
				},
			},
			{
				Config: testAccEBSVolumeConfig_multiAvailabilityZoneFailover(rName, zones, "retry", fmt.Sprintf("%q", zones[0].name)),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVolumeExists(ctx, t, resourceName, &volume),
					testAccCheckVolumeNotRecreated(&volumeBefore, &volume),
					testAccCheckVolumeTopologyMatches(&volume, &initialStandbyAvailabilityZone, &initialActiveAvailabilityZone, zones[1].id, zones[0].id),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: failoverPlanChecks,
				},
			},
			{
				Config: failbackConfig,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVolumeExists(ctx, t, resourceName, &volume),
					testAccCheckVolumeNotRecreated(&volumeBefore, &volume),
					testAccCheckVolumeTopologyMatches(&volume, &initialActiveAvailabilityZone, &initialStandbyAvailabilityZone, zones[0].id, zones[1].id),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: initialPlanChecks,
				},
			},
			{
				RefreshState: true,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVolumeExists(ctx, t, resourceName, &volume),
					testAccCheckVolumeNotRecreated(&volumeBefore, &volume),
					testAccCheckVolumeTopologyMatches(&volume, &initialActiveAvailabilityZone, &initialStandbyAvailabilityZone, zones[0].id, zones[1].id),
					testAccCheckEBSMAZTopologyState(resourceName, "multi_availability_zone_configuration", zones[0].name, zones[0].id, zones[1].name, zones[1].id),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrAvailabilityZone, resourceName, multiAvailabilityZoneConfigurationPath(".0.active_availability_zone")),
				),
				RefreshPlanChecks: resource.RefreshPlanChecks{
					PostRefresh: initialPlanChecks,
				},
			},
			{
				Config: failbackConfig,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVolumeExists(ctx, t, resourceName, &volume),
					testAccCheckVolumeNotRecreated(&volumeBefore, &volume),
					testAccCheckVolumeTopologyMatches(&volume, &initialActiveAvailabilityZone, &initialStandbyAvailabilityZone, zones[0].id, zones[1].id),
					testAccCheckEBSMAZTopologyState(resourceName, "multi_availability_zone_configuration", zones[0].name, zones[0].id, zones[1].name, zones[1].id),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply:             initialPlanChecks,
					PostApplyPostRefresh: initialPlanChecks,
				},
			},
		},
	})
}

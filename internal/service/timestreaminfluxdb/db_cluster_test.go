// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package timestreaminfluxdb_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/YakDriver/regexache"
	"github.com/aws/aws-sdk-go-v2/service/timestreaminfluxdb"
	awstypes "github.com/aws/aws-sdk-go-v2/service/timestreaminfluxdb/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	tfknownvalue "github.com/hashicorp/terraform-provider-aws/internal/acctest/knownvalue"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tftimestreaminfluxdb "github.com/hashicorp/terraform-provider-aws/internal/service/timestreaminfluxdb"
	tfslices "github.com/hashicorp/terraform-provider-aws/internal/slices"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccTimestreamInfluxDBDBCluster_basic(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var dbCluster timestreaminfluxdb.GetDbClusterOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_timestreaminfluxdb_db_cluster.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheckDBClusters(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.TimestreamInfluxDBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckDBClusterDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccDBClusterConfig_basic(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDBClusterExists(ctx, t, resourceName, &dbCluster),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrARN), tfknownvalue.RegionalARNRegexp("timestream-influxdb", regexache.MustCompile(`db-cluster/.+`))),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("db_storage_type"), tfknownvalue.StringExact(awstypes.DbStorageTypeInfluxIoIncludedT1)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("deployment_type"), tfknownvalue.StringExact(awstypes.ClusterDeploymentTypeMultiNodeReadReplicas)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("engine_type"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("failover_mode"), tfknownvalue.StringExact(awstypes.FailoverModeAutomatic)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("influx_auth_parameters_secret_arn"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("network_type"), tfknownvalue.StringExact(awstypes.NetworkTypeIpv4)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrPort), knownvalue.Int32Exact(8086)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrPubliclyAccessible), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("reader_endpoint"), knownvalue.NotNull()),
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrBucket, names.AttrUsername, names.AttrPassword, "organization"},
			},
		},
	})
}

func TestAccTimestreamInfluxDBDBCluster_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var dbCluster timestreaminfluxdb.GetDbClusterOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_timestreaminfluxdb_db_cluster.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheckDBClusters(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.TimestreamInfluxDBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckDBClusterDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccDBClusterConfig_basic(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDBClusterExists(ctx, t, resourceName, &dbCluster),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tftimestreaminfluxdb.ResourceDBCluster, resourceName),
				),
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
			},
		},
	})
}

func TestAccTimestreamInfluxDBDBCluster_dbInstanceType(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var dbCluster timestreaminfluxdb.GetDbClusterOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_timestreaminfluxdb_db_cluster.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheckDBClusters(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.TimestreamInfluxDBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckDBClusterDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccDBClusterConfig_dbInstanceType(rName, string(awstypes.DbInstanceTypeDbInfluxMedium)),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDBClusterExists(ctx, t, resourceName, &dbCluster),
					resource.TestCheckResourceAttr(resourceName, "db_instance_type", string(awstypes.DbInstanceTypeDbInfluxMedium)),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrBucket, names.AttrUsername, names.AttrPassword, "organization"},
			},
			{
				Config: testAccDBClusterConfig_dbInstanceType(rName, string(awstypes.DbInstanceTypeDbInfluxLarge)),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDBClusterExists(ctx, t, resourceName, &dbCluster),
					resource.TestCheckResourceAttr(resourceName, "db_instance_type", string(awstypes.DbInstanceTypeDbInfluxLarge)),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrBucket, names.AttrUsername, names.AttrPassword, "organization"},
			},
		},
	})
}

func TestAccTimestreamInfluxDBDBCluster_logDeliveryConfiguration(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var dbCluster timestreaminfluxdb.GetDbClusterOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_timestreaminfluxdb_db_cluster.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheckDBClusters(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.TimestreamInfluxDBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckDBClusterDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccDBClusterConfig_logDeliveryConfigurationEnabled(rName, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDBClusterExists(ctx, t, resourceName, &dbCluster),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.0.s3_configuration.0.%", "2"),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.0.s3_configuration.0.bucket_name", rName),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.0.s3_configuration.0.enabled", acctest.CtTrue),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrBucket, names.AttrUsername, names.AttrPassword, "organization"},
			},
			{
				Config: testAccDBClusterConfig_logDeliveryConfigurationEnabled(rName, false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDBClusterExists(ctx, t, resourceName, &dbCluster),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.0.s3_configuration.0.%", "2"),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.0.s3_configuration.0.bucket_name", rName),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.0.s3_configuration.0.enabled", acctest.CtFalse),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrBucket, names.AttrUsername, names.AttrPassword, "organization"},
			},
		},
	})
}

func TestAccTimestreamInfluxDBDBCluster_networkType(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var dbCluster timestreaminfluxdb.GetDbClusterOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_timestreaminfluxdb_db_cluster.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheckDBClusters(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.TimestreamInfluxDBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckDBClusterDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccDBClusterConfig_networkTypeIPV4(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDBClusterExists(ctx, t, resourceName, &dbCluster),
					resource.TestCheckResourceAttr(resourceName, "network_type", string(awstypes.NetworkTypeIpv4)),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrBucket, names.AttrUsername, names.AttrPassword, "organization"},
			},
		},
	})
}

func TestAccTimestreamInfluxDBDBCluster_port(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var dbCluster timestreaminfluxdb.GetDbClusterOutput
	port1 := "8086"
	port2 := "8087"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_timestreaminfluxdb_db_cluster.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheckDBClusters(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.TimestreamInfluxDBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckDBClusterDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccDBClusterConfig_port(rName, port1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDBClusterExists(ctx, t, resourceName, &dbCluster),
					resource.TestCheckResourceAttr(resourceName, names.AttrPort, port1),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrBucket, names.AttrUsername, names.AttrPassword, "organization"},
			},
			{
				Config: testAccDBClusterConfig_port(rName, port2),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDBClusterExists(ctx, t, resourceName, &dbCluster),
					resource.TestCheckResourceAttr(resourceName, names.AttrPort, port2),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrBucket, names.AttrUsername, names.AttrPassword, "organization"},
			},
		},
	})
}

func TestAccTimestreamInfluxDBDBCluster_allocatedStorage(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var dbCluster timestreaminfluxdb.GetDbClusterOutput
	allocatedStorage := "20"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_timestreaminfluxdb_db_cluster.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheckDBClusters(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.TimestreamInfluxDBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckDBClusterDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccDBClusterConfig_allocatedStorage(rName, allocatedStorage),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDBClusterExists(ctx, t, resourceName, &dbCluster),
					resource.TestCheckResourceAttr(resourceName, names.AttrAllocatedStorage, allocatedStorage),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrBucket, names.AttrUsername, names.AttrPassword, "organization"},
			},
		},
	})
}

func TestAccTimestreamInfluxDBDBCluster_dbStorageType(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var dbCluster timestreaminfluxdb.GetDbClusterOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_timestreaminfluxdb_db_cluster.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheckDBClusters(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.TimestreamInfluxDBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckDBClusterDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccDBClusterConfig_dbStorageType(rName, string(awstypes.DbStorageTypeInfluxIoIncludedT1)),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDBClusterExists(ctx, t, resourceName, &dbCluster),
					resource.TestCheckResourceAttr(resourceName, "db_storage_type", string(awstypes.DbStorageTypeInfluxIoIncludedT1)),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrBucket, names.AttrUsername, names.AttrPassword, "organization"},
			},
		},
	})
}

func TestAccTimestreamInfluxDBDBCluster_publiclyAccessible(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var dbCluster timestreaminfluxdb.GetDbClusterOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_timestreaminfluxdb_db_cluster.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheckDBClusters(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.TimestreamInfluxDBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckDBClusterDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccDBClusterConfig_publiclyAccessible(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDBClusterExists(ctx, t, resourceName, &dbCluster),
					resource.TestCheckResourceAttrSet(resourceName, names.AttrEndpoint),
					resource.TestCheckResourceAttrSet(resourceName, "reader_endpoint"),
					resource.TestCheckResourceAttr(resourceName, names.AttrPubliclyAccessible, acctest.CtTrue),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrBucket, names.AttrUsername, names.AttrPassword, "organization"},
			},
		},
	})
}

func TestAccTimestreamInfluxDBDBCluster_deploymentType(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var dbCluster timestreaminfluxdb.GetDbClusterOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_timestreaminfluxdb_db_cluster.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheckDBClusters(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.TimestreamInfluxDBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckDBClusterDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccDBClusterConfig_deploymentType(rName, string(awstypes.ClusterDeploymentTypeMultiNodeReadReplicas)),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDBClusterExists(ctx, t, resourceName, &dbCluster),
					resource.TestCheckResourceAttr(resourceName, "deployment_type", string(awstypes.ClusterDeploymentTypeMultiNodeReadReplicas)),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrBucket, names.AttrUsername, names.AttrPassword, "organization"},
			},
		},
	})
}

func TestAccTimestreamInfluxDBDBCluster_failoverMode(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var dbCluster timestreaminfluxdb.GetDbClusterOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_timestreaminfluxdb_db_cluster.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheckDBClusters(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.TimestreamInfluxDBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckDBClusterDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccDBClusterConfig_failoverMode(rName, string(awstypes.FailoverModeAutomatic)),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDBClusterExists(ctx, t, resourceName, &dbCluster),
					resource.TestCheckResourceAttr(resourceName, "failover_mode", string(awstypes.FailoverModeAutomatic)),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrBucket, names.AttrUsername, names.AttrPassword, "organization"},
			},
			{
				Config: testAccDBClusterConfig_failoverMode(rName, string(awstypes.FailoverModeNoFailover)),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDBClusterExists(ctx, t, resourceName, &dbCluster),
					resource.TestCheckResourceAttr(resourceName, "failover_mode", string(awstypes.FailoverModeNoFailover)),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrBucket, names.AttrUsername, names.AttrPassword, "organization"},
			},
		},
	})
}

func TestAccTimestreamInfluxDBDBCluster_dbParameterGroupV3(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var dbCluster timestreaminfluxdb.GetDbClusterOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_timestreaminfluxdb_db_cluster.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheckDBClusters(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.TimestreamInfluxDBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckDBClusterDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccDBClusterConfig_dbParameterGroupV3(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDBClusterExists(ctx, t, resourceName, &dbCluster),
					acctest.MatchResourceAttrRegionalARN(ctx, resourceName, names.AttrARN, "timestream-influxdb", regexache.MustCompile(`db-cluster/.+$`)),
					resource.TestCheckResourceAttr(resourceName, "db_parameter_group_identifier", "InfluxDBV3Core"),
					resource.TestCheckResourceAttrSet(resourceName, names.AttrEndpoint),
					resource.TestCheckResourceAttr(resourceName, names.AttrPort, "8181"),
					resource.TestCheckResourceAttrSet(resourceName, "engine_type"),
					resource.TestCheckResourceAttrSet(resourceName, "influx_auth_parameters_secret_arn"),
				),
			},
			{
				Config: testAccDBClusterConfig_dbParameterGroupV3WithVariable(rName), // var reference
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDBClusterExists(ctx, t, resourceName, &dbCluster),
					resource.TestCheckResourceAttr(resourceName, "db_parameter_group_identifier", "InfluxDBV3Core"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
				},
			},
			{
				Config: testAccDBClusterConfig_dbParameterGroupV3WithConditional(rName), // conditional
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDBClusterExists(ctx, t, resourceName, &dbCluster),
					resource.TestCheckResourceAttr(resourceName, "db_parameter_group_identifier", "InfluxDBV3Core"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrBucket, names.AttrUsername, names.AttrPassword, "organization", names.AttrAllocatedStorage},
			},
		},
	})
}

func TestAccTimestreamInfluxDBDBCluster_maintenanceSchedule(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var dbCluster timestreaminfluxdb.GetDbClusterOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_timestreaminfluxdb_db_cluster.test"
	preferredMaintenanceWindow1 := "Sun:02:00-Sun:06:00"
	preferredMaintenanceWindow2 := "Mon:01:00-Mon:05:00"
	timezone1 := "UTC"
	timezone2 := "America/New_York"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheckDBClusters(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.TimestreamInfluxDBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckDBClusterDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccDBClusterConfig_maintenanceScheduleV3(rName, preferredMaintenanceWindow1, timezone1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDBClusterExists(ctx, t, resourceName, &dbCluster),
					resource.TestCheckResourceAttr(resourceName, "maintenance_schedule.0.preferred_maintenance_window", preferredMaintenanceWindow1),
					resource.TestCheckResourceAttr(resourceName, "maintenance_schedule.0.timezone", timezone1),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrBucket, names.AttrUsername, names.AttrPassword, "organization", names.AttrAllocatedStorage},
			},
			{
				Config: testAccDBClusterConfig_maintenanceScheduleV3(rName, preferredMaintenanceWindow2, timezone2),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDBClusterExists(ctx, t, resourceName, &dbCluster),
					resource.TestCheckResourceAttr(resourceName, "maintenance_schedule.0.preferred_maintenance_window", preferredMaintenanceWindow2),
					resource.TestCheckResourceAttr(resourceName, "maintenance_schedule.0.timezone", timezone2),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrBucket, names.AttrUsername, names.AttrPassword, "organization", names.AttrAllocatedStorage},
			},
		},
	})
}

func TestAccTimestreamInfluxDBDBCluster_deploymentConfiguration(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}
	var dbCluster timestreaminfluxdb.GetDbClusterOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_timestreaminfluxdb_db_cluster.test"
	nodeGroups := tfjsonpath.New("deployment_configuration").AtSliceIndex(0).AtMapKey("influxdb_v3_enterprise").AtSliceIndex(0).AtMapKey("node_group")
	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheckDBClusters(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.TimestreamInfluxDBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckDBClusterDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccDBClusterConfig_deploymentConfiguration(rName, "db.influx.2xlarge", 2),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckDBClusterExists(ctx, t, resourceName, &dbCluster),
					resource.TestCheckResourceAttr(resourceName, "deployment_configuration.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "deployment_configuration.0.influxdb_v3_enterprise.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "engine_type", "INFLUXDB_V3_ENTERPRISE"),
					resource.TestCheckResourceAttrSet(resourceName, names.AttrEndpoint),
					resource.TestCheckResourceAttrSet(resourceName, "reader_endpoint"),
				),
				// AWS reconstructs the shape from the cluster's live nodes and does not preserve
				// node group ordering, so an empty follow-up plan is the assertion that matters.
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, nodeGroups, knownvalue.SetExact([]knownvalue.Check{
						checkNodeGroup(2, "db.influx.large", "INGEST", "QUERY"),
						checkNodeGroup(2, "db.influx.medium", "QUERY"),
						checkNodeGroup(1, "db.influx.2xlarge", "COMPACT"),
					})),
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrBucket, names.AttrUsername, names.AttrPassword, "organization", names.AttrAllocatedStorage},
			},
			{
				Config: testAccDBClusterConfig_deploymentConfiguration(rName, "db.influx.4xlarge", 2),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckDBClusterExists(ctx, t, resourceName, &dbCluster),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, nodeGroups, knownvalue.SetExact([]knownvalue.Check{
						checkNodeGroup(2, "db.influx.large", "INGEST", "QUERY"),
						checkNodeGroup(2, "db.influx.medium", "QUERY"),
						checkNodeGroup(1, "db.influx.4xlarge", "COMPACT"),
					})),
				},
			},
		},
	})
}

func TestAccTimestreamInfluxDBDBCluster_deploymentConfigurationNodeCount(t *testing.T) {
	t.Skip("skipping test: after an update that adds or removes nodes, AWS leaves the cluster UPDATING for hours, which also blocks its deletion")
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}
	var dbCluster timestreaminfluxdb.GetDbClusterOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_timestreaminfluxdb_db_cluster.test"
	nodeGroups := tfjsonpath.New("deployment_configuration").AtSliceIndex(0).AtMapKey("influxdb_v3_enterprise").AtSliceIndex(0).AtMapKey("node_group")
	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheckDBClusters(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.TimestreamInfluxDBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckDBClusterDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccDBClusterConfig_deploymentConfiguration(rName, "db.influx.2xlarge", 2),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckDBClusterExists(ctx, t, resourceName, &dbCluster),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, nodeGroups, knownvalue.SetExact([]knownvalue.Check{
						checkNodeGroup(2, "db.influx.large", "INGEST", "QUERY"),
						checkNodeGroup(2, "db.influx.medium", "QUERY"),
						checkNodeGroup(1, "db.influx.2xlarge", "COMPACT"),
					})),
				},
			},
			{
				Config: testAccDBClusterConfig_deploymentConfiguration(rName, "db.influx.2xlarge", 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckDBClusterExists(ctx, t, resourceName, &dbCluster),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, nodeGroups, knownvalue.SetExact([]knownvalue.Check{
						checkNodeGroup(2, "db.influx.large", "INGEST", "QUERY"),
						checkNodeGroup(1, "db.influx.medium", "QUERY"),
						checkNodeGroup(1, "db.influx.2xlarge", "COMPACT"),
					})),
				},
			},
			{
				Config: testAccDBClusterConfig_deploymentConfiguration(rName, "db.influx.2xlarge", 2),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckDBClusterExists(ctx, t, resourceName, &dbCluster),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, nodeGroups, knownvalue.SetExact([]knownvalue.Check{
						checkNodeGroup(2, "db.influx.large", "INGEST", "QUERY"),
						checkNodeGroup(2, "db.influx.medium", "QUERY"),
						checkNodeGroup(1, "db.influx.2xlarge", "COMPACT"),
					})),
				},
			},
		},
	})
}

func checkNodeGroup(count int32, instanceType string, instanceModes ...string) knownvalue.Check {
	return knownvalue.ObjectExact(map[string]knownvalue.Check{
		"count": knownvalue.Int32Exact(count),
		"instance_modes": knownvalue.SetExact(tfslices.ApplyToAll(instanceModes, func(v string) knownvalue.Check {
			return knownvalue.StringExact(v)
		})),
		names.AttrInstanceType: knownvalue.StringExact(instanceType),
	})
}

func TestAccTimestreamInfluxDBDBCluster_validateConfig(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheckDBClusters(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.TimestreamInfluxDBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckDBClusterDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config:      testAccDBClusterConfig_v2MissingAllocatedStorage(rName),
				ExpectError: regexache.MustCompile("allocated_storage is required for InfluxDB V2 clusters"),
			},
			{
				Config:      testAccDBClusterConfig_v2MissingBucket(rName),
				ExpectError: regexache.MustCompile("bucket is required for InfluxDB V2 clusters"),
			},
			{
				Config:      testAccDBClusterConfig_v2MissingOrganization(rName),
				ExpectError: regexache.MustCompile("organization is required for InfluxDB V2 clusters"),
			},
			{
				Config:      testAccDBClusterConfig_v2MissingPassword(rName),
				ExpectError: regexache.MustCompile("password is required for InfluxDB V2 clusters"),
			},
			{
				Config:      testAccDBClusterConfig_v2MissingUsername(rName),
				ExpectError: regexache.MustCompile("username is required for InfluxDB V2 clusters"),
			},
			{
				Config:      testAccDBClusterConfig_v3WithV2Fields(rName),
				ExpectError: regexache.MustCompile(`(?s)allocated_storage must not be set when using an InfluxDB V3 db parameter.*group`),
			},
			{
				Config:      testAccDBClusterConfig_v2WithV3ParameterGroup(rName),
				ExpectError: regexache.MustCompile(`(?s)allocated_storage must not be set when using an InfluxDB V3 db parameter.*group`),
			},
			{
				Config:      testAccDBClusterConfig_v3WithAllocatedStorage(rName),
				ExpectError: regexache.MustCompile(`(?s)allocated_storage must not be set when using an InfluxDB V3 db parameter.*group`),
			},
			{
				Config:      testAccDBClusterConfig_v3WithBucket(rName),
				ExpectError: regexache.MustCompile(`(?s)bucket must not be set when using an InfluxDB V3 db parameter.*group`),
			},
			{
				Config:      testAccDBClusterConfig_v3WithDeploymentType(rName),
				ExpectError: regexache.MustCompile(`(?s)deployment_type must not be set when using an InfluxDB V3 db parameter.*group`),
			},
			{
				Config:      testAccDBClusterConfig_v3WithOrganization(rName),
				ExpectError: regexache.MustCompile(`(?s)organization must not be set when using an InfluxDB V3 db parameter.*group`),
			},
			{
				Config:      testAccDBClusterConfig_v3WithPassword(rName),
				ExpectError: regexache.MustCompile(`(?s)password must not be set when using an InfluxDB V3 db parameter.*group`),
			},
			{
				Config:      testAccDBClusterConfig_v3WithUsername(rName),
				ExpectError: regexache.MustCompile(`(?s)username must not be set when using an InfluxDB V3 db parameter.*group`),
			},
			{
				Config:      testAccDBClusterConfig_maintenanceScheduleV2(rName, "Sun:02:00-Sun:06:00", "UTC"),
				ExpectError: regexache.MustCompile(`(?s)maintenance_schedule is only supported for InfluxDB V3 clusters`),
			},
			{
				Config:      testAccDBClusterConfig_noTopology(rName),
				ExpectError: regexache.MustCompile(`(?s)"db_instance_type" is required unless the restore block or.*deployment_configuration is configured`),
			},
			{
				Config:      testAccDBClusterConfig_deploymentConfigurationWithBucket(rName),
				ExpectError: regexache.MustCompile(`(?s)bucket must not be set when deployment_configuration is configured`),
			},
			{
				Config:      testAccDBClusterConfig_deploymentConfigurationDuplicateNodeGroup(rName),
				ExpectError: regexache.MustCompile(`(?s)More than one node_group has instance_type`),
			},
			{
				Config:      testAccDBClusterConfig_restoreWithDeploymentConfiguration(rName),
				ExpectError: regexache.MustCompile(`(?s)"deployment_configuration" must not be set when creating a DB cluster`),
			},
		},
	})
}

func testAccCheckDBClusterDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).TimestreamInfluxDBClient(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_timestreaminfluxdb_db_cluster" {
				continue
			}

			_, err := tftimestreaminfluxdb.FindDBClusterByID(ctx, conn, rs.Primary.ID)

			if retry.NotFound(err) {
				continue
			}

			return fmt.Errorf("Timestream InfluxDB DB Cluster %s still exists", rs.Primary.ID)
		}

		return nil
	}
}

func testAccCheckDBClusterExists(ctx context.Context, t *testing.T, n string, v *timestreaminfluxdb.GetDbClusterOutput) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).TimestreamInfluxDBClient(ctx)

		resp, err := tftimestreaminfluxdb.FindDBClusterByID(ctx, conn, rs.Primary.ID)

		if err != nil {
			return err
		}

		*v = *resp

		return nil
	}
}

func testAccPreCheckDBClusters(ctx context.Context, t *testing.T) {
	conn := acctest.ProviderMeta(ctx, t).TimestreamInfluxDBClient(ctx)

	input := &timestreaminfluxdb.ListDbClustersInput{}
	_, err := conn.ListDbClusters(ctx, input)

	if acctest.PreCheckSkipError(err) {
		t.Skipf("skipping acceptance testing: %s", err)
	}
	if err != nil {
		t.Fatalf("unexpected PreCheck error: %s", err)
	}
}

func testAccDBClusterConfig_base(rName string, subnetCount int) string {
	return acctest.ConfigCompose(acctest.ConfigVPCWithSubnets(rName, subnetCount), fmt.Sprintf(`
resource "aws_security_group" "test" {
  vpc_id = aws_vpc.test.id

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccDBClusterConfig_v3Base(rName string) string {
	return fmt.Sprintf(`
data "aws_region" "current" {}

resource "aws_route_table" "test" {
  vpc_id = aws_vpc.test.id

  tags = {
    Name = %[1]q
  }
}

resource "aws_route_table_association" "test" {
  count = 2

  subnet_id      = aws_subnet.test[count.index].id
  route_table_id = aws_route_table.test.id
}

resource "aws_vpc_endpoint" "s3" {
  vpc_id       = aws_vpc.test.id
  service_name = "com.amazonaws.${data.aws_region.current.region}.s3"

  tags = {
    Name = %[1]q
  }
}

resource "aws_vpc_endpoint_route_table_association" "test" {
  route_table_id  = aws_route_table.test.id
  vpc_endpoint_id = aws_vpc_endpoint.s3.id
}

resource "aws_security_group_rule" "test" {
  type              = "egress"
  protocol          = "-1"
  from_port         = 0
  to_port           = 0
  prefix_list_ids   = [aws_vpc_endpoint.s3.prefix_list_id]
  security_group_id = aws_security_group.test.id
}
`, rName)
}

// Minimal configuration.
func testAccDBClusterConfig_basic(rName string) string {
	return acctest.ConfigCompose(testAccDBClusterConfig_base(rName, 2), fmt.Sprintf(`
# InfluxDB V2.
resource "aws_timestreaminfluxdb_db_cluster" "test" {
  allocated_storage      = 20
  bucket                 = "initial"
  db_instance_type       = "db.influx.medium"
  name                   = %[1]q
  organization           = "organization"
  username               = "admin"
  password               = "testpassword"
  vpc_subnet_ids         = aws_subnet.test[*].id
  vpc_security_group_ids = [aws_security_group.test.id]
}
`, rName))
}

func testAccDBClusterConfig_dbInstanceType(rName string, instanceType string) string {
	return acctest.ConfigCompose(testAccDBClusterConfig_base(rName, 2), fmt.Sprintf(`
resource "aws_timestreaminfluxdb_db_cluster" "test" {
  name                   = %[1]q
  allocated_storage      = 20
  username               = "admin"
  password               = "testpassword"
  vpc_subnet_ids         = aws_subnet.test[*].id
  vpc_security_group_ids = [aws_security_group.test.id]
  db_instance_type       = %[2]q
  port                   = 8086
  bucket                 = "initial"
  organization           = "organization"
}
`, rName, instanceType))
}

// Configuration with log_delivery_configuration set and enabled.
func testAccDBClusterConfig_logDeliveryConfigurationEnabled(rName string, enabled bool) string {
	return acctest.ConfigCompose(testAccDBClusterConfig_base(rName, 2), fmt.Sprintf(`
resource "aws_s3_bucket" "test" {
  bucket        = %[1]q
  force_destroy = true
}

data "aws_iam_policy_document" "test" {
  statement {
    actions = ["s3:PutObject"]
    principals {
      type        = "Service"
      identifiers = ["timestream-influxdb.amazonaws.com"]
    }
    resources = [
      "${aws_s3_bucket.test.arn}/*"
    ]
  }
}

resource "aws_s3_bucket_policy" "test" {
  bucket = aws_s3_bucket.test.id
  policy = data.aws_iam_policy_document.test.json
}

resource "aws_timestreaminfluxdb_db_cluster" "test" {
  name                   = %[1]q
  allocated_storage      = 20
  username               = "admin"
  password               = "testpassword"
  vpc_subnet_ids         = aws_subnet.test[*].id
  vpc_security_group_ids = [aws_security_group.test.id]
  db_instance_type       = "db.influx.medium"
  publicly_accessible    = false
  port                   = 8086
  bucket                 = "initial"
  organization           = "organization"

  log_delivery_configuration {
    s3_configuration {
      bucket_name = aws_s3_bucket.test.bucket
      enabled     = %[2]t
    }
  }
}
`, rName, enabled))
}

func testAccDBClusterConfig_publiclyAccessible(rName string) string {
	return acctest.ConfigCompose(testAccDBClusterConfig_base(rName, 2), fmt.Sprintf(`
resource "aws_internet_gateway" "test" {
  vpc_id = aws_vpc.test.id
}

resource "aws_route" "test" {
  route_table_id         = aws_vpc.test.main_route_table_id
  destination_cidr_block = "0.0.0.0/0"
  gateway_id             = aws_internet_gateway.test.id
}

resource "aws_route_table_association" "test" {
  subnet_id      = aws_subnet.test[0].id
  route_table_id = aws_vpc.test.main_route_table_id
}

resource "aws_vpc_security_group_ingress_rule" "test" {
  security_group_id            = aws_security_group.test.id
  referenced_security_group_id = aws_security_group.test.id
  ip_protocol                  = -1
}

resource "aws_timestreaminfluxdb_db_cluster" "test" {
  name                   = %[1]q
  allocated_storage      = 20
  username               = "admin"
  password               = "testpassword"
  db_storage_type        = "InfluxIOIncludedT1"
  vpc_subnet_ids         = aws_subnet.test[*].id
  vpc_security_group_ids = [aws_security_group.test.id]
  db_instance_type       = "db.influx.medium"
  bucket                 = "initial"
  organization           = "organization"

  publicly_accessible = true
}
`, rName))
}

func testAccDBClusterConfig_deploymentType(rName string, deploymentType string) string {
	return acctest.ConfigCompose(testAccDBClusterConfig_base(rName, 2), fmt.Sprintf(`
resource "aws_timestreaminfluxdb_db_cluster" "test" {
  name                   = %[1]q
  allocated_storage      = 20
  username               = "admin"
  password               = "testpassword"
  db_storage_type        = "InfluxIOIncludedT1"
  vpc_subnet_ids         = aws_subnet.test[*].id
  vpc_security_group_ids = [aws_security_group.test.id]
  db_instance_type       = "db.influx.medium"
  bucket                 = "initial"
  organization           = "organization"

  deployment_type = %[2]q
}
`, rName, deploymentType))
}

func testAccDBClusterConfig_networkTypeIPV4(rName string) string {
	return acctest.ConfigCompose(testAccDBClusterConfig_base(rName, 2), fmt.Sprintf(`
resource "aws_timestreaminfluxdb_db_cluster" "test" {
  name                   = %[1]q
  allocated_storage      = 20
  username               = "admin"
  password               = "testpassword"
  vpc_subnet_ids         = aws_subnet.test[*].id
  vpc_security_group_ids = [aws_security_group.test.id]
  db_instance_type       = "db.influx.medium"
  port                   = 8086
  bucket                 = "initial"
  organization           = "organization"

  network_type = "IPV4"
}
`, rName))
}

func testAccDBClusterConfig_port(rName string, port string) string {
	return acctest.ConfigCompose(testAccDBClusterConfig_base(rName, 2), fmt.Sprintf(`
resource "aws_timestreaminfluxdb_db_cluster" "test" {
  name                   = %[1]q
  allocated_storage      = 20
  username               = "admin"
  password               = "testpassword"
  vpc_subnet_ids         = aws_subnet.test[*].id
  vpc_security_group_ids = [aws_security_group.test.id]
  db_instance_type       = "db.influx.medium"
  bucket                 = "initial"
  organization           = "organization"

  port = %[2]s
}
`, rName, port))
}

func testAccDBClusterConfig_allocatedStorage(rName string, storageAmount string) string {
	return acctest.ConfigCompose(testAccDBClusterConfig_base(rName, 2), fmt.Sprintf(`
resource "aws_timestreaminfluxdb_db_cluster" "test" {
  name                   = %[1]q
  username               = "admin"
  password               = "testpassword"
  vpc_subnet_ids         = aws_subnet.test[*].id
  vpc_security_group_ids = [aws_security_group.test.id]
  db_instance_type       = "db.influx.medium"
  bucket                 = "initial"
  organization           = "organization"

  allocated_storage = %[2]s
}
`, rName, storageAmount))
}

func testAccDBClusterConfig_dbStorageType(rName string, dbStorageType string) string {
	return acctest.ConfigCompose(testAccDBClusterConfig_base(rName, 2), fmt.Sprintf(`
resource "aws_timestreaminfluxdb_db_cluster" "test" {
  name                   = %[1]q
  allocated_storage      = 400
  username               = "admin"
  password               = "testpassword"
  vpc_subnet_ids         = aws_subnet.test[*].id
  vpc_security_group_ids = [aws_security_group.test.id]
  db_instance_type       = "db.influx.medium"
  bucket                 = "initial"
  organization           = "organization"

  db_storage_type = %[2]q
}
`, rName, dbStorageType))
}

func testAccDBClusterConfig_failoverMode(rName string, failoverMode string) string {
	return acctest.ConfigCompose(testAccDBClusterConfig_base(rName, 2), fmt.Sprintf(`
resource "aws_timestreaminfluxdb_db_cluster" "test" {
  name                   = %[1]q
  allocated_storage      = 400
  username               = "admin"
  password               = "testpassword"
  vpc_subnet_ids         = aws_subnet.test[*].id
  vpc_security_group_ids = [aws_security_group.test.id]
  db_instance_type       = "db.influx.medium"
  bucket                 = "initial"
  organization           = "organization"

  failover_mode = %[2]q
}
`, rName, failoverMode))
}

func testAccDBClusterConfig_dbParameterGroupV3(rName string) string {
	return acctest.ConfigCompose(
		testAccDBClusterConfig_base(rName, 2),
		testAccDBClusterConfig_v3Base(rName),
		fmt.Sprintf(`
resource "aws_timestreaminfluxdb_db_cluster" "test" {
  name                          = %[1]q
  vpc_subnet_ids                = aws_subnet.test[*].id
  vpc_security_group_ids        = [aws_security_group.test.id]
  db_instance_type              = "db.influx.medium"
  db_parameter_group_identifier = "InfluxDBV3Core"

  depends_on = [
    aws_vpc_endpoint_route_table_association.test,
    aws_security_group_rule.test,
  ]
}
`, rName))
}

// AWS's documented 5-node example: two ingest and query nodes, two query-only nodes, and a
// dedicated compactor, each group on its own instance type.
func testAccDBClusterConfig_deploymentConfiguration(rName, compactInstanceType string, queryCount int) string {
	return acctest.ConfigCompose(
		testAccDBClusterConfig_base(rName, 2),
		testAccDBClusterConfig_v3Base(rName),
		fmt.Sprintf(`
resource "aws_timestreaminfluxdb_db_cluster" "test" {
  name                   = %[1]q
  vpc_subnet_ids         = aws_subnet.test[*].id
  vpc_security_group_ids = [aws_security_group.test.id]

  deployment_configuration {
    influxdb_v3_enterprise {
      node_group {
        instance_modes = ["INGEST", "QUERY"]
        instance_type  = "db.influx.large"
        count          = 2
      }
      node_group {
        instance_modes = ["QUERY"]
        instance_type  = "db.influx.medium"
        count          = %[3]d
      }
      node_group {
        instance_modes = ["COMPACT"]
        instance_type  = %[2]q
        count          = 1
      }
    }
  }

  # AWS doesn't document how long an update takes, so leave room beyond the 30-minute defaults.
  timeouts {
    create = "60m"
    update = "2h"
    delete = "60m"
  }

  # The cluster needs the subnets' S3 route until it's deleted.
  depends_on = [
    aws_route_table_association.test,
    aws_vpc_endpoint_route_table_association.test,
    aws_security_group_rule.test,
  ]
}
`, rName, compactInstanceType, queryCount))
}

// Neither db_instance_type nor deployment_configuration: rejected at plan time.
func testAccDBClusterConfig_noTopology(rName string) string {
	return acctest.ConfigCompose(testAccDBClusterConfig_base(rName, 2), fmt.Sprintf(`
resource "aws_timestreaminfluxdb_db_cluster" "test" {
  allocated_storage      = 20
  bucket                 = "initial"
  name                   = %[1]q
  organization           = "organization"
  username               = "admin"
  password               = "testpassword"
  vpc_subnet_ids         = aws_subnet.test[*].id
  vpc_security_group_ids = [aws_security_group.test.id]
}
`, rName))
}

// An InfluxDB V2-only field alongside a deployment configuration.
func testAccDBClusterConfig_deploymentConfigurationWithBucket(rName string) string {
	return acctest.ConfigCompose(testAccDBClusterConfig_base(rName, 2), fmt.Sprintf(`
resource "aws_timestreaminfluxdb_db_cluster" "test" {
  name                   = %[1]q
  bucket                 = "initial"
  vpc_subnet_ids         = aws_subnet.test[*].id
  vpc_security_group_ids = [aws_security_group.test.id]

  deployment_configuration {
    influxdb_v3_enterprise {
      node_group {
        instance_modes = ["INGEST", "QUERY", "COMPACT"]
        instance_type  = "db.influx.medium"
        count          = 1
      }
    }
  }
}
`, rName))
}

// Two node groups sharing an instance mode set and instance type. AWS accepts this but
// reports the groups merged, so the provider rejects it at plan time.
func testAccDBClusterConfig_deploymentConfigurationDuplicateNodeGroup(rName string) string {
	return acctest.ConfigCompose(testAccDBClusterConfig_base(rName, 2), fmt.Sprintf(`
resource "aws_timestreaminfluxdb_db_cluster" "test" {
  name                   = %[1]q
  vpc_subnet_ids         = aws_subnet.test[*].id
  vpc_security_group_ids = [aws_security_group.test.id]

  deployment_configuration {
    influxdb_v3_enterprise {
      node_group {
        instance_modes = ["INGEST", "QUERY"]
        instance_type  = "db.influx.medium"
        count          = 2
      }
      node_group {
        instance_modes = ["COMPACT"]
        instance_type  = "db.influx.large"
        count          = 1
      }
      node_group {
        instance_modes = ["QUERY"]
        instance_type  = "db.influx.medium"
        count          = 1
      }
      node_group {
        instance_modes = ["QUERY"]
        instance_type  = "db.influx.medium"
        count          = 2
      }
    }
  }
}
`, rName))
}

// The restore API doesn't accept a deployment configuration, so the provider rejects the pair at plan
// time. The plan fails before anything reads the backup ID.
func testAccDBClusterConfig_restoreWithDeploymentConfiguration(rName string) string {
	return acctest.ConfigCompose(testAccDBClusterConfig_base(rName, 2), fmt.Sprintf(`
resource "aws_timestreaminfluxdb_db_cluster" "test" {
  name                   = %[1]q
  vpc_subnet_ids         = aws_subnet.test[*].id
  vpc_security_group_ids = [aws_security_group.test.id]

  restore {
    source_db_backup_id = "abcdefghij"
  }

  deployment_configuration {
    influxdb_v3_enterprise {
      node_group {
        instance_modes = ["INGEST", "QUERY"]
        instance_type  = "db.influx.medium"
        count          = 2
      }
      node_group {
        instance_modes = ["COMPACT"]
        instance_type  = "db.influx.large"
        count          = 1
      }
    }
  }
}
`, rName))
}

func testAccDBClusterConfig_maintenanceScheduleV2(rName, preferredMaintenanceWindow, timezone string) string {
	return acctest.ConfigCompose(testAccDBClusterConfig_base(rName, 2), fmt.Sprintf(`
resource "aws_timestreaminfluxdb_db_cluster" "test" {
  name                   = %[1]q
  allocated_storage      = 20
  username               = "admin"
  password               = "testpassword"
  vpc_subnet_ids         = aws_subnet.test[*].id
  vpc_security_group_ids = [aws_security_group.test.id]
  db_instance_type       = "db.influx.medium"
  bucket                 = "initial"
  organization           = "organization"

  maintenance_schedule {
    preferred_maintenance_window = %[2]q
    timezone                     = %[3]q
  }
}
`, rName, preferredMaintenanceWindow, timezone))
}

func testAccDBClusterConfig_maintenanceScheduleV3(rName, preferredMaintenanceWindow, timezone string) string {
	return acctest.ConfigCompose(
		testAccDBClusterConfig_base(rName, 2),
		testAccDBClusterConfig_v3Base(rName),
		fmt.Sprintf(`
resource "aws_timestreaminfluxdb_db_cluster" "test" {
  name                          = %[1]q
  vpc_subnet_ids                = aws_subnet.test[*].id
  vpc_security_group_ids        = [aws_security_group.test.id]
  db_instance_type              = "db.influx.medium"
  db_parameter_group_identifier = "InfluxDBV3Core"

  maintenance_schedule {
    preferred_maintenance_window = %[2]q
    timezone                     = %[3]q
  }

  depends_on = [
    aws_vpc_endpoint_route_table_association.test,
    aws_security_group_rule.test,
  ]
}
`, rName, preferredMaintenanceWindow, timezone))
}

func testAccDBClusterConfig_v2MissingAllocatedStorage(rName string) string {
	return acctest.ConfigCompose(testAccDBClusterConfig_base(rName, 2), fmt.Sprintf(`
resource "aws_timestreaminfluxdb_db_cluster" "test" {
  name                   = %[1]q
  username               = "admin"
  password               = "testpassword"
  vpc_subnet_ids         = aws_subnet.test[*].id
  vpc_security_group_ids = [aws_security_group.test.id]
  db_instance_type       = "db.influx.medium"
  bucket                 = "initial"
  organization           = "organization"
  deployment_type        = "MULTI_NODE_READ_REPLICAS"
}
`, rName))
}

func testAccDBClusterConfig_v2MissingBucket(rName string) string {
	return acctest.ConfigCompose(testAccDBClusterConfig_base(rName, 2), fmt.Sprintf(`
resource "aws_timestreaminfluxdb_db_cluster" "test" {
  name                   = %[1]q
  allocated_storage      = 20
  username               = "admin"
  password               = "testpassword"
  vpc_subnet_ids         = aws_subnet.test[*].id
  vpc_security_group_ids = [aws_security_group.test.id]
  db_instance_type       = "db.influx.medium"
  organization           = "organization"
  deployment_type        = "MULTI_NODE_READ_REPLICAS"
}
`, rName))
}

func testAccDBClusterConfig_v2MissingOrganization(rName string) string {
	return acctest.ConfigCompose(testAccDBClusterConfig_base(rName, 2), fmt.Sprintf(`
resource "aws_timestreaminfluxdb_db_cluster" "test" {
  name                   = %[1]q
  allocated_storage      = 20
  username               = "admin"
  password               = "testpassword"
  vpc_subnet_ids         = aws_subnet.test[*].id
  vpc_security_group_ids = [aws_security_group.test.id]
  db_instance_type       = "db.influx.medium"
  bucket                 = "initial"
  deployment_type        = "MULTI_NODE_READ_REPLICAS"
}
`, rName))
}

func testAccDBClusterConfig_v2MissingPassword(rName string) string {
	return acctest.ConfigCompose(testAccDBClusterConfig_base(rName, 2), fmt.Sprintf(`
resource "aws_timestreaminfluxdb_db_cluster" "test" {
  name                   = %[1]q
  allocated_storage      = 20
  username               = "admin"
  vpc_subnet_ids         = aws_subnet.test[*].id
  vpc_security_group_ids = [aws_security_group.test.id]
  db_instance_type       = "db.influx.medium"
  bucket                 = "initial"
  organization           = "organization"
  deployment_type        = "MULTI_NODE_READ_REPLICAS"
}
`, rName))
}

func testAccDBClusterConfig_v2MissingUsername(rName string) string {
	return acctest.ConfigCompose(testAccDBClusterConfig_base(rName, 2), fmt.Sprintf(`
resource "aws_timestreaminfluxdb_db_cluster" "test" {
  name                   = %[1]q
  allocated_storage      = 20
  password               = "testpassword"
  vpc_subnet_ids         = aws_subnet.test[*].id
  vpc_security_group_ids = [aws_security_group.test.id]
  db_instance_type       = "db.influx.medium"
  bucket                 = "initial"
  organization           = "organization"
  deployment_type        = "MULTI_NODE_READ_REPLICAS"
}
`, rName))
}

func testAccDBClusterConfig_v2WithV3ParameterGroup(rName string) string {
	return acctest.ConfigCompose(
		testAccDBClusterConfig_base(rName, 2),
		testAccDBClusterConfig_v3Base(rName),
		fmt.Sprintf(`
resource "aws_timestreaminfluxdb_db_cluster" "test" {
  name                          = %[1]q
  allocated_storage             = 20
  username                      = "admin"
  password                      = "testpassword"
  vpc_subnet_ids                = aws_subnet.test[*].id
  vpc_security_group_ids        = [aws_security_group.test.id]
  db_instance_type              = "db.influx.medium"
  db_parameter_group_identifier = "InfluxDBV3Core"
  bucket                        = "initial"
  organization                  = "organization"
  deployment_type               = "MULTI_NODE_READ_REPLICAS"

  depends_on = [
    aws_vpc_endpoint_route_table_association.test,
    aws_security_group_rule.test,
  ]
}
`, rName))
}

func testAccDBClusterConfig_v3WithV2Fields(rName string) string {
	return acctest.ConfigCompose(
		testAccDBClusterConfig_base(rName, 2),
		testAccDBClusterConfig_v3Base(rName),
		fmt.Sprintf(`
resource "aws_timestreaminfluxdb_db_cluster" "test" {
  name                          = %[1]q
  allocated_storage             = 20
  username                      = "admin"
  password                      = "testpassword"
  vpc_subnet_ids                = aws_subnet.test[*].id
  vpc_security_group_ids        = [aws_security_group.test.id]
  db_instance_type              = "db.influx.medium"
  db_parameter_group_identifier = "InfluxDBV3Core"
  bucket                        = "initial"
  organization                  = "organization"
  deployment_type               = "MULTI_NODE_READ_REPLICAS"

  depends_on = [
    aws_vpc_endpoint_route_table_association.test,
    aws_security_group_rule.test,
  ]
}
`, rName))
}

func testAccDBClusterConfig_v3WithAllocatedStorage(rName string) string {
	return acctest.ConfigCompose(
		testAccDBClusterConfig_base(rName, 2),
		testAccDBClusterConfig_v3Base(rName),
		fmt.Sprintf(`
resource "aws_timestreaminfluxdb_db_cluster" "test" {
  name                          = %[1]q
  allocated_storage             = 20
  vpc_subnet_ids                = aws_subnet.test[*].id
  vpc_security_group_ids        = [aws_security_group.test.id]
  db_instance_type              = "db.influx.medium"
  db_parameter_group_identifier = "InfluxDBV3Core"

  depends_on = [
    aws_vpc_endpoint_route_table_association.test,
    aws_security_group_rule.test,
  ]
}
`, rName))
}

func testAccDBClusterConfig_v3WithBucket(rName string) string {
	return acctest.ConfigCompose(
		testAccDBClusterConfig_base(rName, 2),
		testAccDBClusterConfig_v3Base(rName),
		fmt.Sprintf(`
resource "aws_timestreaminfluxdb_db_cluster" "test" {
  name                          = %[1]q
  bucket                        = "initial"
  vpc_subnet_ids                = aws_subnet.test[*].id
  vpc_security_group_ids        = [aws_security_group.test.id]
  db_instance_type              = "db.influx.medium"
  db_parameter_group_identifier = "InfluxDBV3Core"

  depends_on = [
    aws_vpc_endpoint_route_table_association.test,
    aws_security_group_rule.test,
  ]
}
`, rName))
}

func testAccDBClusterConfig_v3WithDeploymentType(rName string) string {
	return acctest.ConfigCompose(
		testAccDBClusterConfig_base(rName, 2),
		testAccDBClusterConfig_v3Base(rName),
		fmt.Sprintf(`
resource "aws_timestreaminfluxdb_db_cluster" "test" {
  name                          = %[1]q
  deployment_type               = "MULTI_NODE_READ_REPLICAS"
  vpc_subnet_ids                = aws_subnet.test[*].id
  vpc_security_group_ids        = [aws_security_group.test.id]
  db_instance_type              = "db.influx.medium"
  db_parameter_group_identifier = "InfluxDBV3Core"

  depends_on = [
    aws_vpc_endpoint_route_table_association.test,
    aws_security_group_rule.test,
  ]
}
`, rName))
}

func testAccDBClusterConfig_v3WithOrganization(rName string) string {
	return acctest.ConfigCompose(
		testAccDBClusterConfig_base(rName, 2),
		testAccDBClusterConfig_v3Base(rName),
		fmt.Sprintf(`
resource "aws_timestreaminfluxdb_db_cluster" "test" {
  name                          = %[1]q
  organization                  = "organization"
  vpc_subnet_ids                = aws_subnet.test[*].id
  vpc_security_group_ids        = [aws_security_group.test.id]
  db_instance_type              = "db.influx.medium"
  db_parameter_group_identifier = "InfluxDBV3Core"

  depends_on = [
    aws_vpc_endpoint_route_table_association.test,
    aws_security_group_rule.test,
  ]
}
`, rName))
}

func testAccDBClusterConfig_v3WithPassword(rName string) string {
	return acctest.ConfigCompose(
		testAccDBClusterConfig_base(rName, 2),
		testAccDBClusterConfig_v3Base(rName),
		fmt.Sprintf(`
resource "aws_timestreaminfluxdb_db_cluster" "test" {
  name                          = %[1]q
  password                      = "testpassword"
  vpc_subnet_ids                = aws_subnet.test[*].id
  vpc_security_group_ids        = [aws_security_group.test.id]
  db_instance_type              = "db.influx.medium"
  db_parameter_group_identifier = "InfluxDBV3Core"

  depends_on = [
    aws_vpc_endpoint_route_table_association.test,
    aws_security_group_rule.test,
  ]
}
`, rName))
}

func testAccDBClusterConfig_v3WithUsername(rName string) string {
	return acctest.ConfigCompose(
		testAccDBClusterConfig_base(rName, 2),
		testAccDBClusterConfig_v3Base(rName),
		fmt.Sprintf(`
resource "aws_timestreaminfluxdb_db_cluster" "test" {
  name                          = %[1]q
  username                      = "admin"
  vpc_subnet_ids                = aws_subnet.test[*].id
  vpc_security_group_ids        = [aws_security_group.test.id]
  db_instance_type              = "db.influx.medium"
  db_parameter_group_identifier = "InfluxDBV3Core"

  depends_on = [
    aws_vpc_endpoint_route_table_association.test,
    aws_security_group_rule.test,
  ]
}
`, rName))
}

func testAccDBClusterConfig_dbParameterGroupV3WithVariable(rName string) string {
	return acctest.ConfigCompose(
		testAccDBClusterConfig_base(rName, 2),
		testAccDBClusterConfig_v3Base(rName),
		fmt.Sprintf(`
variable "db_parameter_group_identifier" {
  type    = string
  default = "InfluxDBV3Core"
}

resource "aws_timestreaminfluxdb_db_cluster" "test" {
  name                          = %[1]q
  vpc_subnet_ids                = aws_subnet.test[*].id
  vpc_security_group_ids        = [aws_security_group.test.id]
  db_instance_type              = "db.influx.medium"
  db_parameter_group_identifier = var.db_parameter_group_identifier

  depends_on = [
    aws_vpc_endpoint_route_table_association.test,
    aws_security_group_rule.test,
  ]
}
`, rName))
}

func testAccDBClusterConfig_dbParameterGroupV3WithConditional(rName string) string {
	return acctest.ConfigCompose(
		testAccDBClusterConfig_base(rName, 2),
		testAccDBClusterConfig_v3Base(rName),
		fmt.Sprintf(`
variable "environment" {
  type    = string
  default = "test"
}

resource "aws_timestreaminfluxdb_db_cluster" "test" {
  name                          = %[1]q
  vpc_subnet_ids                = aws_subnet.test[*].id
  vpc_security_group_ids        = [aws_security_group.test.id]
  db_instance_type              = "db.influx.medium"
  db_parameter_group_identifier = var.environment == "test" ? "InfluxDBV3Core" : "InfluxDBV3Enterprise"

  depends_on = [
    aws_vpc_endpoint_route_table_association.test,
    aws_security_group_rule.test,
  ]
}
`, rName))
}

func TestAccTimestreamInfluxDBDBCluster_dbBackupConfiguration(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var dbCluster timestreaminfluxdb.GetDbClusterOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_timestreaminfluxdb_db_cluster.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheckDBClusters(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.TimestreamInfluxDBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckDBClusterDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccDBClusterConfig_dbBackupConfiguration(rName, string(awstypes.AutomatedDbBackupTypeDaily), 7),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDBClusterExists(ctx, t, resourceName, &dbCluster),
					resource.TestCheckResourceAttr(resourceName, "db_backup_configuration.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "db_backup_configuration.*", map[string]string{
						names.AttrEnabled: acctest.CtTrue,
						names.AttrType:    string(awstypes.AutomatedDbBackupTypeDaily),
						"retention_days":  "7",
					}),
				),
			},
			{
				// Only additive changes: the AWS API does not remove a dropped backup configuration.
				Config: testAccDBClusterConfig_dbBackupConfigurationMultiple(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDBClusterExists(ctx, t, resourceName, &dbCluster),
					resource.TestCheckResourceAttr(resourceName, "db_backup_configuration.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "db_backup_configuration.*", map[string]string{
						names.AttrType:   string(awstypes.AutomatedDbBackupTypeDaily),
						"retention_days": "7",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "db_backup_configuration.*", map[string]string{
						names.AttrType:    string(awstypes.AutomatedDbBackupTypeCustomSchedule),
						"retention_days":  "30",
						"custom_schedule": "cron(0 0 * * ? *)",
					}),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrBucket, names.AttrUsername, names.AttrPassword, "organization"},
			},
		},
	})
}

func testAccDBClusterConfig_dbBackupConfiguration(rName, backupType string, retentionDays int) string {
	return acctest.ConfigCompose(testAccDBClusterConfig_base(rName, 2), fmt.Sprintf(`
# InfluxDB V2.
resource "aws_timestreaminfluxdb_db_cluster" "test" {
  allocated_storage      = 20
  bucket                 = "initial"
  db_instance_type       = "db.influx.medium"
  name                   = %[1]q
  organization           = "organization"
  username               = "admin"
  password               = "testpassword"
  vpc_subnet_ids         = aws_subnet.test[*].id
  vpc_security_group_ids = [aws_security_group.test.id]

  db_backup_configuration {
    enabled        = true
    type           = %[2]q
    retention_days = %[3]d
  }
}
`, rName, backupType, retentionDays))
}

func testAccDBClusterConfig_dbBackupConfigurationMultiple(rName string) string {
	return acctest.ConfigCompose(testAccDBClusterConfig_base(rName, 2), fmt.Sprintf(`
# InfluxDB V2.
resource "aws_timestreaminfluxdb_db_cluster" "test" {
  allocated_storage      = 20
  bucket                 = "initial"
  db_instance_type       = "db.influx.medium"
  name                   = %[1]q
  organization           = "organization"
  username               = "admin"
  password               = "testpassword"
  vpc_subnet_ids         = aws_subnet.test[*].id
  vpc_security_group_ids = [aws_security_group.test.id]

  db_backup_configuration {
    enabled        = true
    type           = "DAILY"
    retention_days = 7
  }

  db_backup_configuration {
    enabled         = true
    type            = "CUSTOM_SCHEDULE"
    retention_days  = 30
    custom_schedule = "cron(0 0 * * ? *)"
  }
}
`, rName))
}

func TestAccTimestreamInfluxDBDBCluster_restore(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var dbCluster timestreaminfluxdb.GetDbClusterOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_timestreaminfluxdb_db_cluster.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheckDBClusters(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.TimestreamInfluxDBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckDBClusterDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccDBClusterConfig_restore(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDBClusterExists(ctx, t, resourceName, &dbCluster),
					resource.TestCheckResourceAttr(resourceName, "restore.#", "1"),
					resource.TestCheckResourceAttrPair(resourceName, "restore.0.source_db_backup_id", "aws_timestreaminfluxdb_db_backup.test", names.AttrID),
					resource.TestCheckResourceAttrPair(resourceName, "restored_from_db_backup_id", "aws_timestreaminfluxdb_db_backup.test", names.AttrID),
					resource.TestCheckResourceAttrSet(resourceName, "db_instance_type"),
				),
			},
			{
				// Arguments inherited from the backup can be updated in place after the restore.
				Config: testAccDBClusterConfig_restoreUpdated(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDBClusterExists(ctx, t, resourceName, &dbCluster),
					resource.TestCheckResourceAttr(resourceName, "db_instance_type", "db.influx.large"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
			},
			{
				// Removing the restore block after creation is a no-op on the AWS side.
				Config: testAccDBClusterConfig_restoreRemoved(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDBClusterExists(ctx, t, resourceName, &dbCluster),
					resource.TestCheckResourceAttr(resourceName, "restore.#", "0"),
					resource.TestCheckResourceAttrPair(resourceName, "restored_from_db_backup_id", "aws_timestreaminfluxdb_db_backup.test", names.AttrID),
					resource.TestCheckResourceAttr(resourceName, "db_instance_type", "db.influx.large"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
			},
		},
	})
}

const testAccDBClusterConfig_restoreBlock = `
  restore {
    source_db_backup_id = aws_timestreaminfluxdb_db_backup.test.id
  }`

func testAccDBClusterConfig_restore(rName string) string {
	return testAccDBClusterConfig_restoreArguments(rName, testAccDBClusterConfig_restoreBlock)
}

func testAccDBClusterConfig_restoreUpdated(rName string) string {
	return testAccDBClusterConfig_restoreArguments(rName, `db_instance_type = "db.influx.large"`+"\n"+testAccDBClusterConfig_restoreBlock)
}

func testAccDBClusterConfig_restoreRemoved(rName string) string {
	return testAccDBClusterConfig_restoreArguments(rName, `db_instance_type = "db.influx.large"`)
}

func testAccDBClusterConfig_restoreArguments(rName, arguments string) string {
	return acctest.ConfigCompose(testAccDBClusterConfig_base(rName, 2), fmt.Sprintf(`
# InfluxDB V2.
resource "aws_timestreaminfluxdb_db_cluster" "source" {
  allocated_storage      = 20
  bucket                 = "initial"
  db_instance_type       = "db.influx.medium"
  name                   = "%[1]s-src"
  organization           = "organization"
  username               = "admin"
  password               = "testpassword"
  vpc_subnet_ids         = aws_subnet.test[*].id
  vpc_security_group_ids = [aws_security_group.test.id]
}

resource "aws_timestreaminfluxdb_db_backup" "test" {
  db_resource_id = aws_timestreaminfluxdb_db_cluster.source.id
  name           = "%[1]s-backup"
}

resource "aws_timestreaminfluxdb_db_cluster" "test" {
  name                   = "%[1]s-restored"
  vpc_subnet_ids         = aws_subnet.test[*].id
  vpc_security_group_ids = [aws_security_group.test.id]

  %[2]s
}
`, rName, arguments))
}

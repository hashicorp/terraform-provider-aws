// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package odb_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/odb"
	odbtypes "github.com/aws/aws-sdk-go-v2/service/odb/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/internal/create"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfodb "github.com/hashicorp/terraform-provider-aws/internal/service/odb"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

type autonomousVMClusterResourceTest struct {
	exaInfraDisplayNamePrefix            string
	odbNetDisplayNamePrefix              string
	autonomousVmClusterDisplayNamePrefix string
}

var autonomousVMClusterResourceTestEntity = autonomousVMClusterResourceTest{
	exaInfraDisplayNamePrefix:            "Ofake-exa",
	odbNetDisplayNamePrefix:              "oracleDB-net",
	autonomousVmClusterDisplayNamePrefix: "Ofake-avmc",
}

func TestAccODBCloudAutonomousVmCluster_basic(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var cloudAVMC odbtypes.CloudAutonomousVmCluster

	resourceName := "aws_odb_cloud_autonomous_vm_cluster.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			autonomousVMClusterResourceTestEntity.testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ODBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             autonomousVMClusterResourceTestEntity.testAccCheckCloudAutonomousVmClusterDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: autonomousVMClusterResourceTestEntity.avmcBasic(t),
				Check: resource.ComposeAggregateTestCheckFunc(
					autonomousVMClusterResourceTestEntity.checkCloudAutonomousVmClusterExists(ctx, t, resourceName, &cloudAVMC),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccODBCloudAutonomousVmCluster_variables(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	avmcDisplayName := acctest.RandomWithPrefix(t, autonomousVMClusterResourceTestEntity.autonomousVmClusterDisplayNamePrefix)
	resourceName := "oci_database_cloud_autonomous_vm_cluster.test"
	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			autonomousVMClusterResourceTestEntity.testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ODBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             autonomousVMClusterResourceTestEntity.testAccCheckCloudAutonomousVmClusterDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: autonomousVmClusterConfig_useVariables(avmcDisplayName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("cloud_exadata_infrastructure_id"), knownvalue.StringExact("exa_gjrmtxl4qk")),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("odb_network_id"), knownvalue.StringExact("odbnet_3l9st3litg")),
					},
				},
			},
		},
	})
}

func TestAccODBCloudAutonomousVmCluster_usingARN(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}
	var avmc1, avmc2 odbtypes.CloudAutonomousVmCluster
	resourceName := "aws_odb_cloud_autonomous_vm_cluster.test"

	avmcWithoutTag, avmcWithTag := autonomousVMClusterResourceTestEntity.autonomousVmClusterByARN(t)
	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			autonomousVMClusterResourceTestEntity.testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ODBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             autonomousVMClusterResourceTestEntity.testAccCheckCloudAutonomousVmClusterDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: avmcWithoutTag,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.ComposeTestCheckFunc(func(state *terraform.State) error {
						return nil
					}),
					autonomousVMClusterResourceTestEntity.checkCloudAutonomousVmClusterExists(ctx, t, resourceName, &avmc1),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: avmcWithTag,
				Check: resource.ComposeAggregateTestCheckFunc(
					autonomousVMClusterResourceTestEntity.checkCloudAutonomousVmClusterExists(ctx, t, resourceName, &avmc2),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "1"),
					resource.TestCheckResourceAttr(resourceName, "tags.env", "dev"),
					resource.ComposeTestCheckFunc(func(state *terraform.State) error {
						if strings.Compare(*(avmc1.CloudAutonomousVmClusterId), *(avmc2.CloudAutonomousVmClusterId)) != 0 {
							return errors.New("shouldn't create a new autonomous vm cluster")
						}
						return nil
					}),
				),
			},
		},
	})
}

func TestAccODBCloudAutonomousVmCluster_withAllParams(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var cloudAVMC odbtypes.CloudAutonomousVmCluster

	resourceName := "aws_odb_cloud_autonomous_vm_cluster.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			//acctest.PreCheckPartitionHasService(t, names.ODBServiceID)
			autonomousVMClusterResourceTestEntity.testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ODBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             autonomousVMClusterResourceTestEntity.testAccCheckCloudAutonomousVmClusterDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: autonomousVMClusterResourceTestEntity.avmcAllParamsConfig(t),
				Check: resource.ComposeAggregateTestCheckFunc(
					autonomousVMClusterResourceTestEntity.checkCloudAutonomousVmClusterExists(ctx, t, resourceName, &cloudAVMC),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccODBCloudAutonomousVmCluster_tagging(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var avmc1, avmc2 odbtypes.CloudAutonomousVmCluster
	resourceName := "aws_odb_cloud_autonomous_vm_cluster.test"
	withoutTag, withTag := autonomousVMClusterResourceTestEntity.avmcNoTagWithTag(t)
	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			autonomousVMClusterResourceTestEntity.testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ODBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             autonomousVMClusterResourceTestEntity.testAccCheckCloudAutonomousVmClusterDestroy(ctx, t),

		Steps: []resource.TestStep{
			{
				Config: withoutTag,

				Check: resource.ComposeAggregateTestCheckFunc(
					autonomousVMClusterResourceTestEntity.checkCloudAutonomousVmClusterExists(ctx, t, resourceName, &avmc1),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "0"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: withTag,
				Check: resource.ComposeAggregateTestCheckFunc(
					autonomousVMClusterResourceTestEntity.checkCloudAutonomousVmClusterExists(ctx, t, resourceName, &avmc2),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "1"),
					resource.TestCheckResourceAttr(resourceName, "tags.env", "dev"),
					resource.ComposeTestCheckFunc(func(state *terraform.State) error {
						if strings.Compare(*(avmc1.CloudAutonomousVmClusterId), *(avmc2.CloudAutonomousVmClusterId)) != 0 {
							return errors.New("shouldn't create a new autonomous vm cluster")
						}
						return nil
					}),
				),
			},
		},
	})
}

func TestAccODBCloudAutonomousVmCluster_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}
	var cloudautonomousvmcluster odbtypes.CloudAutonomousVmCluster
	resourceName := "aws_odb_cloud_autonomous_vm_cluster.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			autonomousVMClusterResourceTestEntity.testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ODBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             autonomousVMClusterResourceTestEntity.testAccCheckCloudAutonomousVmClusterDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: autonomousVMClusterResourceTestEntity.avmcBasic(t),
				Check: resource.ComposeAggregateTestCheckFunc(
					autonomousVMClusterResourceTestEntity.checkCloudAutonomousVmClusterExists(ctx, t, resourceName, &cloudautonomousvmcluster),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfodb.ResourceCloudAutonomousVMCluster, resourceName),
				),
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
			},
		},
	})
}

func (autonomousVMClusterResourceTest) testAccPreCheck(ctx context.Context, t *testing.T) {
	conn := acctest.ProviderMeta(ctx, t).ODBClient(ctx)
	input := odb.ListCloudAutonomousVmClustersInput{}
	_, err := conn.ListCloudAutonomousVmClusters(ctx, &input)
	if acctest.PreCheckSkipError(err) {
		t.Skipf("skipping acceptance testing: %s", err)
	}
	if err != nil {
		t.Fatalf("unexpected PreCheck error: %s", err)
	}
}
func (autonomousVMClusterResourceTest) testAccCheckCloudAutonomousVmClusterDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).ODBClient(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_odb_cloud_autonomous_vm_cluster" {
				continue
			}

			_, err := autonomousVMClusterResourceTestEntity.findAVMC(ctx, conn, rs.Primary.ID)
			if retry.NotFound(err) {
				return nil
			}
			if err != nil {
				return create.Error(names.ODB, create.ErrActionCheckingDestroyed, tfodb.ResNameCloudAutonomousVmCluster, rs.Primary.ID, err)
			}

			return create.Error(names.ODB, create.ErrActionCheckingDestroyed, tfodb.ResNameCloudAutonomousVmCluster, rs.Primary.ID, errors.New("not destroyed"))
		}

		return nil
	}
}

func (autonomousVMClusterResourceTest) checkCloudAutonomousVmClusterExists(ctx context.Context, t *testing.T, name string, cloudAutonomousVMCluster *odbtypes.CloudAutonomousVmCluster) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return create.Error(names.ODB, create.ErrActionCheckingExistence, tfodb.ResNameCloudAutonomousVmCluster, name, errors.New("not found"))
		}

		if rs.Primary.ID == "" {
			return create.Error(names.ODB, create.ErrActionCheckingExistence, tfodb.ResNameCloudAutonomousVmCluster, name, errors.New("not set"))
		}

		conn := acctest.ProviderMeta(ctx, t).ODBClient(ctx)
		resp, err := autonomousVMClusterResourceTestEntity.findAVMC(ctx, conn, rs.Primary.ID)
		if err != nil {
			return create.Error(names.ODB, create.ErrActionCheckingExistence, tfodb.ResNameCloudAutonomousVmCluster, rs.Primary.ID, err)
		}

		*cloudAutonomousVMCluster = *resp

		return nil
	}
}

func (autonomousVMClusterResourceTest) findAVMC(ctx context.Context, conn *odb.Client, id string) (*odbtypes.CloudAutonomousVmCluster, error) {
	input := odb.GetCloudAutonomousVmClusterInput{
		CloudAutonomousVmClusterId: aws.String(id),
	}
	out, err := conn.GetCloudAutonomousVmCluster(ctx, &input)
	if err != nil {
		if errs.IsA[*odbtypes.ResourceNotFoundException](err) {
			return nil, &retry.NotFoundError{
				LastError: err,
			}
		}
		return nil, err
	}

	if out == nil || out.CloudAutonomousVmCluster == nil {
		return nil, tfresource.NewEmptyResultError()
	}

	return out.CloudAutonomousVmCluster, nil
}

func (autonomousVMClusterResourceTest) avmcBasic(t *testing.T) string {
	exaInfraDisplayName := acctest.RandomWithPrefix(t, autonomousVMClusterDSTestEntity.exaInfraDisplayNamePrefix)
	odbNetworkDisplayName := acctest.RandomWithPrefix(t, autonomousVMClusterDSTestEntity.odbNetDisplayNamePrefix)
	avmcDisplayName := acctest.RandomWithPrefix(t, autonomousVMClusterDSTestEntity.autonomousVmClusterDisplayNamePrefix)
	domain := acctest.RandomDomainName(t)
	emailAddress := acctest.RandomEmailAddress(domain)
	exaInfraRes := autonomousVMClusterResourceTestEntity.exaInfra(exaInfraDisplayName, emailAddress)
	odbNetRes := autonomousVMClusterResourceTestEntity.oracleDBNetwork(odbNetworkDisplayName)
	res := fmt.Sprintf(`
%s

%s

data "aws_odb_db_servers" "test" {
  cloud_exadata_infrastructure_id = aws_odb_cloud_exadata_infrastructure.test.id
}

resource "aws_odb_cloud_autonomous_vm_cluster" "test" {
  cloud_exadata_infrastructure_id       = aws_odb_cloud_exadata_infrastructure.test.id
  odb_network_id                        = aws_odb_network.test.id
  display_name                          = %[3]q
  autonomous_data_storage_size_in_tbs   = 5
  memory_per_oracle_compute_unit_in_gbs = 2
  total_container_databases             = 1
  cpu_core_count_per_node               = 40
  license_model                         = "LICENSE_INCLUDED"
  db_servers                            = [for db_server in data.aws_odb_db_servers.test.db_servers : db_server.id]
  scan_listener_port_tls                = 8561
  scan_listener_port_non_tls            = 1024
  maintenance_window {
    preference = "NO_PREFERENCE"
  }

}




`, exaInfraRes, odbNetRes, avmcDisplayName)

	return res
}

func (autonomousVMClusterResourceTest) avmcNoTagWithTag(t *testing.T) (string, string) {
	exaInfraDisplayName := acctest.RandomWithPrefix(t, autonomousVMClusterDSTestEntity.exaInfraDisplayNamePrefix)
	odbNetworkDisplayName := acctest.RandomWithPrefix(t, autonomousVMClusterDSTestEntity.odbNetDisplayNamePrefix)
	avmcDisplayName := acctest.RandomWithPrefix(t, autonomousVMClusterDSTestEntity.autonomousVmClusterDisplayNamePrefix)
	domain := acctest.RandomDomainName(t)
	emailAddress := acctest.RandomEmailAddress(domain)
	exaInfraRes := autonomousVMClusterResourceTestEntity.exaInfra(exaInfraDisplayName, emailAddress)
	odbNetRes := autonomousVMClusterResourceTestEntity.oracleDBNetwork(odbNetworkDisplayName)
	noTag := fmt.Sprintf(`
%s

%s

data "aws_odb_db_servers" "test" {
  cloud_exadata_infrastructure_id = aws_odb_cloud_exadata_infrastructure.test.id
}

resource "aws_odb_cloud_autonomous_vm_cluster" "test" {
  cloud_exadata_infrastructure_id       = aws_odb_cloud_exadata_infrastructure.test.id
  odb_network_id                        = aws_odb_network.test.id
  display_name                          = %[3]q
  autonomous_data_storage_size_in_tbs   = 5
  memory_per_oracle_compute_unit_in_gbs = 2
  total_container_databases             = 1
  cpu_core_count_per_node               = 40
  license_model                         = "LICENSE_INCLUDED"
  db_servers                            = [for db_server in data.aws_odb_db_servers.test.db_servers : db_server.id]
  scan_listener_port_tls                = 8561
  scan_listener_port_non_tls            = 1024
  maintenance_window {
    preference = "NO_PREFERENCE"
  }

}




`, exaInfraRes, odbNetRes, avmcDisplayName)
	withTag := fmt.Sprintf(`
%s

%s

data "aws_odb_db_servers" "test" {
  cloud_exadata_infrastructure_id = aws_odb_cloud_exadata_infrastructure.test.id
}

resource "aws_odb_cloud_autonomous_vm_cluster" "test" {
  cloud_exadata_infrastructure_id       = aws_odb_cloud_exadata_infrastructure.test.id
  odb_network_id                        = aws_odb_network.test.id
  display_name                          = %[3]q
  autonomous_data_storage_size_in_tbs   = 5
  memory_per_oracle_compute_unit_in_gbs = 2
  total_container_databases             = 1
  cpu_core_count_per_node               = 40
  license_model                         = "LICENSE_INCLUDED"
  db_servers                            = [for db_server in data.aws_odb_db_servers.test.db_servers : db_server.id]
  scan_listener_port_tls                = 8561
  scan_listener_port_non_tls            = 1024
  maintenance_window {
    preference = "NO_PREFERENCE"
  }
  tags = {
    "env" = "dev"
  }

}




`, exaInfraRes, odbNetRes, avmcDisplayName)

	return noTag, withTag
}

func (autonomousVMClusterResourceTest) avmcAllParamsConfig(t *testing.T) string {
	exaInfraDisplayName := acctest.RandomWithPrefix(t, autonomousVMClusterDSTestEntity.exaInfraDisplayNamePrefix)
	odbNetworkDisplayName := acctest.RandomWithPrefix(t, autonomousVMClusterDSTestEntity.odbNetDisplayNamePrefix)
	avmcDisplayName := acctest.RandomWithPrefix(t, autonomousVMClusterDSTestEntity.autonomousVmClusterDisplayNamePrefix)
	domain := acctest.RandomDomainName(t)
	emailAddress := acctest.RandomEmailAddress(domain)
	exaInfraRes := autonomousVMClusterResourceTestEntity.exaInfra(exaInfraDisplayName, emailAddress)
	odbNetRes := autonomousVMClusterResourceTestEntity.oracleDBNetwork(odbNetworkDisplayName)
	res := fmt.Sprintf(`
%s

%s

data "aws_odb_db_servers" "test" {
  cloud_exadata_infrastructure_id = aws_odb_cloud_exadata_infrastructure.test.id
}

resource "aws_odb_cloud_autonomous_vm_cluster" "test" {
  description                           = "my first avmc"
  time_zone                             = "UTC"
  cloud_exadata_infrastructure_id       = aws_odb_cloud_exadata_infrastructure.test.id
  odb_network_id                        = aws_odb_network.test.id
  display_name                          = %[3]q
  autonomous_data_storage_size_in_tbs   = 5
  memory_per_oracle_compute_unit_in_gbs = 2
  total_container_databases             = 1
  cpu_core_count_per_node               = 40
  license_model                         = "LICENSE_INCLUDED"
  db_servers                            = [for db_server in data.aws_odb_db_servers.test.db_servers : db_server.id]
  scan_listener_port_tls                = 8561
  scan_listener_port_non_tls            = 1024
  maintenance_window {
    days_of_week       = [{ name = "MONDAY" }, { name = "TUESDAY" }]
    hours_of_day       = [4, 16]
    lead_time_in_weeks = 3
    months             = [{ name = "FEBRUARY" }, { name = "MAY" }, { name = "AUGUST" }, { name = "NOVEMBER" }]
    preference         = "CUSTOM_PREFERENCE"
    weeks_of_month     = [2, 4]
  }
  tags = {
    "env" = "dev"
  }

}




`, exaInfraRes, odbNetRes, avmcDisplayName)

	return res
}

func (autonomousVMClusterResourceTest) oracleDBNetwork(odbNetName string) string {
	networkRes := fmt.Sprintf(`




resource "aws_odb_network" "test" {
  display_name         = %[1]q
  availability_zone_id = "use1-az6"
  client_subnet_cidr   = "10.2.0.0/24"
  backup_subnet_cidr   = "10.2.1.0/24"
  s3_access            = "DISABLED"
  zero_etl_access      = "DISABLED"
}


`, odbNetName)
	return networkRes
}

func (autonomousVMClusterResourceTest) exaInfra(exaDisplayName, emailAddress string) string {
	resource := fmt.Sprintf(`
resource "aws_odb_cloud_exadata_infrastructure" "test" {
  display_name                     = %[1]q
  shape                            = "Exadata.X9M"
  storage_count                    = 3
  compute_count                    = 2
  availability_zone_id             = "use1-az6"
  customer_contacts_to_send_to_oci = [{ email = "%[2]s" }]
  maintenance_window {
    custom_action_timeout_in_mins    = 16
    is_custom_action_timeout_enabled = true
    patching_mode                    = "ROLLING"
    preference                       = "NO_PREFERENCE"
  }
}
`, exaDisplayName, emailAddress)

	return resource
}

func autonomousVmClusterConfig_useVariables(rName string) string {
	return fmt.Sprintf(`
variable cloud_exadata_infrastructure_id {
  default     = "exa_gjrmtxl4qk"
  type        = string
  description = "ODB Exadata Infrastructure Resource ID"

}
variable odb_network_id {
  default     = "odbnet_3l9st3litg"
  type        = string
  description = "ODB Network"
}

resource "aws_odb_cloud_autonomous_vm_cluster" "test" {
  cloud_exadata_infrastructure_id       = var.cloud_exadata_infrastructure_id
  odb_network_id                        = var.odb_network_id
  display_name                          = %[1]q
  autonomous_data_storage_size_in_tbs   = 5
  memory_per_oracle_compute_unit_in_gbs = 2
  total_container_databases             = 1
  cpu_core_count_per_node               = 40
  license_model                         = "LICENSE_INCLUDED"
  db_servers                            = ["db-server-1", "db-server-2"]
  scan_listener_port_tls                = 8561
  scan_listener_port_non_tls            = 1024
  maintenance_window {
    preference = "NO_PREFERENCE"
  }

}
`, rName)
}

func (autonomousVMClusterResourceTest) autonomousVmClusterByARN(t *testing.T) (string, string) {
	exaInfraDisplayName := acctest.RandomWithPrefix(t, autonomousVMClusterDSTestEntity.exaInfraDisplayNamePrefix)
	odbNetworkDisplayName := acctest.RandomWithPrefix(t, autonomousVMClusterDSTestEntity.odbNetDisplayNamePrefix)
	avmcDisplayName := acctest.RandomWithPrefix(t, autonomousVMClusterDSTestEntity.autonomousVmClusterDisplayNamePrefix)
	domain := acctest.RandomDomainName(t)
	emailAddress := acctest.RandomEmailAddress(domain)
	exaInfraRes := autonomousVMClusterResourceTestEntity.exaInfra(exaInfraDisplayName, emailAddress)
	odbNetRes := autonomousVMClusterResourceTestEntity.oracleDBNetwork(odbNetworkDisplayName)
	noTag := fmt.Sprintf(`
%s

%s

data "aws_odb_db_servers" "test" {
  cloud_exadata_infrastructure_id = aws_odb_cloud_exadata_infrastructure.test.arn
}

resource "aws_odb_cloud_autonomous_vm_cluster" "test" {
  cloud_exadata_infrastructure_arn      = aws_odb_cloud_exadata_infrastructure.test.arn
  odb_network_arn                       = aws_odb_network.test.arn
  display_name                          = %[3]q
  autonomous_data_storage_size_in_tbs   = 5
  memory_per_oracle_compute_unit_in_gbs = 2
  total_container_databases             = 1
  cpu_core_count_per_node               = 40
  license_model                         = "LICENSE_INCLUDED"
  db_servers                            = [for db_server in data.aws_odb_db_servers.test.db_servers : db_server.id]
  scan_listener_port_tls                = 8561
  scan_listener_port_non_tls            = 1024
  maintenance_window {
    preference = "NO_PREFERENCE"
  }

}
`, exaInfraRes, odbNetRes, avmcDisplayName)

	withTag := fmt.Sprintf(`
%s

%s

data "aws_odb_db_servers" "test" {
  cloud_exadata_infrastructure_id = aws_odb_cloud_exadata_infrastructure.test.id
}

resource "aws_odb_cloud_autonomous_vm_cluster" "test" {
  cloud_exadata_infrastructure_arn      = aws_odb_cloud_exadata_infrastructure.test.arn
  odb_network_arn                       = aws_odb_network.test.arn
  display_name                          = %[3]q
  autonomous_data_storage_size_in_tbs   = 5
  memory_per_oracle_compute_unit_in_gbs = 2
  total_container_databases             = 1
  cpu_core_count_per_node               = 40
  license_model                         = "LICENSE_INCLUDED"
  db_servers                            = [for db_server in data.aws_odb_db_servers.test.db_servers : db_server.id]
  scan_listener_port_tls                = 8561
  scan_listener_port_non_tls            = 1024
  maintenance_window {
    preference = "NO_PREFERENCE"
  }
  tags = {
    "env" = "dev"
  }

}
`, exaInfraRes, odbNetRes, avmcDisplayName)

	return noTag, withTag
}

// This test creates a dedicated cluster on existing infrastructure. Its supplied
// capacities must support scaling in both directions without allocated ACDs.
func TestAccODBCloudAutonomousVmCluster_scalingLive(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}
	for _, name := range []string{
		"TF_ACC_ODB_EXA_INFRA_ID", "TF_ACC_ODB_NETWORK_ID", "TF_ACC_ODB_AVMC_DB_SERVER_IDS",
		"TF_ACC_ODB_AVMC_CPU_BASE", "TF_ACC_ODB_AVMC_CPU_SCALED",
		"TF_ACC_ODB_AVMC_STORAGE_TBS_BASE", "TF_ACC_ODB_AVMC_STORAGE_TBS_SCALED",
		"TF_ACC_ODB_AVMC_CONTAINERS_BASE", "TF_ACC_ODB_AVMC_CONTAINERS_SCALED",
	} {
		acctest.SkipIfEnvVarNotSet(t, name)
	}
	integerCapacity := func(name string) int32 {
		value, err := strconv.ParseInt(os.Getenv(name), 10, 32)
		if err != nil || value <= 0 {
			t.Fatalf("%s must contain a positive 32-bit integer", name)
		}
		return int32(value)
	}
	storageCapacity := func(name string) float64 {
		value, err := strconv.ParseFloat(os.Getenv(name), 64)
		if err != nil || value <= 0 || math.IsInf(value, 0) || math.IsNaN(value) {
			t.Fatalf("%s must contain a finite positive number", name)
		}
		return value
	}
	cpuBase, cpuScaled := integerCapacity("TF_ACC_ODB_AVMC_CPU_BASE"), integerCapacity("TF_ACC_ODB_AVMC_CPU_SCALED")
	storageBase, storageScaled := storageCapacity("TF_ACC_ODB_AVMC_STORAGE_TBS_BASE"), storageCapacity("TF_ACC_ODB_AVMC_STORAGE_TBS_SCALED")
	containersBase, containersScaled := integerCapacity("TF_ACC_ODB_AVMC_CONTAINERS_BASE"), integerCapacity("TF_ACC_ODB_AVMC_CONTAINERS_SCALED")
	if cpuScaled <= cpuBase || storageScaled <= storageBase || containersScaled <= containersBase {
		t.Fatal("each scaled capacity must exceed its baseline capacity")
	}
	var servers []string
	seen := make(map[string]bool)
	for id := range strings.SplitSeq(os.Getenv("TF_ACC_ODB_AVMC_DB_SERVER_IDS"), ",") {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			t.Fatal("TF_ACC_ODB_AVMC_DB_SERVER_IDS must contain unique, nonempty server IDs")
		}
		seen[id] = true
		servers = append(servers, id)
	}
	if len(servers) < 2 {
		t.Fatal("TF_ACC_ODB_AVMC_DB_SERVER_IDS must contain at least two server IDs")
	}
	serverJSON, err := json.Marshal(servers)
	if err != nil {
		t.Fatal(err)
	}
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_odb_cloud_autonomous_vm_cluster.test"
	var originalID string
	var cluster odbtypes.CloudAutonomousVmCluster
	var steps []resource.TestStep
	for index, capacity := range []struct {
		cpu        int32
		storage    float64
		containers int32
	}{
		{cpuBase, storageBase, containersBase},
		{cpuScaled, storageBase, containersBase},
		{cpuBase, storageBase, containersBase},
		{cpuBase, storageScaled, containersBase},
		{cpuBase, storageBase, containersBase},
		{cpuBase, storageBase, containersScaled},
		{cpuBase, storageBase, containersBase},
		{cpuScaled, storageScaled, containersScaled},
		{cpuBase, storageBase, containersBase},
	} {
		action := plancheck.ResourceActionUpdate
		if index == 0 {
			action = plancheck.ResourceActionCreate
		}
		steps = append(steps, resource.TestStep{
			Config: fmt.Sprintf(`
resource "aws_odb_cloud_autonomous_vm_cluster" "test" {
  cloud_exadata_infrastructure_id       = %[1]q
  odb_network_id                        = %[2]q
  db_servers                            = %[3]s
  display_name                          = %[4]q
  cpu_core_count_per_node               = %[5]d
  autonomous_data_storage_size_in_tbs   = %[6]g
  total_container_databases             = %[7]d
  memory_per_oracle_compute_unit_in_gbs = 2
  license_model                         = "LICENSE_INCLUDED"
  scan_listener_port_non_tls            = 1521
  scan_listener_port_tls                = 2484

  maintenance_window {
    preference = "NO_PREFERENCE"
  }
}
`, os.Getenv("TF_ACC_ODB_EXA_INFRA_ID"), os.Getenv("TF_ACC_ODB_NETWORK_ID"), serverJSON, rName, capacity.cpu, capacity.storage, capacity.containers),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply:             []plancheck.PlanCheck{plancheck.ExpectResourceAction(resourceName, action)},
				PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
			},
			Check: resource.ComposeAggregateTestCheckFunc(
				autonomousVMClusterResourceTestEntity.checkCloudAutonomousVmClusterExists(ctx, t, resourceName, &cluster),
				func(_ *terraform.State) error {
					id := aws.ToString(cluster.CloudAutonomousVmClusterId)
					if originalID == "" {
						originalID = id
					}
					if id == "" || id != originalID {
						return fmt.Errorf("AVMC scaling replaced the resource: ID %q, original %q", id, originalID)
					}
					if cluster.Status != odbtypes.ResourceStatusAvailable {
						return fmt.Errorf("AVMC status = %s, want AVAILABLE", cluster.Status)
					}
					if aws.ToInt32(cluster.CpuCoreCountPerNode) != capacity.cpu || aws.ToFloat64(cluster.AutonomousDataStorageSizeInTBs) != capacity.storage || aws.ToInt32(cluster.TotalContainerDatabases) != capacity.containers {
						return fmt.Errorf("AVMC scaling readback did not match configured capacities")
					}
					return nil
				},
				resource.TestCheckResourceAttr(resourceName, "cpu_core_count_per_node", strconv.FormatInt(int64(capacity.cpu), 10)),
				resource.TestCheckResourceAttr(resourceName, "autonomous_data_storage_size_in_tbs", strconv.FormatFloat(capacity.storage, 'f', -1, 64)),
				resource.TestCheckResourceAttr(resourceName, "total_container_databases", strconv.FormatInt(int64(capacity.containers), 10)),
			),
		})
	}
	steps = append(steps, resource.TestStep{ResourceName: resourceName, ImportState: true, ImportStateVerify: true})
	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			autonomousVMClusterResourceTestEntity.testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ODBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             autonomousVMClusterResourceTestEntity.testAccCheckCloudAutonomousVmClusterDestroy(ctx, t),
		Steps:                    steps,
	})
}

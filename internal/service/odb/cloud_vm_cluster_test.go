// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package odb_test

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/odb"
	odbtypes "github.com/aws/aws-sdk-go-v2/service/odb/types"
	sdkacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/internal/create"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfodb "github.com/hashicorp/terraform-provider-aws/internal/service/odb"
	"github.com/hashicorp/terraform-provider-aws/names"
)

type cloudVmClusterResourceTest struct {
	vmClusterDisplayNamePrefix string
	exaInfraDisplayNamePrefix  string
	odbNetDisplayNamePrefix    string
}

var vmClusterTestEntity = cloudVmClusterResourceTest{
	vmClusterDisplayNamePrefix: "Ofake-vmc",
	exaInfraDisplayNamePrefix:  "Ofake-exa-infra",
	odbNetDisplayNamePrefix:    "odb-net",
}

func TestAccODBCloudVmCluster_basic(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}
	var cloudvmcluster odbtypes.CloudVmCluster
	vmcDisplayName := acctest.RandomWithPrefix(t, vmClusterTestEntity.vmClusterDisplayNamePrefix)
	publicKey, _, err := sdkacctest.RandSSHKeyPair(acctest.DefaultEmailAddress)
	if err != nil {
		t.Fatal(err)
		return
	}
	resourceName := "aws_odb_cloud_vm_cluster.test"
	basicConfig, _ := vmClusterTestEntity.testAccCloudVmClusterConfigBasic(t, vmcDisplayName, publicKey)
	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			vmClusterTestEntity.testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ODBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             vmClusterTestEntity.testAccCheckCloudVmClusterDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: basicConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					vmClusterTestEntity.testAccCheckCloudVmClusterExists(ctx, t, resourceName, &cloudvmcluster),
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

func TestAccODBCloudVmCluster_allParams(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}
	var cloudvmcluster odbtypes.CloudVmCluster
	vmcClusterDisplayName := acctest.RandomWithPrefix(t, vmClusterTestEntity.vmClusterDisplayNamePrefix)
	publicKey, _, err := sdkacctest.RandSSHKeyPair(acctest.DefaultEmailAddress)
	if err != nil {
		t.Fatal(err)
		return
	}
	resourceName := "aws_odb_cloud_vm_cluster.test"
	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			vmClusterTestEntity.testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ODBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             vmClusterTestEntity.testAccCheckCloudVmClusterDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: vmClusterTestEntity.cloudVmClusterWithAllParameters(t, vmcClusterDisplayName, publicKey),
				Check: resource.ComposeAggregateTestCheckFunc(
					vmClusterTestEntity.testAccCheckCloudVmClusterExists(ctx, t, resourceName, &cloudvmcluster),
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

func TestAccODBCloudVmCluster_taggingTest(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}
	var cloudvmcluster1 odbtypes.CloudVmCluster
	var cloudvmcluster2 odbtypes.CloudVmCluster
	vmcDisplayName := acctest.RandomWithPrefix(t, vmClusterTestEntity.vmClusterDisplayNamePrefix)
	resourceName := "aws_odb_cloud_vm_cluster.test"

	publicKey, _, err := sdkacctest.RandSSHKeyPair(acctest.DefaultEmailAddress)
	if err != nil {
		t.Fatal(err)
		return
	}
	vmcNoTag, vmcWithTag := vmClusterTestEntity.testAccCloudVmClusterConfigBasic(t, vmcDisplayName, publicKey)
	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			vmClusterTestEntity.testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ODBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             vmClusterTestEntity.testAccCheckCloudVmClusterDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: vmcNoTag,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.ComposeTestCheckFunc(func(state *terraform.State) error {
						return nil
					}),
					vmClusterTestEntity.testAccCheckCloudVmClusterExists(ctx, t, resourceName, &cloudvmcluster1),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: vmcWithTag,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "2"),
					resource.TestCheckResourceAttr(resourceName, "tags.env", "dev"),
					resource.TestCheckResourceAttr(resourceName, "tags.foo", "bar"),
					vmClusterTestEntity.testAccCheckCloudVmClusterExists(ctx, t, resourceName, &cloudvmcluster2),
					resource.ComposeTestCheckFunc(func(state *terraform.State) error {
						if strings.Compare(*(cloudvmcluster1.CloudVmClusterId), *(cloudvmcluster2.CloudVmClusterId)) != 0 {
							return errors.New("Should  not create a new cloud vm cluster for tag update")
						}
						return nil
					}),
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

func TestAccODBCloudVmCluster_giVersionTag(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}
	var cloudvmcluster1 odbtypes.CloudVmCluster
	vmcDisplayName := acctest.RandomWithPrefix(t, vmClusterTestEntity.vmClusterDisplayNamePrefix)
	resourceName := "aws_odb_cloud_vm_cluster.test"

	publicKey, _, err := sdkacctest.RandSSHKeyPair(acctest.DefaultEmailAddress)
	if err != nil {
		t.Fatal(err)
		return
	}
	vmcWithGiVersionTag := vmClusterTestEntity.cloudVmClusterConfigWithGiVersionTag(t, vmcDisplayName, publicKey)
	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			vmClusterTestEntity.testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ODBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             vmClusterTestEntity.testAccCheckCloudVmClusterDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: vmcWithGiVersionTag,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.ComposeTestCheckFunc(func(state *terraform.State) error {
						return nil
					}),
					resource.TestCheckResourceAttr(resourceName, "gi_version_computed", "26.0.0.0"),
					vmClusterTestEntity.testAccCheckCloudVmClusterExists(ctx, t, resourceName, &cloudvmcluster1),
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

func TestAccODBCloudVmCluster_real(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}
	var cloudvmcluster1 odbtypes.CloudVmCluster
	var cloudvmcluster2 odbtypes.CloudVmCluster
	vmcDisplayName := acctest.RandomWithPrefix(t, "tf-real")
	resourceName := "aws_odb_cloud_vm_cluster.test"

	publicKey, _, err := sdkacctest.RandSSHKeyPair(acctest.DefaultEmailAddress)
	if err != nil {
		t.Fatal(err)
		return
	}
	vmcWithoutTag, vmcWithTag := vmClusterTestEntity.cloudVmClusterReal(t, vmcDisplayName, publicKey)
	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			vmClusterTestEntity.testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ODBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             vmClusterTestEntity.testAccCheckCloudVmClusterDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: vmcWithoutTag,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.ComposeTestCheckFunc(func(state *terraform.State) error {
						return nil
					}),
					vmClusterTestEntity.testAccCheckCloudVmClusterExists(ctx, t, resourceName, &cloudvmcluster1),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: vmcWithTag,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "1"),
					resource.TestCheckResourceAttr(resourceName, "tags.env", "dev"),
					vmClusterTestEntity.testAccCheckCloudVmClusterExists(ctx, t, resourceName, &cloudvmcluster2),
					resource.ComposeTestCheckFunc(func(state *terraform.State) error {
						if strings.Compare(*(cloudvmcluster1.CloudVmClusterId), *(cloudvmcluster2.CloudVmClusterId)) != 0 {
							return errors.New("Should  not create a new cloud vm cluster for tag update")
						}
						return nil
					}),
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

func TestAccODBCloudVmCluster_scaling(t *testing.T) {
	testAccCloudVmClusterScaling(t, false)
}

func TestAccODBCloudVmCluster_scalingDBServers(t *testing.T) {
	testAccCloudVmClusterScaling(t, true)
}

func testAccCloudVmClusterScaling(t *testing.T, membership bool) {
	t.Helper()
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}
	infraID, networkID, giVersion := os.Getenv("TF_ACC_ODB_EXA_INFRA_ID"), os.Getenv("TF_ACC_ODB_NETWORK_ID"), os.Getenv("TF_ACC_ODB_GI_VERSION")
	if infraID == "" || networkID == "" || giVersion == "" {
		t.Skip("set TF_ACC_ODB_EXA_INFRA_ID, TF_ACC_ODB_NETWORK_ID, and TF_ACC_ODB_GI_VERSION to test a disposable VM cluster on existing infrastructure")
	}
	capacity := func(suffix string) [4]string {
		var values [4]string
		for i, field := range []string{"CPU", "MEMORY", "DATA_STORAGE", "DB_NODE_STORAGE"} {
			key := "TF_ACC_ODB_EXA_" + field + suffix
			value := os.Getenv(key)
			if value == "" {
				t.Skipf("set %s to a capacity supported by the live infrastructure", key)
			}
			if i == 2 {
				parsed, err := strconv.ParseFloat(value, 64)
				if err != nil || parsed <= 0 || math.IsNaN(parsed) || math.IsInf(parsed, 0) {
					t.Fatalf("%s must be a positive number", key)
				}
				value = strconv.FormatFloat(parsed, 'f', -1, 64)
			} else {
				parsed, err := strconv.ParseInt(value, 10, 32)
				if err != nil || parsed <= 0 {
					t.Fatalf("%s must be a positive integer", key)
				}
				value = strconv.FormatInt(parsed, 10)
			}
			values[i] = value
		}
		return values
	}
	initial := capacity("")
	scaled := initial
	if !membership {
		scaled = capacity("_SCALED")
		for i := range initial {
			before, err := strconv.ParseFloat(initial[i], 64)
			if err != nil {
				t.Fatal(err)
			}
			after, err := strconv.ParseFloat(scaled[i], 64)
			if err != nil {
				t.Fatal(err)
			}
			if after <= before {
				t.Fatal("each scaled capacity must exceed the corresponding initial capacity")
			}
		}
	}
	publicKey, _, err := sdkacctest.RandSSHKeyPair(acctest.DefaultEmailAddress)
	if err != nil {
		t.Fatal(err)
	}
	rName := acctest.RandomWithPrefix(t, "tf-scale")
	hostnamePrefix := "tf" + acctest.RandString(t, 8)
	resourceName := "aws_odb_cloud_vm_cluster.test"
	var before, after odbtypes.CloudVmCluster
	config := func(values [4]string, servers int) string {
		return fmt.Sprintf(`
data "aws_odb_db_servers" "test" {
  cloud_exadata_infrastructure_id = %[1]q
}

resource "aws_odb_cloud_vm_cluster" "test" {
  display_name                    = %[4]q
  cloud_exadata_infrastructure_id = %[1]q
  odb_network_id                  = %[2]q
  gi_version                      = %[3]q
  hostname_prefix                 = %[11]q
  ssh_public_keys                 = [%[5]q]
  license_model                   = "LICENSE_INCLUDED"
  cpu_core_count                  = %[6]s
  memory_size_in_gbs              = %[7]s
  data_storage_size_in_tbs        = %[8]s
  db_node_storage_size_in_gbs     = %[9]s
  db_servers                      = slice(sort([for server in data.aws_odb_db_servers.test.db_servers : server.id]), 0, %[10]d)
  tags = {
    "odb:input_gi_version" = %[3]q
  }

  data_collection_options {
    is_diagnostics_events_enabled = false
    is_health_monitoring_enabled  = false
    is_incident_logs_enabled      = false
  }
}
`, infraID, networkID, giVersion, rName, publicKey, values[0], values[1], values[2], values[3], servers, hostnamePrefix)
	}
	check := func(values [4]string, servers int, unchangedID bool) resource.TestCheckFunc {
		checks := []resource.TestCheckFunc{
			vmClusterTestEntity.testAccCheckCloudVmClusterExists(ctx, t, resourceName, &after),
			resource.TestCheckResourceAttr(resourceName, "cpu_core_count", values[0]),
			resource.TestCheckResourceAttr(resourceName, "memory_size_in_gbs", values[1]),
			resource.TestCheckResourceAttr(resourceName, "data_storage_size_in_tbs", values[2]),
			resource.TestCheckResourceAttr(resourceName, "db_node_storage_size_in_gbs", values[3]),
			resource.TestCheckResourceAttr(resourceName, "db_servers.#", strconv.Itoa(servers)),
			resource.TestCheckResourceAttr(resourceName, "node_count", strconv.Itoa(servers)),
			resource.TestCheckResourceAttr(resourceName, names.AttrStatus, "AVAILABLE"),
			func(state *terraform.State) error {
				if after.CpuCoreCount == nil || after.MemorySizeInGBs == nil || after.DataStorageSizeInTBs == nil || after.DbNodeStorageSizeInGBs == nil || after.NodeCount == nil {
					return errors.New("API readback omitted cluster capacity")
				}
				actual := [4]string{strconv.FormatInt(int64(*after.CpuCoreCount), 10), strconv.FormatInt(int64(*after.MemorySizeInGBs), 10), strconv.FormatFloat(*after.DataStorageSizeInTBs, 'f', -1, 64), strconv.FormatInt(int64(*after.DbNodeStorageSizeInGBs), 10)}
				if actual != values || int(aws.ToInt32(after.NodeCount)) != servers || len(after.DbServers) != servers || after.Status != odbtypes.ResourceStatusAvailable {
					return errors.New("API readback does not match requested cluster scaling")
				}
				data, ok := state.RootModule().Resources["data.aws_odb_db_servers.test"]
				if !ok || data.Primary == nil {
					return errors.New("database server data source missing from state")
				}
				count, err := strconv.Atoi(data.Primary.Attributes["db_servers.#"])
				if err != nil {
					return err
				}
				available := make([]string, count)
				for i := range available {
					available[i] = data.Primary.Attributes[fmt.Sprintf("db_servers.%d.id", i)]
				}
				slices.Sort(available)
				actualServers := slices.Clone(after.DbServers)
				slices.Sort(actualServers)
				if len(available) < servers || !slices.Equal(actualServers, available[:servers]) {
					return errors.New("API database server membership does not match configured server IDs")
				}
				return nil
			},
		}
		if unchangedID {
			checks = append(checks, func(*terraform.State) error {
				if before.CloudVmClusterId == nil || after.CloudVmClusterId == nil || *before.CloudVmClusterId != *after.CloudVmClusterId {
					return errors.New("scaling replaced the VM cluster")
				}
				return nil
			})
		}
		return resource.ComposeAggregateTestCheckFunc(checks...)
	}
	scaledServers := 2
	if membership {
		scaledServers = 3
	}
	final := scaled
	final[0], final[1] = initial[0], initial[1]
	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			vmClusterTestEntity.testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ODBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             vmClusterTestEntity.testAccCheckCloudVmClusterDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: config(initial, 2),
				Check: resource.ComposeAggregateTestCheckFunc(
					vmClusterTestEntity.testAccCheckCloudVmClusterExists(ctx, t, resourceName, &before),
					check(initial, 2, false),
				),
			},
			{
				Config: config(scaled, scaledServers),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
				}},
				Check: check(scaled, scaledServers, true),
			},
			{
				Config: config(final, 2),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
				}},
				Check: check(final, 2, true),
			},
			{
				Config:           config(final, 2),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}},
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccODBCloudVmCluster_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}
	var cloudvmcluster odbtypes.CloudVmCluster
	vmClusterDisplayName := acctest.RandomWithPrefix(t, vmClusterTestEntity.vmClusterDisplayNamePrefix)
	resourceName := "aws_odb_cloud_vm_cluster.test"
	publicKey, _, err := sdkacctest.RandSSHKeyPair(acctest.DefaultEmailAddress)
	if err != nil {
		t.Fatal(err)
		return
	}
	vmcBasicConfig, _ := vmClusterTestEntity.testAccCloudVmClusterConfigBasic(t, vmClusterDisplayName, publicKey)
	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			vmClusterTestEntity.testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ODBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             vmClusterTestEntity.testAccCheckCloudVmClusterDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: vmcBasicConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					vmClusterTestEntity.testAccCheckCloudVmClusterExists(ctx, t, resourceName, &cloudvmcluster),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfodb.ResourceCloudVmCluster, resourceName),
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

func TestAccODBCloudVmCluster_usingARN(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}
	var cloudvmcluster1 odbtypes.CloudVmCluster
	var cloudvmcluster2 odbtypes.CloudVmCluster
	vmcDisplayName := acctest.RandomWithPrefix(t, "Ofake")
	resourceName := "aws_odb_cloud_vm_cluster.test"

	publicKey, _, err := sdkacctest.RandSSHKeyPair(acctest.DefaultEmailAddress)
	if err != nil {
		t.Fatal(err)
		return
	}
	vmcWithoutTag, vmcWithTag := vmClusterTestEntity.cloudVmClusterByARN(t, vmcDisplayName, publicKey)
	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			vmClusterTestEntity.testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ODBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             vmClusterTestEntity.testAccCheckCloudVmClusterDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: vmcWithoutTag,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.ComposeTestCheckFunc(func(state *terraform.State) error {
						return nil
					}),
					vmClusterTestEntity.testAccCheckCloudVmClusterExists(ctx, t, resourceName, &cloudvmcluster1),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: vmcWithTag,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "1"),
					resource.TestCheckResourceAttr(resourceName, "tags.env", "dev"),
					vmClusterTestEntity.testAccCheckCloudVmClusterExists(ctx, t, resourceName, &cloudvmcluster2),
					resource.ComposeTestCheckFunc(func(state *terraform.State) error {
						if strings.Compare(*(cloudvmcluster1.CloudVmClusterId), *(cloudvmcluster2.CloudVmClusterId)) != 0 {
							return errors.New("Should  not create a new cloud vm cluster for tag update")
						}
						return nil
					}),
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

func TestAccODBCloudVmCluster_variables(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	vmcDisplayName := acctest.RandomWithPrefix(t, vmClusterTestEntity.vmClusterDisplayNamePrefix)
	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			vmClusterTestEntity.testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ODBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             vmClusterTestEntity.testAccCheckCloudVmClusterDestroy(ctx, t),
		Steps: []resource.TestStep{
			// nosemgrep:ci.semgrep.acctest.checks.replace-planonly-checks
			{
				Config:             testAccCloudVmClusterConfig_useVariables(vmcDisplayName),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func (cloudVmClusterResourceTest) testAccCheckCloudVmClusterDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).ODBClient(ctx)
		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_odb_cloud_vm_cluster" {
				continue
			}
			_, err := tfodb.FindCloudVmClusterForResourceByID(ctx, conn, rs.Primary.ID)
			if retry.NotFound(err) {
				return nil
			}
			if err != nil {
				return create.Error(names.ODB, create.ErrActionCheckingDestroyed, tfodb.ResNameCloudVmCluster, rs.Primary.ID, err)
			}
			return create.Error(names.ODB, create.ErrActionCheckingDestroyed, tfodb.ResNameCloudVmCluster, rs.Primary.ID, errors.New("not destroyed"))
		}
		return nil
	}
}

func (cloudVmClusterResourceTest) testAccCheckCloudVmClusterExists(ctx context.Context, t *testing.T, name string, cloudvmcluster *odbtypes.CloudVmCluster) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return create.Error(names.ODB, create.ErrActionCheckingExistence, tfodb.ResNameCloudVmCluster, name, errors.New("not found"))
		}
		if rs.Primary.ID == "" {
			return create.Error(names.ODB, create.ErrActionCheckingExistence, tfodb.ResNameCloudVmCluster, name, errors.New("not set"))
		}
		conn := acctest.ProviderMeta(ctx, t).ODBClient(ctx)
		resp, err := tfodb.FindCloudVmClusterForResourceByID(ctx, conn, rs.Primary.ID)
		if err != nil {
			return create.Error(names.ODB, create.ErrActionCheckingExistence, tfodb.ResNameCloudVmCluster, rs.Primary.ID, err)
		}
		*cloudvmcluster = *resp
		return nil
	}
}

func (cloudVmClusterResourceTest) testAccPreCheck(ctx context.Context, t *testing.T) {
	conn := acctest.ProviderMeta(ctx, t).ODBClient(ctx)
	input := odb.ListCloudVmClustersInput{}
	_, err := conn.ListCloudVmClusters(ctx, &input)
	if acctest.PreCheckSkipError(err) {
		t.Skipf("skipping acceptance testing: %s", err)
	}
	if err != nil {
		t.Fatalf("unexpected PreCheck error: %s", err)
	}
}

func testAccCloudVmClusterConfig_useVariables(rName string) string {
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

resource "aws_odb_cloud_vm_cluster" "test" {
  display_name                    = %[1]q
  cloud_exadata_infrastructure_id = var.cloud_exadata_infrastructure_id
  cpu_core_count                  = 6
  gi_version                      = "23.0.0.0"
  hostname_prefix                 = "apollo12"
  ssh_public_keys                 = ["public-ssh-key"]
  odb_network_id                  = var.odb_network_id
  is_local_backup_enabled         = true
  is_sparse_diskgroup_enabled     = true
  license_model                   = "LICENSE_INCLUDED"
  data_storage_size_in_tbs        = 20.0
  db_servers                      = ["db-server-1", "db-server-2"]
  db_node_storage_size_in_gbs     = 120.0
  memory_size_in_gbs              = 60
  data_collection_options {
    is_diagnostics_events_enabled = false
    is_health_monitoring_enabled  = false
    is_incident_logs_enabled      = false
  }
}
`, rName)
}
func (cloudVmClusterResourceTest) testAccCloudVmClusterConfigBasic(t *testing.T, vmClusterDisplayName, sshKey string) (string, string) {
	exaInfraDisplayName := acctest.RandomWithPrefix(t, vmClusterTestEntity.exaInfraDisplayNamePrefix)
	odbNetDisplayName := acctest.RandomWithPrefix(t, vmClusterTestEntity.odbNetDisplayNamePrefix)
	exaInfra := vmClusterTestEntity.exaInfra(exaInfraDisplayName)
	odbNet := vmClusterTestEntity.oracleDBNetwork(odbNetDisplayName)
	vmcNoTag := fmt.Sprintf(`

%s

%s

data "aws_odb_db_servers" "test" {
  cloud_exadata_infrastructure_id = aws_odb_cloud_exadata_infrastructure.test.id
}

resource "aws_odb_cloud_vm_cluster" "test" {
  display_name                    = %[3]q
  cloud_exadata_infrastructure_id = aws_odb_cloud_exadata_infrastructure.test.id
  cpu_core_count                  = 16
  gi_version                      = "26.0.0.0"
  hostname_prefix                 = "apollo-12"
  ssh_public_keys                 = ["%[4]s"]
  odb_network_id                  = aws_odb_network.test.id
  is_local_backup_enabled         = true
  is_sparse_diskgroup_enabled     = true
  license_model                   = "LICENSE_INCLUDED"
  data_storage_size_in_tbs        = 20.0
  db_servers                      = [for db_server in data.aws_odb_db_servers.test.db_servers : db_server.id]
  db_node_storage_size_in_gbs     = 120.0
  memory_size_in_gbs              = 60
  data_collection_options {
    is_diagnostics_events_enabled = false
    is_health_monitoring_enabled  = false
    is_incident_logs_enabled      = false
  }

}
`, exaInfra, odbNet, vmClusterDisplayName, sshKey)

	vmcWithTag := fmt.Sprintf(`

%s

%s

data "aws_odb_db_servers" "test" {
  cloud_exadata_infrastructure_id = aws_odb_cloud_exadata_infrastructure.test.id
}

resource "aws_odb_cloud_vm_cluster" "test" {
  display_name                    = %[3]q
  cloud_exadata_infrastructure_id = aws_odb_cloud_exadata_infrastructure.test.id
  cpu_core_count                  = 16
  gi_version                      = "26.0.0.0"
  hostname_prefix                 = "apollo-12"
  ssh_public_keys                 = ["%[4]s"]
  odb_network_id                  = aws_odb_network.test.id
  is_local_backup_enabled         = true
  is_sparse_diskgroup_enabled     = true
  license_model                   = "LICENSE_INCLUDED"
  data_storage_size_in_tbs        = 20.0
  db_servers                      = [for db_server in data.aws_odb_db_servers.test.db_servers : db_server.id]
  db_node_storage_size_in_gbs     = 120.0
  memory_size_in_gbs              = 60
  data_collection_options {
    is_diagnostics_events_enabled = false
    is_health_monitoring_enabled  = false
    is_incident_logs_enabled      = false
  }
  tags = {
    "env" = "dev"
    "foo" = "bar"
  }

}
`, exaInfra, odbNet, vmClusterDisplayName, sshKey)
	return vmcNoTag, vmcWithTag
}

func (cloudVmClusterResourceTest) cloudVmClusterWithAllParameters(t *testing.T, vmClusterDisplayName, sshKey string) string {
	exaInfraDisplayName := acctest.RandomWithPrefix(t, vmClusterTestEntity.exaInfraDisplayNamePrefix)
	odbNetDisplayName := acctest.RandomWithPrefix(t, vmClusterTestEntity.odbNetDisplayNamePrefix)
	exaInfra := vmClusterTestEntity.exaInfra(exaInfraDisplayName)
	odbNet := vmClusterTestEntity.oracleDBNetwork(odbNetDisplayName)

	res := fmt.Sprintf(`

%s

%s


data "aws_odb_db_servers" "test" {
  cloud_exadata_infrastructure_id = aws_odb_cloud_exadata_infrastructure.test.id
}

resource "aws_odb_cloud_vm_cluster" "test" {
  display_name                    = %[3]q
  cloud_exadata_infrastructure_id = aws_odb_cloud_exadata_infrastructure.test.id
  cpu_core_count                  = 6
  gi_version                      = "23.0.0.0"
  hostname_prefix                 = "apollo12"
  ssh_public_keys                 = ["%[4]s"]
  odb_network_id                  = aws_odb_network.test.id
  is_local_backup_enabled         = true
  is_sparse_diskgroup_enabled     = true
  license_model                   = "LICENSE_INCLUDED"
  data_storage_size_in_tbs        = 20.0
  db_servers                      = [for db_server in data.aws_odb_db_servers.test.db_servers : db_server.id]
  db_node_storage_size_in_gbs     = 120.0
  memory_size_in_gbs              = 60
  cluster_name                    = "julia-13"
  timezone                        = "UTC"
  scan_listener_port_tcp          = 1521
  tags = {
    "env" = "dev"
  }
  data_collection_options {
    is_diagnostics_events_enabled = true
    is_health_monitoring_enabled  = true
    is_incident_logs_enabled      = true
  }
}
`, exaInfra, odbNet, vmClusterDisplayName, sshKey)
	return res
}

func (cloudVmClusterResourceTest) exaInfra(rName string) string {
	resource := fmt.Sprintf(`
resource "aws_odb_cloud_exadata_infrastructure" "test" {
  display_name         = %[1]q
  shape                = "Exadata.X9M"
  storage_count        = 3
  compute_count        = 2
  availability_zone_id = "use1-az6"
  maintenance_window {
    custom_action_timeout_in_mins    = 16
    is_custom_action_timeout_enabled = true
    patching_mode                    = "ROLLING"
    preference                       = "NO_PREFERENCE"
  }
}
`, rName)
	return resource
}

func (cloudVmClusterResourceTest) oracleDBNetwork(rName string) string {
	resource := fmt.Sprintf(`
resource "aws_odb_network" "test" {
  display_name         = %[1]q
  availability_zone_id = "use1-az6"
  client_subnet_cidr   = "10.2.0.0/24"
  backup_subnet_cidr   = "10.2.1.0/24"
  s3_access            = "DISABLED"
  zero_etl_access      = "DISABLED"
}
`, rName)
	return resource
}

func (cloudVmClusterResourceTest) cloudVmClusterReal(t *testing.T, vmClusterDisplayName, sshKey string) (string, string) {
	exaInfraDisplayName := acctest.RandomWithPrefix(t, "tf-real")
	odbNetDisplayName := acctest.RandomWithPrefix(t, vmClusterTestEntity.odbNetDisplayNamePrefix)
	exaInfra := vmClusterTestEntity.exaInfra(exaInfraDisplayName)
	odbNet := vmClusterTestEntity.oracleDBNetwork(odbNetDisplayName)
	vmClusterResourceNoTag := fmt.Sprintf(`

%s

%s

data "aws_odb_db_servers" "test" {
  cloud_exadata_infrastructure_id = aws_odb_cloud_exadata_infrastructure.test.id
}

resource "aws_odb_cloud_vm_cluster" "test" {
  display_name                    = %[3]q
  cloud_exadata_infrastructure_id = aws_odb_cloud_exadata_infrastructure.test.id
  cpu_core_count                  = 16
  gi_version                      = "23.0.0.0"
  hostname_prefix                 = "apollo12"
  ssh_public_keys                 = ["%[4]s"]
  odb_network_id                  = aws_odb_network.test.id
  is_local_backup_enabled         = true
  is_sparse_diskgroup_enabled     = true
  license_model                   = "LICENSE_INCLUDED"
  data_storage_size_in_tbs        = 20.0
  db_servers                      = [for db_server in data.aws_odb_db_servers.test.db_servers : db_server.id]
  db_node_storage_size_in_gbs     = 120.0
  memory_size_in_gbs              = 60
  data_collection_options {
    is_diagnostics_events_enabled = false
    is_health_monitoring_enabled  = false
    is_incident_logs_enabled      = false
  }

}
`, exaInfra, odbNet, vmClusterDisplayName, sshKey)

	vmClusterResourceWithTag := fmt.Sprintf(`

%s

%s

data "aws_odb_db_servers" "test" {
  cloud_exadata_infrastructure_id = aws_odb_cloud_exadata_infrastructure.test.id
}

resource "aws_odb_cloud_vm_cluster" "test" {
  display_name                    = %[3]q
  cloud_exadata_infrastructure_id = aws_odb_cloud_exadata_infrastructure.test.id
  cpu_core_count                  = 16
  gi_version                      = "23.0.0.0"
  hostname_prefix                 = "apollo12"
  ssh_public_keys                 = ["%[4]s"]
  odb_network_id                  = aws_odb_network.test.id
  is_local_backup_enabled         = true
  is_sparse_diskgroup_enabled     = true
  license_model                   = "LICENSE_INCLUDED"
  data_storage_size_in_tbs        = 20.0
  db_servers                      = [for db_server in data.aws_odb_db_servers.test.db_servers : db_server.id]
  db_node_storage_size_in_gbs     = 120.0
  memory_size_in_gbs              = 60
  data_collection_options {
    is_diagnostics_events_enabled = false
    is_health_monitoring_enabled  = false
    is_incident_logs_enabled      = false
  }
  tags = {
    "env" = "dev"
  }

}
`, exaInfra, odbNet, vmClusterDisplayName, sshKey)

	return vmClusterResourceNoTag, vmClusterResourceWithTag
}

func (cloudVmClusterResourceTest) cloudVmClusterByARN(t *testing.T, vmClusterDisplayName, sshKey string) (string, string) {
	exaInfraDisplayName := acctest.RandomWithPrefix(t, "Ofake-exa")
	odbNetDisplayName := acctest.RandomWithPrefix(t, vmClusterTestEntity.odbNetDisplayNamePrefix)
	exaInfra := vmClusterTestEntity.exaInfra(exaInfraDisplayName)
	odbNet := vmClusterTestEntity.oracleDBNetwork(odbNetDisplayName)
	vmClusterResourceNoTag := fmt.Sprintf(`




%s

%s



data "aws_odb_db_servers" "test" {
  cloud_exadata_infrastructure_id = aws_odb_cloud_exadata_infrastructure.test.arn
}

resource "aws_odb_cloud_vm_cluster" "test" {
  display_name                     = %[3]q
  cloud_exadata_infrastructure_arn = aws_odb_cloud_exadata_infrastructure.test.arn
  cpu_core_count                   = 16
  gi_version                       = "26.0.0.0"
  hostname_prefix                  = "apollo12"
  ssh_public_keys                  = ["%[4]s"]
  odb_network_arn                  = aws_odb_network.test.arn
  is_local_backup_enabled          = true
  is_sparse_diskgroup_enabled      = true
  license_model                    = "LICENSE_INCLUDED"
  data_storage_size_in_tbs         = 20.0
  db_servers                       = [for db_server in data.aws_odb_db_servers.test.db_servers : db_server.id]
  db_node_storage_size_in_gbs      = 120.0
  memory_size_in_gbs               = 60
  data_collection_options {
    is_diagnostics_events_enabled = false
    is_health_monitoring_enabled  = false
    is_incident_logs_enabled      = false
  }

}
`, exaInfra, odbNet, vmClusterDisplayName, sshKey)

	vmClusterResourceWithTag := fmt.Sprintf(`


%s

%s




data "aws_odb_db_servers" "test" {
  cloud_exadata_infrastructure_id = aws_odb_cloud_exadata_infrastructure.test.arn
}

resource "aws_odb_cloud_vm_cluster" "test" {
  display_name                     = %[3]q
  cloud_exadata_infrastructure_arn = aws_odb_cloud_exadata_infrastructure.test.arn
  cpu_core_count                   = 16
  gi_version                       = "26.0.0.0"
  hostname_prefix                  = "apollo12"
  ssh_public_keys                  = ["%[4]s"]
  odb_network_arn                  = aws_odb_network.test.arn
  is_local_backup_enabled          = true
  is_sparse_diskgroup_enabled      = true
  license_model                    = "LICENSE_INCLUDED"
  data_storage_size_in_tbs         = 20.0
  db_servers                       = [for db_server in data.aws_odb_db_servers.test.db_servers : db_server.id]
  db_node_storage_size_in_gbs      = 120.0
  memory_size_in_gbs               = 60
  data_collection_options {
    is_diagnostics_events_enabled = false
    is_health_monitoring_enabled  = false
    is_incident_logs_enabled      = false
  }
  tags = {
    "env" = "dev"
  }

}
`, exaInfra, odbNet, vmClusterDisplayName, sshKey)

	return vmClusterResourceNoTag, vmClusterResourceWithTag
}

func (cloudVmClusterResourceTest) cloudVmClusterConfigWithGiVersionTag(t *testing.T, vmClusterDisplayName, sshKey string) string {
	exaInfraDisplayName := acctest.RandomWithPrefix(t, vmClusterTestEntity.exaInfraDisplayNamePrefix)
	odbNetDisplayName := acctest.RandomWithPrefix(t, vmClusterTestEntity.odbNetDisplayNamePrefix)
	exaInfra := vmClusterTestEntity.exaInfra(exaInfraDisplayName)
	odbNet := vmClusterTestEntity.oracleDBNetwork(odbNetDisplayName)
	vmcWithGiVersionTag := fmt.Sprintf(`


%s

%s



data "aws_odb_db_servers" "test" {
  cloud_exadata_infrastructure_id = aws_odb_cloud_exadata_infrastructure.test.id
}

resource "aws_odb_cloud_vm_cluster" "test" {
  display_name                    = %[3]q
  cloud_exadata_infrastructure_id = aws_odb_cloud_exadata_infrastructure.test.id
  cpu_core_count                  = 16
  gi_version                      = "23.0.0.0"
  hostname_prefix                 = "apollo-12"
  ssh_public_keys                 = ["%[4]s"]
  odb_network_id                  = aws_odb_network.test.id
  is_local_backup_enabled         = true
  is_sparse_diskgroup_enabled     = true
  license_model                   = "LICENSE_INCLUDED"
  data_storage_size_in_tbs        = 20.0
  db_servers                      = [for db_server in data.aws_odb_db_servers.test.db_servers : db_server.id]
  db_node_storage_size_in_gbs     = 120.0
  memory_size_in_gbs              = 60
  data_collection_options {
    is_diagnostics_events_enabled = false
    is_health_monitoring_enabled  = false
    is_incident_logs_enabled      = false
  }
  tags = {
    "odb:input_gi_version" = "23.0.0.0"
    "foo"                  = "bar"
  }

}
`, exaInfra, odbNet, vmClusterDisplayName, sshKey)

	return vmcWithGiVersionTag
}

/*
To ensure fallback works as expected, an additional acceptance tests which creates the cluster with a previous version
that does not have the GI version tag, then upgrade to the latest version.
We are using an ExternalProviders block to pin to a previous version of the provider for the first test step.
*/
func TestAccODBCloudVmCluster_previousProviderVersion(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}
	var cloudvmcluster1 odbtypes.CloudVmCluster
	var cloudvmcluster2 odbtypes.CloudVmCluster
	var cloudvmcluster3 odbtypes.CloudVmCluster
	vmcDisplayName := acctest.RandomWithPrefix(t, vmClusterTestEntity.vmClusterDisplayNamePrefix)
	resourceName := "aws_odb_cloud_vm_cluster.test"

	publicKey, _, err := sdkacctest.RandSSHKeyPair(acctest.DefaultEmailAddress)
	if err != nil {
		t.Fatal(err)
		return
	}

	vmcWithoutGiVersionTag, vmcWithGiVersionTag := vmClusterTestEntity.cloudVmClusterConfigWithOlderTfProviderAndUpgradeToLatest(t, vmcDisplayName, publicKey)
	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			vmClusterTestEntity.testAccPreCheck(ctx, t)
		},
		ErrorCheck:   acctest.ErrorCheck(t, names.ODBServiceID),
		CheckDestroy: vmClusterTestEntity.testAccCheckCloudVmClusterDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ExternalProviders: map[string]resource.ExternalProvider{
					"aws": {
						Source:            "hashicorp/aws",
						VersionConstraint: "6.43.0",
					},
				},
				Config: vmcWithoutGiVersionTag,
				Check: resource.ComposeAggregateTestCheckFunc(
					vmClusterTestEntity.testAccCheckCloudVmClusterExists(ctx, t, resourceName, &cloudvmcluster1),
					resource.TestCheckResourceAttrSet(resourceName, names.AttrID),
					resource.TestCheckResourceAttr(resourceName, "tags.foo", "bar"),
				),
			},
			{
				ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
				Config:                   vmcWithoutGiVersionTag,
				Check: resource.ComposeAggregateTestCheckFunc(
					vmClusterTestEntity.testAccCheckCloudVmClusterExists(ctx, t, resourceName, &cloudvmcluster2),
					resource.TestCheckResourceAttrSet(resourceName, names.AttrID),
					resource.ComposeTestCheckFunc(func(state *terraform.State) error {
						if strings.Compare(*(cloudvmcluster1.CloudVmClusterId), *(cloudvmcluster2.CloudVmClusterId)) != 0 {
							return errors.New("Should  not create a new cloud vm cluster")
						}
						return nil
					}),
				),
			},
			{
				ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
				Config:                   vmcWithGiVersionTag,
				Check: resource.ComposeAggregateTestCheckFunc(
					vmClusterTestEntity.testAccCheckCloudVmClusterExists(ctx, t, resourceName, &cloudvmcluster3),
					resource.TestCheckResourceAttrSet(resourceName, names.AttrID),
					resource.TestCheckResourceAttr(resourceName, "tags.foo", "bar"),
					resource.TestCheckResourceAttr(resourceName, "tags.odb:input_gi_version", "26.0.0.0"),
					resource.ComposeTestCheckFunc(func(state *terraform.State) error {
						if strings.Compare(*(cloudvmcluster1.CloudVmClusterId), *(cloudvmcluster3.CloudVmClusterId)) != 0 {
							return errors.New("Should  not create a new cloud vm cluster")
						}
						return nil
					}),
				),
			},
		},
	})
}

func (cloudVmClusterResourceTest) cloudVmClusterConfigWithOlderTfProviderAndUpgradeToLatest(t *testing.T, vmClusterDisplayName, sshKey string) (string, string) {
	exaInfraDisplayName := acctest.RandomWithPrefix(t, vmClusterTestEntity.exaInfraDisplayNamePrefix)
	odbNetDisplayName := acctest.RandomWithPrefix(t, vmClusterTestEntity.odbNetDisplayNamePrefix)
	exaInfra := vmClusterTestEntity.exaInfra(exaInfraDisplayName)
	odbNet := vmClusterTestEntity.oracleDBNetwork(odbNetDisplayName)
	vmcWithoutGiVersionTag := fmt.Sprintf(`


%s

%s



data "aws_odb_db_servers" "test" {
  cloud_exadata_infrastructure_id = aws_odb_cloud_exadata_infrastructure.test.id
}

resource "aws_odb_cloud_vm_cluster" "test" {
  display_name                    = %[3]q
  cloud_exadata_infrastructure_id = aws_odb_cloud_exadata_infrastructure.test.id
  cpu_core_count                  = 16
  gi_version                      = "26.0.0.0"
  hostname_prefix                 = "apollo-12"
  ssh_public_keys                 = ["%[4]s"]
  odb_network_id                  = aws_odb_network.test.id
  is_local_backup_enabled         = true
  is_sparse_diskgroup_enabled     = true
  license_model                   = "LICENSE_INCLUDED"
  data_storage_size_in_tbs        = 20.0
  db_servers                      = [for db_server in data.aws_odb_db_servers.test.db_servers : db_server.id]
  db_node_storage_size_in_gbs     = 120.0
  memory_size_in_gbs              = 60
  data_collection_options {
    is_diagnostics_events_enabled = false
    is_health_monitoring_enabled  = false
    is_incident_logs_enabled      = false
  }
  tags = {
    "foo" = "bar"
  }

}
`, exaInfra, odbNet, vmClusterDisplayName, sshKey)

	vmcWithGiVersionTag := fmt.Sprintf(`


%s

%s



data "aws_odb_db_servers" "test" {
  cloud_exadata_infrastructure_id = aws_odb_cloud_exadata_infrastructure.test.id
}

resource "aws_odb_cloud_vm_cluster" "test" {
  display_name                    = %[3]q
  cloud_exadata_infrastructure_id = aws_odb_cloud_exadata_infrastructure.test.id
  cpu_core_count                  = 16
  gi_version                      = "26.0.0.0"
  hostname_prefix                 = "apollo-12"
  ssh_public_keys                 = ["%[4]s"]
  odb_network_id                  = aws_odb_network.test.id
  is_local_backup_enabled         = true
  is_sparse_diskgroup_enabled     = true
  license_model                   = "LICENSE_INCLUDED"
  data_storage_size_in_tbs        = 20.0
  db_servers                      = [for db_server in data.aws_odb_db_servers.test.db_servers : db_server.id]
  db_node_storage_size_in_gbs     = 120.0
  memory_size_in_gbs              = 60
  data_collection_options {
    is_diagnostics_events_enabled = false
    is_health_monitoring_enabled  = false
    is_incident_logs_enabled      = false
  }
  tags = {
    "odb:input_gi_version" = "26.0.0.0"
    "foo"                  = "bar"
  }

}
`, exaInfra, odbNet, vmClusterDisplayName, sshKey)

	return vmcWithoutGiVersionTag, vmcWithGiVersionTag
}

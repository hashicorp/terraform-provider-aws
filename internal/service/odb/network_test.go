// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package odb_test

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/odb"
	odbtypes "github.com/aws/aws-sdk-go-v2/service/odb/types"
	"github.com/hashicorp/aws-sdk-go-base/v2/endpoints"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/internal/create"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfodb "github.com/hashicorp/terraform-provider-aws/internal/service/odb"
	"github.com/hashicorp/terraform-provider-aws/names"
)

type oracleDBNetworkResourceTest struct {
	displayNamePrefix string
}

var oracleDBNetworkResourceTestEntity = oracleDBNetworkResourceTest{
	displayNamePrefix: "tf-ora-net",
}

// Basic test with bare minimum input
func TestAccODBNetworkResource_basic(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}
	importStateVerifyIgnore := []string{
		"delete_associated_resources",
	}
	var network odbtypes.OdbNetwork
	rName := acctest.RandomWithPrefix(t, oracleDBNetworkResourceTestEntity.displayNamePrefix)
	resourceName := "aws_odb_network.test"
	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			oracleDBNetworkResourceTestEntity.testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ODBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             oracleDBNetworkResourceTestEntity.testAccCheckNetworkDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: oracleDBNetworkResourceTestEntity.basicNetwork(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					oracleDBNetworkResourceTestEntity.testAccCheckNetworkExists(ctx, t, resourceName, &network),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: importStateVerifyIgnore,
			},
		},
	})
}

func TestAccODBNetworkResource_withAllParams(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}
	importStateVerifyIgnore := []string{
		"delete_associated_resources",
	}
	var network1 odbtypes.OdbNetwork
	rName := acctest.RandomWithPrefix(t, oracleDBNetworkResourceTestEntity.displayNamePrefix)
	resourceName := "aws_odb_network.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			oracleDBNetworkResourceTestEntity.testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ODBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             oracleDBNetworkResourceTestEntity.testAccCheckNetworkDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: oracleDBNetworkResourceTestEntity.networkWithAllParams(rName, "julia.com", endpoints.UsWest2RegionID),
				Check: resource.ComposeAggregateTestCheckFunc(
					oracleDBNetworkResourceTestEntity.testAccCheckNetworkExists(ctx, t, resourceName, &network1),
					resource.TestCheckResourceAttr(
						resourceName,
						"cross_region_s3_restore_sources_access.#",
						"1",
					),
					resource.TestCheckTypeSetElemAttr(
						resourceName,
						"cross_region_s3_restore_sources_access.*",
						endpoints.UsWest2RegionID,
					),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: importStateVerifyIgnore,
			},
		},
	})
}

func TestAccODBNetworkResource_ec2PlacementGroupIDs(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}
	importStateVerifyIgnore := []string{
		"delete_associated_resources",
	}
	var network odbtypes.OdbNetwork
	rName := acctest.RandomWithPrefix(t, oracleDBNetworkResourceTestEntity.displayNamePrefix)
	resourceName := "aws_odb_network.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			oracleDBNetworkResourceTestEntity.testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ODBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             oracleDBNetworkResourceTestEntity.testAccCheckNetworkDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: oracleDBNetworkResourceTestEntity.basicNetworkFroEC2PlacementGroup(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					oracleDBNetworkResourceTestEntity.testAccCheckNetworkExists(ctx, t, resourceName, &network),
					resource.TestCheckResourceAttrWith(resourceName, "ec2_placement_group_ids.#", func(value string) error {
						count, err := strconv.Atoi(value)
						if err != nil {
							return fmt.Errorf("parsing ec2_placement_group_ids count: %w", err)
						}
						if count <= 0 {
							return fmt.Errorf("expected ec2_placement_group_ids to be non-empty, got %d", count)
						}
						return nil
					}),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: importStateVerifyIgnore,
			},
		},
	})
}

func TestAccODBNetworkResource_updateManagedService(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}
	importStateVerifyIgnore := []string{
		"delete_associated_resources",
	}
	var network1, network2 odbtypes.OdbNetwork
	rName := acctest.RandomWithPrefix(t, oracleDBNetworkResourceTestEntity.displayNamePrefix)
	resourceName := "aws_odb_network.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			oracleDBNetworkResourceTestEntity.testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ODBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             oracleDBNetworkResourceTestEntity.testAccCheckNetworkDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: oracleDBNetworkResourceTestEntity.basicNetwork(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					oracleDBNetworkResourceTestEntity.testAccCheckNetworkExists(ctx, t, resourceName, &network1),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: importStateVerifyIgnore,
			},
			{
				Config: oracleDBNetworkResourceTestEntity.basicNetworkWithActiveManagedService(rName, endpoints.UsWest2RegionID),
				Check: resource.ComposeAggregateTestCheckFunc(
					oracleDBNetworkResourceTestEntity.testAccCheckNetworkExists(ctx, t, resourceName, &network2),
					resource.ComposeTestCheckFunc(func(state *terraform.State) error {
						if strings.Compare(*(network1.OdbNetworkId), *(network2.OdbNetworkId)) != 0 {
							return errors.New("should not  create a new cloud odb network")
						}
						return nil
					}),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: importStateVerifyIgnore,
			},
		},
	})
}

func TestAccODBNetworkResource_disableManagedService(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}
	importStateVerifyIgnore := []string{
		"delete_associated_resources",
	}
	var network1, network2 odbtypes.OdbNetwork
	rName := acctest.RandomWithPrefix(t, oracleDBNetworkResourceTestEntity.displayNamePrefix)
	resourceName := "aws_odb_network.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			oracleDBNetworkResourceTestEntity.testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ODBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             oracleDBNetworkResourceTestEntity.testAccCheckNetworkDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: oracleDBNetworkResourceTestEntity.basicNetworkWithActiveManagedService(rName, endpoints.UsWest2RegionID),
				Check: resource.ComposeAggregateTestCheckFunc(
					oracleDBNetworkResourceTestEntity.testAccCheckNetworkExists(ctx, t, resourceName, &network1),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: importStateVerifyIgnore,
			},
			{
				Config: oracleDBNetworkResourceTestEntity.basicNetwork(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					oracleDBNetworkResourceTestEntity.testAccCheckNetworkExists(ctx, t, resourceName, &network2),
					resource.ComposeTestCheckFunc(func(state *terraform.State) error {
						if strings.Compare(*(network1.OdbNetworkId), *(network2.OdbNetworkId)) != 0 {
							return errors.New("should not  create a new cloud odb network")
						}
						return nil
					}),
					resource.TestCheckResourceAttr(
						resourceName,
						"cross_region_s3_restore_sources_access.#",
						"0",
					),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: importStateVerifyIgnore,
			},
		},
	})
}

func TestAccODBNetworkResource_updateTags(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}
	importStateVerifyIgnore := []string{
		"delete_associated_resources",
	}
	var network1, network2 odbtypes.OdbNetwork
	rName := acctest.RandomWithPrefix(t, oracleDBNetworkResourceTestEntity.displayNamePrefix)
	resourceName := "aws_odb_network.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			oracleDBNetworkResourceTestEntity.testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ODBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             oracleDBNetworkResourceTestEntity.testAccCheckNetworkDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: oracleDBNetworkResourceTestEntity.basicNetwork(rName),

				Check: resource.ComposeAggregateTestCheckFunc(
					oracleDBNetworkResourceTestEntity.testAccCheckNetworkExists(ctx, t, resourceName, &network1),
				),
			},
			{
				Config: oracleDBNetworkResourceTestEntity.updateNetworkTags(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					oracleDBNetworkResourceTestEntity.testAccCheckNetworkExists(ctx, t, resourceName, &network2),
					resource.ComposeTestCheckFunc(func(state *terraform.State) error {
						if strings.Compare(*(network1.OdbNetworkId), *(network2.OdbNetworkId)) != 0 {
							return errors.New("should not  create a new cloud odb network")
						}
						return nil
					}),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "1"),
					resource.TestCheckResourceAttr(resourceName, "tags.env", "dev"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: importStateVerifyIgnore,
			},
		},
	})
}

func TestAccODBNetworkResource_updateWithoutStsAccess(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var network1, network2 odbtypes.OdbNetwork
	rName := acctest.RandomWithPrefix(t, oracleDBNetworkResourceTestEntity.displayNamePrefix)
	resourceName := "aws_odb_network.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			oracleDBNetworkResourceTestEntity.testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ODBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             oracleDBNetworkResourceTestEntity.testAccCheckNetworkDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: oracleDBNetworkResourceTestEntity.networkWithoutStsAccess(rName, false),
				Check: resource.ComposeAggregateTestCheckFunc(
					oracleDBNetworkResourceTestEntity.testAccCheckNetworkExists(ctx, t, resourceName, &network1),
					resource.TestCheckResourceAttrSet(resourceName, "sts_access"),
				),
			},
			{
				Config: oracleDBNetworkResourceTestEntity.networkWithoutStsAccess(rName, true),
				Check: resource.ComposeAggregateTestCheckFunc(
					oracleDBNetworkResourceTestEntity.testAccCheckNetworkExists(ctx, t, resourceName, &network2),
					func(s *terraform.State) error {
						if *network1.OdbNetworkId != *network2.OdbNetworkId {
							return errors.New("ODB network was recreated")
						}
						if network1.ManagedServices.StsAccess.Status != network2.ManagedServices.StsAccess.Status {
							return errors.New("STS access status changed unexpectedly")
						}
						return nil
					},
					resource.TestCheckResourceAttrSet(resourceName, "sts_access"),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "1"),
					resource.TestCheckResourceAttr(resourceName, "tags.env", "dev"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_associated_resources"},
			},
		},
	})
}

func TestAccODBNetworkResource_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var network odbtypes.OdbNetwork
	rName := acctest.RandomWithPrefix(t, oracleDBNetworkResourceTestEntity.displayNamePrefix)
	resourceName := "aws_odb_network.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			oracleDBNetworkResourceTestEntity.testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ODBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             oracleDBNetworkResourceTestEntity.testAccCheckNetworkDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: oracleDBNetworkResourceTestEntity.basicNetwork(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					oracleDBNetworkResourceTestEntity.testAccCheckNetworkExists(ctx, t, resourceName, &network),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfodb.OracleDBNetwork, resourceName),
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

func TestAccODBNetworkResource_updateDeleteAssociatedResource(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}
	importStateVerifyIgnore := []string{
		"delete_associated_resources",
	}
	var network1, network2 odbtypes.OdbNetwork
	rName := acctest.RandomWithPrefix(t, oracleDBNetworkResourceTestEntity.displayNamePrefix)
	resourceName := "aws_odb_network.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			oracleDBNetworkResourceTestEntity.testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ODBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             oracleDBNetworkResourceTestEntity.testAccCheckNetworkDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: oracleDBNetworkResourceTestEntity.basicNetworkWithWithDeleteAssociatedResourceFalse(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					oracleDBNetworkResourceTestEntity.testAccCheckNetworkExists(ctx, t, resourceName, &network1),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: importStateVerifyIgnore,
			},
			{
				Config: oracleDBNetworkResourceTestEntity.basicNetwork(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					oracleDBNetworkResourceTestEntity.testAccCheckNetworkExists(ctx, t, resourceName, &network2),
					resource.ComposeTestCheckFunc(func(state *terraform.State) error {
						if strings.Compare(*(network1.OdbNetworkId), *(network2.OdbNetworkId)) != 0 {
							return errors.New("should not  create a new cloud odb network")
						}
						return nil
					}),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: importStateVerifyIgnore,
			},
		},
	})
}

func TestAccODBNetworkResource_updateCrossRegionRestore(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}
	importStateVerifyIgnore := []string{
		"delete_associated_resources",
	}
	var network1, network2 odbtypes.OdbNetwork
	rName := acctest.RandomWithPrefix(t, oracleDBNetworkResourceTestEntity.displayNamePrefix)
	resourceName := "aws_odb_network.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			oracleDBNetworkResourceTestEntity.testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ODBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             oracleDBNetworkResourceTestEntity.testAccCheckNetworkDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: oracleDBNetworkResourceTestEntity.basicNetworkWithActiveManagedService(rName, endpoints.UsWest2RegionID),
				Check: resource.ComposeAggregateTestCheckFunc(
					oracleDBNetworkResourceTestEntity.testAccCheckNetworkExists(ctx, t, resourceName, &network1),
					resource.TestCheckResourceAttr(
						resourceName,
						"cross_region_s3_restore_sources_access.#",
						"1",
					),
					resource.TestCheckTypeSetElemAttr(
						resourceName,
						"cross_region_s3_restore_sources_access.*",
						endpoints.UsWest2RegionID,
					),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: importStateVerifyIgnore,
			},
			{
				Config: oracleDBNetworkResourceTestEntity.updateNetworkCrossRegionRestore(rName, endpoints.UsEast2RegionID),
				Check: resource.ComposeAggregateTestCheckFunc(
					oracleDBNetworkResourceTestEntity.testAccCheckNetworkExists(ctx, t, resourceName, &network2),
					resource.ComposeTestCheckFunc(func(state *terraform.State) error {
						if *(network1.OdbNetworkId) != *(network2.OdbNetworkId) {
							return errors.New("should not create a new cloud odb network")
						}
						return nil
					}),
					resource.TestCheckResourceAttr(
						resourceName,
						"cross_region_s3_restore_sources_access.#",
						"1",
					),
					resource.TestCheckTypeSetElemAttr(
						resourceName,
						"cross_region_s3_restore_sources_access.*",
						endpoints.UsEast2RegionID,
					),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: importStateVerifyIgnore,
			},
		},
	})
}

func (oracleDBNetworkResourceTest) testAccCheckNetworkDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).ODBClient(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_odb_network" {
				continue
			}
			_, err := tfodb.FindOracleDBNetworkResourceByID(ctx, conn, rs.Primary.ID)
			if retry.NotFound(err) {
				return nil
			}
			if err != nil {
				return create.Error(names.ODB, create.ErrActionCheckingDestroyed, tfodb.ResNameNetwork, rs.Primary.ID, err)
			}

			return create.Error(names.ODB, create.ErrActionCheckingDestroyed, tfodb.ResNameNetwork, rs.Primary.ID, errors.New("not destroyed"))
		}

		return nil
	}
}

func (oracleDBNetworkResourceTest) testAccCheckNetworkExists(ctx context.Context, t *testing.T, name string, network *odbtypes.OdbNetwork) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return create.Error(names.ODB, create.ErrActionCheckingExistence, tfodb.ResNameNetwork, name, errors.New("not found"))
		}

		if rs.Primary.ID == "" {
			return create.Error(names.ODB, create.ErrActionCheckingExistence, tfodb.ResNameNetwork, name, errors.New("not set"))
		}

		conn := acctest.ProviderMeta(ctx, t).ODBClient(ctx)

		resp, err := tfodb.FindOracleDBNetworkResourceByID(ctx, conn, rs.Primary.ID)
		if err != nil {
			return create.Error(names.ODB, create.ErrActionCheckingExistence, tfodb.ResNameNetwork, rs.Primary.ID, err)
		}

		*network = *resp

		return nil
	}
}

func (oracleDBNetworkResourceTest) testAccPreCheck(ctx context.Context, t *testing.T) {
	conn := acctest.ProviderMeta(ctx, t).ODBClient(ctx)
	input := odb.ListOdbNetworksInput{}
	_, err := conn.ListOdbNetworks(ctx, &input)
	if acctest.PreCheckSkipError(err) {
		t.Skipf("skipping acceptance testing: %s", err)
	}
	if err != nil {
		t.Fatalf("unexpected PreCheck error: %s", err)
	}
}

func (oracleDBNetworkResourceTest) basicNetwork(rName string) string {
	networkRes := fmt.Sprintf(`








resource "aws_odb_network" "test" {
  display_name                           = %[1]q
  availability_zone_id                   = "use1-az6"
  client_subnet_cidr                     = "10.2.0.0/24"
  backup_subnet_cidr                     = "10.2.1.0/24"
  s3_access                              = "DISABLED"
  zero_etl_access                        = "DISABLED"
  sts_access                             = "DISABLED"
  kms_access                             = "DISABLED"
  cross_region_s3_restore_sources_access = []
  delete_associated_resources            = true
}

`, rName)
	return networkRes
}

func (oracleDBNetworkResourceTest) basicNetworkFroEC2PlacementGroup(rName string) string {
	networkRes := fmt.Sprintf(`

resource "aws_odb_network" "test" {
  display_name                = %[1]q
  availability_zone_id        = "aps2-az3"
  client_subnet_cidr          = "10.2.0.0/24"
  backup_subnet_cidr          = "10.2.1.0/24"
  s3_access                   = "DISABLED"
  zero_etl_access             = "DISABLED"
  sts_access                  = "DISABLED"
  kms_access                  = "DISABLED"
  delete_associated_resources = true
}




`, rName)
	return networkRes
}

func (oracleDBNetworkResourceTest) basicNetworkWithWithDeleteAssociatedResourceFalse(rName string) string {
	networkRes := fmt.Sprintf(`
















resource "aws_odb_network" "test" {
  display_name         = %[1]q
  availability_zone_id = "use1-az6"
  client_subnet_cidr   = "10.2.0.0/24"
  backup_subnet_cidr   = "10.2.1.0/24"
  s3_access            = "DISABLED"
  zero_etl_access      = "DISABLED"
  sts_access           = "DISABLED"
  kms_access           = "DISABLED"
}








`, rName)
	return networkRes
}

func (oracleDBNetworkResourceTest) basicNetworkWithActiveManagedService(rName, rRegion string) string {
	networkRes := fmt.Sprintf(`








resource "aws_odb_network" "test" {
  display_name                           = %[1]q
  availability_zone_id                   = "use1-az6"
  client_subnet_cidr                     = "10.2.0.0/24"
  backup_subnet_cidr                     = "10.2.1.0/24"
  s3_access                              = "ENABLED"
  zero_etl_access                        = "ENABLED"
  sts_access                             = "ENABLED"
  kms_access                             = "ENABLED"
  cross_region_s3_restore_sources_access = [%[2]q]
  delete_associated_resources            = true
}




`, rName, rRegion)
	return networkRes
}

func (oracleDBNetworkResourceTest) networkWithAllParams(rName, customDomainName, rRegion string) string {
	networkRes := fmt.Sprintf(`








resource "aws_odb_network" "test" {
  display_name                           = %[1]q
  availability_zone_id                   = "use1-az6"
  client_subnet_cidr                     = "10.2.0.0/24"
  backup_subnet_cidr                     = "10.2.1.0/24"
  s3_access                              = "DISABLED"
  zero_etl_access                        = "DISABLED"
  sts_access                             = "DISABLED"
  kms_access                             = "DISABLED"
  cross_region_s3_restore_sources_access = [%[3]q]
  custom_domain_name                     = %[2]q
  delete_associated_resources            = true
}




`, rName, customDomainName, rRegion)
	return networkRes
}

func (oracleDBNetworkResourceTest) updateNetworkTags(rName string) string {
	networkRes := fmt.Sprintf(`








resource "aws_odb_network" "test" {
  display_name                           = %[1]q
  availability_zone_id                   = "use1-az6"
  client_subnet_cidr                     = "10.2.0.0/24"
  backup_subnet_cidr                     = "10.2.1.0/24"
  s3_access                              = "DISABLED"
  zero_etl_access                        = "DISABLED"
  sts_access                             = "DISABLED"
  kms_access                             = "DISABLED"
  cross_region_s3_restore_sources_access = []
  delete_associated_resources            = true
  tags = {
    "env" = "dev"
  }
}
`, rName)
	return networkRes
}

func (oracleDBNetworkResourceTest) networkWithoutStsAccess(rName string, withTags bool) string {
	tags := ""
	if withTags {
		tags = `
  tags = {
    "env" = "dev"
  }
`
	}

	return fmt.Sprintf(`
resource "aws_odb_network" "test" {
  display_name                           = %[1]q
  availability_zone_id                   = "use1-az6"
  client_subnet_cidr                     = "10.2.0.0/24"
  backup_subnet_cidr                     = "10.2.1.0/24"
  s3_access                              = "DISABLED"
  zero_etl_access                        = "DISABLED"
  kms_access                             = "DISABLED"
  cross_region_s3_restore_sources_access = []
  delete_associated_resources            = true
  %[2]s
}
`, rName, tags)
}

func (oracleDBNetworkResourceTest) updateNetworkCrossRegionRestore(rName, rRegion string) string {
	networkRes := fmt.Sprintf(`








resource "aws_odb_network" "test" {
  display_name                           = %[1]q
  availability_zone_id                   = "use1-az6"
  client_subnet_cidr                     = "10.2.0.0/24"
  backup_subnet_cidr                     = "10.2.1.0/24"
  s3_access                              = "ENABLED"
  zero_etl_access                        = "ENABLED"
  sts_access                             = "ENABLED"
  kms_access                             = "ENABLED"
  cross_region_s3_restore_sources_access = [%[2]q]
  delete_associated_resources            = true
}

`, rName, rRegion)
	return networkRes
}

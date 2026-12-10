// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ec2_test

import (
	"fmt"
	"os"
	"testing"

	awstypes "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// This test needs an instance type that supports secondary network interfaces on a
// `virtual-edge` secondary network and at least 16 ENA queues per secondary interface.
// Set TF_AWS_EC2_SECONDARY_NETWORK_INTERFACE_ENABLED and
// TF_AWS_EC2_SECONDARY_NETWORK_INTERFACE_INSTANCE_TYPE to run it.
// TF_AWS_EC2_SECONDARY_NETWORK_INTERFACE_HOST_ID places the instance on a Dedicated Host,
// and TF_ACC_SECONDARY_NETWORK_AZ_ID selects the Availability Zone ID (default use1-az6).
func TestAccEC2Instance_SecondaryNetworkInterface_vlanModeENAQueueCount(t *testing.T) {
	ctx := acctest.Context(t)
	acctest.SkipIfEnvVarNotSet(t, "TF_AWS_EC2_SECONDARY_NETWORK_INTERFACE_ENABLED")
	instanceType := acctest.SkipIfEnvVarNotSet(t, "TF_AWS_EC2_SECONDARY_NETWORK_INTERFACE_INSTANCE_TYPE")

	zoneID := os.Getenv("TF_ACC_SECONDARY_NETWORK_AZ_ID")
	if zoneID == "" {
		zoneID = "use1-az6"
	}
	hostID := os.Getenv("TF_AWS_EC2_SECONDARY_NETWORK_INTERFACE_HOST_ID")

	var instance awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckSecondaryNetworkInterface(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_secondaryNetworkInterface_vlanModeENAQueueCount(rName, instanceType, zoneID, hostID, "null"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &instance),
					resource.TestCheckResourceAttr(resourceName, "secondary_network_interface.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "secondary_network_interface.*", map[string]string{
						"ena_queue_count":    "16",
						"network_card_index": "1",
						"vlan_mode":          "access",
					}),
				),
			},
		},
	})
}

// Needs the same environment as the test above.
func TestAccEC2Instance_SecondaryNetworkInterface_privateIPAddresses(t *testing.T) {
	ctx := acctest.Context(t)
	acctest.SkipIfEnvVarNotSet(t, "TF_AWS_EC2_SECONDARY_NETWORK_INTERFACE_ENABLED")
	instanceType := acctest.SkipIfEnvVarNotSet(t, "TF_AWS_EC2_SECONDARY_NETWORK_INTERFACE_INSTANCE_TYPE")

	zoneID := os.Getenv("TF_ACC_SECONDARY_NETWORK_AZ_ID")
	if zoneID == "" {
		zoneID = "use1-az6"
	}
	hostID := os.Getenv("TF_AWS_EC2_SECONDARY_NETWORK_INTERFACE_HOST_ID")

	var instance awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckSecondaryNetworkInterface(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_secondaryNetworkInterface_vlanModeENAQueueCount(rName, instanceType, zoneID, hostID, `["10.0.0.5"]`),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &instance),
					resource.TestCheckResourceAttr(resourceName, "secondary_network_interface.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "secondary_network_interface.*", map[string]string{
						"private_ip_addresses.#": "1",
						"private_ip_addresses.0": "10.0.0.5",
					}),
				),
			},
		},
	})
}

// privateIPAddresses is an HCL value: "null" or a list of addresses.
func testAccInstanceConfig_secondaryNetworkInterface_vlanModeENAQueueCount(rName, instanceType, zoneID, hostID, privateIPAddresses string) string {
	tenancy, host := "null", "null"
	if hostID != "" {
		tenancy, host = `"host"`, fmt.Sprintf("%q", hostID)
	}

	return acctest.ConfigCompose(
		testAccLatestAmazonLinux2023AMIConfig(),
		fmt.Sprintf(`
resource "aws_vpc" "test" {
  cidr_block = "10.1.0.0/16"

  tags = {
    Name = %[1]q
  }
}

resource "aws_subnet" "test" {
  vpc_id               = aws_vpc.test.id
  cidr_block           = "10.1.1.0/24"
  availability_zone_id = %[3]q

  tags = {
    Name = %[1]q
  }
}

resource "aws_ec2_secondary_network" "test" {
  network_type         = "virtual-edge"
  availability_zone_id = %[3]q
  vlan_mode            = "access"
  default_native_vlan  = 1

  tags = {
    Name = %[1]q
  }
}

resource "aws_ec2_secondary_subnet" "test" {
  secondary_network_id = aws_ec2_secondary_network.test.id
  ipv4_cidr_block      = "10.0.0.0/28"
  availability_zone_id = %[3]q

  tags = {
    Name = %[1]q
  }
}

resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn-linux-2023-ami.id
  instance_type = %[2]q
  subnet_id     = aws_subnet.test.id
  tenancy       = %[4]s
  host_id       = %[5]s

  secondary_network_interface {
    secondary_subnet_id = aws_ec2_secondary_subnet.test.id
    network_card_index  = 1
    vlan_mode           = "access"
    ena_queue_count     = 16

    private_ip_addresses = %[6]s
  }

  tags = {
    Name = %[1]q
  }
}
`, rName, instanceType, zoneID, tenancy, host, privateIPAddresses))
}

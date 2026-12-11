// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ec2_test

import (
	"context"
	"crypto/sha1" //nolint:gosec // AWS EC2 API uses SHA1 for user_data fingerprint (not cryptographic security), must match AWS behavior
	"encoding/hex"
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/YakDriver/regexache"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	awstypes "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/hashicorp/aws-sdk-go-base/v2/endpoints"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-testing/compare"
	sdkacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	tfknownvalue "github.com/hashicorp/terraform-provider-aws/internal/acctest/knownvalue"
	tfstatecheck "github.com/hashicorp/terraform-provider-aws/internal/acctest/statecheck"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/flex"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfec2 "github.com/hashicorp/terraform-provider-aws/internal/service/ec2"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// func TestFetchRootDevice(t *testing.T) {
// 	ctx := acctest.Context(t)
// 	t.Parallel()

// 	cases := []struct {
// 		label  string
// 		images []*awstypes.Image
// 		name   string
// 	}{
// 		{
// 			"device name in mappings",
// 			[]*awstypes.Image{{
// 				ImageId:        aws.String("ami-123"),
// 				RootDeviceType: awstypes.DeviceType("ebs"),
// 				RootDeviceName: aws.String("/dev/xvda"),
// 				BlockDeviceMappings: []awstypes.BlockDeviceMapping{
// 					{DeviceName: aws.String("/dev/xvdb")},
// 					{DeviceName: aws.String("/dev/xvda")},
// 				},
// 			}},
// 			"/dev/xvda",
// 		},
// 		{
// 			"device name not in mappings",
// 			[]*awstypes.Image{{
// 				ImageId:        aws.String("ami-123"),
// 				RootDeviceType: awstypes.DeviceType("ebs"),
// 				RootDeviceName: aws.String("/dev/xvda"),
// 				BlockDeviceMappings: []awstypes.BlockDeviceMapping{
// 					{DeviceName: aws.String("/dev/xvdb")},
// 					{DeviceName: aws.String("/dev/xvdc")},
// 				},
// 			}},
// 			"/dev/xvdb",
// 		},
// 		{
// 			"no images",
// 			[]*awstypes.Image{},
// 			"",
// 		},
// 	}

// 	sess, err := session.NewSession(nil)
// 	if err != nil {
// 		t.Errorf("Error new session: %s", err)
// 	}

// 	for _, tc := range cases {
// 		tc := tc
// 		t.Run(fmt.Sprintf(tc.label), func(t *testing.T) {

// 			t.Parallel()

// 			conn := ec2.New(sess)
// 			conn.Handlers.Clear()
// 			conn.Handlers.Send.PushBack(func(r *request.Request) {
// 				data := r.Data.(*ec2.DescribeImagesOutput)
// 				data.Images = tc.images
// 			})
// 			name, _ := tfec2.FetchRootDeviceName(ctx, conn, "ami-123")
// 			if tc.name != aws.ToString(name) {
// 				t.Errorf("Expected name %s, got %s", tc.name, aws.ToString(name))
// 			}
// 		})
// 	}
// }

func TestParseInstanceType(t *testing.T) {
	t.Parallel()

	invalidInstanceTypes := []string{
		"",
		"abc",
		"abc4",
		"abc4.",
		"abc.xlarge",
		"4g.3xlarge",
	}

	for _, v := range invalidInstanceTypes {
		if _, err := tfec2.ParseInstanceType(v); err == nil {
			t.Errorf("Expected error for %s", v)
		}
	}

	v, err := tfec2.ParseInstanceType("c4.large")

	if err != nil {
		t.Errorf("Unexpected error: %s", err)
	}

	if got, want := v.Type, "c4"; got != want {
		t.Errorf("Got: %s, want: %s", got, want)
	}

	if got, want := v.Family, "c"; got != want {
		t.Errorf("Got: %s, want: %s", got, want)
	}

	if got, want := v.Generation, 4; got != want {
		t.Errorf("Got: %d, want: %d", got, want)
	}

	if got, want := v.AdditionalCapabilities, ""; got != want {
		t.Errorf("Got: %s, want: %s", got, want)
	}

	if got, want := v.Size, "large"; got != want {
		t.Errorf("Got: %s, want: %s", got, want)
	}

	v, err = tfec2.ParseInstanceType("im4gn.16xlarge")

	if err != nil {
		t.Errorf("Unexpected error: %s", err)
	}

	if got, want := v.Type, "im4gn"; got != want {
		t.Errorf("Got: %s, want: %s", got, want)
	}

	if got, want := v.Family, "im"; got != want {
		t.Errorf("Got: %s, want: %s", got, want)
	}

	if got, want := v.Generation, 4; got != want {
		t.Errorf("Got: %d, want: %d", got, want)
	}

	if got, want := v.AdditionalCapabilities, "gn"; got != want {
		t.Errorf("Got: %s, want: %s", got, want)
	}

	if got, want := v.Size, "16xlarge"; got != want {
		t.Errorf("Got: %s, want: %s", got, want)
	}
}

func TestAccEC2Instance_basic(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		// No subnet_id specified requires default VPC with default subnets.
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheckHasDefaultVPCDefaultSubnets(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_basic(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					acctest.CheckResourceAttrRegionalARNFormat(ctx, resourceName, names.AttrARN, "ec2", "instance/{id}"),
					resource.TestCheckResourceAttr(resourceName, "instance_initiated_shutdown_behavior", "stop"),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("capacity_reservation_specification"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"capacity_reservation_preference": tfknownvalue.StringExact(awstypes.CapacityReservationPreferenceOpen),
							"capacity_reservation_target":     knownvalue.ListExact([]knownvalue.Check{}),
						}),
					})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("instance_lifecycle"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("instance_market_options"), knownvalue.ListExact([]knownvalue.Check{})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("network_interface"), knownvalue.SetExact([]knownvalue.Check{})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("primary_network_interface_id"), knownvalue.StringRegexp(regexache.MustCompile(`^eni-[0-9a-f]+$`))),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("primary_network_interface"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							names.AttrDeleteOnTermination: knownvalue.Bool(true),
							names.AttrNetworkInterfaceID:  knownvalue.StringRegexp(regexache.MustCompile(`^eni-[0-9a-f]+$`)),
						}),
					})),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("primary_network_interface").AtSliceIndex(0).AtMapKey(names.AttrNetworkInterfaceID), resourceName, tfjsonpath.New("primary_network_interface_id"), compare.ValuesSame()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("spot_instance_request_id"), tfknownvalue.StringLegacyNull()),
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"user_data_replace_on_change"},
			},
		},
	})
}

// https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ena-queues.html.
// This test requires an expensive instance type that supports configurable ENA queue allocation, such as "c6i.4xlarge".
// Set the environment variable `EC2_INSTANCE_TEST_ENA_QUEUE_COUNT` to run this test.
func TestAccEC2Instance_enaQueueCount(t *testing.T) {
	acctest.SkipIfEnvVarNotSet(t, "EC2_INSTANCE_TEST_ENA_QUEUE_COUNT")
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	ctx := acctest.Context(t)
	var v awstypes.Instance
	var instanceID string
	resourceName := "aws_instance.test"
	dataSourceName := "data.aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_enaQueueCount(rName, "ena_queue_count = 4"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "ena_queue_count", "4"),
					resource.TestCheckResourceAttr(resourceName, "instance_state", string(awstypes.InstanceStateNameRunning)),
					resource.TestCheckResourceAttr(dataSourceName, "ena_queue_count", "4"),
					testAccCheckInstanceEnaQueueCount(&v, 4),
					testAccCheckInstanceIDStable(&v, &instanceID),
				),
			},
			{
				Config: testAccInstanceConfig_enaQueueCount(rName, "ena_queue_count = 16"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "ena_queue_count", "16"),
					resource.TestCheckResourceAttr(resourceName, "instance_state", string(awstypes.InstanceStateNameRunning)),
					resource.TestCheckResourceAttr(dataSourceName, "ena_queue_count", "16"),
					testAccCheckInstanceEnaQueueCount(&v, 16),
					testAccCheckInstanceIDStable(&v, &instanceID),
				),
			},
			{
				Config: testAccInstanceConfig_enaQueueCount(rName, ""),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "ena_queue_count", "0"),
					resource.TestCheckResourceAttr(resourceName, "instance_state", string(awstypes.InstanceStateNameRunning)),
					resource.TestCheckResourceAttr(dataSourceName, "ena_queue_count", "0"),
					testAccCheckInstanceEnaQueueCount(&v, 0),
					testAccCheckInstanceIDStable(&v, &instanceID),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"ena_queue_count", "user_data_replace_on_change"},
			},
		},
	})
}

func testAccCheckInstanceEnaQueueCount(instance *awstypes.Instance, expected int32) resource.TestCheckFunc {
	return func(*terraform.State) error {
		for _, networkInterface := range instance.NetworkInterfaces {
			if aws.ToInt32(networkInterface.Attachment.DeviceIndex) == 0 {
				if got := aws.ToInt32(networkInterface.Attachment.EnaQueueCount); got != expected {
					return fmt.Errorf("expected ENA queue count %d, got %d", expected, got)
				}
				return nil
			}
		}

		return fmt.Errorf("primary network interface not found")
	}
}

func testAccCheckInstanceIDStable(instance *awstypes.Instance, instanceID *string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		got := aws.ToString(instance.InstanceId)
		if *instanceID == "" {
			*instanceID = got
			return nil
		}
		if got != *instanceID {
			return fmt.Errorf("expected EC2 Instance ID %s, got %s", *instanceID, got)
		}

		return nil
	}
}

func TestAccEC2Instance_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		// No subnet_id specified requires default VPC with default subnets.
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheckHasDefaultVPCDefaultSubnets(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_basic(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					acctest.CheckSDKResourceDisappears(ctx, t, tfec2.ResourceInstance(), resourceName),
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

func TestAccEC2Instance_inDefaultVPCBySgName(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_inDefaultVPCBySgName(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_inDefaultVPCBySgID(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_inDefaultVPCBySGID(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_atLeastOneOtherEBSVolume(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_atLeastOneOtherEBSVolume(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "user_data", "foo:-with-character's"),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.#", "0"), // This is an instance store AMI
					resource.TestCheckResourceAttr(resourceName, "ebs_block_device.#", "0"),
					resource.TestCheckResourceAttr(resourceName, names.AttrOutpostARN, ""),
					acctest.CheckResourceAttrRegionalARNFormat(ctx, resourceName, names.AttrARN, "ec2", "instance/{id}"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
			// We repeat the exact same test so that we can be sure
			// that the user data hash stuff is working without generating
			// an incorrect diff.
			{
				Config: testAccInstanceConfig_atLeastOneOtherEBSVolume(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "user_data", "foo:-with-character's"),
					resource.TestCheckResourceAttr(resourceName, "ebs_block_device.#", "0"),
				),
			},
		},
	})
}

func TestAccEC2Instance_EBSBlockDevice_kmsKeyARN(t *testing.T) {
	ctx := acctest.Context(t)
	var instance awstypes.Instance
	kmsKeyResourceName := "aws_kms_key.test"
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_ebsKMSKeyARN(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &instance),
					resource.TestCheckResourceAttr(resourceName, "ebs_block_device.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "ebs_block_device.*", map[string]string{
						names.AttrEncrypted: acctest.CtTrue,
					}),
					resource.TestCheckTypeSetElemAttrPair(resourceName, "ebs_block_device.*.kms_key_id", kmsKeyResourceName, names.AttrARN),
				),
			},
		},
	})
}

// Reference: https://github.com/hashicorp/terraform-provider-aws/issues/12667
func TestAccEC2Instance_EBSBlockDevice_invalidIopsForVolumeType(t *testing.T) {
	ctx := acctest.Context(t)
	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config:      testAccInstanceConfig_ebsBlockDeviceInvalidIOPS,
				ExpectError: regexache.MustCompile(`creating resource: iops attribute not supported for ebs_block_device with volume_type gp2`),
			},
		},
	})
}

func TestAccEC2Instance_EBSBlockDevice_invalidThroughputForVolumeType(t *testing.T) {
	ctx := acctest.Context(t)
	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config:      testAccInstanceConfig_ebsBlockDeviceInvalidThroughput,
				ExpectError: regexache.MustCompile(`creating resource: throughput attribute not supported for ebs_block_device with volume_type gp2`),
			},
		},
	})
}

// TestAccEC2Instance_EBSBlockDevice_RootBlockDevice_removed verifies block device mappings
// removed outside terraform no longer result in a panic.
// Reference: https://github.com/hashicorp/terraform-provider-aws/issues/20821
func TestAccEC2Instance_EBSBlockDevice_RootBlockDevice_removed(t *testing.T) {
	ctx := acctest.Context(t)
	var instance awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_ebsAndRootBlockDevice(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &instance),
					// Instance must be stopped before detaching a root block device
					testAccCheckStopInstance(ctx, t, &instance),
					testAccCheckDetachVolumes(ctx, t, &instance),
				),
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestAccEC2Instance_RootBlockDevice_kmsKeyARN(t *testing.T) {
	ctx := acctest.Context(t)
	var instance awstypes.Instance
	kmsKeyResourceName := "aws_kms_key.test"
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_rootBlockDeviceKMSKeyARN(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &instance),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.encrypted", acctest.CtTrue),
					resource.TestCheckResourceAttrPair(resourceName, "root_block_device.0.kms_key_id", kmsKeyResourceName, names.AttrARN),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_userDataBase64(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_userDataBase64(rName, "hello world"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "user_data_base64", "aGVsbG8gd29ybGQ="),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data", "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_userDataBase64_updateWithBashFile(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_userDataBase64(rName, "hello world"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "user_data_base64", "aGVsbG8gd29ybGQ="),
				),
			},
			{
				Config: testAccInstanceConfig_userDataBase64Base64EncodedFile(rName, "test-fixtures/userdata-test.sh"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data", "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_userDataBase64_updateWithZipFile(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_userDataBase64(rName, "hello world"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "user_data_base64", "aGVsbG8gd29ybGQ="),
				),
			},
			{
				Config: testAccInstanceConfig_userDataBase64Base64EncodedFile(rName, "test-fixtures/userdata-test.zip"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data", "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_userDataBase64_update(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_userDataBase64(rName, "hello world"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "user_data_base64", "aGVsbG8gd29ybGQ="),
				),
			},
			{
				Config: testAccInstanceConfig_userDataBase64(rName, "new world"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "user_data_base64", "bmV3IHdvcmxk"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data", "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_gp2IopsDevice(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	testCheck := func() resource.TestCheckFunc {
		return func(*terraform.State) error {
			// Map out the block devices by name, which should be unique.
			blockDevices := make(map[string]awstypes.InstanceBlockDeviceMapping)
			for _, blockDevice := range v.BlockDeviceMappings {
				blockDevices[aws.ToString(blockDevice.DeviceName)] = blockDevice
			}

			// Check if the root block device exists.
			if _, ok := blockDevices["/dev/xvda"]; !ok {
				return fmt.Errorf("block device doesn't exist: /dev/xvda")
			}

			return nil
		}
	}

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_gp2IOPSDevice(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.volume_size", "11"),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.volume_type", "gp2"),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.iops", "100"),
					testCheck(),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

// TestAccEC2Instance_gp2WithIopsValue updated in v3.0.0
// to account for apply-time validation of the root_block_device.iops attribute for supported volume types
// Reference: https://github.com/hashicorp/terraform-provider-aws/pull/14310
func TestAccEC2Instance_gp2WithIopsValue(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config:      testAccInstanceConfig_gp2IOPSValue(rName),
				ExpectError: regexache.MustCompile(`creating resource: iops attribute not supported for root_block_device with volume_type gp2`),
			},
		},
	})
}

func TestAccEC2Instance_blockDevices(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	testCheck := func() resource.TestCheckFunc {
		return func(*terraform.State) error {
			// Map out the block devices by name, which should be unique.
			blockDevices := make(map[string]awstypes.InstanceBlockDeviceMapping)
			for _, blockDevice := range v.BlockDeviceMappings {
				blockDevices[aws.ToString(blockDevice.DeviceName)] = blockDevice
			}

			// Check if the root block device exists.
			if _, ok := blockDevices["/dev/xvda"]; !ok {
				return fmt.Errorf("block device doesn't exist: /dev/xvda")
			}

			// Check if the secondary block device exists.
			if _, ok := blockDevices["/dev/sdb"]; !ok {
				return fmt.Errorf("block device doesn't exist: /dev/sdb")
			}

			// Check if the third block device exists.
			if _, ok := blockDevices["/dev/sdc"]; !ok {
				return fmt.Errorf("block device doesn't exist: /dev/sdc")
			}

			// Check if the encrypted block device exists
			if _, ok := blockDevices["/dev/sdd"]; !ok {
				return fmt.Errorf("block device doesn't exist: /dev/sdd")
			}

			if _, ok := blockDevices["/dev/sdf"]; !ok {
				return fmt.Errorf("block device doesn't exist: /dev/sdf")
			}

			if _, ok := blockDevices["/dev/sdg"]; !ok {
				return fmt.Errorf("block device doesn't exist: /dev/sdg")
			}

			return nil
		}
	}

	rootVolumeSize := "11"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_blockDevices(rName, rootVolumeSize),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.#", "1"),
					resource.TestMatchResourceAttr(resourceName, "root_block_device.0.volume_id", regexache.MustCompile("vol-[0-9a-z]+")),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.volume_size", rootVolumeSize),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.volume_type", "gp2"),
					resource.TestCheckResourceAttr(resourceName, "ebs_block_device.#", "5"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "ebs_block_device.*", map[string]string{
						names.AttrDeviceName: "/dev/sdb",
						names.AttrVolumeSize: "9",
						names.AttrVolumeType: "gp2",
					}),
					resource.TestMatchTypeSetElemNestedAttrs(resourceName, "ebs_block_device.*", map[string]*regexp.Regexp{
						"volume_id": regexache.MustCompile("vol-[0-9a-z]+"),
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "ebs_block_device.*", map[string]string{
						names.AttrDeviceName: "/dev/sdc",
						names.AttrVolumeSize: "10",
						names.AttrVolumeType: "io1",
						names.AttrIOPS:       "100",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "ebs_block_device.*", map[string]string{
						names.AttrDeviceName: "/dev/sdf",
						names.AttrVolumeSize: "10",
						names.AttrVolumeType: "gp3",
						names.AttrThroughput: "300",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "ebs_block_device.*", map[string]string{
						names.AttrDeviceName: "/dev/sdg",
						names.AttrVolumeSize: "10",
						names.AttrVolumeType: "gp3",
						names.AttrThroughput: "300",
						names.AttrIOPS:       "4000",
					}),
					resource.TestMatchTypeSetElemNestedAttrs(resourceName, "ebs_block_device.*", map[string]*regexp.Regexp{
						"volume_id": regexache.MustCompile("vol-[0-9a-z]+"),
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "ebs_block_device.*", map[string]string{
						names.AttrDeviceName: "/dev/sdd",
						names.AttrEncrypted:  acctest.CtTrue,
						names.AttrVolumeSize: "12",
					}),
					resource.TestMatchTypeSetElemNestedAttrs(resourceName, "ebs_block_device.*", map[string]*regexp.Regexp{
						"volume_id": regexache.MustCompile("vol-[0-9a-z]+"),
					}),
					resource.TestCheckResourceAttr(resourceName, "ephemeral_block_device.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "ephemeral_block_device.*", map[string]string{
						names.AttrDeviceName:  "/dev/sde",
						names.AttrVirtualName: "ephemeral0",
					}),
					testCheck(),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"ephemeral_block_device", names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_rootInstanceStore(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_rootStore(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "ebs_block_device.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "ebs_optimized", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.#", "0"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_noAMIEphemeralDevices(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	testCheck := func() resource.TestCheckFunc {
		return func(*terraform.State) error {
			// Map out the block devices by name, which should be unique.
			blockDevices := make(map[string]awstypes.InstanceBlockDeviceMapping)
			for _, blockDevice := range v.BlockDeviceMappings {
				blockDevices[aws.ToString(blockDevice.DeviceName)] = blockDevice
			}

			// Check if the root block device exists.
			if _, ok := blockDevices["/dev/xvda"]; !ok {
				return fmt.Errorf("block device doesn't exist: /dev/xvda")
			}

			// Check if the secondary block not exists.
			if _, ok := blockDevices["/dev/sdb"]; ok {
				return fmt.Errorf("block device exist: /dev/sdb")
			}

			// Check if the third block device not exists.
			if _, ok := blockDevices["/dev/sdc"]; ok {
				return fmt.Errorf("block device exist: /dev/sdc")
			}
			return nil
		}
	}

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_noAMIEphemeralDevices(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "ebs_optimized", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.volume_size", "11"),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.volume_type", "gp2"),
					resource.TestCheckResourceAttr(resourceName, "ebs_block_device.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "ephemeral_block_device.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "ephemeral_block_device.*", map[string]string{
						names.AttrDeviceName: "/dev/sdb",
						"no_device":          acctest.CtTrue,
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "ephemeral_block_device.*", map[string]string{
						names.AttrDeviceName: "/dev/sdc",
						"no_device":          acctest.CtTrue,
					}),
					testCheck(),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"ephemeral_block_device", names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_sourceDestCheck(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	testCheck := func(enabled bool) resource.TestCheckFunc {
		return func(*terraform.State) error {
			if v.SourceDestCheck == nil {
				return fmt.Errorf("bad source_dest_check: got nil")
			}
			if *v.SourceDestCheck != enabled {
				return fmt.Errorf("bad source_dest_check: %#v", *v.SourceDestCheck)
			}

			return nil
		}
	}

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_sourceDestDisable(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					testCheck(false),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
			{
				Config: testAccInstanceConfig_sourceDestEnable(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					testCheck(true),
				),
			},
			{
				Config: testAccInstanceConfig_sourceDestDisable(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					testCheck(false),
				),
			},
		},
	})
}

func TestAccEC2Instance_autoRecovery(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_autoRecovery(rName, "default"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "maintenance_options.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "maintenance_options.0.auto_recovery", "default"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
			{
				Config: testAccInstanceConfig_autoRecovery(rName, "disabled"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "maintenance_options.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "maintenance_options.0.auto_recovery", "disabled"),
				),
			},
		},
	})
}

func TestAccEC2Instance_disableAPIStop(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_disableAPIStop(rName, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "disable_api_stop", acctest.CtTrue),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
			{
				Config: testAccInstanceConfig_disableAPIStop(rName, false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "disable_api_stop", acctest.CtFalse),
				),
			},
			{
				Config: testAccInstanceConfig_disableAPIStop(rName, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "disable_api_stop", acctest.CtTrue),
				),
			},
		},
	})
}

func TestAccEC2Instance_disableAPITerminationFinalFalse(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_disableAPITermination(rName, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "disable_api_termination", acctest.CtTrue),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
			{
				Config: testAccInstanceConfig_disableAPITermination(rName, false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "disable_api_termination", acctest.CtFalse),
				),
			},
		},
	})
}

func TestAccEC2Instance_disableAPITerminationFinalTrue(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_disableAPITermination(rName, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "disable_api_termination", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, names.AttrForceDestroy, acctest.CtTrue),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_dedicatedInstance(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_dedicated(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "tenancy", "dedicated"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"associate_public_ip_address",
					"user_data",
					"user_data_replace_on_change",
				},
			},
		},
	})
}

func TestAccEC2Instance_outpost(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	outpostDataSourceName := "data.aws_outposts_outpost.test"
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); acctest.PreCheckOutpostsOutposts(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_outpost(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrOutpostARN, outpostDataSourceName, names.AttrARN),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_placementGroup(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_placementGroup(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "placement_group", rName),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"user_data_replace_on_change", "user_data"},
			},
		},
	})
}

func TestAccEC2Instance_placementGroupID(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_placementGroupID(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttrSet(resourceName, "placement_group_id"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"user_data_replace_on_change", "user_data"},
			},
		},
	})
}

func TestAccEC2Instance_placementPartitionNumber(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_placementPartitionNumber(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "placement_group", rName),
					resource.TestCheckResourceAttr(resourceName, "placement_partition_number", "3"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"user_data_replace_on_change", "user_data"},
			},
		},
	})
}

func TestAccEC2Instance_placementGroupUpdate(t *testing.T) {
	ctx := acctest.Context(t)
	var v1, v2, v3, v4 awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_placementGroupUpdate(rName, "null", "null"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v1),
					resource.TestCheckResourceAttr(resourceName, "placement_group", ""),
				),
			},
			{
				Config: testAccInstanceConfig_placementGroupUpdate(rName, "aws_placement_group.test.name", "1"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v2),
					testAccCheckInstanceNotRecreated(&v1, &v2),
					resource.TestCheckResourceAttr(resourceName, "placement_group", rName),
					resource.TestCheckResourceAttrPair(resourceName, "placement_group_id", "aws_placement_group.test", "placement_group_id"),
					resource.TestCheckResourceAttr(resourceName, "placement_partition_number", "1"),
				),
			},
			{
				Config: testAccInstanceConfig_placementGroupUpdate(rName, "aws_placement_group.test.name", "2"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v3),
					testAccCheckInstanceNotRecreated(&v2, &v3),
					resource.TestCheckResourceAttr(resourceName, "placement_group", rName),
					resource.TestCheckResourceAttr(resourceName, "placement_partition_number", "2"),
				),
			},
			{
				Config: testAccInstanceConfig_placementGroupUpdate(rName, `""`, "2"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v4),
					testAccCheckInstanceNotRecreated(&v3, &v4),
					resource.TestCheckResourceAttr(resourceName, "placement_group", rName),
					resource.TestCheckResourceAttr(resourceName, "placement_partition_number", "2"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"user_data_replace_on_change", "user_data"},
			},
		},
	})
}

func TestAccEC2Instance_disableAPIStop_placementGroupUpdate(t *testing.T) {
	ctx := acctest.Context(t)
	var v1, v2 awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_disableAPIStopPlacementGroup(rName, "null"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v1),
					resource.TestCheckResourceAttr(resourceName, "disable_api_stop", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "placement_group", ""),
				),
			},
			{
				// Stop protection blocks an in-place update; force_destroy allows replacement.
				Config: testAccInstanceConfig_disableAPIStopPlacementGroup(rName, "aws_placement_group.test.name"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionReplace),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v2),
					testAccCheckInstanceRecreated(&v1, &v2),
					resource.TestCheckResourceAttr(resourceName, "disable_api_stop", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "placement_group", rName),
				),
			},
		},
	})
}

func TestAccEC2Instance_disableAPIStopOff_placementGroupUpdate(t *testing.T) {
	ctx := acctest.Context(t)
	var v1, v2 awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_disableAPIStopOffPlacementGroup(rName, true, "null"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v1),
					resource.TestCheckResourceAttr(resourceName, "disable_api_stop", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, names.AttrForceDestroy, acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "placement_group", ""),
				),
			},
			{
				// Disable stop protection and move into a placement group in the same apply.
				Config: testAccInstanceConfig_disableAPIStopOffPlacementGroup(rName, false, "aws_placement_group.test.name"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v2),
					testAccCheckInstanceNotRecreated(&v1, &v2),
					resource.TestCheckResourceAttr(resourceName, "disable_api_stop", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "placement_group", rName),
				),
			},
		},
	})
}

func TestAccEC2Instance_IPv6_supportAddressCount(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_ipv6Support(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "ipv6_address_count", "1"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_IPv6AddressCountAndSingleAddressCausesError(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config:      testAccInstanceConfig_ipv6Error(rName),
				ExpectError: regexache.MustCompile("Conflicting configuration arguments"),
			},
		},
	})
}

func TestAccEC2Instance_IPv6_primaryEnable(t *testing.T) {
	ctx := acctest.Context(t)
	var original, updated awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_enablePrimaryIPv6(rName, false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &original),
					resource.TestCheckResourceAttr(resourceName, "ipv6_address_count", "1"),
				),
			},
			{
				Config: testAccInstanceConfig_enablePrimaryIPv6(rName, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &updated),
					testAccCheckInstanceNotRecreated(&original, &updated),
					resource.TestCheckResourceAttr(resourceName, "ipv6_address_count", "1"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_IPv6_primaryDisable(t *testing.T) {
	ctx := acctest.Context(t)
	var original, updated awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_enablePrimaryIPv6(rName, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &original),
					resource.TestCheckResourceAttr(resourceName, "ipv6_address_count", "1"),
				),
			},
			{
				Config: testAccInstanceConfig_enablePrimaryIPv6(rName, false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &updated),
					testAccCheckInstanceRecreated(&original, &updated),
					resource.TestCheckResourceAttr(resourceName, "ipv6_address_count", "1"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_IPv6_supportAddressCountWithIPv4(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_ipv6Supportv4(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "ipv6_address_count", "1"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_IPv6AddressCount(t *testing.T) {
	ctx := acctest.Context(t)
	var original, updated awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	originalCount := 0
	updatedCount := 2
	shrunkenCount := 1

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_ipv6AddressCount(rName, originalCount),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &original),
					resource.TestCheckResourceAttr(resourceName, "ipv6_address_count", strconv.Itoa(originalCount)),
					resource.TestCheckResourceAttr(resourceName, "ipv6_addresses.#", strconv.Itoa(originalCount)),
				),
			},
			{
				Config: testAccInstance_ipv6AddressCount(rName, updatedCount),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &updated),
					testAccCheckInstanceNotRecreated(&original, &updated),
					resource.TestCheckResourceAttr(resourceName, "ipv6_address_count", strconv.Itoa(updatedCount)),
					resource.TestCheckResourceAttr(resourceName, "ipv6_addresses.#", strconv.Itoa(updatedCount)),
				),
			},
			{
				Config: testAccInstance_ipv6AddressCount(rName, shrunkenCount),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &updated),
					testAccCheckInstanceNotRecreated(&original, &updated),
					resource.TestCheckResourceAttr(resourceName, "ipv6_address_count", strconv.Itoa(shrunkenCount)),
					resource.TestCheckResourceAttr(resourceName, "ipv6_addresses.#", strconv.Itoa(shrunkenCount)),
				),
			},
		},
	})
}

func TestAccEC2Instance_IPv6AddressesExplicit(t *testing.T) {
	ctx := acctest.Context(t)
	var original, updated awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_ipv6AddressesExplicit(rName, 1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &original),
					resource.TestCheckResourceAttr(resourceName, "ipv6_addresses.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "ipv6_address_count", "1"),
				),
			},
			{
				Config: testAccInstance_ipv6AddressesExplicit(rName, 3),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &updated),
					testAccCheckInstanceRecreated(&original, &updated),
					resource.TestCheckResourceAttr(resourceName, "ipv6_addresses.#", "3"),
					resource.TestCheckResourceAttr(resourceName, "ipv6_address_count", "3"),
				),
			},
			{
				Config: testAccInstance_ipv6AddressesExplicit(rName, 2),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &updated),
					testAccCheckInstanceRecreated(&original, &updated),
					resource.TestCheckResourceAttr(resourceName, "ipv6_addresses.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "ipv6_address_count", "2"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_networkInstanceSecurityGroups(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_networkSecurityGroups(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"public_ip", "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_networkInstanceRemovingAllSecurityGroups(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_networkVPCSecurityGroupIDs(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "security_groups.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "vpc_security_group_ids.#", "1"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"associate_public_ip_address",
					"public_ip",
					"user_data_replace_on_change",
				},
			},
			{
				Config:      testAccInstanceConfig_networkVPCRemoveSecurityGroupIDs(rName),
				ExpectError: regexache.MustCompile(`VPC-based instances require at least one security group to be attached`),
			},
		},
	})
}

func TestAccEC2Instance_networkInstanceVPCSecurityGroupIDs(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_networkVPCSecurityGroupIDs(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "security_groups.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "vpc_security_group_ids.#", "1"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"associate_public_ip_address",
					"public_ip",
					"user_data_replace_on_change",
				},
			},
		},
	})
}

func TestAccEC2Instance_BlockDeviceTags_volumeTags(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_blockDeviceTagsNoVolumeTags(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckNoResourceAttr(resourceName, "volume_tags"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"ephemeral_block_device", names.AttrForceDestroy, "user_data_replace_on_change"},
			},
			{
				Config: testAccInstanceConfig_blockDeviceTagsVolumeTags(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "volume_tags.%", "1"),
					resource.TestCheckResourceAttr(resourceName, "volume_tags.Name", "acceptance-test-volume-tag"),
				),
			},
			{
				Config: testAccInstanceConfig_blockDeviceTagsVolumeTagsUpdate(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "volume_tags.%", "2"),
					resource.TestCheckResourceAttr(resourceName, "volume_tags.Name", "acceptance-test-volume-tag"),
					resource.TestCheckResourceAttr(resourceName, "volume_tags.Environment", "dev"),
				),
			},
			{
				Config: testAccInstanceConfig_blockDeviceTagsNoVolumeTags(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "volume_tags.%", "0"),
				),
			},
		},
	})
}

func TestAccEC2Instance_BlockDeviceTags_attachedVolume(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	ebsVolumeName := "aws_ebs_volume.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_blockDeviceTagsAttachedVolumeTags(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(ebsVolumeName, acctest.CtTagsPercent, "2"),
					resource.TestCheckResourceAttr(ebsVolumeName, "tags.Name", rName),
					resource.TestCheckResourceAttr(ebsVolumeName, "tags.Factum", "PerAsperaAdAstra"),
				),
			},
			{
				//https://github.com/hashicorp/terraform-provider-aws/issues/17074
				Config: testAccInstanceConfig_blockDeviceTagsAttachedVolumeTags(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(ebsVolumeName, acctest.CtTagsPercent, "2"),
					resource.TestCheckResourceAttr(ebsVolumeName, "tags.Name", rName),
					resource.TestCheckResourceAttr(ebsVolumeName, "tags.Factum", "PerAsperaAdAstra"),
				),
			},
			{
				Config: testAccInstanceConfig_blockDeviceTagsAttachedVolumeTagsUpdate(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(ebsVolumeName, acctest.CtTagsPercent, "2"),
					resource.TestCheckResourceAttr(ebsVolumeName, "tags.Name", rName),
					resource.TestCheckResourceAttr(ebsVolumeName, "tags.Factum", "VincitQuiSeVincit"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"ebs_block_device.0.tags", "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_BlockDeviceTags_ebsAndRoot(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config:      testAccInstanceConfig_blockDeviceTagsRootTagsConflict(rName),
				ExpectError: regexache.MustCompile(`"root_block_device\.0\.tags": conflicts with volume_tags`),
			},
			{
				Config:      testAccInstanceConfig_blockDeviceTagsEBSTagsConflict(rName),
				ExpectError: regexache.MustCompile(`"ebs_block_device\.0\.tags": conflicts with volume_tags`),
			},
			{
				Config: testAccInstanceConfig_blockDeviceTagsEBSTags(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.tags.%", "0"),
					resource.TestCheckResourceAttr(resourceName, "ebs_block_device.0.tags.%", "1"),
					resource.TestCheckResourceAttr(resourceName, "ebs_block_device.0.tags.Name", rName),
					resource.TestCheckResourceAttr(resourceName, "ebs_block_device.1.tags.%", "0"),
				),
			},
			{
				Config: testAccInstanceConfig_blockDeviceTagsEBSAndRootTags(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.tags.%", "2"),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.tags.Name", rName),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.tags.Purpose", "test"),
				),
			},
			{
				Config: testAccInstanceConfig_blockDeviceTagsEBSAndRootTagsUpdate(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.tags.%", "2"),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.tags.Name", rName),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.tags.Env", "dev"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"ephemeral_block_device", names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_BlockDeviceTags_defaultTagsVolumeTags(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"

	emptyMap := map[string]string{}
	mapWithOneKey1 := map[string]string{"brodo": "baggins"}
	mapWithOneKey2 := map[string]string{"every": "gnomesie"}
	mapWithTwoKeys := map[string]string{"brodo": "baggins", "jelly": "bean"}

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{ // 1 defaultTags
				Config: testAccInstanceConfig_blockDeviceTagsDefaultVolumeRBDEBS(mapWithOneKey2, emptyMap, emptyMap, emptyMap),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "0"),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsAllPercent, "1"),
					resource.TestCheckResourceAttr(resourceName, "volume_tags.%", "0"),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.tags.%", "0"),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.tags_all.%", "1"),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.tags_all.every", "gnomesie"),
					resource.TestCheckResourceAttr(resourceName, "ebs_block_device.0.tags.%", "0"),
					resource.TestCheckResourceAttr(resourceName, "ebs_block_device.0.tags_all.%", "1"),
					resource.TestCheckResourceAttr(resourceName, "ebs_block_device.0.tags_all.every", "gnomesie"),
				),
			},
			{ // 1 defaultTags + 1 volumeTags (no overlap)
				Config: testAccInstanceConfig_blockDeviceTagsDefaultVolumeRBDEBS(mapWithOneKey2, mapWithOneKey1, emptyMap, emptyMap),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "0"),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsAllPercent, "1"),
					resource.TestCheckResourceAttr(resourceName, "volume_tags.%", "1"),
					resource.TestCheckResourceAttr(resourceName, "volume_tags.brodo", "baggins"),
				),
			},
			{ // 1 defaultTags + 2 volumeTags (no overlap)
				Config: testAccInstanceConfig_blockDeviceTagsDefaultVolumeRBDEBS(mapWithOneKey2, mapWithTwoKeys, emptyMap, emptyMap),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "0"),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsAllPercent, "1"),
					resource.TestCheckResourceAttr(resourceName, "volume_tags.%", "2"),
					resource.TestCheckResourceAttr(resourceName, "volume_tags.brodo", "baggins"),
					resource.TestCheckResourceAttr(resourceName, "volume_tags.jelly", "bean"),
				),
			},
			{ // 1 defaultTags (no overlap)
				Config: testAccInstanceConfig_blockDeviceTagsDefaultVolumeRBDEBS(mapWithOneKey2, emptyMap, emptyMap, emptyMap),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "0"),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsAllPercent, "1"),
					resource.TestCheckResourceAttr(resourceName, "volume_tags.%", "0"),
				),
			},
			{ // no tags (no overlap)
				Config: testAccInstanceConfig_blockDeviceTagsDefaultVolumeRBDEBS(emptyMap, emptyMap, emptyMap, emptyMap),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "0"),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsAllPercent, "0"),
					resource.TestCheckResourceAttr(resourceName, "volume_tags.%", "0"),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.tags.%", "0"),
				),
			},
		},
	})
}

func TestAccEC2Instance_BlockDeviceTags_defaultTagsEBSRoot(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"

	emptyMap := map[string]string{}
	mapWithOneKey1 := map[string]string{"gigi": "kitty"}
	mapWithOneKey2 := map[string]string{"every": "gnomesie"}
	mapWithTwoKeys1 := map[string]string{"brodo": "baggins", "jelly": "bean"}
	mapWithTwoKeys2 := map[string]string{"brodo": "baggins", "jelly": "andrew"}

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{ // 1 defaultTags + 0 rootTags + 1 ebsTags
				Config: testAccInstanceConfig_blockDeviceTagsDefaultVolumeRBDEBS(mapWithOneKey2, emptyMap, emptyMap, mapWithOneKey1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "0"),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsAllPercent, "1"),
					resource.TestCheckResourceAttr(resourceName, "volume_tags.%", "0"),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.tags.%", "0"),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.tags_all.%", "1"),
					resource.TestCheckResourceAttr(resourceName, "ebs_block_device.0.tags.%", "1"),
					resource.TestCheckResourceAttr(resourceName, "ebs_block_device.0.tags_all.%", "2"),
					resource.TestCheckResourceAttr(resourceName, "ebs_block_device.0.tags_all.gigi", "kitty"),
					resource.TestCheckResourceAttr(resourceName, "ebs_block_device.0.tags_all.every", "gnomesie"),
				),
			},
			{ // 1 defaultTags + 2 rootTags + 1 ebsTags
				Config: testAccInstanceConfig_blockDeviceTagsDefaultVolumeRBDEBS(mapWithOneKey2, emptyMap, mapWithTwoKeys1, mapWithOneKey1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "0"),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsAllPercent, "1"),
					resource.TestCheckResourceAttr(resourceName, "volume_tags.%", "0"),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.tags.%", "2"),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.tags_all.%", "3"),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.tags_all.every", "gnomesie"),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.tags_all.brodo", "baggins"),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.tags_all.jelly", "bean"),
				),
			},
			{ // 1 defaultTags + 2 rootTags (1 update) + 1 ebsTags
				Config: testAccInstanceConfig_blockDeviceTagsDefaultVolumeRBDEBS(mapWithOneKey2, emptyMap, mapWithTwoKeys2, mapWithOneKey1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "0"),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsAllPercent, "1"),
					resource.TestCheckResourceAttr(resourceName, "volume_tags.%", "0"),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.tags.%", "2"),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.tags_all.%", "3"),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.tags_all.every", "gnomesie"),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.tags_all.brodo", "baggins"),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.tags_all.jelly", "andrew"),
				),
			},
			{ // 0 defaultTags + 2 rootTags + 1 ebsTags
				Config: testAccInstanceConfig_blockDeviceTagsDefaultVolumeRBDEBS(emptyMap, emptyMap, mapWithTwoKeys2, mapWithOneKey1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "0"),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsAllPercent, "0"),
					resource.TestCheckResourceAttr(resourceName, "volume_tags.%", "0"),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.tags.%", "2"),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.tags_all.%", "2"),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.tags_all.brodo", "baggins"),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.tags_all.jelly", "andrew"),
				),
			},
		},
	})
}

func TestAccEC2Instance_BlockDeviceTags_defaultTagsRBDOverlap(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"

	emptyMap := map[string]string{}

	// default tags and root tags overlapping is causing perpetual diffs
	defTags := map[string]string{"every": "gnomesie", "iz": "paws", "gigi": "kitty", "brodo": "baggins"}
	rbdTags := map[string]string{"gigi": "kitty", "brodo": "baggins", "tristy": "boo", "jelly": "bean"}

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{ // 4 defaultTags + 4 rbdTags with 2 in common
				Config: testAccInstanceConfig_blockDeviceTagsDefaultVolumeRBDEBS(defTags, emptyMap, rbdTags, emptyMap),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "0"),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsAllPercent, "4"),
					resource.TestCheckResourceAttr(resourceName, "volume_tags.%", "0"),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.tags.%", "4"),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.tags_all.%", "6"),
					resource.TestCheckResourceAttr(resourceName, "ebs_block_device.0.tags.%", "0"),
					resource.TestCheckResourceAttr(resourceName, "ebs_block_device.0.tags_all.%", "4"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
			},
			{ // 4 defaultTags + 4 rbdTags with 2 in common
				Config: testAccInstanceConfig_blockDeviceTagsDefaultVolumeRBDEBS(defTags, emptyMap, rbdTags, emptyMap),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
				},
			},
		},
	})
}

func TestAccEC2Instance_BlockDeviceTags_defaultTagsEBDOverlaps(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"

	emptyMap := map[string]string{}

	// default tags and root tags overlapping is causing perpetual diffs
	defTags := map[string]string{"every": "gnomesie", "iz": "paws", "gigi": "kitty", "brodo": "baggins"}
	ebdTags2 := map[string]string{"gigi": "kitty", "brodo": "baggins", "tristy": "boo", "jelly": "bean"}
	ebdTags3 := map[string]string{"gigi": "kitty", "brodo": "baggins"}

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{ // 4 defaultTags + 4 rbdTags with 2 in common
				Config: testAccInstanceConfig_blockDeviceTagsDefault3EBS(defTags, emptyMap, ebdTags2, ebdTags3),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "0"),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsAllPercent, "4"),
					resource.TestCheckResourceAttr(resourceName, "volume_tags.%", "0"),
					resource.TestCheckResourceAttr(resourceName, "ebs_block_device.0.tags.%", "0"),
					resource.TestCheckResourceAttr(resourceName, "ebs_block_device.0.tags_all.%", "4"),
					resource.TestCheckResourceAttr(resourceName, "ebs_block_device.1.tags.%", "4"),
					resource.TestCheckResourceAttr(resourceName, "ebs_block_device.1.tags_all.%", "6"),
					resource.TestCheckResourceAttr(resourceName, "ebs_block_device.2.tags.%", "2"),
					resource.TestCheckResourceAttr(resourceName, "ebs_block_device.2.tags_all.%", "4"),
				),
			},
		},
	})
}

func TestAccEC2Instance_BlockDeviceTags_defaultTagsVolumeTagsOverlap(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"

	emptyMap := map[string]string{}
	defTags := map[string]string{"brodo": "baggins", "jelly": "bean"}
	volTags1 := map[string]string{"every": "gnomesie"}
	volTags2 := map[string]string{"brodo": "baggins"}
	volTags3 := map[string]string{"every": "gnomesie", "iz": "paws", "gigi": "kitty", "brodo": "baggins", "jelly": "bean"}

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{ // 2 defaultTags + 1 volumeTags (no overlap)
				Config: testAccInstanceConfig_blockDeviceTagsDefaultVolumeRBDEBS(defTags, volTags1, emptyMap, emptyMap),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "0"),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsAllPercent, "2"),
					resource.TestCheckResourceAttr(resourceName, "volume_tags.%", "1"),
					resource.TestCheckResourceAttr(resourceName, "volume_tags.every", "gnomesie"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
			},
			{ // 2 defaultTags + 1 volumeTags (overlap)
				Config: testAccInstanceConfig_blockDeviceTagsDefaultVolumeRBDEBS(defTags, volTags2, emptyMap, emptyMap),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "0"),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsAllPercent, "2"),
					resource.TestCheckResourceAttr(resourceName, "volume_tags.%", "1"),
					resource.TestCheckResourceAttr(resourceName, "volume_tags.brodo", "baggins"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
			},
			{ // 2 defaultTags + 5 volumeTags (overlap)
				Config: testAccInstanceConfig_blockDeviceTagsDefaultVolumeRBDEBS(defTags, volTags3, emptyMap, emptyMap),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "0"),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsAllPercent, "2"),
					resource.TestCheckResourceAttr(resourceName, "volume_tags.%", "5"),
					resource.TestCheckResourceAttr(resourceName, "volume_tags.brodo", "baggins"),  // overlap
					resource.TestCheckResourceAttr(resourceName, "volume_tags.jelly", "bean"),     // overlap
					resource.TestCheckResourceAttr(resourceName, "volume_tags.every", "gnomesie"), // non-overlap
					resource.TestCheckResourceAttr(resourceName, "volume_tags.iz", "paws"),        // non-overlap
					resource.TestCheckResourceAttr(resourceName, "volume_tags.gigi", "kitty"),     // non-overlap
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
			},
			{ // 2 defaultTags + 5 volumeTags (overlap)
				Config: testAccInstanceConfig_blockDeviceTagsDefaultVolumeRBDEBS(defTags, volTags3, emptyMap, emptyMap),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
				},
			},
		},
	})
}

func TestAccEC2Instance_instanceProfileChange(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName1 := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	rName2 := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	testCheckInstanceProfile := func() resource.TestCheckFunc {
		return func(*terraform.State) error {
			if v.IamInstanceProfile == nil {
				return fmt.Errorf("Instance Profile is nil - we expected an InstanceProfile associated with the Instance")
			}

			return nil
		}
	}

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_noProfile(rName1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
			{
				Config: testAccInstanceConfig_profile(rName1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					testCheckInstanceProfile(),
				),
			},
			{
				Config: testAccInstanceConfig_profile(rName1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckStopInstance(ctx, t, &v), // GH-8262: Error on EC2 instance role change when stopped
				),
			},
			{
				Config: testAccInstanceConfig_profile(rName2),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					testCheckInstanceProfile(),
				),
			},
		},
	})
}

func TestAccEC2Instance_iamInstanceProfile(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	testCheckInstanceProfile := func() resource.TestCheckFunc {
		return func(*terraform.State) error {
			if v.IamInstanceProfile == nil {
				return fmt.Errorf("Instance Profile is nil - we expected an InstanceProfile associated with the Instance")
			}

			return nil
		}
	}

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_profile(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					testCheckInstanceProfile(),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

// Reference: https://github.com/hashicorp/terraform-provider-aws/issues/17719
func TestAccEC2Instance_iamInstanceProfilePath(t *testing.T) {
	ctx := acctest.Context(t)
	var instance awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_profilePath(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &instance),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_privateIP(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	testCheckPrivateIP := func() resource.TestCheckFunc {
		return func(*terraform.State) error {
			if *v.PrivateIpAddress != "10.1.1.42" {
				return fmt.Errorf("bad private IP: %s", *v.PrivateIpAddress)
			}

			return nil
		}
	}

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_privateIP(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					testCheckPrivateIP(),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_associatePublicIPAndPrivateIP(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	testCheckPrivateIP := func() resource.TestCheckFunc {
		return func(*terraform.State) error {
			if *v.PrivateIpAddress != "10.1.1.42" {
				return fmt.Errorf("bad private IP: %s", *v.PrivateIpAddress)
			}

			return nil
		}
	}

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_associatePublicIPAndPrivateIP(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					testCheckPrivateIP(),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

// Allow Empty Private IP
// https://github.com/hashicorp/terraform-provider-aws/issues/13626
func TestAccEC2Instance_Empty_privateIP(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	testCheckPrivateIP := func() resource.TestCheckFunc {
		return func(*terraform.State) error {
			if aws.ToString(v.PrivateIpAddress) == "" {
				return fmt.Errorf("bad computed private IP: %s", aws.ToString(v.PrivateIpAddress))
			}

			return nil
		}
	}

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_emptyPrivateIP(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					testCheckPrivateIP(),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_PrivateDNSNameOptions_computed(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_PrivateDNSNameOptions_computed(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "private_dns_name_options.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "private_dns_name_options.0.enable_resource_name_dns_aaaa_record", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "private_dns_name_options.0.enable_resource_name_dns_a_record", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "private_dns_name_options.0.hostname_type", "resource-name"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_PrivateDNSNameOptions_configured(t *testing.T) {
	ctx := acctest.Context(t)
	var v1, v2, v3 awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_PrivateDNSNameOptions_configured(rName, false, true, "ip-name"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v1),
					resource.TestCheckResourceAttr(resourceName, "private_dns_name_options.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "private_dns_name_options.0.enable_resource_name_dns_aaaa_record", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "private_dns_name_options.0.enable_resource_name_dns_a_record", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "private_dns_name_options.0.hostname_type", "ip-name"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
			{
				Config: testAccInstanceConfig_PrivateDNSNameOptions_configured(rName, true, true, "ip-name"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v2),
					testAccCheckInstanceNotRecreated(&v1, &v2),
					resource.TestCheckResourceAttr(resourceName, "private_dns_name_options.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "private_dns_name_options.0.enable_resource_name_dns_aaaa_record", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "private_dns_name_options.0.enable_resource_name_dns_a_record", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "private_dns_name_options.0.hostname_type", "ip-name"),
				),
			},
			// "InvalidParameterValue: Cannot modify hostname-type for running instances".
			{
				Config: testAccInstanceConfig_PrivateDNSNameOptions_configured(rName, true, true, "ip-name"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckStopInstance(ctx, t, &v2),
				),
			},
			{
				Config: testAccInstanceConfig_PrivateDNSNameOptions_configured(rName, true, true, "resource-name"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v3),
					testAccCheckInstanceNotRecreated(&v2, &v3),
					resource.TestCheckResourceAttr(resourceName, "private_dns_name_options.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "private_dns_name_options.0.enable_resource_name_dns_aaaa_record", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "private_dns_name_options.0.enable_resource_name_dns_a_record", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "private_dns_name_options.0.hostname_type", "resource-name"),
				),
			},
		},
	})
}

// Guard against regression with KeyPairs
// https://github.com/hashicorp/terraform/issues/2302
func TestAccEC2Instance_keyPairCheck(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	keyPairResourceName := "aws_key_pair.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	publicKey, _, err := sdkacctest.RandSSHKeyPair(acctest.DefaultEmailAddress)
	if err != nil {
		t.Fatalf("error generating random SSH key: %s", err)
	}

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_keyPair(rName, publicKey),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttrPair(resourceName, "key_name", keyPairResourceName, "key_name"),
				),
			},
		},
	})
}

// This test reproduces the bug here:
//
//	https://github.com/hashicorp/terraform/issues/1752
//
// I wish there were a way to exercise resources built with helper.Schema in a
// unit context, in which case this test could be moved there, but for now this
// will cover the bugfix.
//
// The following triggers "diffs didn't match during apply" without the fix in to
// set NewRemoved on the .# field when it changes to 0.
func TestAccEC2Instance_forceNewAndTagsDrift(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_forceNewAndTagsDrift(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					driftTags(ctx, t, &v),
				),
				ExpectNonEmptyPlan: true,
			},
			{
				Config: testAccInstanceConfig_forceNewAndTagsDriftUpdate(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

// TestAccEC2Instance_tagsIgnoreChangesEmptyValue verifies that a tag listed in
// lifecycle.ignore_changes is not overwritten when an unrelated tag in the
// same map is updated to an empty string.
//
// See https://github.com/hashicorp/terraform-provider-aws/issues/48007 for the
// root-cause analysis. In short: when a tag value is set to "", `setTagsAll`
// marks `tags_all` as Computed, which causes `tagsResourceCRUDInterceptor`'s
// `Finally/Update` branch to run. That branch reads desired tags from
// `d.GetRawConfig()` (the literal user config) instead of the plan, bypassing
// `ignore_changes` and overwriting any externally-modified tag value.
func TestAccEC2Instance_tagsIgnoreChangesEmptyValue(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheckHasDefaultVPCDefaultSubnets(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				// Initial apply: instance with stagingState tag covered by ignore_changes.
				Config: testAccInstanceConfig_tagsIgnoreChangesEmptyValue(rName, "InitialTag"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "tags.Step", "InitialTag"),
					resource.TestCheckResourceAttr(resourceName, "tags.stagingState", "trigger"),
				),
			},
			{
				// Sanity case: changing Step to a non-empty value preserves the
				// out-of-band stagingState change. ignore_changes works here.
				PreConfig: func() {
					if err := overrideInstanceTag(ctx, t, &v, "stagingState", "CHANGED"); err != nil {
						t.Fatalf("setting external tag: %s", err)
					}
				},
				Config: testAccInstanceConfig_tagsIgnoreChangesEmptyValue(rName, "UpdatedTag"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "tags.Step", "UpdatedTag"),
					testAccCheckInstanceAPITagValue(ctx, t, &v, "stagingState", "CHANGED"),
				),
			},
			{
				// Bug case: changing Step to an empty string must not overwrite
				// the externally modified stagingState tag.
				PreConfig: func() {
					if err := overrideInstanceTag(ctx, t, &v, "stagingState", "CHANGED"); err != nil {
						t.Fatalf("setting external tag: %s", err)
					}
				},
				Config: testAccInstanceConfig_tagsIgnoreChangesEmptyValue(rName, ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					testAccCheckInstanceAPITagValue(ctx, t, &v, "Step", ""),
					testAccCheckInstanceAPITagValue(ctx, t, &v, "stagingState", "CHANGED"),
				),
			},
		},
	})
}

func TestAccEC2Instance_changeInstanceType(t *testing.T) {
	ctx := acctest.Context(t)
	var before, after awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_instanceType(rName, "t2.medium"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &before),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrInstanceType), knownvalue.StringExact("t2.medium")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("public_dns"), knownvalue.NotNull()),
					tfstatecheck.ExpectNotKnownValue(resourceName, tfjsonpath.New("public_dns"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("public_ip"), knownvalue.NotNull()),
					tfstatecheck.ExpectNotKnownValue(resourceName, tfjsonpath.New("public_ip"), knownvalue.StringExact("")),
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
			{
				Config: testAccInstanceConfig_instanceType(rName, "t2.large"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &after),
					testAccCheckInstanceNotRecreated(&before, &after),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
						plancheck.ExpectUnknownValue(resourceName, tfjsonpath.New("public_dns")),
						plancheck.ExpectUnknownValue(resourceName, tfjsonpath.New("public_ip")),
					},
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrInstanceType), knownvalue.StringExact("t2.large")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("public_dns"), knownvalue.NotNull()),
					tfstatecheck.ExpectNotKnownValue(resourceName, tfjsonpath.New("public_dns"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("public_ip"), knownvalue.NotNull()),
					tfstatecheck.ExpectNotKnownValue(resourceName, tfjsonpath.New("public_ip"), knownvalue.StringExact("")),
				},
			},
		},
	})
}

func TestAccEC2Instance_changeInstanceTypeReplace(t *testing.T) {
	ctx := acctest.Context(t)
	var before, after awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_typeReplace(rName, "m5.2xlarge"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &before),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrInstanceType), knownvalue.StringExact("m5.2xlarge")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("public_dns"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("public_ip"), knownvalue.StringExact("")),
				},
			},
			{
				Config: testAccInstanceConfig_typeReplace(rName, "m6g.2xlarge"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &after),
					testAccCheckInstanceRecreated(&before, &after),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionDestroyBeforeCreate),
					},
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrInstanceType), knownvalue.StringExact("m6g.2xlarge")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("public_dns"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("public_ip"), knownvalue.StringExact("")),
				},
			},
		},
	})
}

func TestAccEC2Instance_changeInstanceTypeAndUserData(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_typeAndUserData(rName, "t2.medium", "hello world"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrInstanceType), knownvalue.StringExact("t2.medium")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("public_dns"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("public_ip"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("user_data"), knownvalue.StringExact("hello world")),
				},
			},
			{
				Config: testAccInstanceConfig_typeAndUserData(rName, "t2.large", "new world"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("public_dns"), knownvalue.StringExact("")),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("public_ip"), knownvalue.StringExact("")),
					},
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrInstanceType), knownvalue.StringExact("t2.large")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("public_dns"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("public_ip"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("user_data"), knownvalue.StringExact("new world")),
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data", "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_changeInstanceTypeAndUserDataBase64(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_typeAndUserDataBase64(rName, "t2.medium", "hello world"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, names.AttrInstanceType, "t2.medium"),
					resource.TestCheckResourceAttr(resourceName, "user_data_base64", "aGVsbG8gd29ybGQ="),
				),
			},
			{
				Config: testAccInstanceConfig_typeAndUserDataBase64(rName, "t2.large", "new world"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, names.AttrInstanceType, "t2.large"),
					resource.TestCheckResourceAttr(resourceName, "user_data_base64", "bmV3IHdvcmxk"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data", "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_EBSRootDevice_basic(t *testing.T) {
	ctx := acctest.Context(t)
	var instance awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_ebsRootDeviceBasic(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &instance),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.#", "1"),
					resource.TestCheckResourceAttrSet(resourceName, "root_block_device.0.delete_on_termination"),
					resource.TestCheckResourceAttrSet(resourceName, "root_block_device.0.encrypted"),
					resource.TestCheckResourceAttrSet(resourceName, "root_block_device.0.iops"),
					resource.TestCheckResourceAttrSet(resourceName, "root_block_device.0.volume_size"),
					resource.TestCheckResourceAttrSet(resourceName, "root_block_device.0.volume_type"),
					resource.TestCheckResourceAttrSet(resourceName, "root_block_device.0.volume_id"),
					resource.TestCheckResourceAttrSet(resourceName, "root_block_device.0.device_name"),
				),
			},
		},
	})
}

func TestAccEC2Instance_EBSRootDevice_modifySize(t *testing.T) {
	ctx := acctest.Context(t)
	var original, updated awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	volumeType := "gp2"

	originalSize := "30"
	updatedSize := "32"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_rootBlockDevice(rName, originalSize, acctest.CtTrue, volumeType),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &original),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.volume_size", originalSize),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.delete_on_termination", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.volume_type", volumeType),
				),
			},
			{
				Config: testAccInstanceConfig_rootBlockDevice(rName, updatedSize, acctest.CtTrue, volumeType),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &updated),
					testAccCheckInstanceNotRecreated(&original, &updated),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.volume_size", updatedSize),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.delete_on_termination", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.volume_type", volumeType),
				),
			},
		},
	})
}

func TestAccEC2Instance_EBSRootDevice_modifyType(t *testing.T) {
	ctx := acctest.Context(t)
	var original, updated awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	volumeSize := "30"

	originalType := "gp2"
	updatedType := "standard"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_rootBlockDevice(rName, volumeSize, acctest.CtTrue, originalType),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &original),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.volume_size", volumeSize),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.delete_on_termination", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.volume_type", originalType),
				),
			},
			{
				Config: testAccInstanceConfig_rootBlockDevice(rName, volumeSize, acctest.CtTrue, updatedType),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &updated),
					testAccCheckInstanceNotRecreated(&original, &updated),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.volume_size", volumeSize),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.delete_on_termination", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.volume_type", updatedType),
				),
			},
		},
	})
}

func TestAccEC2Instance_EBSRootDeviceModifyIOPS_io1(t *testing.T) {
	ctx := acctest.Context(t)
	var original, updated awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	volumeSize := "30"

	volumeType := "io1"

	originalIOPS := "100"
	updatedIOPS := "200"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_rootBlockDeviceIOPS(rName, volumeSize, acctest.CtTrue, volumeType, originalIOPS),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &original),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.volume_size", volumeSize),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.delete_on_termination", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.volume_type", volumeType),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.iops", originalIOPS),
				),
			},
			{
				Config: testAccInstanceConfig_rootBlockDeviceIOPS(rName, volumeSize, acctest.CtTrue, volumeType, updatedIOPS),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &updated),
					testAccCheckInstanceNotRecreated(&original, &updated),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.volume_size", volumeSize),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.delete_on_termination", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.volume_type", volumeType),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.iops", updatedIOPS),
				),
			},
		},
	})
}

func TestAccEC2Instance_EBSRootDeviceModifyIOPS_io2(t *testing.T) {
	ctx := acctest.Context(t)
	var original, updated awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	volumeSize := "30"
	volumeType := "io2"

	originalIOPS := "100"
	updatedIOPS := "200"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_rootBlockDeviceIOPS(rName, volumeSize, acctest.CtTrue, volumeType, originalIOPS),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &original),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.volume_size", volumeSize),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.delete_on_termination", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.volume_type", volumeType),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.iops", originalIOPS),
				),
			},
			{
				Config: testAccInstanceConfig_rootBlockDeviceIOPS(rName, volumeSize, acctest.CtTrue, volumeType, updatedIOPS),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &updated),
					testAccCheckInstanceNotRecreated(&original, &updated),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.volume_size", volumeSize),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.delete_on_termination", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.volume_type", volumeType),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.iops", updatedIOPS),
				),
			},
		},
	})
}

func TestAccEC2Instance_EBSRootDeviceModifyThroughput_gp3(t *testing.T) {
	ctx := acctest.Context(t)
	var original, updated awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	volumeSize := "30"

	volumeType := "gp3"

	originalThroughput := "250"
	updatedThroughput := "300"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_rootBlockDeviceThroughput(rName, volumeSize, acctest.CtTrue, volumeType, originalThroughput),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &original),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.volume_size", volumeSize),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.delete_on_termination", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.volume_type", volumeType),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.throughput", originalThroughput),
				),
			},
			{
				Config: testAccInstanceConfig_rootBlockDeviceThroughput(rName, volumeSize, acctest.CtTrue, volumeType, updatedThroughput),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &updated),
					testAccCheckInstanceNotRecreated(&original, &updated),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.volume_size", volumeSize),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.delete_on_termination", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.volume_type", volumeType),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.throughput", updatedThroughput),
				),
			},
		},
	})
}

func TestAccEC2Instance_EBSRootDevice_modifyDeleteOnTermination(t *testing.T) {
	ctx := acctest.Context(t)
	var original, updated awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	volumeSize := "30"
	volumeType := "gp2"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_rootBlockDevice(rName, volumeSize, acctest.CtFalse, volumeType),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &original),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.volume_size", volumeSize),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.delete_on_termination", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.volume_type", volumeType),
				),
			},
			{
				Config: testAccInstanceConfig_rootBlockDevice(rName, volumeSize, acctest.CtTrue, volumeType),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &updated),
					testAccCheckInstanceNotRecreated(&original, &updated),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.volume_size", volumeSize),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.delete_on_termination", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.volume_type", volumeType),
				),
			},
		},
	})
}

func TestAccEC2Instance_EBSRootDevice_modifyAll(t *testing.T) {
	ctx := acctest.Context(t)
	var original, updated awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	originalSize := "30"
	updatedSize := "32"

	originalType := "gp2"
	updatedType := "io1"

	updatedIOPS := "200"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_rootBlockDevice(rName, originalSize, acctest.CtFalse, originalType),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &original),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.volume_size", originalSize),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.delete_on_termination", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.volume_type", originalType),
				),
			},
			{
				Config: testAccInstanceConfig_rootBlockDeviceIOPS(rName, updatedSize, acctest.CtTrue, updatedType, updatedIOPS),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &updated),
					testAccCheckInstanceNotRecreated(&original, &updated),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.volume_size", updatedSize),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.delete_on_termination", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.volume_type", updatedType),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.iops", updatedIOPS),
				),
			},
		},
	})
}

func TestAccEC2Instance_EBSRootDeviceMultipleBlockDevices_modifySize(t *testing.T) {
	ctx := acctest.Context(t)
	var before, after awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	updatedRootVolumeSize := "14"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_blockDevicesDeleteOnTerminate(rName, "10", acctest.CtTrue),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &before),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.volume_size", "10"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "ebs_block_device.*", map[string]string{
						names.AttrVolumeSize: "9",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "ebs_block_device.*", map[string]string{
						names.AttrVolumeSize: "10",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "ebs_block_device.*", map[string]string{
						names.AttrVolumeSize: "12",
					}),
				),
			},
			{
				Config: testAccInstanceConfig_blockDevicesDeleteOnTerminate(rName, updatedRootVolumeSize, acctest.CtTrue),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &after),
					testAccCheckInstanceNotRecreated(&before, &after),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.volume_size", updatedRootVolumeSize),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "ebs_block_device.*", map[string]string{
						names.AttrVolumeSize: "9",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "ebs_block_device.*", map[string]string{
						names.AttrVolumeSize: "10",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "ebs_block_device.*", map[string]string{
						names.AttrVolumeSize: "12",
					}),
				),
			},
		},
	})
}

func TestAccEC2Instance_EBSRootDeviceMultipleBlockDevices_modifyDeleteOnTermination(t *testing.T) {
	ctx := acctest.Context(t)
	var before, after awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_blockDevicesDeleteOnTerminate(rName, "10", acctest.CtFalse),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &before),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.volume_size", "10"),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.delete_on_termination", acctest.CtFalse),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "ebs_block_device.*", map[string]string{
						names.AttrVolumeSize: "9",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "ebs_block_device.*", map[string]string{
						names.AttrVolumeSize: "10",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "ebs_block_device.*", map[string]string{
						names.AttrVolumeSize: "12",
					}),
				),
			},
			{
				Config: testAccInstanceConfig_blockDevicesDeleteOnTerminate(rName, "10", acctest.CtTrue),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &after),
					testAccCheckInstanceNotRecreated(&before, &after),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.volume_size", "10"),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.delete_on_termination", acctest.CtTrue),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "ebs_block_device.*", map[string]string{
						names.AttrVolumeSize: "9",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "ebs_block_device.*", map[string]string{
						names.AttrVolumeSize: "10",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "ebs_block_device.*", map[string]string{
						names.AttrVolumeSize: "12",
					}),
				),
			},
		},
	})
}

// Test to validate fix for GH-ISSUE #1318 (dynamic ebs_block_devices forcing replacement after state refresh)
func TestAccEC2Instance_EBSRootDevice_multipleDynamicEBSBlockDevices(t *testing.T) {
	ctx := acctest.Context(t)
	var instance awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_dynamicEBSBlockDevices(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &instance),
					resource.TestCheckResourceAttr(resourceName, "ebs_block_device.#", "3"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "ebs_block_device.*", map[string]string{
						names.AttrDeleteOnTermination: acctest.CtTrue,
						names.AttrDeviceName:          "/dev/sdd",
						names.AttrEncrypted:           acctest.CtFalse,
						names.AttrIOPS:                "100",
						names.AttrVolumeSize:          "10",
						names.AttrVolumeType:          "gp2",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "ebs_block_device.*", map[string]string{
						names.AttrDeleteOnTermination: acctest.CtTrue,
						names.AttrDeviceName:          "/dev/sdc",
						names.AttrEncrypted:           acctest.CtFalse,
						names.AttrIOPS:                "100",
						names.AttrVolumeSize:          "10",
						names.AttrVolumeType:          "gp2",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "ebs_block_device.*", map[string]string{
						names.AttrDeleteOnTermination: acctest.CtTrue,
						names.AttrDeviceName:          "/dev/sdb",
						names.AttrEncrypted:           acctest.CtFalse,
						names.AttrIOPS:                "100",
						names.AttrVolumeSize:          "10",
						names.AttrVolumeType:          "gp2",
					}),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_gp3RootBlockDevice(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	testCheck := func() resource.TestCheckFunc {
		return func(*terraform.State) error {
			// Map out the block devices by name, which should be unique.
			blockDevices := make(map[string]awstypes.InstanceBlockDeviceMapping)
			for _, blockDevice := range v.BlockDeviceMappings {
				blockDevices[aws.ToString(blockDevice.DeviceName)] = blockDevice
			}

			// Check if the root block device exists.
			if _, ok := blockDevices["/dev/xvda"]; !ok {
				return fmt.Errorf("block device doesn't exist: /dev/xvda")
			}

			return nil
		}
	}

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_gp3RootBlockDevice(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.volume_size", "10"),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.volume_type", "gp3"),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.iops", "4000"),
					resource.TestCheckResourceAttr(resourceName, "root_block_device.0.throughput", "300"),
					testCheck(),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_PrimaryNetworkInterface_basic(t *testing.T) {
	ctx := acctest.Context(t)
	var instance awstypes.Instance
	var eni awstypes.NetworkInterface
	resourceName := "aws_instance.test"
	eniResourceName := "aws_network_interface.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_primaryNetworkInterface_basic(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &instance),
					testAccCheckNetworkInterfaceExists(ctx, t, eniResourceName, &eni),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("network_interface"), knownvalue.SetExact([]knownvalue.Check{})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("primary_network_interface_id"), knownvalue.StringRegexp(regexache.MustCompile(`^eni-[0-9a-f]+$`))),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("primary_network_interface"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							names.AttrDeleteOnTermination: knownvalue.Bool(false),
							names.AttrNetworkInterfaceID:  knownvalue.StringRegexp(regexache.MustCompile(`^eni-[0-9a-f]+$`)),
						}),
					})),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("primary_network_interface").AtSliceIndex(0).AtMapKey(names.AttrNetworkInterfaceID), resourceName, tfjsonpath.New("primary_network_interface_id"), compare.ValuesSame()),
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_NetworkInterface_primaryNetworkInterface(t *testing.T) {
	ctx := acctest.Context(t)
	var instance awstypes.Instance
	var eni awstypes.NetworkInterface
	resourceName := "aws_instance.test"
	eniResourceName := "aws_network_interface.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_networkInterface_primaryNetworkInterface(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &instance),
					testAccCheckNetworkInterfaceExists(ctx, t, eniResourceName, &eni),
					resource.TestCheckResourceAttr(resourceName, "network_interface.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "network_interface.*", map[string]string{
						"device_index":       "0",
						"network_card_index": "0",
					}),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("network_interface"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							names.AttrDeleteOnTermination: knownvalue.Bool(false),
							"device_index":                knownvalue.Int64Exact(0),
							"network_card_index":          knownvalue.Int64Exact(0),
							names.AttrNetworkInterfaceID:  knownvalue.StringRegexp(regexache.MustCompile(`^eni-[0-9a-f]+$`)),
						}),
					})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("primary_network_interface_id"), knownvalue.StringRegexp(regexache.MustCompile(`^eni-[0-9a-f]+$`))),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("network_interface").AtSliceIndex(0).AtMapKey(names.AttrNetworkInterfaceID), resourceName, tfjsonpath.New("primary_network_interface_id"), compare.ValuesSame()),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("primary_network_interface_id"), eniResourceName, tfjsonpath.New(names.AttrID), compare.ValuesSame()),
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"network_interface", "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_NetworkInterface_networkCardIndex(t *testing.T) {
	ctx := acctest.Context(t)
	var instance awstypes.Instance
	resourceName := "aws_instance.test"
	eniResourceName := "aws_network_interface.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	// https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/using-eni.html#network-cards.
	// Only specialized (and expensive) instance types support multiple network cards (and hence network_card_index > 0).
	// Don't attempt to test with such instance types.
	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_networkInterface_networkCardIndex(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &instance),
					resource.TestCheckResourceAttr(resourceName, "network_interface.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "network_interface.*", map[string]string{
						"device_index":       "0",
						"network_card_index": "0",
					}),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("network_interface"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							names.AttrDeleteOnTermination: knownvalue.Bool(false),
							"device_index":                knownvalue.Int64Exact(0),
							"network_card_index":          knownvalue.Int64Exact(0),
							names.AttrNetworkInterfaceID:  knownvalue.StringRegexp(regexache.MustCompile(`^eni-[0-9a-f]+$`)),
						}),
					})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("primary_network_interface_id"), knownvalue.StringRegexp(regexache.MustCompile(`^eni-[0-9a-f]+$`))),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("network_interface").AtSliceIndex(0).AtMapKey(names.AttrNetworkInterfaceID), resourceName, tfjsonpath.New("primary_network_interface_id"), compare.ValuesSame()),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("primary_network_interface_id"), eniResourceName, tfjsonpath.New(names.AttrID), compare.ValuesSame()),
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"network_interface", "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_NetworkInterface_primaryNetworkInterfaceSourceDestCheck(t *testing.T) {
	ctx := acctest.Context(t)
	var instance awstypes.Instance
	var eni awstypes.NetworkInterface
	resourceName := "aws_instance.test"
	eniResourceName := "aws_network_interface.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_networkInterface_primaryNetworkInterfaceSourceDestCheck(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &instance),
					testAccCheckNetworkInterfaceExists(ctx, t, eniResourceName, &eni),
					resource.TestCheckResourceAttr(resourceName, "source_dest_check", acctest.CtFalse),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"network_interface", "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_NetworkInterface_attachSecondaryInterface_inlineAttachment(t *testing.T) {
	ctx := acctest.Context(t)
	var before, after awstypes.Instance
	var eniPrimary awstypes.NetworkInterface
	var eniSecondary awstypes.NetworkInterface
	resourceName := "aws_instance.test"
	eniPrimaryResourceName := "aws_network_interface.primary"
	eniSecondaryResourceName := "aws_network_interface.secondary"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_networkInterface_attachSecondaryNetworkInterface_inlineAttachment_Setup(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &before),
					testAccCheckNetworkInterfaceExists(ctx, t, eniPrimaryResourceName, &eniPrimary),
					testAccCheckNetworkInterfaceExists(ctx, t, eniSecondaryResourceName, &eniSecondary),
					resource.TestCheckResourceAttr(resourceName, "network_interface.#", "1"),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("network_interface"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							names.AttrDeleteOnTermination: knownvalue.Bool(false),
							"device_index":                knownvalue.Int64Exact(0),
							"network_card_index":          knownvalue.Int64Exact(0),
							names.AttrNetworkInterfaceID:  knownvalue.StringRegexp(regexache.MustCompile(`^eni-[0-9a-f]+$`)),
						}),
					})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("primary_network_interface_id"), knownvalue.StringRegexp(regexache.MustCompile(`^eni-[0-9a-f]+$`))),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("network_interface").AtSliceIndex(0).AtMapKey(names.AttrNetworkInterfaceID), resourceName, tfjsonpath.New("primary_network_interface_id"), compare.ValuesSame()),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("primary_network_interface_id"), eniPrimaryResourceName, tfjsonpath.New(names.AttrID), compare.ValuesSame()),

					statecheck.ExpectKnownValue(eniSecondaryResourceName, tfjsonpath.New("attachment"), knownvalue.SetExact([]knownvalue.Check{})),
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"network_interface", "user_data_replace_on_change"},
			},
			{
				Config: testAccInstanceConfig_networkInterface_attachSecondaryNetworkInterface_inlineAttachment(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &after),
					testAccCheckNetworkInterfaceExists(ctx, t, eniPrimaryResourceName, &eniPrimary),
					testAccCheckNetworkInterfaceExists(ctx, t, eniSecondaryResourceName, &eniSecondary),
					resource.TestCheckResourceAttr(resourceName, "network_interface.#", "1"),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("network_interface"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							names.AttrDeleteOnTermination: knownvalue.Bool(false),
							"device_index":                knownvalue.Int64Exact(0),
							"network_card_index":          knownvalue.Int64Exact(0),
							names.AttrNetworkInterfaceID:  knownvalue.StringRegexp(regexache.MustCompile(`^eni-[0-9a-f]+$`)),
						}),
					})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("primary_network_interface_id"), knownvalue.StringRegexp(regexache.MustCompile(`^eni-[0-9a-f]+$`))),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("network_interface").AtSliceIndex(0).AtMapKey(names.AttrNetworkInterfaceID), resourceName, tfjsonpath.New("primary_network_interface_id"), compare.ValuesSame()),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("primary_network_interface_id"), eniPrimaryResourceName, tfjsonpath.New(names.AttrID), compare.ValuesSame()),

					statecheck.ExpectKnownValue(eniSecondaryResourceName, tfjsonpath.New("attachment"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"attachment_id":      knownvalue.NotNull(),
							"device_index":       knownvalue.Int64Exact(1),
							"instance":           knownvalue.NotNull(),
							"network_card_index": knownvalue.Int64Exact(0),
						}),
					})),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New(names.AttrID), eniSecondaryResourceName, tfjsonpath.New("attachment").AtSliceIndex(0).AtMapKey("instance"), compare.ValuesSame()),
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"network_interface", "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_NetworkInterface_attachSecondaryInterface_attachmentResource(t *testing.T) {
	ctx := acctest.Context(t)
	var before, after awstypes.Instance
	var eniPrimary awstypes.NetworkInterface
	var eniSecondary awstypes.NetworkInterface
	resourceName := "aws_instance.test"
	eniPrimaryResourceName := "aws_network_interface.primary"
	eniSecondaryResourceName := "aws_network_interface.secondary"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_networkInterface_attachSecondaryNetworkInterface_attachmentResource_Setup(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &before),
					testAccCheckNetworkInterfaceExists(ctx, t, eniPrimaryResourceName, &eniPrimary),
					testAccCheckNetworkInterfaceExists(ctx, t, eniSecondaryResourceName, &eniSecondary),
					resource.TestCheckResourceAttr(resourceName, "network_interface.#", "1"),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("network_interface"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							names.AttrDeleteOnTermination: knownvalue.Bool(false),
							"device_index":                knownvalue.Int64Exact(0),
							"network_card_index":          knownvalue.Int64Exact(0),
							names.AttrNetworkInterfaceID:  knownvalue.StringRegexp(regexache.MustCompile(`^eni-[0-9a-f]+$`)),
						}),
					})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("primary_network_interface_id"), knownvalue.StringRegexp(regexache.MustCompile(`^eni-[0-9a-f]+$`))),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("network_interface").AtSliceIndex(0).AtMapKey(names.AttrNetworkInterfaceID), resourceName, tfjsonpath.New("primary_network_interface_id"), compare.ValuesSame()),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("primary_network_interface_id"), eniPrimaryResourceName, tfjsonpath.New(names.AttrID), compare.ValuesSame()),

					statecheck.ExpectKnownValue(eniSecondaryResourceName, tfjsonpath.New("attachment"), knownvalue.SetExact([]knownvalue.Check{})),
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"network_interface", "user_data_replace_on_change"},
			},
			{
				Config: testAccInstanceConfig_networkInterface_attachSecondaryNetworkInterface_attachmentResource(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &after),
					testAccCheckNetworkInterfaceExists(ctx, t, eniPrimaryResourceName, &eniPrimary),
					testAccCheckNetworkInterfaceExists(ctx, t, eniSecondaryResourceName, &eniSecondary),
					resource.TestCheckResourceAttr(resourceName, "network_interface.#", "1"),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("network_interface"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							names.AttrDeleteOnTermination: knownvalue.Bool(false),
							"device_index":                knownvalue.Int64Exact(0),
							"network_card_index":          knownvalue.Int64Exact(0),
							names.AttrNetworkInterfaceID:  knownvalue.StringRegexp(regexache.MustCompile(`^eni-[0-9a-f]+$`)),
						}),
					})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("primary_network_interface_id"), knownvalue.StringRegexp(regexache.MustCompile(`^eni-[0-9a-f]+$`))),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("network_interface").AtSliceIndex(0).AtMapKey(names.AttrNetworkInterfaceID), resourceName, tfjsonpath.New("primary_network_interface_id"), compare.ValuesSame()),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("primary_network_interface_id"), eniPrimaryResourceName, tfjsonpath.New(names.AttrID), compare.ValuesSame()),

					statecheck.ExpectKnownValue("aws_network_interface_attachment.secondary", tfjsonpath.New("device_index"), knownvalue.Int64Exact(1)),
					statecheck.CompareValuePairs("aws_network_interface_attachment.secondary", tfjsonpath.New(names.AttrInstanceID), resourceName, tfjsonpath.New(names.AttrID), compare.ValuesSame()),
					statecheck.CompareValuePairs("aws_network_interface_attachment.secondary", tfjsonpath.New(names.AttrNetworkInterfaceID), eniSecondaryResourceName, tfjsonpath.New(names.AttrID), compare.ValuesSame()),
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"network_interface", "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_NetworkInterface_addSecondaryInterface(t *testing.T) {
	ctx := acctest.Context(t)
	var before, after awstypes.Instance
	var eniPrimary awstypes.NetworkInterface
	var eniSecondary awstypes.NetworkInterface
	resourceName := "aws_instance.test"
	eniPrimaryResourceName := "aws_network_interface.primary"
	eniSecondaryResourceName := "aws_network_interface.secondary"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_networkInterface_addSecondaryNetworkInterfaceBefore(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &before),
					testAccCheckNetworkInterfaceExists(ctx, t, eniPrimaryResourceName, &eniPrimary),
					testAccCheckNetworkInterfaceExists(ctx, t, eniSecondaryResourceName, &eniSecondary),
					resource.TestCheckResourceAttr(resourceName, "network_interface.#", "1"),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("network_interface"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							names.AttrDeleteOnTermination: knownvalue.Bool(false),
							"device_index":                knownvalue.Int64Exact(0),
							"network_card_index":          knownvalue.Int64Exact(0),
							names.AttrNetworkInterfaceID:  knownvalue.StringRegexp(regexache.MustCompile(`^eni-[0-9a-f]+$`)),
						}),
					})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("primary_network_interface_id"), knownvalue.StringRegexp(regexache.MustCompile(`^eni-[0-9a-f]+$`))),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("network_interface").AtSliceIndex(0).AtMapKey(names.AttrNetworkInterfaceID), resourceName, tfjsonpath.New("primary_network_interface_id"), compare.ValuesSame()),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("primary_network_interface_id"), eniPrimaryResourceName, tfjsonpath.New(names.AttrID), compare.ValuesSame()),
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"network_interface", "user_data_replace_on_change"},
			},
			{
				Config: testAccInstanceConfig_networkInterface_addSecondaryNetworkInterface(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &after),
					testAccCheckNetworkInterfaceExists(ctx, t, eniPrimaryResourceName, &eniPrimary),
					testAccCheckNetworkInterfaceExists(ctx, t, eniSecondaryResourceName, &eniSecondary),
					resource.TestCheckResourceAttr(resourceName, "network_interface.#", "2"),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("network_interface"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							names.AttrDeleteOnTermination: knownvalue.Bool(false),
							"device_index":                knownvalue.Int64Exact(0),
							"network_card_index":          knownvalue.Int64Exact(0),
							names.AttrNetworkInterfaceID:  knownvalue.StringRegexp(regexache.MustCompile(`^eni-[0-9a-f]+$`)),
						}),
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							names.AttrDeleteOnTermination: knownvalue.Bool(false),
							"device_index":                knownvalue.Int64Exact(1),
							"network_card_index":          knownvalue.Int64Exact(0),
							names.AttrNetworkInterfaceID:  knownvalue.StringRegexp(regexache.MustCompile(`^eni-[0-9a-f]+$`)),
						}),
					})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("primary_network_interface_id"), knownvalue.StringRegexp(regexache.MustCompile(`^eni-[0-9a-f]+$`))),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("network_interface").AtSliceIndex(0).AtMapKey(names.AttrNetworkInterfaceID), resourceName, tfjsonpath.New("primary_network_interface_id"), compare.ValuesSame()),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("primary_network_interface_id"), eniPrimaryResourceName, tfjsonpath.New(names.AttrID), compare.ValuesSame()),
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionReplace),
					},
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"network_interface", "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_SecondaryNetworkInterface_multiple(t *testing.T) {
	ctx := acctest.Context(t)
	acctest.SkipIfEnvVarNotSet(t, "TF_AWS_EC2_SECONDARY_NETWORK_INTERFACE_ENABLED")
	instanceType := acctest.SkipIfEnvVarNotSet(t, "TF_AWS_EC2_SECONDARY_NETWORK_INTERFACE_INSTANCE_TYPE")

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
				Config: testAccInstanceConfig_secondaryNetworkInterface_multiple(rName, instanceType),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &instance),
					resource.TestCheckResourceAttr(resourceName, "secondary_network_interface.#", "4"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "secondary_network_interface.*", map[string]string{
						"network_card_index":          "1",
						"device_index":                "0",
						"interface_type":              "secondary",
						names.AttrDeleteOnTermination: acctest.CtTrue,
						"private_ip_address_count":    "1",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "secondary_network_interface.*", map[string]string{
						"network_card_index":          "2",
						"device_index":                "0",
						"interface_type":              "secondary",
						names.AttrDeleteOnTermination: acctest.CtTrue,
						"private_ip_address_count":    "2",
					}),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"network_interface", "additional_info", "user_data_replace_on_change"},
			},
		},
	})
}

// https://github.com/hashicorp/terraform/issues/3205
func TestAccEC2Instance_addSecurityGroupNetworkInterface(t *testing.T) {
	ctx := acctest.Context(t)
	var before, after awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_addSecurityGroupBefore(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &before),
					resource.TestCheckResourceAttr(resourceName, "vpc_security_group_ids.#", "1"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
			{
				Config: testAccInstanceConfig_addSecurityGroupAfter(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &after),
					resource.TestCheckResourceAttr(resourceName, "vpc_security_group_ids.#", "2"),
				),
			},
		},
	})
}

// Reference: https://github.com/hashicorp/terraform-provider-aws/issues/7063
func TestAccEC2Instance_NewNetworkInterface_publicIPAndSecondaryPrivateIPs(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_publicAndPrivateSecondaryIPs(rName, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "associate_public_ip_address", acctest.CtTrue),
					resource.TestCheckResourceAttrSet(resourceName, "public_ip"),
					resource.TestCheckResourceAttr(resourceName, "secondary_private_ips.#", "2"),
				),
			},
			{
				Config: testAccInstanceConfig_publicAndPrivateSecondaryIPs(rName, false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "associate_public_ip_address", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "public_ip", ""),
					resource.TestCheckResourceAttr(resourceName, "secondary_private_ips.#", "2"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

// Reference: https://github.com/hashicorp/terraform-provider-aws/issues/7063
func TestAccEC2Instance_NewNetworkInterface_emptyPrivateIPAndSecondaryPrivateIPs(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	secondaryIPs := fmt.Sprintf("%q, %q", "10.1.1.42", "10.1.1.43")

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_privateIPAndSecondaryIPsNullPrivate(rName, secondaryIPs),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttrSet(resourceName, "private_ip"),
					resource.TestCheckResourceAttr(resourceName, "secondary_private_ips.#", "2"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

// Reference: https://github.com/hashicorp/terraform-provider-aws/issues/7063
func TestAccEC2Instance_NewNetworkInterface_emptyPrivateIPAndSecondaryPrivateIPsUpdate(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	secondaryIP := fmt.Sprintf("%q", "10.1.1.42")
	secondaryIPs := fmt.Sprintf("%s, %q", secondaryIP, "10.1.1.43")

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_privateIPAndSecondaryIPsNullPrivate(rName, secondaryIPs),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttrSet(resourceName, "private_ip"),
					resource.TestCheckResourceAttr(resourceName, "secondary_private_ips.#", "2"),
				),
			},
			{
				Config: testAccInstanceConfig_privateIPAndSecondaryIPsNullPrivate(rName, ""),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttrSet(resourceName, "private_ip"),
					resource.TestCheckResourceAttr(resourceName, "secondary_private_ips.#", "0"),
				),
			},
			{
				Config: testAccInstanceConfig_privateIPAndSecondaryIPsNullPrivate(rName, secondaryIP),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttrSet(resourceName, "private_ip"),
					resource.TestCheckResourceAttr(resourceName, "secondary_private_ips.#", "1"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

// Reference: https://github.com/hashicorp/terraform-provider-aws/issues/7063
func TestAccEC2Instance_NewNetworkInterface_privateIPAndSecondaryPrivateIPs(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	privateIP := "10.1.1.42"
	secondaryIPs := fmt.Sprintf("%q, %q", "10.1.1.43", "10.1.1.44")

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_privateIPAndSecondaryIPs(rName, privateIP, secondaryIPs),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "private_ip", privateIP),
					resource.TestCheckResourceAttr(resourceName, "secondary_private_ips.#", "2"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

// Reference: https://github.com/hashicorp/terraform-provider-aws/issues/7063
func TestAccEC2Instance_NewNetworkInterface_privateIPAndSecondaryPrivateIPsUpdate(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	privateIP := "10.1.1.42"
	secondaryIP := fmt.Sprintf("%q", "10.1.1.43")
	secondaryIPs := fmt.Sprintf("%s, %q", secondaryIP, "10.1.1.44")

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_privateIPAndSecondaryIPs(rName, privateIP, secondaryIPs),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "private_ip", privateIP),
					resource.TestCheckResourceAttr(resourceName, "secondary_private_ips.#", "2"),
				),
			},
			{
				Config: testAccInstanceConfig_privateIPAndSecondaryIPs(rName, privateIP, ""),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttrSet(resourceName, "private_ip"),
					resource.TestCheckResourceAttr(resourceName, "secondary_private_ips.#", "0"),
				),
			},
			{
				Config: testAccInstanceConfig_privateIPAndSecondaryIPs(rName, privateIP, secondaryIP),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "private_ip", privateIP),
					resource.TestCheckResourceAttr(resourceName, "secondary_private_ips.#", "1"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

// https://github.com/hashicorp/terraform-provider-aws/issues/227
func TestAccEC2Instance_AssociatePublic_defaultPrivate(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_associatePublicDefaultPrivate(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "associate_public_ip_address", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "public_ip", ""),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

// https://github.com/hashicorp/terraform-provider-aws/issues/227
func TestAccEC2Instance_AssociatePublic_defaultPublic(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_associatePublicDefaultPublic(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "associate_public_ip_address", acctest.CtTrue),
					resource.TestCheckResourceAttrSet(resourceName, "public_ip"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

// https://github.com/hashicorp/terraform-provider-aws/issues/227
func TestAccEC2Instance_AssociatePublic_explicitPublic(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_associatePublicExplicitPublic(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "associate_public_ip_address", acctest.CtTrue),
					resource.TestCheckResourceAttrSet(resourceName, "public_ip"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

// https://github.com/hashicorp/terraform-provider-aws/issues/227
func TestAccEC2Instance_AssociatePublic_explicitPrivate(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_associatePublicExplicitPrivate(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "associate_public_ip_address", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "public_ip", ""),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

// https://github.com/hashicorp/terraform-provider-aws/issues/227
func TestAccEC2Instance_AssociatePublic_overridePublic(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_associatePublicOverridePublic(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "associate_public_ip_address", acctest.CtTrue),
					resource.TestCheckResourceAttrSet(resourceName, "public_ip"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

// https://github.com/hashicorp/terraform-provider-aws/issues/227
func TestAccEC2Instance_AssociatePublic_overridePrivate(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_associatePublicOverridePrivate(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "associate_public_ip_address", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "public_ip", ""),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_LaunchTemplate_basic(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	launchTemplateResourceName := "aws_launch_template.test"
	amiDataSourceName := "data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64"
	instanceTypeDataSourceName := "data.aws_ec2_instance_type_offering.available"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_templateBasic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttrPair(resourceName, "launch_template.0.id", launchTemplateResourceName, names.AttrID),
					resource.TestCheckResourceAttrPair(resourceName, "launch_template.0.name", launchTemplateResourceName, names.AttrName),
					resource.TestCheckResourceAttr(resourceName, "launch_template.0.version", "$Default"),
					resource.TestCheckResourceAttrPair(resourceName, "ami", amiDataSourceName, names.AttrID),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrInstanceType, instanceTypeDataSourceName, names.AttrInstanceType),
				),
			},
		},
	})
}

func TestAccEC2Instance_LaunchTemplate_overrideTemplate(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	launchTemplateResourceName := "aws_launch_template.test"
	amiDataSourceName := "data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64"
	instanceTypeDataSourceName := "data.aws_ec2_instance_type_offering.small"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_templateOverrideTemplate(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttrPair(resourceName, "launch_template.0.id", launchTemplateResourceName, names.AttrID),
					resource.TestCheckResourceAttrPair(resourceName, "ami", amiDataSourceName, names.AttrID),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrInstanceType, instanceTypeDataSourceName, names.AttrInstanceType),
				),
			},
		},
	})
}

func TestAccEC2Instance_LaunchTemplate_setSpecificVersion(t *testing.T) {
	ctx := acctest.Context(t)
	var v1, v2 awstypes.Instance
	resourceName := "aws_instance.test"
	launchTemplateResourceName := "aws_launch_template.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_templateBasic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v1),
					resource.TestCheckResourceAttrPair(resourceName, "launch_template.0.id", launchTemplateResourceName, names.AttrID),
					resource.TestCheckResourceAttr(resourceName, "launch_template.0.version", "$Default"),
				),
			},
			{
				Config: testAccInstanceConfig_templateSpecificVersion(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v2),
					testAccCheckInstanceNotRecreated(&v1, &v2),
					resource.TestCheckResourceAttrPair(resourceName, "launch_template.0.id", launchTemplateResourceName, names.AttrID),
					resource.TestCheckResourceAttrPair(resourceName, "launch_template.0.version", launchTemplateResourceName, "default_version"),
				),
			},
		},
	})
}

func TestAccEC2Instance_LaunchTemplateModifyTemplate_defaultVersion(t *testing.T) {
	ctx := acctest.Context(t)
	var v1, v2 awstypes.Instance
	resourceName := "aws_instance.test"
	launchTemplateResourceName := "aws_launch_template.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_templateBasic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v1),
					resource.TestCheckResourceAttrPair(resourceName, "launch_template.0.id", launchTemplateResourceName, names.AttrID),
					resource.TestCheckResourceAttr(resourceName, "launch_template.0.version", "$Default"),
				),
			},
			{
				Config: testAccInstanceConfig_templateModifyTemplate(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v2),
					testAccCheckInstanceNotRecreated(&v1, &v2),
					resource.TestCheckResourceAttrPair(resourceName, "launch_template.0.id", launchTemplateResourceName, names.AttrID),
					resource.TestCheckResourceAttr(resourceName, "launch_template.0.version", "$Default"),
				),
			},
		},
	})
}

func TestAccEC2Instance_LaunchTemplate_updateTemplateVersion(t *testing.T) {
	ctx := acctest.Context(t)
	var v1, v2 awstypes.Instance
	resourceName := "aws_instance.test"
	launchTemplateResourceName := "aws_launch_template.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_templateSpecificVersion(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v1),
					resource.TestCheckResourceAttrPair(resourceName, "launch_template.0.id", launchTemplateResourceName, names.AttrID),
					resource.TestCheckResourceAttrPair(resourceName, "launch_template.0.version", launchTemplateResourceName, "default_version"),
				),
			},
			{
				Config: testAccInstanceConfig_templateUpdateVersion(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v2),
					testAccCheckInstanceRecreated(&v1, &v2),
					resource.TestCheckResourceAttrPair(resourceName, "launch_template.0.id", launchTemplateResourceName, names.AttrID),
					resource.TestCheckResourceAttrPair(resourceName, "launch_template.0.version", launchTemplateResourceName, "default_version"),
				),
			},
		},
	})
}

func TestAccEC2Instance_LaunchTemplate_swapIDAndName(t *testing.T) {
	ctx := acctest.Context(t)
	var v1, v2 awstypes.Instance
	resourceName := "aws_instance.test"
	launchTemplateResourceName := "aws_launch_template.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_templateBasic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v1),
					resource.TestCheckResourceAttrPair(resourceName, "launch_template.0.id", launchTemplateResourceName, names.AttrID),
					resource.TestCheckResourceAttrPair(resourceName, "launch_template.0.name", launchTemplateResourceName, names.AttrName),
				),
			},
			{
				Config: testAccInstanceConfig_templateName(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v2),
					testAccCheckInstanceNotRecreated(&v1, &v2),
					resource.TestCheckResourceAttrPair(resourceName, "launch_template.0.id", launchTemplateResourceName, names.AttrID),
					resource.TestCheckResourceAttrPair(resourceName, "launch_template.0.name", launchTemplateResourceName, names.AttrName),
				),
			},
		},
	})
}

func TestAccEC2Instance_LaunchTemplate_iamInstanceProfile(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	launchTemplateResourceName := "aws_launch_template.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_templateWithIAMInstanceProfile(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttrPair(resourceName, "launch_template.0.id", launchTemplateResourceName, names.AttrID),
					resource.TestCheckResourceAttrPair(resourceName, "iam_instance_profile", launchTemplateResourceName, "iam_instance_profile.0.name"),
				),
			},
		},
	})
}

func TestAccEC2Instance_LaunchTemplate_spotAndStop(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	launchTemplateResourceName := "aws_launch_template.test"
	rName := acctest.RandomWithPrefix(t, "tf-acc-test")

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_templateSpotAndStop(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttrPair(resourceName, "launch_template.0.id", launchTemplateResourceName, names.AttrID),
				),
			},
		},
	})
}

func TestAccEC2Instance_LaunchTemplate_vpcSecurityGroup(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	launchTemplateResourceName := "aws_launch_template.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_templateWithVPCSecurityGroups(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttrPair(resourceName, "launch_template.0.id", launchTemplateResourceName, names.AttrID),
				),
			},
		},
	})
}

func TestAccEC2Instance_GetPasswordData_falseToTrue(t *testing.T) {
	ctx := acctest.Context(t)
	var before, after awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	publicKey, _, err := sdkacctest.RandSSHKeyPair(acctest.DefaultEmailAddress)
	if err != nil {
		t.Fatalf("error generating random SSH key: %s", err)
	}

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_getPasswordData(rName, publicKey, false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &before),
					resource.TestCheckResourceAttr(resourceName, "get_password_data", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "password_data", ""),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
			{
				Config: testAccInstanceConfig_getPasswordData(rName, publicKey, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &after),
					testAccCheckInstanceNotRecreated(&before, &after),
					resource.TestCheckResourceAttr(resourceName, "get_password_data", acctest.CtTrue),
					resource.TestCheckResourceAttrSet(resourceName, "password_data"),
				),
			},
		},
	})
}

func TestAccEC2Instance_GetPasswordData_trueToFalse(t *testing.T) {
	ctx := acctest.Context(t)
	var before, after awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	publicKey, _, err := sdkacctest.RandSSHKeyPair(acctest.DefaultEmailAddress)
	if err != nil {
		t.Fatalf("error generating random SSH key: %s", err)
	}

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_getPasswordData(rName, publicKey, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &before),
					resource.TestCheckResourceAttr(resourceName, "get_password_data", acctest.CtTrue),
					resource.TestCheckResourceAttrSet(resourceName, "password_data"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"password_data",
					"get_password_data",
					"user_data_replace_on_change",
				},
			},
			{
				Config: testAccInstanceConfig_getPasswordData(rName, publicKey, false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &after),
					testAccCheckInstanceNotRecreated(&before, &after),
					resource.TestCheckResourceAttr(resourceName, "get_password_data", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "password_data", ""),
				),
			},
		},
	})
}

func TestAccEC2Instance_cpuOptionsAmdSevSnpUnspecifiedToDisabledToEnabledToUnspecified(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			// AMD SEV-SNP currently only supported in us-east-2
			// Ref: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/snp-requirements.html
			acctest.PreCheckRegion(t, endpoints.UsEast2RegionID)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_cpuOptionsAmdSevSnpUnspecified(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cpu_options"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectPartial(map[string]knownvalue.Check{
						"amd_sev_snp": knownvalue.StringExact(""), // empty string set if amd_sev_snp is not specified
					})})),
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
			{
				// test DiffSuppressFunc to suppress "" to "disabled"
				Config: testAccInstanceConfig_cpuOptionsAmdSevSnp(rName, awstypes.AmdSevSnpSpecificationDisabled),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
				},
			},
			{
				// expect recreation when it is enabled
				Config: testAccInstanceConfig_cpuOptionsAmdSevSnp(rName, awstypes.AmdSevSnpSpecificationEnabled),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionReplace),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cpu_options"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectPartial(map[string]knownvalue.Check{
						"amd_sev_snp": tfknownvalue.StringExact(awstypes.AmdSevSnpSpecificationEnabled),
					})})),
				},
			},
			{
				// expect no recreation if the cpu options block is removed
				Config: testAccInstanceConfig_cpuOptionsAmdSevSnpUnspecified(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
				},
			},
		},
	})
}

func TestAccEC2Instance_cpuOptionsAmdSevSnpUnspecifiedToEnabledToDisabledToUnspecified(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			// AMD SEV-SNP currently only supported in us-east-2
			// Ref: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/snp-requirements.html
			acctest.PreCheckRegion(t, endpoints.UsEast2RegionID)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_cpuOptionsAmdSevSnpUnspecified(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cpu_options"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectPartial(map[string]knownvalue.Check{
						"amd_sev_snp": knownvalue.StringExact(""), // empty string set if amd_sev_snp is not specified
					})})),
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
			{
				// expect recreation when it is enabled
				Config: testAccInstanceConfig_cpuOptionsAmdSevSnp(rName, awstypes.AmdSevSnpSpecificationEnabled),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionReplace),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cpu_options"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectPartial(map[string]knownvalue.Check{
						"amd_sev_snp": tfknownvalue.StringExact(awstypes.AmdSevSnpSpecificationEnabled),
					})})),
				},
			},
			{
				// expect recreation when it is disabled
				Config: testAccInstanceConfig_cpuOptionsAmdSevSnp(rName, awstypes.AmdSevSnpSpecificationDisabled),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionReplace),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cpu_options"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectPartial(map[string]knownvalue.Check{
						"amd_sev_snp": tfknownvalue.StringExact(awstypes.AmdSevSnpSpecificationDisabled),
					})})),
				},
			},
			{
				// expect no recreation if the cpu options block is removed
				Config: testAccInstanceConfig_cpuOptionsAmdSevSnpUnspecified(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
				},
			},
		},
	})
}

func TestAccEC2Instance_cpuOptionsAmdSevSnpEnabledToDisabled(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			// AMD SEV-SNP currently only supported in us-east-2
			// Ref: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/snp-requirements.html
			acctest.PreCheckRegion(t, endpoints.UsEast2RegionID)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_cpuOptionsAmdSevSnp(rName, awstypes.AmdSevSnpSpecificationEnabled),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cpu_options"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectPartial(map[string]knownvalue.Check{
						"amd_sev_snp": tfknownvalue.StringExact(awstypes.AmdSevSnpSpecificationEnabled),
					})})),
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
			{
				Config: testAccInstanceConfig_cpuOptionsAmdSevSnp(rName, awstypes.AmdSevSnpSpecificationDisabled),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionReplace),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cpu_options"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectPartial(map[string]knownvalue.Check{
						"amd_sev_snp": tfknownvalue.StringExact(awstypes.AmdSevSnpSpecificationDisabled),
					})})),
				},
			},
		},
	})
}

func TestAccEC2Instance_cpuOptionsAmdSevSnpDisabledToEnabled(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			// AMD SEV-SNP currently only supported in us-east-2
			// Ref: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/snp-requirements.html
			acctest.PreCheckRegion(t, endpoints.UsEast2RegionID)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_cpuOptionsAmdSevSnp(rName, awstypes.AmdSevSnpSpecificationDisabled),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cpu_options"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectPartial(map[string]knownvalue.Check{
						"amd_sev_snp": tfknownvalue.StringExact(awstypes.AmdSevSnpSpecificationDisabled),
					})})),
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
			{
				Config: testAccInstanceConfig_cpuOptionsAmdSevSnp(rName, awstypes.AmdSevSnpSpecificationEnabled),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionReplace),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cpu_options"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectPartial(map[string]knownvalue.Check{
						"amd_sev_snp": tfknownvalue.StringExact(awstypes.AmdSevSnpSpecificationEnabled),
					})})),
				},
			},
		},
	})
}

func TestAccEC2Instance_cpuOptionsAmdSevSnpCoreThreads(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	var (
		originalCoreCount      int32 = 2
		updatedCoreCount       int32 = 3
		originalThreadsPerCore int32 = 2
		updatedThreadsPerCore  int32 = 1
	)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			// AMD SEV-SNP currently only supported in us-east-2
			// Ref: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/snp-requirements.html
			acctest.PreCheckRegion(t, endpoints.UsEast2RegionID)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_cpuOptionsAmdSevSnpCoreThreads(rName, awstypes.AmdSevSnpSpecificationEnabled, originalCoreCount, originalThreadsPerCore),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cpu_options"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectPartial(map[string]knownvalue.Check{
						"amd_sev_snp":      tfknownvalue.StringExact(awstypes.AmdSevSnpSpecificationEnabled),
						"core_count":       knownvalue.Int32Exact(originalCoreCount),
						"threads_per_core": knownvalue.Int32Exact(originalThreadsPerCore),
					})})),
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
			{
				Config: testAccInstanceConfig_cpuOptionsAmdSevSnpCoreThreads(rName, awstypes.AmdSevSnpSpecificationDisabled, updatedCoreCount, updatedThreadsPerCore),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionReplace),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cpu_options"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectPartial(map[string]knownvalue.Check{
						"amd_sev_snp":      tfknownvalue.StringExact(awstypes.AmdSevSnpSpecificationDisabled),
						"core_count":       knownvalue.Int32Exact(updatedCoreCount),
						"threads_per_core": knownvalue.Int32Exact(updatedThreadsPerCore),
					})})),
				},
			},
			{
				Config: testAccInstanceConfig_cpuOptionsAmdSevSnpCoreThreads(rName, awstypes.AmdSevSnpSpecificationDisabled, originalCoreCount, originalThreadsPerCore),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cpu_options"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectPartial(map[string]knownvalue.Check{
						"amd_sev_snp":      tfknownvalue.StringExact(awstypes.AmdSevSnpSpecificationDisabled),
						"core_count":       knownvalue.Int32Exact(originalCoreCount),
						"threads_per_core": knownvalue.Int32Exact(originalThreadsPerCore),
					})})),
				},
			},
		},
	})
}

func TestAccEC2Instance_cpuOptionsCoreThreads(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	var (
		originalCoreCount      int32 = 2
		updatedCoreCount       int32 = 3
		originalThreadsPerCore int32 = 2
		updatedThreadsPerCore  int32 = 1
	)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_cpuOptionsCoreThreads(rName, originalCoreCount, originalThreadsPerCore),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cpu_options"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectPartial(map[string]knownvalue.Check{
						"core_count":       knownvalue.Int32Exact(originalCoreCount),
						"threads_per_core": knownvalue.Int32Exact(originalThreadsPerCore),
					})})),
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
			{
				Config: testAccInstanceConfig_cpuOptionsCoreThreads(rName, updatedCoreCount, updatedThreadsPerCore),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cpu_options"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectPartial(map[string]knownvalue.Check{
						"core_count":       knownvalue.Int32Exact(updatedCoreCount),
						"threads_per_core": knownvalue.Int32Exact(updatedThreadsPerCore),
					})})),
				},
			},
		},
	})
}

func TestAccEC2Instance_cpuOptionsCoreCountOnly(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	var (
		originalCoreCount      int32 = 2
		updatedCoreCount       int32 = 3
		originalThreadsPerCore int32 = 2
	)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_cpuOptionsCoreThreads(rName, originalCoreCount, originalThreadsPerCore),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cpu_options"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectPartial(map[string]knownvalue.Check{
						"core_count":       knownvalue.Int32Exact(originalCoreCount),
						"threads_per_core": knownvalue.Int32Exact(originalThreadsPerCore),
					})})),
				},
			},
			{
				// Update only core_count, keeping threads_per_core the same.
				// This verifies that the provider sends both CoreCount and ThreadsPerCore
				// to the AWS API even when only one of them changes.
				Config: testAccInstanceConfig_cpuOptionsCoreThreads(rName, updatedCoreCount, originalThreadsPerCore),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cpu_options"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectPartial(map[string]knownvalue.Check{
						"core_count":       knownvalue.Int32Exact(updatedCoreCount),
						"threads_per_core": knownvalue.Int32Exact(originalThreadsPerCore),
					})})),
				},
			},
		},
	})
}

func TestAccEC2Instance_cpuOptionsThreadsPerCoreOnly(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	var (
		originalCoreCount      int32 = 2
		originalThreadsPerCore int32 = 2
		updatedThreadsPerCore  int32 = 1
	)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_cpuOptionsCoreThreads(rName, originalCoreCount, originalThreadsPerCore),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cpu_options"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectPartial(map[string]knownvalue.Check{
						"core_count":       knownvalue.Int32Exact(originalCoreCount),
						"threads_per_core": knownvalue.Int32Exact(originalThreadsPerCore),
					})})),
				},
			},
			{
				// Update only threads_per_core, keeping core_count the same.
				// This verifies that the provider sends both CoreCount and ThreadsPerCore
				// to the AWS API even when only one of them changes.
				Config: testAccInstanceConfig_cpuOptionsCoreThreads(rName, originalCoreCount, updatedThreadsPerCore),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cpu_options"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectPartial(map[string]knownvalue.Check{
						"core_count":       knownvalue.Int32Exact(originalCoreCount),
						"threads_per_core": knownvalue.Int32Exact(updatedThreadsPerCore),
					})})),
				},
			},
		},
	})
}

func TestAccEC2Instance_cpuOptionsCoreThreadsUnspecifiedToSpecified(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	var (
		defaultCoreCount      int32 = 4
		defaultThreadsPerCore int32 = 2
	)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_cpuOptionsUnspecified(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cpu_options"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectPartial(map[string]knownvalue.Check{
						"core_count":       knownvalue.Int32Exact(defaultCoreCount),
						"threads_per_core": knownvalue.Int32Exact(defaultThreadsPerCore),
					})})),
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
			{
				Config: testAccInstanceConfig_cpuOptionsCoreThreads(rName, defaultCoreCount, defaultThreadsPerCore),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
				},
			},
		},
	})
}

func TestAccEC2Instance_cpuOptionsNestedVirtualizationUnspecifiedToDisabledToEnabledToUnspecified(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			// Nested virtualization currently only supported in us-west-2
			// Ref: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/nested-virtualization.html
			acctest.PreCheckRegion(t, endpoints.UsWest2RegionID)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_cpuOptionsNestedVirtualizationUnspecified(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cpu_options"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectPartial(map[string]knownvalue.Check{
						"nested_virtualization": knownvalue.StringExact(""), // empty string set if nested_virtualization is not specified
					})})),
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
			{
				// test DiffSuppressFunc to suppress "" to "disabled"
				Config: testAccInstanceConfig_cpuOptionsNestedVirtualization(rName, awstypes.NestedVirtualizationSpecificationDisabled),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
				},
			},
			{
				// expect update when it is enabled
				Config: testAccInstanceConfig_cpuOptionsNestedVirtualization(rName, awstypes.NestedVirtualizationSpecificationEnabled),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cpu_options"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectPartial(map[string]knownvalue.Check{
						"nested_virtualization": tfknownvalue.StringExact(awstypes.NestedVirtualizationSpecificationEnabled),
					})})),
				},
			},
			{
				// expect no recreation if the cpu options block is removed
				Config: testAccInstanceConfig_cpuOptionsNestedVirtualizationUnspecified(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
				},
			},
		},
	})
}

func TestAccEC2Instance_cpuOptionsNestedVirtualizationUnspecifiedToEnabledToDisabledToUnspecified(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			// Nested virtualization currently only supported in us-west-2
			// Ref: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/nested-virtualization.html
			acctest.PreCheckRegion(t, endpoints.UsWest2RegionID)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_cpuOptionsNestedVirtualizationUnspecified(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cpu_options"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectPartial(map[string]knownvalue.Check{
						"nested_virtualization": knownvalue.StringExact(""), // empty string set if nested_virtualization is not specified
					})})),
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
			{
				// expect update when it is enabled
				Config: testAccInstanceConfig_cpuOptionsNestedVirtualization(rName, awstypes.NestedVirtualizationSpecificationEnabled),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cpu_options"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectPartial(map[string]knownvalue.Check{
						"nested_virtualization": tfknownvalue.StringExact(awstypes.NestedVirtualizationSpecificationEnabled),
					})})),
				},
			},
			{
				// update recreation when it is disabled
				Config: testAccInstanceConfig_cpuOptionsNestedVirtualization(rName, awstypes.NestedVirtualizationSpecificationDisabled),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cpu_options"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectPartial(map[string]knownvalue.Check{
						"nested_virtualization": tfknownvalue.StringExact(awstypes.NestedVirtualizationSpecificationDisabled),
					})})),
				},
			},
			{
				// expect no recreation if the cpu options block is removed
				Config: testAccInstanceConfig_cpuOptionsNestedVirtualizationUnspecified(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
				},
			},
		},
	})
}

func TestAccEC2Instance_cpuOptionsNestedVirtualizationEnabledToDisabled(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			// Nested virtualization currently only supported in us-west-2
			// Ref: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/nested-virtualization.html
			acctest.PreCheckRegion(t, endpoints.UsWest2RegionID)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_cpuOptionsNestedVirtualization(rName, awstypes.NestedVirtualizationSpecificationEnabled),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cpu_options"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectPartial(map[string]knownvalue.Check{
						"nested_virtualization": tfknownvalue.StringExact(awstypes.NestedVirtualizationSpecificationEnabled),
					})})),
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
			{
				Config: testAccInstanceConfig_cpuOptionsNestedVirtualization(rName, awstypes.NestedVirtualizationSpecificationDisabled),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cpu_options"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectPartial(map[string]knownvalue.Check{
						"nested_virtualization": tfknownvalue.StringExact(awstypes.NestedVirtualizationSpecificationDisabled),
					})})),
				},
			},
		},
	})
}

func TestAccEC2Instance_cpuOptionsNestedVirtualizationDisabledToEnabled(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			// Nested virtualization currently only supported in us-west-2
			// Ref: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/nested-virtualization.html
			acctest.PreCheckRegion(t, endpoints.UsWest2RegionID)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_cpuOptionsNestedVirtualization(rName, awstypes.NestedVirtualizationSpecificationDisabled),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cpu_options"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectPartial(map[string]knownvalue.Check{
						"nested_virtualization": tfknownvalue.StringExact(awstypes.NestedVirtualizationSpecificationDisabled),
					})})),
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
			{
				Config: testAccInstanceConfig_cpuOptionsNestedVirtualization(rName, awstypes.NestedVirtualizationSpecificationEnabled),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cpu_options"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectPartial(map[string]knownvalue.Check{
						"nested_virtualization": tfknownvalue.StringExact(awstypes.NestedVirtualizationSpecificationEnabled),
					})})),
				},
			},
		},
	})
}

func TestAccEC2Instance_upgradeV6CPUOptions(t *testing.T) {
	ctx := acctest.Context(t)
	var v1, v2 awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:     func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:   acctest.ErrorCheck(t, names.EC2ServiceID),
		CheckDestroy: testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ExternalProviders: map[string]resource.ExternalProvider{
					"aws": {
						Source:            "hashicorp/aws",
						VersionConstraint: "5.95.0",
					},
				},
				Config: testAccInstanceConfig_cpuOptionsCoreLegacy(rName, 2, 2),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v1),
					resource.TestCheckResourceAttr(resourceName, "cpu_options.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "cpu_core_count", strconv.Itoa(2)),
					resource.TestCheckResourceAttr(resourceName, "cpu_threads_per_core", strconv.Itoa(2)),
				),
			},
			{
				Config:                   testAccInstanceConfig_cpuOptionsCoreThreads(rName, 2, 2),
				ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v2),
					resource.TestCheckResourceAttr(resourceName, "cpu_options.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "cpu_options.0.core_count", strconv.Itoa(2)),
					resource.TestCheckResourceAttr(resourceName, "cpu_options.0.threads_per_core", strconv.Itoa(2)),
					resource.TestCheckNoResourceAttr(resourceName, "cpu_core_count"),
					resource.TestCheckNoResourceAttr(resourceName, "cpu_threads_per_core"),
				),
				// The config plan check also ensures that the instance is not recreated
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

func TestAccEC2Instance_CreditSpecificationEmpty_nonBurstable(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_creditSpecificationEmptyNonBurstable(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"credit_specification", "user_data_replace_on_change"},
			},
		},
	})
}

// Reference: https://github.com/hashicorp/terraform-provider-aws/issues/10203
func TestAccEC2Instance_CreditSpecificationUnspecifiedToEmpty_nonBurstable(t *testing.T) {
	ctx := acctest.Context(t)
	var instance awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_creditSpecificationUnspecifiedNonBurstable(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &instance),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
			{
				Config: testAccInstanceConfig_creditSpecificationEmptyNonBurstable(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &instance),
				),
			},
		},
	})
}

func TestAccEC2Instance_CreditSpecification_unspecifiedDefaultsToStandard(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_creditSpecificationUnspecified(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.0.cpu_credits", "standard"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_CreditSpecification_standardCPUCredits(t *testing.T) {
	ctx := acctest.Context(t)
	var first, second awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_creditSpecificationStandardCPUCredits(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &first),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.0.cpu_credits", "standard"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
			{
				Config: testAccInstanceConfig_creditSpecificationUnspecified(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &second),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.0.cpu_credits", "standard"),
				),
			},
		},
	})
}

func TestAccEC2Instance_CreditSpecification_unlimitedCPUCredits(t *testing.T) {
	ctx := acctest.Context(t)
	var first, second awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_creditSpecificationUnlimitedCPUCredits(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &first),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.0.cpu_credits", "unlimited"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
			{
				Config: testAccInstanceConfig_creditSpecificationUnspecified(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &second),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.0.cpu_credits", "unlimited"),
				),
			},
		},
	})
}

func TestAccEC2Instance_CreditSpecificationUnknownCPUCredits_t2(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_creditSpecificationUnknownCPUCredits(rName, "t2.micro"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.0.cpu_credits", "standard"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_CreditSpecificationUnknownCPUCredits_t3(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_creditSpecificationUnknownCPUCredits(rName, "t3.micro"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.0.cpu_credits", "unlimited"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_CreditSpecificationUnknownCPUCredits_t3a(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_creditSpecificationUnknownCPUCredits(rName, "t3a.micro"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.0.cpu_credits", "unlimited"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_CreditSpecificationUnknownCPUCredits_t4g(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_creditSpecificationUnknownCPUCredits(rName, "t4g.micro"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.0.cpu_credits", "standard"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_CreditSpecification_updateCPUCredits(t *testing.T) {
	ctx := acctest.Context(t)
	var first, second, third awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_creditSpecificationStandardCPUCredits(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &first),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.0.cpu_credits", "standard"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
			{
				Config: testAccInstanceConfig_creditSpecificationUnlimitedCPUCredits(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &second),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.0.cpu_credits", "unlimited"),
				),
			},
			{
				Config: testAccInstanceConfig_creditSpecificationStandardCPUCredits(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &third),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.0.cpu_credits", "standard"),
				),
			},
		},
	})
}

func TestAccEC2Instance_CreditSpecification_isNotAppliedToNonBurstable(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_creditSpecificationIsNotAppliedToNonBurstable(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"credit_specification", "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_CreditSpecificationT3_unspecifiedDefaultsToUnlimited(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_creditSpecificationUnspecifiedT3(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.0.cpu_credits", "unlimited"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_CreditSpecificationT3_standardCPUCredits(t *testing.T) {
	ctx := acctest.Context(t)
	var first, second awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_creditSpecificationStandardCPUCreditsT3(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &first),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.0.cpu_credits", "standard"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
			{
				Config: testAccInstanceConfig_creditSpecificationUnspecifiedT3(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &second),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.0.cpu_credits", "standard"),
				),
			},
		},
	})
}

func TestAccEC2Instance_CreditSpecificationT3_unlimitedCPUCredits(t *testing.T) {
	ctx := acctest.Context(t)
	var first, second awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_creditSpecificationUnlimitedCPUCreditsT3(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &first),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.0.cpu_credits", "unlimited"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
			{
				Config: testAccInstanceConfig_creditSpecificationUnspecifiedT3(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &second),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.0.cpu_credits", "unlimited"),
				),
			},
		},
	})
}

func TestAccEC2Instance_CreditSpecificationT3_updateCPUCredits(t *testing.T) {
	ctx := acctest.Context(t)
	var first, second, third awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_creditSpecificationStandardCPUCreditsT3(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &first),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.0.cpu_credits", "standard"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
			{
				Config: testAccInstanceConfig_creditSpecificationUnlimitedCPUCreditsT3(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &second),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.0.cpu_credits", "unlimited"),
				),
			},
			{
				Config: testAccInstanceConfig_creditSpecificationStandardCPUCreditsT3(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &third),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.0.cpu_credits", "standard"),
				),
			},
		},
	})
}

func TestAccEC2Instance_CreditSpecificationStandardCPUCredits_t2Tot3Taint(t *testing.T) {
	ctx := acctest.Context(t)
	var before, after awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_creditSpecificationStandardCPUCredits(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &before),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.0.cpu_credits", "standard"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
			{
				Config: testAccInstanceConfig_creditSpecificationStandardCPUCreditsT3(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &after),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.0.cpu_credits", "standard"),
				),
				Taint: []string{resourceName},
			},
		},
	})
}

func TestAccEC2Instance_CreditSpecificationUnlimitedCPUCredits_t2Tot3Taint(t *testing.T) {
	ctx := acctest.Context(t)
	var before, after awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_creditSpecificationUnlimitedCPUCredits(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &before),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.0.cpu_credits", "unlimited"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
			{
				Config: testAccInstanceConfig_creditSpecificationUnlimitedCPUCreditsT3(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &after),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "credit_specification.0.cpu_credits", "unlimited"),
				),
				Taint: []string{resourceName},
			},
		},
	})
}

func TestAccEC2Instance_UserData_migrate(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	hash := sha1.Sum([]byte("hello world")) //nolint:gosec // AWS EC2 API uses SHA1 for user_data fingerprint (not cryptographic security), must match AWS behavior
	expectedUserData := hex.EncodeToString(hash[:])

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:     func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:   acctest.ErrorCheck(t, names.EC2ServiceID),
		CheckDestroy: testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ExternalProviders: map[string]resource.ExternalProvider{
					"aws": {
						Source:            "hashicorp/aws",
						VersionConstraint: "5.93.0",
					},
				},
				Config: testAccInstanceConfig_userData(rName, "hello world"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("user_data"), knownvalue.StringExact(expectedUserData)),
				},
			},
			{
				ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
				Config:                   testAccInstanceConfig_userData(rName, "hello world"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("user_data"), knownvalue.StringExact("hello world")),
				},
			},
			{
				// test for migration path from user_data to user_data_base64
				ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
				Config:                   testAccInstanceConfig_userDataBase64(rName, "hello world"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("user_data"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("user_data_base64"), knownvalue.StringExact("aGVsbG8gd29ybGQ=")),
				},
			},
		},
	})
}

func TestAccEC2Instance_UserData_basic(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_userData(rName, "hello world"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("user_data"), knownvalue.StringExact("hello world")),
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_UserData_update(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_userData(rName, "hello world"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("user_data"), knownvalue.StringExact("hello world")),
				},
			},
			{
				Config: testAccInstanceConfig_userData(rName, "new world"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("user_data"), knownvalue.StringExact("new world")),
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_UserData_stringToEncodedString(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_userData(rName, "hello world"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
			},
			{
				Config: testAccInstanceConfig_userDataBase64Encoded(rName, "new world"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data", "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_UserData_emptyStringToUnspecified(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_userDataEmptyString(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data", "user_data_replace_on_change"},
			},
			// Switching should show no difference
			{
				Config: testAccInstanceConfig_userDataUnspecified(rName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
				},
			},
		},
	})
}

func TestAccEC2Instance_UserData_unspecifiedToEmptyString(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_userDataUnspecified(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
			// Switching should show no difference
			{
				Config:             testAccInstanceConfig_userDataEmptyString(rName),
				ExpectNonEmptyPlan: false,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
				},
			},
		},
	})
}

func TestAccEC2Instance_UserData_ReplaceOnChange_On(t *testing.T) {
	ctx := acctest.Context(t)
	var instance1, instance2 awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_userDataSpecifiedReplaceFlag(rName, "TestData1", acctest.CtTrue),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &instance1),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("user_data"), knownvalue.StringExact("TestData1")),
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
			// Switching should force a recreate
			{
				Config: testAccInstanceConfig_userDataSpecifiedReplaceFlag(rName, "TestData2", acctest.CtTrue),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &instance2),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionReplace),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("user_data"), knownvalue.StringExact("TestData2")),
				},
			},
		},
	})
}

func TestAccEC2Instance_UserData_ReplaceOnChange_On_Base64(t *testing.T) {
	ctx := acctest.Context(t)
	var instance1, instance2 awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_userData64SpecifiedReplaceFlag(rName, "3dc39dda39be1205215e776bad998da361a5955d", acctest.CtTrue),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &instance1),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"user_data_replace_on_change", "user_data"},
			},
			// Switching should force a recreate
			{
				Config: testAccInstanceConfig_userData64SpecifiedReplaceFlag(rName, "3dc39dda39be1205215e776bad998da361a5955e", acctest.CtTrue),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &instance2),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionReplace),
					},
				},
			},
		},
	})
}

func TestAccEC2Instance_UserData_ReplaceOnChange_Off(t *testing.T) {
	ctx := acctest.Context(t)
	var instance1, instance2 awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_userDataSpecifiedReplaceFlag(rName, "TestData1", acctest.CtFalse),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &instance1),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("user_data"), knownvalue.StringExact("TestData1")),
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
			// Switching should not force a recreate
			{
				Config: testAccInstanceConfig_userDataSpecifiedReplaceFlag(rName, "TestData2", acctest.CtFalse),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &instance2),
					testAccCheckInstanceNotRecreated(&instance1, &instance2),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("user_data"), knownvalue.StringExact("TestData2")),
				},
			},
		},
	})
}

func TestAccEC2Instance_UserData_ReplaceOnChange_Off_Base64(t *testing.T) {
	ctx := acctest.Context(t)
	var instance1, instance2 awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_userData64SpecifiedReplaceFlag(rName, "3dc39dda39be1205215e776bad998da361a5955d", acctest.CtFalse),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &instance1),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"user_data_replace_on_change", "user_data"},
			},
			// Switching should not force a recreate
			{
				Config: testAccInstanceConfig_userData64SpecifiedReplaceFlag(rName, "3dc39dda39be1205215e776bad998da361a5955e", acctest.CtFalse),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &instance2),
					testAccCheckInstanceNotRecreated(&instance1, &instance2),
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

func TestAccEC2Instance_hibernation(t *testing.T) {
	ctx := acctest.Context(t)
	var v1, v2 awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_hibernation(rName, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v1),
					resource.TestCheckResourceAttr(resourceName, "hibernation", acctest.CtTrue),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
			{
				Config: testAccInstanceConfig_hibernation(rName, false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v2),
					testAccCheckInstanceRecreated(&v1, &v2),
					resource.TestCheckResourceAttr(resourceName, "hibernation", acctest.CtFalse),
				),
			},
		},
	})
}

func TestAccEC2Instance_metadataOptions(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_metadataOptionsDefaults(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "metadata_options.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "metadata_options.0.http_endpoint", names.AttrEnabled),
					resource.TestCheckResourceAttr(resourceName, "metadata_options.0.http_protocol_ipv6", "disabled"),
					resource.TestCheckResourceAttr(resourceName, "metadata_options.0.http_tokens", "optional"),
					resource.TestCheckResourceAttr(resourceName, "metadata_options.0.http_put_response_hop_limit", "1"),
					resource.TestCheckResourceAttr(resourceName, "metadata_options.0.instance_metadata_tags", "disabled"),
				),
			},
			{
				Config: testAccInstanceConfig_metadataOptionsDisabled(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "metadata_options.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "metadata_options.0.http_endpoint", "disabled"),
					resource.TestCheckResourceAttr(resourceName, "metadata_options.0.http_protocol_ipv6", "disabled"),
					resource.TestCheckResourceAttr(resourceName, "metadata_options.0.http_tokens", "optional"),
					resource.TestCheckResourceAttr(resourceName, "metadata_options.0.http_put_response_hop_limit", "1"),
					resource.TestCheckResourceAttr(resourceName, "metadata_options.0.instance_metadata_tags", "disabled"),
				),
			},
			{
				Config: testAccInstanceConfig_metadataOptionsUpdated(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "metadata_options.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "metadata_options.0.http_endpoint", names.AttrEnabled),
					resource.TestCheckResourceAttr(resourceName, "metadata_options.0.http_protocol_ipv6", names.AttrEnabled),
					resource.TestCheckResourceAttr(resourceName, "metadata_options.0.http_tokens", "required"),
					resource.TestCheckResourceAttr(resourceName, "metadata_options.0.http_put_response_hop_limit", "2"),
					resource.TestCheckResourceAttr(resourceName, "metadata_options.0.instance_metadata_tags", names.AttrEnabled),
				),
			},
			{
				Config: testAccInstanceConfig_metadataOptionsUpdatedAgain(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "metadata_options.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "metadata_options.0.http_endpoint", names.AttrEnabled),
					resource.TestCheckResourceAttr(resourceName, "metadata_options.0.http_protocol_ipv6", "disabled"),
					resource.TestCheckResourceAttr(resourceName, "metadata_options.0.http_tokens", "optional"),
					resource.TestCheckResourceAttr(resourceName, "metadata_options.0.http_put_response_hop_limit", "1"),
					resource.TestCheckResourceAttr(resourceName, "metadata_options.0.instance_metadata_tags", "disabled"),
				),
			},
			{
				Config: testAccInstanceConfig_metadataOptionsUpdatedWithOptionalTokensAndDisabledHTTPEndPoint(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "metadata_options.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "metadata_options.0.http_endpoint", "disabled"),
					resource.TestCheckResourceAttr(resourceName, "metadata_options.0.http_protocol_ipv6", "disabled"),
					resource.TestCheckResourceAttr(resourceName, "metadata_options.0.http_tokens", "optional"),
					resource.TestCheckResourceAttr(resourceName, "metadata_options.0.http_put_response_hop_limit", "1"),
					resource.TestCheckResourceAttr(resourceName, "metadata_options.0.instance_metadata_tags", "disabled"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_enclaveOptions(t *testing.T) {
	ctx := acctest.Context(t)
	var v1, v2 awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_enclaveOptions(rName, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v1),
					resource.TestCheckResourceAttr(resourceName, "enclave_options.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "enclave_options.0.enabled", acctest.CtTrue),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
			{
				Config: testAccInstanceConfig_enclaveOptions(rName, false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v2),
					testAccCheckInstanceRecreated(&v1, &v2),
					resource.TestCheckResourceAttr(resourceName, "enclave_options.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "enclave_options.0.enabled", acctest.CtFalse),
				),
			},
		},
	})
}

func TestAccEC2Instance_CapacityReservation_unspecifiedDefaultsToOpen(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_capacityReservationSpecificationUnspecified(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "capacity_reservation_specification.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "capacity_reservation_specification.0.capacity_reservation_preference", "open"),
					resource.TestCheckResourceAttr(resourceName, "capacity_reservation_specification.0.capacity_reservation_target.#", "0"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
			// Adding 'open' preference should show no difference
			{
				Config: testAccInstanceConfig_capacityReservationSpecificationPreference(rName, "open"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
				},
			},
		},
	})
}

func TestAccEC2Instance_CapacityReservationPreference_open(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_capacityReservationSpecificationPreference(rName, "open"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "capacity_reservation_specification.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "capacity_reservation_specification.0.capacity_reservation_preference", "open"),
					resource.TestCheckResourceAttr(resourceName, "capacity_reservation_specification.0.capacity_reservation_target.#", "0"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_CapacityReservationPreference_none(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_capacityReservationSpecificationPreference(rName, "none"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "capacity_reservation_specification.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "capacity_reservation_specification.0.capacity_reservation_preference", "none"),
					resource.TestCheckResourceAttr(resourceName, "capacity_reservation_specification.0.capacity_reservation_target.#", "0"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_CapacityReservation_targetID(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_capacityReservationSpecificationTargetID(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("capacity_reservation_specification"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"capacity_reservation_preference": tfknownvalue.StringExact(""),
							"capacity_reservation_target": knownvalue.ListExact([]knownvalue.Check{
								knownvalue.ObjectExact(map[string]knownvalue.Check{
									"capacity_reservation_id":                 knownvalue.NotNull(),
									"capacity_reservation_resource_group_arn": tfknownvalue.StringLegacyNull(),
								}),
							}),
						}),
					})),
					statecheck.CompareValuePairs(
						resourceName, tfjsonpath.New("capacity_reservation_specification").AtSliceIndex(0).AtMapKey("capacity_reservation_target").AtSliceIndex(0).AtMapKey("capacity_reservation_id"),
						"aws_ec2_capacity_reservation.test", tfjsonpath.New(names.AttrID),
						compare.ValuesSame(),
					),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("instance_lifecycle"), tfknownvalue.StringLegacyNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("spot_instance_request_id"), tfknownvalue.StringLegacyNull()),
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_CapacityReservation_modifyPreference(t *testing.T) {
	ctx := acctest.Context(t)
	var original, updated awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_capacityReservationSpecificationPreference(rName, "open"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &original),
					resource.TestCheckResourceAttr(resourceName, "capacity_reservation_specification.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "capacity_reservation_specification.0.capacity_reservation_preference", "open"),
					resource.TestCheckResourceAttr(resourceName, "capacity_reservation_specification.0.capacity_reservation_target.#", "0"),
				),
			},
			{Config: testAccInstanceConfig_capacityReservationSpecificationPreference(rName, "open"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckStopInstance(ctx, t, &original), // Stop instance to modify capacity reservation
				),
			},
			{
				Config: testAccInstanceConfig_capacityReservationSpecificationPreference(rName, "none"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &updated),
					testAccCheckInstanceNotRecreated(&original, &updated),
					resource.TestCheckResourceAttr(resourceName, "capacity_reservation_specification.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "capacity_reservation_specification.0.capacity_reservation_preference", "none"),
					resource.TestCheckResourceAttr(resourceName, "capacity_reservation_specification.0.capacity_reservation_target.#", "0"),
				),
			},
		},
	})
}

func TestAccEC2Instance_CapacityReservation_modifyTarget(t *testing.T) {
	ctx := acctest.Context(t)
	var original, updated awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_capacityReservationSpecificationPreference(rName, "none"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &original),
					resource.TestCheckResourceAttr(resourceName, "capacity_reservation_specification.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "capacity_reservation_specification.0.capacity_reservation_preference", "none"),
					resource.TestCheckResourceAttr(resourceName, "capacity_reservation_specification.0.capacity_reservation_target.#", "0"),
				),
			},
			{Config: testAccInstanceConfig_capacityReservationSpecificationPreference(rName, "none"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckStopInstance(ctx, t, &original), // Stop instance to modify capacity reservation
				),
			},
			{
				Config: testAccInstanceConfig_capacityReservationSpecificationTargetID(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &updated),
					testAccCheckInstanceNotRecreated(&original, &updated),
					resource.TestCheckResourceAttr(resourceName, "capacity_reservation_specification.0.capacity_reservation_target.#", "1"),
					resource.TestCheckResourceAttrSet(resourceName, "capacity_reservation_specification.0.capacity_reservation_target.0.capacity_reservation_id"),
					resource.TestCheckResourceAttr(resourceName, "capacity_reservation_specification.0.capacity_reservation_target.0.capacity_reservation_resource_group_arn", ""),
				),
			},
		},
	})
}

// Capacity Blocks must be purchased upfront with real money and only exist
// for limited GPU/ML instance types, so the acceptance tests below assume an
// existing pre-provisioned Capacity Block reservation discoverable via the
// TF_AWS_EC2_CAPACITY_BLOCK_RESERVATION_ID environment variable. Tests are skipped when
// this and TF_AWS_EC2_CAPACITY_BLOCK_INSTANCE_TYPE are not set.
func TestAccEC2Instance_CapacityReservation_capacityBlocksForML(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"

	reservationID := acctest.SkipIfEnvVarNotSet(t, "TF_AWS_EC2_CAPACITY_BLOCK_RESERVATION_ID")
	instanceType := acctest.SkipIfEnvVarNotSet(t, "TF_AWS_EC2_CAPACITY_BLOCK_INSTANCE_TYPE")

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_capacityReservation_capacityBlocksForML(reservationID, instanceType),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("capacity_reservation_specification"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"capacity_reservation_preference": tfknownvalue.StringExact(""),
							"capacity_reservation_target": knownvalue.ListExact([]knownvalue.Check{
								knownvalue.ObjectExact(map[string]knownvalue.Check{
									"capacity_reservation_id":                 knownvalue.NotNull(),
									"capacity_reservation_resource_group_arn": tfknownvalue.StringLegacyNull(),
								}),
							}),
						}),
					})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("capacity_reservation_specification").AtSliceIndex(0).AtMapKey("capacity_reservation_target").AtSliceIndex(0).AtMapKey("capacity_reservation_id"), knownvalue.StringExact(reservationID)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("instance_lifecycle"), knownvalue.StringExact(string(awstypes.InstanceLifecycleTypeCapacityBlock))),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("instance_market_options"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"market_type":  tfknownvalue.StringExact(string(awstypes.MarketTypeCapacityBlock)),
							"spot_options": knownvalue.ListExact([]knownvalue.Check{}),
						}),
					})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("spot_instance_request_id"), tfknownvalue.StringLegacyNull()),
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
			{
				Config: testAccInstanceConfig_capacityReservation_capacityBlocksForML(reservationID, instanceType),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

func TestAccEC2Instance_spot_basic(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		// No subnet_id specified requires default VPC with default subnets.
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_spot_basic(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("instance_lifecycle"), tfknownvalue.StringExact(awstypes.InstanceLifecycleTypeSpot)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("instance_market_options"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"market_type": tfknownvalue.StringExact(awstypes.MarketTypeSpot),
							"spot_options": knownvalue.ListExact([]knownvalue.Check{
								knownvalue.ObjectExact(map[string]knownvalue.Check{
									"instance_interruption_behavior": tfknownvalue.StringExact(awstypes.SpotInstanceInterruptionBehaviorTerminate),
									"max_price":                      knownvalue.NotNull(),
									"spot_instance_type":             tfknownvalue.StringExact(awstypes.SpotInstanceTypeOneTime),
									"valid_until":                    tfknownvalue.StringLegacyNull(),
								}),
							}),
						}),
					})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("spot_instance_request_id"), knownvalue.StringRegexp(regexache.MustCompile(`^sir-[a-z0-9]{8}$`))),
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_spot_instanceMarketOptions(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		// No subnet_id specified requires default VPC with default subnets.
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_spot_instanceMarketOptions(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("instance_lifecycle"), tfknownvalue.StringExact(awstypes.InstanceLifecycleTypeSpot)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("instance_market_options"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"market_type": tfknownvalue.StringExact(awstypes.MarketTypeSpot),
							"spot_options": knownvalue.ListExact([]knownvalue.Check{
								knownvalue.ObjectExact(map[string]knownvalue.Check{
									"instance_interruption_behavior": tfknownvalue.StringExact(awstypes.SpotInstanceInterruptionBehaviorStop),
									"max_price":                      knownvalue.NotNull(),
									"spot_instance_type":             tfknownvalue.StringExact(awstypes.SpotInstanceTypePersistent),
									"valid_until":                    tfknownvalue.StringLegacyNull(),
								}),
							}),
						}),
					})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("spot_instance_request_id"), knownvalue.StringRegexp(regexache.MustCompile(`^sir-[a-z0-9]{8}$`))),
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy, "user_data_replace_on_change"},
			},
		},
	})
}

func TestAccEC2Instance_spot_placementGroupUpdate(t *testing.T) {
	ctx := acctest.Context(t)
	var v1, v2 awstypes.Instance
	resourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckInstanceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccInstanceConfig_spot_placementGroupUpdate(rName, "null"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v1),
					resource.TestCheckResourceAttr(resourceName, "placement_group", ""),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("instance_lifecycle"), tfknownvalue.StringExact(awstypes.InstanceLifecycleTypeSpot)),
				},
			},
			{
				// Spot Instances can't always be stopped, so a placement change replaces the instance.
				Config: testAccInstanceConfig_spot_placementGroupUpdate(rName, "aws_placement_group.test.name"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionReplace),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckInstanceExists(ctx, t, resourceName, &v2),
					testAccCheckInstanceRecreated(&v1, &v2),
					resource.TestCheckResourceAttr(resourceName, "placement_group", rName),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("instance_lifecycle"), tfknownvalue.StringExact(awstypes.InstanceLifecycleTypeSpot)),
				},
			},
		},
	})
}

func testAccCheckInstanceNotRecreated(before, after *awstypes.Instance) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if before, after := aws.ToString(before.InstanceId), aws.ToString(after.InstanceId); before != after {
			return fmt.Errorf("EC2 Instance (%s/%s) recreated", before, after)
		}

		return nil
	}
}

func testAccCheckInstanceRecreated(before, after *awstypes.Instance) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if before, after := aws.ToString(before.InstanceId), aws.ToString(after.InstanceId); before == after {
			return fmt.Errorf("EC2 Instance (%s) not recreated", before)
		}

		return nil
	}
}

func testAccCheckInstanceDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).EC2Client(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_instance" {
				continue
			}

			_, err := tfec2.FindInstanceByID(ctx, conn, rs.Primary.ID)

			if retry.NotFound(err) {
				continue
			}

			if err != nil {
				return err
			}

			return fmt.Errorf("EC2 Instance %s still exists", rs.Primary.ID)
		}

		return nil
	}
}

func testAccCheckInstanceExists(ctx context.Context, t *testing.T, n string, v *awstypes.Instance) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		if rs.Primary.ID == "" {
			return fmt.Errorf("No EC2 Instance ID is set")
		}

		conn := acctest.ProviderMeta(ctx, t).EC2Client(ctx)

		output, err := tfec2.FindInstanceByID(ctx, conn, rs.Primary.ID)

		if err != nil {
			return err
		}

		*v = *output

		return nil
	}
}

func testAccCheckStopInstance(ctx context.Context, t *testing.T, v *awstypes.Instance) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).EC2Client(ctx)

		return tfec2.StopInstance(ctx, conn, aws.ToString(v.InstanceId), false, 10*time.Minute)
	}
}

func testAccCheckDetachVolumes(ctx context.Context, t *testing.T, instance *awstypes.Instance) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).EC2Client(ctx)

		for _, v := range instance.BlockDeviceMappings {
			if v.Ebs != nil && v.Ebs.VolumeId != nil {
				deviceName := aws.ToString(v.DeviceName)
				instanceID := aws.ToString(instance.InstanceId)
				volumeID := aws.ToString(v.Ebs.VolumeId)

				// Make sure in correct state before detaching.
				if _, err := tfec2.WaitVolumeAttachmentCreated(ctx, conn, volumeID, instanceID, deviceName, 5*time.Minute); err != nil {
					return err
				}

				r := tfec2.ResourceVolumeAttachment()
				d := r.Data(nil)
				d.Set(names.AttrDeviceName, deviceName)
				d.Set(names.AttrInstanceID, instanceID)
				d.Set("volume_id", volumeID)

				if err := acctest.DeleteResource(ctx, r, d, acctest.Provider.Meta()); err != nil {
					return err
				}
			}
		}

		return nil
	}
}

func TestInstanceHostIDSchema(t *testing.T) {
	t.Parallel()

	actualSchema := tfec2.ResourceInstance().SchemaMap()["host_id"]
	expectedSchema := &schema.Schema{
		Type:     schema.TypeString,
		Optional: true,
		Computed: true,
		ForceNew: true,
	}
	if !reflect.DeepEqual(actualSchema, expectedSchema) {
		t.Fatalf(
			"Got:\n\n%#v\n\nExpected:\n\n%#v\n",
			actualSchema,
			expectedSchema)
	}
}

func driftTags(ctx context.Context, t *testing.T, instance *awstypes.Instance) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).EC2Client(ctx)
		input := ec2.CreateTagsInput{
			Resources: []string{aws.ToString(instance.InstanceId)},
			Tags: []awstypes.Tag{
				{
					Key:   aws.String("Drift"),
					Value: aws.String("Happens"),
				},
			},
		}
		_, err := conn.CreateTags(ctx, &input)
		return err
	}
}

// overrideInstanceTag simulates an out-of-band modification of a single tag
// on the EC2 instance, mimicking a change made directly via the AWS console
// or another tool.
func overrideInstanceTag(ctx context.Context, t *testing.T, instance *awstypes.Instance, key, value string) error {
	t.Helper()

	if instance == nil || instance.InstanceId == nil {
		return fmt.Errorf("instance is nil or has no ID")
	}

	conn := acctest.ProviderMeta(ctx, t).EC2Client(ctx)
	return tfec2.CreateTags(ctx, conn, aws.ToString(instance.InstanceId), []awstypes.Tag{
		{
			Key:   aws.String(key),
			Value: aws.String(value),
		},
	})
}

// testAccCheckInstanceAPITagValue verifies that an EC2 instance has the
// expected tag value as reported by the AWS API. This bypasses the Terraform
// state to detect cases where the provider has overwritten an externally
// modified tag despite ignore_changes.
func testAccCheckInstanceAPITagValue(ctx context.Context, t *testing.T, instance *awstypes.Instance, key, want string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if instance == nil || instance.InstanceId == nil {
			return fmt.Errorf("instance is nil or has no ID")
		}

		conn := acctest.ProviderMeta(ctx, t).EC2Client(ctx)
		output, err := tfec2.FindInstanceByID(ctx, conn, aws.ToString(instance.InstanceId))
		if err != nil {
			return fmt.Errorf("reading EC2 Instance (%s): %w", aws.ToString(instance.InstanceId), err)
		}

		for _, tag := range output.Tags {
			if aws.ToString(tag.Key) == key {
				got := aws.ToString(tag.Value)
				if got != want {
					return fmt.Errorf("EC2 Instance (%s) tag %q: got %q, want %q", aws.ToString(instance.InstanceId), key, got, want)
				}
				return nil
			}
		}

		return fmt.Errorf("EC2 Instance (%s) tag %q: not found", aws.ToString(instance.InstanceId), key)
	}
}

// testAccPreCheckHasDefaultVPCDefaultSubnets checks that the test region has
// - A default VPC with default subnets.
// This check is useful to ensure that an instance can be launched without specifying a subnet.
func testAccPreCheckHasDefaultVPCDefaultSubnets(ctx context.Context, t *testing.T) {
	client := acctest.Provider.Meta().(*conns.AWSClient)

	if !(hasDefaultVPC(ctx, t) && defaultSubnetCount(ctx, t) > 0) {
		t.Skipf("skipping tests; %s does not have a default VPC with default subnets", client.Region(ctx))
	}
}

// defaultVPC returns the ID of the default VPC for the current AWS Region, or "" if none exists.
func defaultVPC(ctx context.Context, t *testing.T) string {
	conn := acctest.ProviderMeta(ctx, t).EC2Client(ctx)

	input := ec2.DescribeAccountAttributesInput{
		AttributeNames: flex.ExpandStringyValueList[awstypes.AccountAttributeName]([]any{string(awstypes.AccountAttributeNameDefaultVpc)}),
	}
	output, err := conn.DescribeAccountAttributes(ctx, &input)

	if acctest.PreCheckSkipError(err) {
		return ""
	}

	if err != nil {
		t.Fatalf("error describing EC2 account attributes: %s", err)
	}

	if len(output.AccountAttributes) > 0 && len(output.AccountAttributes[0].AttributeValues) > 0 {
		if v := aws.ToString(output.AccountAttributes[0].AttributeValues[0].AttributeValue); v != "none" {
			return v
		}
	}

	return ""
}

func hasDefaultVPC(ctx context.Context, t *testing.T) bool {
	return defaultVPC(ctx, t) != ""
}

// defaultSubnetCount returns the number of default subnets in the current region's default VPC.
func defaultSubnetCount(ctx context.Context, t *testing.T) int {
	conn := acctest.ProviderMeta(ctx, t).EC2Client(ctx)

	input := ec2.DescribeSubnetsInput{
		Filters: tfec2.NewAttributeFilterList(
			map[string]string{
				"defaultForAz": acctest.CtTrue,
			},
		),
	}

	subnets, err := tfec2.FindSubnets(ctx, conn, &input)

	if acctest.PreCheckSkipError(err) {
		return 0
	}

	if err != nil {
		t.Fatalf("error listing default subnets: %s", err)
	}

	return len(subnets)
}

func testAccPreCheckSecondaryNetworkInterface(ctx context.Context, t *testing.T) {
	conn := acctest.ProviderMeta(ctx, t).EC2Client(ctx)

	input := ec2.DescribeSecondaryNetworksInput{}
	_, err := conn.DescribeSecondaryNetworks(ctx, &input)

	if acctest.PreCheckSkipError(err) {
		t.Skipf("skipping acceptance testing: %s", err)
	}

	if err != nil {
		t.Fatalf("unexpected PreCheck error: %s", err)
	}
}

// testAccLatestWindowsServer2016CoreAMIConfig returns the configuration for a data source that
// describes the latest Microsoft Windows Server 2016 Core AMI.
// The data source is named 'win2016core-ami'.
func testAccLatestWindowsServer2016CoreAMIConfig() string {
	return `
data "aws_ami" "win2016core-ami" {
  most_recent = true
  owners      = ["amazon"]

  filter {
    name   = "name"
    values = ["Windows_Server-2016-English-Core-Base-*"]
  }
}
`
}

// testAccLatestAmazonLinux2023AMIConfig returns the configuration for a data source that
// describes the latest Amazon Linux 2023 AMI for x86.
// The data source is named 'amzn-linux-2023-ami'.
func testAccLatestAmazonLinux2023AMIConfig() string {
	return testAccLatestAmazonLinux2023AMIConfigWithProvider(acctest.ProviderName)
}

func testAccLatestAmazonLinux2023AMIConfigWithProvider(provider string) string {
	return fmt.Sprintf(`
data "aws_ami" "amzn-linux-2023-ami" {
  provider    = %[1]q
  most_recent = true
  owners      = ["amazon"]

  filter {
    name   = "name"
    values = ["al2023-ami-2023.*-x86_64"]
  }
}
`, provider)
}

func testAccAvailableAZsWavelengthZonesExcludeConfig(excludeZoneIds ...string) string {
	return fmt.Sprintf(`
data "aws_availability_zones" "available" {
  exclude_zone_ids = [%[1]q]
  state            = "available"

  filter {
    name   = "zone-type"
    values = ["wavelength-zone"]
  }

  filter {
    name   = "opt-in-status"
    values = ["opted-in"]
  }
}
`, strings.Join(excludeZoneIds, "\", \""))
}

func testAccAvailableAZsWavelengthZonesDefaultExcludeConfig() string {
	// Exclude usw2-wl1-den-wlz1 as there may be problems allocating carrier IP addresses.
	return testAccAvailableAZsWavelengthZonesExcludeConfig("usw2-wl1-den-wlz1")
}

// testAccInstanceConfig_vpcBase returns the configuration for tests that create
//  1. a VPC without IPv6 support
//  2. a subnet in the VPC that optionally assigns public IP addresses to ENIs
//
// The resources are named 'test'.
func testAccInstanceConfig_vpcBase(rName string, mapPublicIpOnLaunch bool, azIndex int) string {
	return acctest.ConfigCompose(acctest.ConfigAvailableAZsNoOptInDefaultExclude(), fmt.Sprintf(`
resource "aws_vpc" "test" {
  cidr_block = "10.1.0.0/16"

  tags = {
    Name = %[1]q
  }
}

resource "aws_subnet" "test" {
  cidr_block              = "10.1.1.0/24"
  vpc_id                  = aws_vpc.test.id
  availability_zone       = data.aws_availability_zones.available.names[%[3]d]
  map_public_ip_on_launch = %[2]t

  tags = {
    Name = %[1]q
  }
}
`, rName, mapPublicIpOnLaunch, azIndex))
}

// testAccInstanceConfig_vpcSecurityGroupBase returns the configuration for tests that create
//  1. a VPC security group
//  2. an internet gateway in the VPC
//
// The resources are named 'test'.
func testAccInstanceConfig_vpcSecurityGroupBase(rName string) string {
	return fmt.Sprintf(`
resource "aws_internet_gateway" "test" {
  vpc_id = aws_vpc.test.id

  tags = {
    Name = %[1]q
  }
}

resource "aws_security_group" "test" {
  name        = %[1]q
  description = "test"
  vpc_id      = aws_vpc.test.id

  ingress {
    protocol    = "icmp"
    from_port   = -1
    to_port     = -1
    cidr_blocks = ["0.0.0.0/0"]
  }

  tags = {
    Name = %[1]q
  }
}
`, rName)
}

// testAccInstanceConfig_vpcIPv6Base returns the configuration for tests that create
//  1. a VPC with IPv6 support
//  2. a subnet in the VPC with an assigned IPv6 CIDR block
//
// The resources are named 'test'.
func testAccInstanceConfig_vpcIPv6Base(rName string) string {
	return acctest.ConfigCompose(acctest.ConfigAvailableAZsNoOptInDefaultExclude(), fmt.Sprintf(`
resource "aws_vpc" "test" {
  cidr_block = "10.1.0.0/16"

  assign_generated_ipv6_cidr_block = true

  tags = {
    Name = %[1]q
  }
}

resource "aws_subnet" "test" {
  cidr_block        = "10.1.1.0/24"
  vpc_id            = aws_vpc.test.id
  availability_zone = data.aws_availability_zones.available.names[0]
  ipv6_cidr_block   = cidrsubnet(aws_vpc.test.ipv6_cidr_block, 8, 1)

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

// testAccInstanceConfig_vpcEnableDNSBase returns the configuration for tests that create
//  1. an IPv4 VPC with DNS support
//  2. a subnet in the VPC that optionally assigns public IP addresses to ENIs
//
// The resources are named 'test'.
func testAccInstanceConfig_vpcEnableDNSBase(rName string, mapPublicIpOnLaunch bool) string {
	return acctest.ConfigCompose(acctest.ConfigAvailableAZsNoOptInDefaultExclude(), fmt.Sprintf(`
resource "aws_vpc" "test" {
  cidr_block           = "10.1.0.0/16"
  enable_dns_hostnames = true
  enable_dns_support   = true

  tags = {
    Name = %[1]q
  }
}

resource "aws_subnet" "test" {
  cidr_block              = "10.1.1.0/24"
  vpc_id                  = aws_vpc.test.id
  availability_zone       = data.aws_availability_zones.available.names[0]
  map_public_ip_on_launch = %[2]t

  tags = {
    Name = %[1]q
  }
}
`, rName, mapPublicIpOnLaunch))
}

func testAccInstanceConfig_enaQueueCount(rName, enaQueueCount string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		acctest.AvailableEC2InstanceTypeForRegion("c6i.4xlarge"),
		acctest.ConfigAvailableAZsNoOptIn(),
		fmt.Sprintf(`
resource "aws_vpc" "test" {
  cidr_block = "172.16.0.0/16"

  tags = {
    Name = %[1]q
  }
}

resource "aws_subnet" "test" {
  vpc_id            = aws_vpc.test.id
  cidr_block        = "172.16.10.0/24"
  availability_zone = data.aws_availability_zones.available.names[0]

  tags = {
    Name = %[1]q
  }
}

resource "aws_security_group" "test" {
  name   = %[1]q
  vpc_id = aws_vpc.test.id

  tags = {
    Name = %[1]q
  }
}

resource "aws_instance" "test" {
  ami                    = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type          = data.aws_ec2_instance_type_offering.available.instance_type
  subnet_id              = aws_subnet.test.id
  vpc_security_group_ids = [aws_security_group.test.id]
  %[2]s

  tags = {
    Name = %[1]q
  }
}

data "aws_instance" "test" {
  instance_id = aws_instance.test.id

  depends_on = [aws_instance.test]
}
`, rName, enaQueueCount))
}

func testAccInstanceConfig_basic() string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		acctest.AvailableEC2InstanceTypeForRegion("t3.micro", "t2.micro", "t1.micro", "m1.small"),
		`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = data.aws_ec2_instance_type_offering.available.instance_type
  # Explicitly no tags so as to test creation without tags.
}
`)
}

func testAccInstanceConfig_inDefaultVPCBySgName(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigAvailableAZsNoOptInDefaultExclude(),
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		fmt.Sprintf(`
data "aws_vpc" "default" {
  default = true
}

resource "aws_security_group" "test" {
  name   = %[1]q
  vpc_id = data.aws_vpc.default.id

  tags = {
    Name = %[1]q
  }
}

resource "aws_instance" "test" {
  ami               = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type     = "t2.micro"
  security_groups   = [aws_security_group.test.name]
  availability_zone = data.aws_availability_zones.available.names[0]

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_inDefaultVPCBySGID(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigAvailableAZsNoOptInDefaultExclude(),
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		fmt.Sprintf(`
data "aws_vpc" "default" {
  default = true
}

resource "aws_security_group" "test" {
  name   = %[1]q
  vpc_id = data.aws_vpc.default.id

  tags = {
    Name = %[1]q
  }
}

resource "aws_instance" "test" {
  ami                    = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type          = "t2.micro"
  vpc_security_group_ids = [aws_security_group.test.id]
  availability_zone      = data.aws_availability_zones.available.names[0]

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_atLeastOneOtherEBSVolume(rName string) string {
	return acctest.ConfigCompose(
		testAccAMIDataSourceConfig_latestUbuntuBionicHVMInstanceStore(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
# Ensure that there is at least 1 EBS volume in the current region.
# See https://github.com/hashicorp/terraform/issues/1249.
resource "aws_ebs_volume" "test" {
  availability_zone = data.aws_availability_zones.available.names[0]
  size              = 5

  tags = {
    Name = %[1]q
  }
}

resource "aws_instance" "test" {
  ami = data.aws_ami.ubuntu-bionic-ami-hvm-instance-store.id

  # tflint-ignore: aws_instance_previous_type
  instance_type = "m1.small"
  subnet_id     = aws_subnet.test.id
  user_data     = "foo:-with-character's"

  tags = {
    Name = %[1]q
  }

  depends_on = [aws_ebs_volume.test]
}
`, rName))
}

func testAccInstanceConfig_userData(rName, userData string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami       = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  subnet_id = aws_subnet.test.id

  instance_type = "t2.small"
  user_data     = %[2]q

  tags = {
    Name = %[1]q
  }
}
`, rName, userData))
}

func testAccInstanceConfig_userDataBase64Encoded(rName, userData string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami       = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  subnet_id = aws_subnet.test.id

  instance_type = "t2.small"
  user_data     = base64encode(%[2]q)

  tags = {
    Name = %[1]q
  }
}
`, rName, userData))
}

func testAccInstanceConfig_userDataBase64(rName, userData string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami       = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  subnet_id = aws_subnet.test.id

  instance_type    = "t2.small"
  user_data_base64 = base64encode(%[2]q)

  tags = {
    Name = %[1]q
  }
}
`, rName, userData))
}

func testAccInstanceConfig_userDataBase64Base64EncodedFile(rName, filename string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami       = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  subnet_id = aws_subnet.test.id

  instance_type    = "t2.small"
  user_data_base64 = filebase64(%[2]q)

  tags = {
    Name = %[1]q
  }
}
`, rName, filename))
}

func testAccInstanceConfig_instanceType(rName, instanceType string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcEnableDNSBase(rName, true),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami                         = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  subnet_id                   = aws_subnet.test.id
  associate_public_ip_address = true

  instance_type = %[1]q

  tags = {
    Name = %[2]q
  }
}
`, instanceType, rName))
}

func testAccInstanceConfig_typeReplace(rName, instanceType string) string {
	arch := acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI()
	archs := "x86_64"
	if strings.HasPrefix(instanceType, "m6g.") {
		arch = acctest.ConfigLatestAmazonLinux2HVMEBSARM64AMI()
		archs = "arm64"
	}
	return acctest.ConfigCompose(
		arch,
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami       = data.aws_ami.amzn2-ami-minimal-hvm-ebs-%[3]s.id
  subnet_id = aws_subnet.test.id

  instance_type = %[1]q

  tags = {
    Name = %[2]q
  }

  lifecycle {
    ignore_changes = [ami]
  }
}
`, instanceType, rName, archs))
}

func testAccInstanceConfig_typeAndUserData(rName, instanceType, userData string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami       = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  subnet_id = aws_subnet.test.id

  instance_type = %[2]q
  user_data     = %[3]q

  tags = {
    Name = %[1]q
  }
}
`, rName, instanceType, userData))
}

func testAccInstanceConfig_typeAndUserDataBase64(rName, instanceType, userData string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami       = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  subnet_id = aws_subnet.test.id

  instance_type    = %[2]q
  user_data_base64 = base64encode(%[3]q)

  tags = {
    Name = %[1]q
  }
}
`, rName, instanceType, userData))
}

func testAccInstanceConfig_gp2IOPSDevice(rName string) string {
	return acctest.ConfigCompose(acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(), fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = "t2.medium"

  root_block_device {
    volume_type = "gp2"
    volume_size = 11
  }

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_gp2IOPSValue(rName string) string {
	return acctest.ConfigCompose(acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(), fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = "t2.medium"

  root_block_device {
    volume_type = "gp2"
    volume_size = 11
    # configured explicitly
    iops = 10
  }

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_rootStore(rName string) string {
	return acctest.ConfigCompose(testAccAMIDataSourceConfig_latestUbuntuBionicHVMInstanceStore(), fmt.Sprintf(`
resource "aws_instance" "test" {
  ami = data.aws_ami.ubuntu-bionic-ami-hvm-instance-store.id

  # Only certain instance types support ephemeral root instance stores.
  # http://docs.aws.amazon.com/AWSEC2/latest/UserGuide/InstanceStorage.html
  # tflint-ignore: aws_instance_previous_type
  instance_type = "m3.medium"

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_noAMIEphemeralDevices(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		acctest.AvailableEC2InstanceTypeForRegion("t3.micro", "t2.micro"),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = data.aws_ec2_instance_type_offering.available.instance_type

  root_block_device {
    volume_type = "gp2"
    volume_size = 11
  }

  ephemeral_block_device {
    device_name = "/dev/sdb"
    no_device   = true
  }

  ephemeral_block_device {
    device_name = "/dev/sdc"
    no_device   = true
  }

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_ebsRootDeviceBasic(rName string) string {
	return acctest.ConfigCompose(testAccInstanceAMIWithEBSRootVolume, fmt.Sprintf(`
resource "aws_instance" "test" {
  ami = data.aws_ami.ami.id

  instance_type = "t2.medium"

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_rootBlockDevice(rName, size, delete, volumeType string) string {
	return testAccInstanceConfig_rootBlockDeviceIOPS(rName, size, delete, volumeType, "")
}

func testAccInstanceConfig_rootBlockDeviceIOPS(rName, size, delete, volumeType, iops string) string {
	if iops == "" {
		iops = "null"
	}

	return acctest.ConfigCompose(testAccInstanceAMIWithEBSRootVolume, fmt.Sprintf(`
resource "aws_instance" "test" {
  ami = data.aws_ami.ami.id

  instance_type = "t2.medium"

  root_block_device {
    volume_size           = %[2]s
    delete_on_termination = %[3]s
    volume_type           = %[4]q
    iops                  = %[5]s
  }

  tags = {
    Name = %[1]q
  }
}
`, rName, size, delete, volumeType, iops))
}

func testAccInstanceConfig_rootBlockDeviceThroughput(rName, size, delete, volumeType, throughput string) string {
	if throughput == "" {
		throughput = "null"
	}

	return acctest.ConfigCompose(testAccInstanceAMIWithEBSRootVolume, fmt.Sprintf(`
resource "aws_instance" "test" {
  ami = data.aws_ami.ami.id

  instance_type = "t2.medium"

  root_block_device {
    volume_size           = %[2]s
    delete_on_termination = %[3]s
    volume_type           = %[4]q
    throughput            = %[5]s
  }

  tags = {
    Name = %[1]q
  }
}
`, rName, size, delete, volumeType, throughput))
}

func testAccInstanceConfig_gp3RootBlockDevice(rName string) string {
	return acctest.ConfigCompose(acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(), fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = "t2.medium"

  root_block_device {
    volume_size = 10
    volume_type = "gp3"
    throughput  = 300
    iops        = 4000
  }

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

const testAccInstanceAMIWithEBSRootVolume = `
data "aws_ami" "ami" {
  owners      = ["amazon"]
  most_recent = true

  filter {
    name   = "name"
    values = ["amzn2-ami-*"]
  }

  filter {
    name   = "root-device-type"
    values = ["ebs"]
  }

  filter {
    name   = "architecture"
    values = ["x86_64"]
  }
}
`

func testAccInstanceConfig_blockDevices(rName, size string) string {
	return testAccInstanceConfig_blockDevicesDeleteOnTerminate(rName, size, "")
}

func testAccInstanceConfig_blockDevicesDeleteOnTerminate(rName, size, delete string) string {
	if delete == "" {
		delete = "null"
	}

	return acctest.ConfigCompose(acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(), fmt.Sprintf(`
resource "aws_instance" "test" {
  ami = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id

  instance_type = "t2.medium"

  root_block_device {
    volume_type           = "gp2"
    volume_size           = %[2]s
    delete_on_termination = %[3]s
  }

  ebs_block_device {
    device_name = "/dev/sdb"
    volume_size = 9
  }

  ebs_block_device {
    device_name = "/dev/sdc"
    volume_size = 10
    volume_type = "io1"
    iops        = 100
  }

  # Encrypted ebs block device

  ebs_block_device {
    device_name = "/dev/sdd"
    volume_size = 12
    encrypted   = true
  }

  ephemeral_block_device {
    device_name  = "/dev/sde"
    virtual_name = "ephemeral0"
  }

  ebs_block_device {
    device_name = "/dev/sdf"
    volume_size = 10
    volume_type = "gp3"
    throughput  = 300
  }

  ebs_block_device {
    device_name = "/dev/sdg"
    volume_size = 10
    volume_type = "gp3"
    throughput  = 300
    iops        = 4000
  }

  tags = {
    Name = %[1]q
  }
}
`, rName, size, delete))
}

func testAccInstanceConfig_sourceDestEnable(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = "t2.small"
  subnet_id     = aws_subnet.test.id

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_sourceDestDisable(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami               = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type     = "t2.small"
  subnet_id         = aws_subnet.test.id
  source_dest_check = false

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_autoRecovery(rName string, val string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = "t2.micro"

  maintenance_options {
    auto_recovery = %[2]q
  }

  tags = {
    Name = %[1]q
  }
}
`, rName, val))
}

func testAccInstanceConfig_disableAPIStop(rName string, val bool) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami              = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type    = "t2.small"
  subnet_id        = aws_subnet.test.id
  disable_api_stop = %[2]t

  force_destroy = true

  tags = {
    Name = %[1]q
  }
}
`, rName, val))
}

func testAccInstanceConfig_disableAPITermination(rName string, val bool) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami                     = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type           = "t2.small"
  subnet_id               = aws_subnet.test.id
  disable_api_termination = %[2]t
  force_destroy           = true

  tags = {
    Name = %[1]q
  }
}
`, rName, val))
}

func testAccInstanceConfig_dedicated(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 1),
		// Prevent frequent errors like
		//	"InsufficientInstanceCapacity: We currently do not have sufficient m1.small capacity in the Availability Zone you requested (us-west-2a)."
		acctest.AvailableEC2InstanceTypeForAvailabilityZone("data.aws_availability_zones.available.names[1]", "t3.small", "t3.micro", "m1.small", "a1.medium"),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami                         = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type               = data.aws_ec2_instance_type_offering.available.instance_type
  subnet_id                   = aws_subnet.test.id
  associate_public_ip_address = true
  tenancy                     = "dedicated"
  # pre-encoded base64 data
  user_data_base64 = "3dc39dda39be1205215e776bad998da361a5955d"

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_outpost(rName string) string {
	return acctest.ConfigCompose(acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(), fmt.Sprintf(`
data "aws_outposts_outposts" "test" {}

data "aws_outposts_outpost" "test" {
  id = tolist(data.aws_outposts_outposts.test.ids)[0]
}

data "aws_outposts_outpost_instance_types" "test" {
  arn = data.aws_outposts_outpost.test.arn
}

resource "aws_vpc" "test" {
  cidr_block = "10.1.0.0/16"

  tags = {
    Name = %[1]q
  }
}

resource "aws_subnet" "test" {
  availability_zone = data.aws_outposts_outpost.test.availability_zone
  cidr_block        = "10.1.1.0/24"
  outpost_arn       = data.aws_outposts_outpost.test.arn
  vpc_id            = aws_vpc.test.id

  tags = {
    Name = %[1]q
  }
}

resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = tolist(data.aws_outposts_outpost_instance_types.test.instance_types)[0]
  subnet_id     = aws_subnet.test.id

  root_block_device {
    volume_type = "gp2"
    volume_size = 8
  }

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_placementGroup(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_placement_group" "test" {
  name     = %[1]q
  strategy = "cluster"
}

# Limitations: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/placement-groups.html#concepts-placement-groups
resource "aws_instance" "test" {
  ami                         = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type               = "c5.large"
  subnet_id                   = aws_subnet.test.id
  associate_public_ip_address = true
  placement_group             = aws_placement_group.test.name

  # pre-encoded base64 data
  user_data_base64 = "3dc39dda39be1205215e776bad998da361a5955d"

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_placementGroupID(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_placement_group" "test" {
  name     = %[1]q
  strategy = "cluster"
}

# Limitations: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/placement-groups.html#concepts-placement-groups
resource "aws_instance" "test" {
  ami                         = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type               = "c5.large"
  subnet_id                   = aws_subnet.test.id
  associate_public_ip_address = true
  placement_group_id          = aws_placement_group.test.placement_group_id

  # pre-encoded base64 data
  user_data_base64 = "3dc39dda39be1205215e776bad998da361a5955d"

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_placementPartitionNumber(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_placement_group" "test" {
  name            = %[1]q
  strategy        = "partition"
  partition_count = 4
}

# Limitations: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/placement-groups.html#concepts-placement-groups
resource "aws_instance" "test" {
  ami                         = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type               = "c5.large"
  subnet_id                   = aws_subnet.test.id
  associate_public_ip_address = true
  placement_group             = aws_placement_group.test.name
  placement_partition_number  = 3

  # pre-encoded base64 data
  user_data_base64 = "3dc39dda39be1205215e776bad998da361a5955d"

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_placementGroupUpdate(rName, placementGroup, partitionNumber string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_placement_group" "test" {
  name            = %[1]q
  strategy        = "partition"
  partition_count = 4
}

# Limitations: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/placement-groups.html#concepts-placement-groups
resource "aws_instance" "test" {
  ami                         = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type               = "c5.large"
  subnet_id                   = aws_subnet.test.id
  associate_public_ip_address = true
  placement_group             = %[2]s
  placement_partition_number  = %[3]s

  depends_on = [aws_placement_group.test]

  tags = {
    Name = %[1]q
  }
}
`, rName, placementGroup, partitionNumber))
}

func testAccInstanceConfig_disableAPIStopPlacementGroup(rName, placementGroup string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_placement_group" "test" {
  name     = %[1]q
  strategy = "spread"
}

resource "aws_instance" "test" {
  ami              = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type    = "t2.small"
  subnet_id        = aws_subnet.test.id
  disable_api_stop = true
  placement_group  = %[2]s

  force_destroy = true

  depends_on = [aws_placement_group.test]

  tags = {
    Name = %[1]q
  }
}
`, rName, placementGroup))
}

func testAccInstanceConfig_disableAPIStopOffPlacementGroup(rName string, disableAPIStop bool, placementGroup string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_placement_group" "test" {
  name     = %[1]q
  strategy = "spread"
}

resource "aws_instance" "test" {
  ami              = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type    = "t2.small"
  subnet_id        = aws_subnet.test.id
  disable_api_stop = %[2]t
  placement_group  = %[3]s

  depends_on = [aws_placement_group.test]

  tags = {
    Name = %[1]q
  }
}
`, rName, disableAPIStop, placementGroup))
}

func testAccInstanceConfig_ipv6Error(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcIPv6Base(rName),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami                = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type      = "t2.micro"
  subnet_id          = aws_subnet.test.id
  ipv6_addresses     = ["2600:1f14:bb2:e501::10"]
  ipv6_address_count = 1

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_enablePrimaryIPv6(rName string, primaryIPv6 bool) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcIPv6Base(rName),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami                 = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type       = "t2.micro"
  subnet_id           = aws_subnet.test.id
  enable_primary_ipv6 = %[1]t
  ipv6_address_count  = 1

  tags = {
    Name = %[2]q
  }
}
`, primaryIPv6, rName))
}

func testAccInstanceConfig_ipv6Support(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcIPv6Base(rName),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami                = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type      = "t2.micro"
  subnet_id          = aws_subnet.test.id
  ipv6_address_count = 1

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_ipv6Supportv4(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcIPv6Base(rName),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami                         = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type               = "t2.micro"
  subnet_id                   = aws_subnet.test.id
  associate_public_ip_address = true
  ipv6_address_count          = 1

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstance_ipv6AddressCount(rName string, ipv6AddressCount int) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcIPv6Base(rName),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami                = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type      = "t2.medium"
  subnet_id          = aws_subnet.test.id
  ipv6_address_count = %[2]d

  tags = {
    Name = %[1]q
  }
}
`, rName, ipv6AddressCount))
}

func testAccInstance_ipv6AddressesExplicit(rName string, addressCount int) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcIPv6Base(rName),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami            = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type  = "t2.medium"
  subnet_id      = aws_subnet.test.id
  ipv6_addresses = [for i in range(%[2]d) : cidrhost(aws_subnet.test.ipv6_cidr_block, i + 10)]

  tags = {
    Name = %[1]q
  }
}
`, rName, addressCount))
}

func testAccInstanceConfig_ebsKMSKeyARN(rName string) string {
	return acctest.ConfigCompose(acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(), fmt.Sprintf(`
resource "aws_kms_key" "test" {
  deletion_window_in_days = 7
  enable_key_rotation     = true
}

resource "aws_instance" "test" {
  ami = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id

  instance_type = "t2.medium"

  root_block_device {
    volume_type = "gp2"
    volume_size = 11
  }

  # Encrypted ebs block device

  ebs_block_device {
    device_name = "/dev/sdd"
    encrypted   = true
    kms_key_id  = aws_kms_key.test.arn
    volume_size = 12
  }

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_rootBlockDeviceKMSKeyARN(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_kms_key" "test" {
  deletion_window_in_days = 7
  enable_key_rotation     = true
}

resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = "t3.nano"
  subnet_id     = aws_subnet.test.id

  root_block_device {
    delete_on_termination = true
    encrypted             = true
    kms_key_id            = aws_kms_key.test.arn
  }

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_blockDeviceTagsAttachedVolumeTags(rName string) string {
	// https://github.com/hashicorp/terraform-provider-aws/issues/17074
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		acctest.ConfigAvailableAZsNoOptIn(),
		acctest.AvailableEC2InstanceTypeForAvailabilityZone("data.aws_availability_zones.available.names[0]", "t3.micro", "t2.micro"),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami               = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type     = data.aws_ec2_instance_type_offering.available.instance_type
  availability_zone = data.aws_availability_zones.available.names[0]

  tags = {
    Name = %[1]q
  }
}

resource "aws_ebs_volume" "test" {
  availability_zone = aws_instance.test.availability_zone
  size              = "10"
  type              = "gp2"

  tags = {
    Name   = %[1]q
    Factum = "PerAsperaAdAstra"
  }
}

resource "aws_volume_attachment" "test" {
  device_name = "/dev/xvdg"
  volume_id   = aws_ebs_volume.test.id
  instance_id = aws_instance.test.id
}
`, rName))
}

func testAccInstanceConfig_blockDeviceTagsAttachedVolumeTagsUpdate(rName string) string {
	// https://github.com/hashicorp/terraform-provider-aws/issues/17074
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		acctest.ConfigAvailableAZsNoOptIn(),
		acctest.AvailableEC2InstanceTypeForAvailabilityZone("data.aws_availability_zones.available.names[0]", "t3.micro", "t2.micro"),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami               = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type     = data.aws_ec2_instance_type_offering.available.instance_type
  availability_zone = data.aws_availability_zones.available.names[0]

  tags = {
    Name = %[1]q
  }
}

resource "aws_ebs_volume" "test" {
  availability_zone = aws_instance.test.availability_zone
  size              = "10"
  type              = "gp2"

  tags = {
    Name   = %[1]q
    Factum = "VincitQuiSeVincit"
  }
}

resource "aws_volume_attachment" "test" {
  device_name = "/dev/xvdg"
  volume_id   = aws_ebs_volume.test.id
  instance_id = aws_instance.test.id
}
`, rName))
}

func testAccInstanceConfig_blockDeviceTagsRootTagsConflict(rName string) string {
	return acctest.ConfigCompose(acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(), fmt.Sprintf(`
resource "aws_instance" "test" {
  ami = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id

  instance_type = "t2.medium"

  root_block_device {
    volume_type = "gp2"
    volume_size = 11

    tags = {
      Name = "root-tag"
    }
  }

  ebs_block_device {
    device_name = "/dev/sdb"
    volume_size = 9
  }

  volume_tags = {
    Name = "volume-tags"
  }

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_blockDeviceTagsEBSTagsConflict(rName string) string {
	return acctest.ConfigCompose(acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(), fmt.Sprintf(`
resource "aws_instance" "test" {
  ami = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id

  instance_type = "t2.medium"

  root_block_device {
    volume_type = "gp2"
    volume_size = 11
  }

  ebs_block_device {
    device_name = "/dev/sdb"
    volume_size = 9

    tags = {
      Name = "ebs-volume"
    }
  }

  volume_tags = {
    Name = "volume-tags"
  }

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_blockDeviceTagsNoVolumeTags(rName string) string {
	return acctest.ConfigCompose(acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(), fmt.Sprintf(`
resource "aws_instance" "test" {
  ami = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id

  instance_type = "t2.medium"

  root_block_device {
    volume_type = "gp2"
    volume_size = 11
  }

  ebs_block_device {
    device_name = "/dev/sdb"
    volume_size = 9
  }

  ebs_block_device {
    device_name = "/dev/sdc"
    volume_size = 10
    volume_type = "io1"
    iops        = 100
  }

  ebs_block_device {
    device_name = "/dev/sdd"
    volume_size = 12
    encrypted   = true
  }

  ephemeral_block_device {
    device_name  = "/dev/sde"
    virtual_name = "ephemeral0"
  }

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func mapToTagConfig(m map[string]string, indent int) string {
	if len(m) == 0 {
		return ""
	}

	var tags []string
	for k, v := range m {
		tags = append(tags, fmt.Sprintf("%q = %q", k, v))
	}

	return fmt.Sprintf("%s\n", strings.Join(tags, fmt.Sprintf("\n%s", strings.Repeat(" ", indent))))
}

func testAccInstanceConfig_blockDeviceTagsDefaultVolumeRBDEBS(defTg, volTg, rbdTg, ebsTg map[string]string) string {
	defTgCfg := ""
	if len(defTg) > 0 {
		//lintignore:AT004
		defTgCfg = fmt.Sprintf(`
provider "aws" {
  default_tags {
    tags = {
      %[1]s
    }
  }
}`, mapToTagConfig(defTg, 6))
	}

	volTgCfg := ""
	if len(volTg) > 0 {
		volTgCfg = fmt.Sprintf(`
  volume_tags = {
    %[1]s
  }`, mapToTagConfig(volTg, 4))
	}

	rbdTgCfg := ""
	if len(rbdTg) > 0 {
		rbdTgCfg = fmt.Sprintf(`
    tags = {
      %[1]s
    }`, mapToTagConfig(rbdTg, 6))
	}

	ebsTgCfg := ""
	if len(ebsTg) > 0 {
		ebsTgCfg = fmt.Sprintf(`
    tags = {
      %[1]s
    }`, mapToTagConfig(ebsTg, 6))
	}

	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		fmt.Sprintf(`
%[1]s

resource "aws_instance" "test" {
  ami = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id

  instance_type = "t2.medium"

  %[2]s

  root_block_device {
    volume_type = "gp2"

    %[3]s
  }

  ebs_block_device {
    device_name = "/dev/sdb"
    volume_size = 1

    %[4]s
  }
}
`, defTgCfg, volTgCfg, rbdTgCfg, ebsTgCfg))
}

func testAccInstanceConfig_blockDeviceTagsDefault3EBS(defTg, ebsTg1, ebsTg2, ebsTg3 map[string]string) string {
	//lintignore:AT004
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		fmt.Sprintf(`
provider "aws" {
  default_tags {
    tags = {
      %[1]s
    }
  }
}

resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = "t2.medium"

  ebs_block_device {
    device_name = "/dev/sdb"
    volume_size = 1

    tags = {
      %[2]s
    }
  }

  ebs_block_device {
    device_name = "/dev/sdc"
    volume_size = 1

    tags = {
      %[3]s
    }
  }

  ebs_block_device {
    device_name = "/dev/sdd"
    volume_size = 1

    tags = {
      %[4]s
    }
  }
}
`, mapToTagConfig(defTg, 6), mapToTagConfig(ebsTg1, 6), mapToTagConfig(ebsTg2, 6), mapToTagConfig(ebsTg3, 6)))
}

func testAccInstanceConfig_blockDeviceTagsEBSTags(rName string) string {
	return acctest.ConfigCompose(acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(), fmt.Sprintf(`
resource "aws_instance" "test" {
  ami = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id

  instance_type = "t2.medium"

  root_block_device {
    volume_type = "gp2"
  }

  ebs_block_device {
    device_name = "/dev/sdb"
    volume_size = 1

    tags = {
      Name = %[1]q
    }
  }

  ebs_block_device {
    device_name = "/dev/sdc"
    volume_size = 1
  }

  ephemeral_block_device {
    device_name  = "/dev/sde"
    virtual_name = "ephemeral0"
  }

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_blockDeviceTagsEBSAndRootTags(rName string) string {
	return acctest.ConfigCompose(acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(), fmt.Sprintf(`
resource "aws_instance" "test" {
  ami = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id

  instance_type = "t2.medium"

  root_block_device {
    volume_type = "gp2"

    tags = {
      Name    = %[1]q
      Purpose = "test"
    }
  }

  ebs_block_device {
    device_name = "/dev/sdb"
    volume_size = 1

    tags = {
      Name = %[1]q
    }
  }

  ebs_block_device {
    device_name = "/dev/sdc"
    volume_size = 1
  }

  ephemeral_block_device {
    device_name  = "/dev/sde"
    virtual_name = "ephemeral0"
  }

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_blockDeviceTagsEBSAndRootTagsUpdate(rName string) string {
	return acctest.ConfigCompose(acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(), fmt.Sprintf(`
resource "aws_instance" "test" {
  ami = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id

  instance_type = "t2.medium"

  root_block_device {
    volume_type = "gp2"

    tags = {
      Name = %[1]q
      Env  = "dev"
    }
  }

  ebs_block_device {
    device_name = "/dev/sdb"
    volume_size = 1

    tags = {
      Name = %[1]q
    }
  }

  ebs_block_device {
    device_name = "/dev/sdc"
    volume_size = 1
  }

  ephemeral_block_device {
    device_name  = "/dev/sde"
    virtual_name = "ephemeral0"
  }

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

var testAccInstanceConfig_ebsBlockDeviceInvalidIOPS = acctest.ConfigCompose(testAccInstanceAMIWithEBSRootVolume, `
resource "aws_instance" "test" {
  ami = data.aws_ami.ami.id

  instance_type = "t2.medium"

  ebs_block_device {
    device_name = "/dev/sdc"
    volume_size = 10
    volume_type = "gp2"
    iops        = 100
  }
}
`)

var testAccInstanceConfig_ebsBlockDeviceInvalidThroughput = acctest.ConfigCompose(testAccInstanceAMIWithEBSRootVolume, `
resource "aws_instance" "test" {
  ami = data.aws_ami.ami.id

  instance_type = "t2.medium"

  ebs_block_device {
    device_name = "/dev/sdc"
    volume_size = 10
    volume_type = "gp2"
    throughput  = 300
  }
}
`)

func testAccInstanceConfig_ebsAndRootBlockDevice(rName string) string {
	return acctest.ConfigCompose(acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(), fmt.Sprintf(`
resource "aws_instance" "test" {
  ami = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id

  instance_type = "t2.medium"

  root_block_device {
    volume_type           = "gp2"
    volume_size           = 9
    delete_on_termination = true
  }

  ebs_block_device {
    device_name = "/dev/sdb"
    volume_size = 9
  }

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_blockDeviceTagsVolumeTags(rName string) string {
	return acctest.ConfigCompose(acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(), fmt.Sprintf(`
resource "aws_instance" "test" {
  ami = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id

  instance_type = "t2.medium"

  root_block_device {
    volume_type = "gp2"
    volume_size = 11
  }

  ebs_block_device {
    device_name = "/dev/sdb"
    volume_size = 9
  }

  ebs_block_device {
    device_name = "/dev/sdc"
    volume_size = 10
    volume_type = "io1"
    iops        = 100
  }

  ebs_block_device {
    device_name = "/dev/sdd"
    volume_size = 12
    encrypted   = true
  }

  ephemeral_block_device {
    device_name  = "/dev/sde"
    virtual_name = "ephemeral0"
  }

  volume_tags = {
    Name = "acceptance-test-volume-tag"
  }

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_blockDeviceTagsVolumeTagsUpdate(rName string) string {
	return acctest.ConfigCompose(acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(), fmt.Sprintf(`
resource "aws_instance" "test" {
  ami = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id

  instance_type = "t2.medium"

  root_block_device {
    volume_type = "gp2"
    volume_size = 11
  }

  ebs_block_device {
    device_name = "/dev/sdb"
    volume_size = 9
  }

  ebs_block_device {
    device_name = "/dev/sdc"
    volume_size = 10
    volume_type = "io1"
    iops        = 100
  }

  ebs_block_device {
    device_name = "/dev/sdd"
    volume_size = 12
    encrypted   = true
  }

  ephemeral_block_device {
    device_name  = "/dev/sde"
    virtual_name = "ephemeral0"
  }

  volume_tags = {
    Name        = "acceptance-test-volume-tag"
    Environment = "dev"
  }

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_noProfile(rName string) string {
	return acctest.ConfigCompose(acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(), fmt.Sprintf(`
resource "aws_iam_role" "test" {
  name = %[1]q

  assume_role_policy = <<EOF
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Principal": {
        "Service": [
          "ec2.amazonaws.com"
        ]
      },
      "Action": [
        "sts:AssumeRole"
      ]
    }
  ]
}
EOF
}

resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = "t2.small"

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_profile(rName string) string {
	return acctest.ConfigCompose(acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(), fmt.Sprintf(`
resource "aws_iam_role" "test" {
  name = %[1]q

  assume_role_policy = <<EOF
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Principal": {
        "Service": [
          "ec2.amazonaws.com"
        ]
      },
      "Action": [
        "sts:AssumeRole"
      ]
    }
  ]
}
EOF
}

resource "aws_iam_instance_profile" "test" {
  name = %[1]q
  role = aws_iam_role.test.name
}

resource "aws_instance" "test" {
  ami                  = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type        = "t2.small"
  iam_instance_profile = aws_iam_instance_profile.test.name

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_profilePath(rName string) string {
	return acctest.ConfigCompose(acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(), fmt.Sprintf(`
data "aws_partition" "current" {}

resource "aws_iam_role" "test" {
  name = %[1]q

  assume_role_policy = <<EOF
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Principal": {
        "Service": [
          "ec2.${data.aws_partition.current.dns_suffix}"
        ]
      },
      "Action": [
        "sts:AssumeRole"
      ]
    }
  ]
}
EOF
}

resource "aws_iam_instance_profile" "test" {
  name = %[1]q
  path = "/test/"
  role = aws_iam_role.test.name
}

resource "aws_instance" "test" {
  ami                  = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type        = "t2.small"
  iam_instance_profile = aws_iam_instance_profile.test.name

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_privateIP(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = "t2.micro"
  subnet_id     = aws_subnet.test.id
  private_ip    = "10.1.1.42"

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_emptyPrivateIP(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = "t2.micro"
  subnet_id     = aws_subnet.test.id
  private_ip    = null

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_associatePublicIPAndPrivateIP(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami                         = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type               = "t2.micro"
  subnet_id                   = aws_subnet.test.id
  associate_public_ip_address = true
  private_ip                  = "10.1.1.42"

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstancePrivateDNSNameOptionsConfig_base(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigAvailableAZsNoOptInDefaultExclude(),
		fmt.Sprintf(`
resource "aws_vpc" "test" {
  cidr_block                       = "10.1.0.0/16"
  assign_generated_ipv6_cidr_block = true

  tags = {
    Name = %[1]q
  }
}

resource "aws_subnet" "test" {
  cidr_block                      = cidrsubnet(aws_vpc.test.cidr_block, 8, 0)
  vpc_id                          = aws_vpc.test.id
  availability_zone               = data.aws_availability_zones.available.names[2]
  ipv6_cidr_block                 = cidrsubnet(aws_vpc.test.ipv6_cidr_block, 8, 1)
  assign_ipv6_address_on_creation = true

  enable_resource_name_dns_aaaa_record_on_launch = true
  enable_resource_name_dns_a_record_on_launch    = true
  private_dns_hostname_type_on_launch            = "resource-name"

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_PrivateDNSNameOptions_computed(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstancePrivateDNSNameOptionsConfig_base(rName),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = "t2.micro"
  subnet_id     = aws_subnet.test.id

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_PrivateDNSNameOptions_configured(rName string, enableAAAA, enableA bool, hostNameType string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstancePrivateDNSNameOptionsConfig_base(rName),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = "t2.micro"
  subnet_id     = aws_subnet.test.id

  private_dns_name_options {
    enable_resource_name_dns_aaaa_record = %[2]t
    enable_resource_name_dns_a_record    = %[3]t
    hostname_type                        = %[4]q
  }

  tags = {
    Name = %[1]q
  }
}
`, rName, enableAAAA, enableA, hostNameType))
}

func testAccInstanceConfig_networkSecurityGroups(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		testAccInstanceConfig_vpcSecurityGroupBase(rName),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami                         = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type               = "t2.micro"
  vpc_security_group_ids      = [aws_security_group.test.id]
  subnet_id                   = aws_subnet.test.id
  associate_public_ip_address = true
  depends_on                  = [aws_internet_gateway.test]

  tags = {
    Name = %[1]q
  }
}

resource "aws_eip" "test" {
  instance   = aws_instance.test.id
  domain     = "vpc"
  depends_on = [aws_internet_gateway.test]

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_networkVPCSecurityGroupIDs(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		testAccInstanceConfig_vpcSecurityGroupBase(rName),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami                    = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type          = "t2.micro"
  vpc_security_group_ids = [aws_security_group.test.id]
  subnet_id              = aws_subnet.test.id
  depends_on             = [aws_internet_gateway.test]

  tags = {
    Name = %[1]q
  }
}

resource "aws_eip" "test" {
  instance   = aws_instance.test.id
  domain     = "vpc"
  depends_on = [aws_internet_gateway.test]

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_networkVPCRemoveSecurityGroupIDs(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		testAccInstanceConfig_vpcSecurityGroupBase(rName),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami                    = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type          = "t2.micro"
  vpc_security_group_ids = []
  subnet_id              = aws_subnet.test.id
  depends_on             = [aws_internet_gateway.test]

  tags = {
    Name = %[1]q
  }
}

resource "aws_eip" "test" {
  instance   = aws_instance.test.id
  domain     = "vpc"
  depends_on = [aws_internet_gateway.test]

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_keyPair(rName, publicKey string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		fmt.Sprintf(`
resource "aws_key_pair" "test" {
  key_name   = %[1]q
  public_key = %[2]q
}

resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = "t2.micro"
  key_name      = aws_key_pair.test.key_name

  tags = {
    Name = %[1]q
  }
}
`, rName, publicKey))
}

func testAccInstanceConfig_forceNewAndTagsDrift(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = "t2.nano"
  subnet_id     = aws_subnet.test.id

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_forceNewAndTagsDriftUpdate(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = "t2.micro"
  subnet_id     = aws_subnet.test.id

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_tagsIgnoreChangesEmptyValue(rName, stepValue string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		acctest.AvailableEC2InstanceTypeForRegion("t3.micro", "t2.micro", "t1.micro", "m1.small"),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = data.aws_ec2_instance_type_offering.available.instance_type

  tags = {
    Name         = %[1]q
    Step         = %[2]q
    stagingState = "trigger"
  }

  lifecycle {
    ignore_changes = [tags["stagingState"]]
  }
}
`, rName, stepValue))
}

func testAccInstanceConfig_primaryNetworkInterface_basic(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0), `
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = "t2.micro"

  primary_network_interface {
    network_interface_id = aws_network_interface.test.id
  }
}

resource "aws_network_interface" "test" {
  subnet_id   = aws_subnet.test.id
  private_ips = ["10.1.1.42"]
}
`)
}

func testAccInstanceConfig_networkInterface_primaryNetworkInterface(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_network_interface" "test" {
  subnet_id   = aws_subnet.test.id
  private_ips = ["10.1.1.42"]

  tags = {
    Name = %[1]q
  }
}

resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = "t2.micro"

  network_interface {
    network_interface_id = aws_network_interface.test.id
    device_index         = 0
  }

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_networkInterface_networkCardIndex(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_network_interface" "test" {
  subnet_id   = aws_subnet.test.id
  private_ips = ["10.1.1.42"]

  tags = {
    Name = %[1]q
  }
}

resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = "t2.micro"

  network_interface {
    network_interface_id = aws_network_interface.test.id
    device_index         = 0
    network_card_index   = 0
  }

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_networkInterface_primaryNetworkInterfaceSourceDestCheck(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_network_interface" "test" {
  subnet_id         = aws_subnet.test.id
  private_ips       = ["10.1.1.42"]
  source_dest_check = false

  tags = {
    Name = %[1]q
  }
}

resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = "t2.micro"

  network_interface {
    network_interface_id = aws_network_interface.test.id
    device_index         = 0
  }

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_networkInterface_attachSecondaryNetworkInterface_inlineAttachment_Setup(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_network_interface" "primary" {
  subnet_id   = aws_subnet.test.id
  private_ips = ["10.1.1.42"]

  tags = {
    Name = %[1]q
  }
}

resource "aws_network_interface" "secondary" {
  subnet_id   = aws_subnet.test.id
  private_ips = ["10.1.1.43"]

  tags = {
    Name = %[1]q
  }
}

resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = "t2.micro"

  network_interface {
    network_interface_id = aws_network_interface.primary.id
    device_index         = 0
  }

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_networkInterface_attachSecondaryNetworkInterface_inlineAttachment(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_network_interface" "primary" {
  subnet_id   = aws_subnet.test.id
  private_ips = ["10.1.1.42"]

  tags = {
    Name = %[1]q
  }
}

# Attach previously created network interface, observe no state diff on instance resource
resource "aws_network_interface" "secondary" {
  subnet_id   = aws_subnet.test.id
  private_ips = ["10.1.1.43"]

  tags = {
    Name = %[1]q
  }

  attachment {
    instance     = aws_instance.test.id
    device_index = 1
  }
}

resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = "t2.micro"

  network_interface {
    network_interface_id = aws_network_interface.primary.id
    device_index         = 0
  }

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_networkInterface_attachSecondaryNetworkInterface_attachmentResource_Setup(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = "t2.micro"

  network_interface {
    network_interface_id = aws_network_interface.primary.id
    device_index         = 0
  }

  tags = {
    Name = %[1]q
  }
}

resource "aws_network_interface" "primary" {
  subnet_id   = aws_subnet.test.id
  private_ips = ["10.1.1.42"]

  tags = {
    Name = %[1]q
  }
}

resource "aws_network_interface" "secondary" {
  subnet_id   = aws_subnet.test.id
  private_ips = ["10.1.1.43"]

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_networkInterface_attachSecondaryNetworkInterface_attachmentResource(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = "t2.micro"

  network_interface {
    network_interface_id = aws_network_interface.primary.id
    device_index         = 0
  }

  tags = {
    Name = %[1]q
  }
}

resource "aws_network_interface" "primary" {
  subnet_id   = aws_subnet.test.id
  private_ips = ["10.1.1.42"]

  tags = {
    Name = %[1]q
  }
}

resource "aws_network_interface" "secondary" {
  subnet_id   = aws_subnet.test.id
  private_ips = ["10.1.1.43"]

  tags = {
    Name = %[1]q
  }
}

resource "aws_network_interface_attachment" "secondary" {
  instance_id          = aws_instance.test.id
  network_interface_id = aws_network_interface.secondary.id
  device_index         = 1
}
`, rName))
}

func testAccInstanceConfig_networkInterface_addSecondaryNetworkInterfaceBefore(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = "t2.micro"

  network_interface {
    network_interface_id = aws_network_interface.primary.id
    device_index         = 0
  }

  tags = {
    Name = %[1]q
  }
}

resource "aws_network_interface" "primary" {
  subnet_id   = aws_subnet.test.id
  private_ips = ["10.1.1.42"]

  tags = {
    Name = %[1]q
  }
}

resource "aws_network_interface" "secondary" {
  subnet_id   = aws_subnet.test.id
  private_ips = ["10.1.1.43"]

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_networkInterface_addSecondaryNetworkInterface(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = "t2.micro"

  network_interface {
    network_interface_id = aws_network_interface.primary.id
    device_index         = 0
  }

  network_interface {
    network_interface_id = aws_network_interface.secondary.id
    device_index         = 1
  }

  tags = {
    Name = %[1]q
  }
}

resource "aws_network_interface" "primary" {
  subnet_id   = aws_subnet.test.id
  private_ips = ["10.1.1.42"]

  tags = {
    Name = %[1]q
  }
}

resource "aws_network_interface" "secondary" {
  subnet_id   = aws_subnet.test.id
  private_ips = ["10.1.1.43"]

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_addSecurityGroupBefore(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_subnet" "test2" {
  cidr_block        = "10.1.2.0/24"
  vpc_id            = aws_vpc.test.id
  availability_zone = data.aws_availability_zones.available.names[0]

  tags = {
    Name = %[1]q
  }
}

resource "aws_security_group" "test" {
  vpc_id = aws_vpc.test.id
  name   = "%[1]s_1"

  tags = {
    Name = %[1]q
  }
}

resource "aws_security_group" "test2" {
  vpc_id = aws_vpc.test.id
  name   = "%[1]s_2"

  tags = {
    Name = %[1]q
  }
}

resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = "t2.micro"
  subnet_id     = aws_subnet.test.id

  associate_public_ip_address = false

  vpc_security_group_ids = [
    aws_security_group.test.id,
  ]

  tags = {
    Name = %[1]q
  }
}

resource "aws_network_interface" "test" {
  subnet_id       = aws_subnet.test.id
  private_ips     = ["10.1.1.42"]
  security_groups = [aws_security_group.test.id]

  attachment {
    instance     = aws_instance.test.id
    device_index = 1
  }

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_addSecurityGroupAfter(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_subnet" "test2" {
  cidr_block        = "10.1.2.0/24"
  vpc_id            = aws_vpc.test.id
  availability_zone = data.aws_availability_zones.available.names[0]

  tags = {
    Name = %[1]q
  }
}

resource "aws_security_group" "test" {
  vpc_id = aws_vpc.test.id
  name   = "%[1]s_1"

  tags = {
    Name = %[1]q
  }
}

resource "aws_security_group" "test2" {
  vpc_id = aws_vpc.test.id
  name   = "%[1]s_2"

  tags = {
    Name = %[1]q
  }
}

resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = "t2.micro"
  subnet_id     = aws_subnet.test.id

  associate_public_ip_address = false

  vpc_security_group_ids = [
    aws_security_group.test.id,
    aws_security_group.test2.id,
  ]

  tags = {
    Name = %[1]q
  }
}

resource "aws_network_interface" "test" {
  subnet_id       = aws_subnet.test.id
  private_ips     = ["10.1.1.42"]
  security_groups = [aws_security_group.test.id]

  attachment {
    instance     = aws_instance.test.id
    device_index = 1
  }

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_publicAndPrivateSecondaryIPs(rName string, isPublic bool) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_security_group" "test" {
  vpc_id = aws_vpc.test.id
  name   = %[1]q

  tags = {
    Name = %[1]q
  }
}

resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = "t3.small"
  subnet_id     = aws_subnet.test.id

  associate_public_ip_address = %[2]t

  secondary_private_ips = ["10.1.1.42", "10.1.1.43"]

  vpc_security_group_ids = [
    aws_security_group.test.id
  ]

  tags = {
    Name = %[1]q
  }
}
`, rName, isPublic))
}

func testAccInstanceConfig_privateIPAndSecondaryIPs(rName, privateIP, secondaryIPs string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_security_group" "test" {
  vpc_id = aws_vpc.test.id
  name   = %[1]q

  tags = {
    Name = %[1]q
  }
}

resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = "t3.small"
  subnet_id     = aws_subnet.test.id

  private_ip            = %[2]q
  secondary_private_ips = [%[3]s]

  vpc_security_group_ids = [
    aws_security_group.test.id
  ]

  tags = {
    Name = %[1]q
  }
}
`, rName, privateIP, secondaryIPs))
}

func testAccInstanceConfig_privateIPAndSecondaryIPsNullPrivate(rName, secondaryIPs string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_security_group" "test" {
  vpc_id = aws_vpc.test.id
  name   = %[1]q

  tags = {
    Name = %[1]q
  }
}

resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = "t3.small"
  subnet_id     = aws_subnet.test.id

  private_ip            = null
  secondary_private_ips = [%[2]s]

  vpc_security_group_ids = [
    aws_security_group.test.id
  ]

  tags = {
    Name = %[1]q
  }
}
`, rName, secondaryIPs))
}

func testAccInstanceConfig_associatePublicDefaultPrivate(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = "t2.micro"
  subnet_id     = aws_subnet.test.id

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_associatePublicDefaultPublic(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, true, 0),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = "t2.micro"
  subnet_id     = aws_subnet.test.id

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_associatePublicExplicitPublic(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, true, 0),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami                         = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type               = "t2.micro"
  subnet_id                   = aws_subnet.test.id
  associate_public_ip_address = true

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_associatePublicExplicitPrivate(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, true, 0),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami                         = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type               = "t2.micro"
  subnet_id                   = aws_subnet.test.id
  associate_public_ip_address = false

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_associatePublicOverridePublic(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami                         = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type               = "t2.micro"
  subnet_id                   = aws_subnet.test.id
  associate_public_ip_address = true

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_associatePublicOverridePrivate(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, true, 0),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami                         = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type               = "t2.micro"
  subnet_id                   = aws_subnet.test.id
  associate_public_ip_address = false

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_getPasswordData(rName, publicKey string, val bool) string {
	return acctest.ConfigCompose(testAccLatestWindowsServer2016CoreAMIConfig(), fmt.Sprintf(`
resource "aws_key_pair" "test" {
  key_name   = %[1]q
  public_key = %[2]q
}

resource "aws_instance" "test" {
  ami           = data.aws_ami.win2016core-ami.id
  instance_type = "t2.medium"
  key_name      = aws_key_pair.test.key_name

  get_password_data = %[3]t

  tags = {
    Name = %[1]q
  }
}
`, rName, publicKey, val))
}

func testAccInstanceConfig_cpuOptionsAmdSevSnpUnspecified(rName string) string {
	return acctest.ConfigCompose(
		testAccInstanceConfig_vpcBase(rName, false, 0),
		testAccLatestAmazonLinux2023AMIConfig(),
		acctest.AvailableEC2InstanceTypeForRegion("c6a.2xlarge", "m6a.2xlarge"),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn-linux-2023-ami.id
  instance_type = data.aws_ec2_instance_type_offering.available.instance_type
  subnet_id     = aws_subnet.test.id

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_cpuOptionsAmdSevSnp(rName string, amdSevSnp awstypes.AmdSevSnpSpecification) string {
	return acctest.ConfigCompose(
		testAccInstanceConfig_vpcBase(rName, false, 0),
		testAccLatestAmazonLinux2023AMIConfig(),
		acctest.AvailableEC2InstanceTypeForRegion("c6a.2xlarge", "m6a.2xlarge"),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn-linux-2023-ami.id
  instance_type = data.aws_ec2_instance_type_offering.available.instance_type
  subnet_id     = aws_subnet.test.id

  cpu_options {
    amd_sev_snp = %[2]q
  }

  tags = {
    Name = %[1]q
  }
}
`, rName, amdSevSnp))
}

func testAccInstanceConfig_cpuOptionsAmdSevSnpCoreThreads(rName string, amdSevSnp awstypes.AmdSevSnpSpecification, coreCount, threadsPerCore int32) string {
	return acctest.ConfigCompose(
		testAccInstanceConfig_vpcBase(rName, false, 0),
		testAccLatestAmazonLinux2023AMIConfig(),
		acctest.AvailableEC2InstanceTypeForRegion("c6a.2xlarge", "m6a.2xlarge"),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn-linux-2023-ami.id
  instance_type = data.aws_ec2_instance_type_offering.available.instance_type
  subnet_id     = aws_subnet.test.id

  cpu_options {
    amd_sev_snp      = %[2]q
    core_count       = %[3]d
    threads_per_core = %[4]d
  }

  tags = {
    Name = %[1]q
  }
}
`, rName, amdSevSnp, coreCount, threadsPerCore))
}

func testAccInstanceConfig_cpuOptionsUnspecified(rName string) string {
	return acctest.ConfigCompose(
		testAccInstanceConfig_vpcBase(rName, false, 0),
		testAccLatestAmazonLinux2023AMIConfig(),
		acctest.AvailableEC2InstanceTypeForRegion("c6a.2xlarge", "m6a.2xlarge"),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn-linux-2023-ami.id
  instance_type = data.aws_ec2_instance_type_offering.available.instance_type
  subnet_id     = aws_subnet.test.id

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_cpuOptionsCoreThreads(rName string, coreCount, threadsPerCore int32) string {
	return acctest.ConfigCompose(
		testAccInstanceConfig_vpcBase(rName, false, 0),
		testAccLatestAmazonLinux2023AMIConfig(),
		acctest.AvailableEC2InstanceTypeForRegion("c6a.2xlarge", "m6a.2xlarge"),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn-linux-2023-ami.id
  instance_type = data.aws_ec2_instance_type_offering.available.instance_type
  subnet_id     = aws_subnet.test.id

  cpu_options {
    core_count       = %[2]d
    threads_per_core = %[3]d
  }

  tags = {
    Name = %[1]q
  }
}
`, rName, coreCount, threadsPerCore))
}

func testAccInstanceConfig_cpuOptionsNestedVirtualizationUnspecified(rName string) string {
	return acctest.ConfigCompose(
		testAccInstanceConfig_vpcBase(rName, false, 0),
		testAccLatestAmazonLinux2023AMIConfig(),
		acctest.AvailableEC2InstanceTypeForRegion("c8i.large", "m8i.large"),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn-linux-2023-ami.id
  instance_type = data.aws_ec2_instance_type_offering.available.instance_type
  subnet_id     = aws_subnet.test.id

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_cpuOptionsNestedVirtualization(rName string, nestedVirtualization awstypes.NestedVirtualizationSpecification) string {
	return acctest.ConfigCompose(
		testAccInstanceConfig_vpcBase(rName, false, 0),
		testAccLatestAmazonLinux2023AMIConfig(),
		acctest.AvailableEC2InstanceTypeForRegion("c8i.large", "m8i.large"),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn-linux-2023-ami.id
  instance_type = data.aws_ec2_instance_type_offering.available.instance_type
  subnet_id     = aws_subnet.test.id

  cpu_options {
    nested_virtualization = %[2]q
  }

  tags = {
    Name = %[1]q
  }
}
`, rName, nestedVirtualization))
}

// DO NOT use this style of configuration in v6+!
func testAccInstanceConfig_cpuOptionsCoreLegacy(rName string, coreCount, threadsPerCore int) string {
	return acctest.ConfigCompose(
		testAccInstanceConfig_vpcBase(rName, false, 0),
		testAccLatestAmazonLinux2023AMIConfig(),
		acctest.AvailableEC2InstanceTypeForRegion("c6a.2xlarge", "m6a.2xlarge"),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn-linux-2023-ami.id
  instance_type = data.aws_ec2_instance_type_offering.available.instance_type
  subnet_id     = aws_subnet.test.id

  cpu_core_count       = %[2]d
  cpu_threads_per_core = %[3]d

  tags = {
    Name = %[1]q
  }
}
`, rName, coreCount, threadsPerCore))
}

func testAccInstanceConfig_creditSpecificationEmptyNonBurstable(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = "m5.large"
  subnet_id     = aws_subnet.test.id

  credit_specification {}

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_creditSpecificationUnspecifiedNonBurstable(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = "m5.large"
  subnet_id     = aws_subnet.test.id

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_creditSpecificationUnspecified(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = "t2.micro"
  subnet_id     = aws_subnet.test.id

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_creditSpecificationUnspecifiedT3(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = "t3.micro"
  subnet_id     = aws_subnet.test.id

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_creditSpecificationStandardCPUCredits(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = "t2.micro"
  subnet_id     = aws_subnet.test.id

  credit_specification {
    cpu_credits = "standard"
  }

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_creditSpecificationStandardCPUCreditsT3(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = "t3.micro"
  subnet_id     = aws_subnet.test.id

  credit_specification {
    cpu_credits = "standard"
  }

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_creditSpecificationUnlimitedCPUCredits(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = "t2.micro"
  subnet_id     = aws_subnet.test.id

  credit_specification {
    cpu_credits = "unlimited"
  }

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_creditSpecificationUnlimitedCPUCreditsT3(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = "t3.micro"
  subnet_id     = aws_subnet.test.id

  credit_specification {
    cpu_credits = "unlimited"
  }

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_creditSpecificationIsNotAppliedToNonBurstable(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = "c6i.large"
  subnet_id     = aws_subnet.test.id

  credit_specification {
    cpu_credits = "standard"
  }

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_creditSpecificationUnknownCPUCredits(rName, instanceType string) string {
	var amiConfig, amiIDRef string

	if v, err := tfec2.ParseInstanceType(instanceType); err == nil && v.Type == "t4g" {
		amiConfig = acctest.ConfigLatestAmazonLinux2HVMEBSARM64AMI()
		amiIDRef = "data.aws_ami.amzn2-ami-minimal-hvm-ebs-arm64.id"
	} else {
		amiConfig = acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI()
		amiIDRef = "data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id"
	}

	return acctest.ConfigCompose(
		amiConfig,
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = %[3]s
  instance_type = %[2]q
  subnet_id     = aws_subnet.test.id

  credit_specification {}

  tags = {
    Name = %[1]q
  }
}
`, rName, instanceType, amiIDRef))
}

func testAccInstanceConfig_userDataUnspecified(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = "t2.micro"
  subnet_id     = aws_subnet.test.id

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_userDataEmptyString(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = "t2.micro"
  subnet_id     = aws_subnet.test.id
  user_data     = ""

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_userDataSpecifiedReplaceFlag(rName string, userData string, replaceOnChange string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami                         = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type               = "t2.micro"
  subnet_id                   = aws_subnet.test.id
  user_data                   = %[2]q
  user_data_replace_on_change = %[3]q

  tags = {
    Name = %[1]q
  }
}
`, rName, userData, replaceOnChange))
}

func testAccInstanceConfig_userData64SpecifiedReplaceFlag(rName string, userData string, replaceOnChange string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami                         = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type               = "t2.micro"
  subnet_id                   = aws_subnet.test.id
  user_data_base64            = base64encode(%[2]q)
  user_data_replace_on_change = %[3]q

  tags = {
    Name = %[1]q
  }
}
`, rName, userData, replaceOnChange))
}

func testAccInstanceConfig_hibernation(rName string, hibernation bool) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		fmt.Sprintf(`
resource "aws_vpc" "test" {
  cidr_block = "10.1.0.0/16"

  tags = {
    Name = %[1]q
  }
}

resource "aws_subnet" "test" {
  cidr_block = "10.1.1.0/24"
  vpc_id     = aws_vpc.test.id

  tags = {
    Name = %[1]q
  }
}

# must be >= m3 and have an encrypted root volume to enable hibernation
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  hibernation   = %[2]t
  instance_type = "m5.large"
  subnet_id     = aws_subnet.test.id

  root_block_device {
    encrypted   = true
    volume_size = 20
  }

  tags = {
    Name = %[1]q
  }
}
`, rName, hibernation))
}

func testAccInstanceConfig_metadataOptionsDefaults(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		acctest.AvailableEC2InstanceTypeForRegion("t3.micro", "t2.micro"),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = data.aws_ec2_instance_type_offering.available.instance_type
  subnet_id     = aws_subnet.test.id

  tags = {
    Name = %[1]q
  }

  metadata_options {}
}
`, rName))
}

func testAccInstanceConfig_metadataOptionsDisabled(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		acctest.AvailableEC2InstanceTypeForRegion("t3.micro", "t2.micro"),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = data.aws_ec2_instance_type_offering.available.instance_type
  subnet_id     = aws_subnet.test.id

  tags = {
    Name = %[1]q
  }

  metadata_options {
    http_endpoint = "disabled"
  }
}
`, rName))
}

func testAccInstanceConfig_metadataOptionsUpdated(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		acctest.AvailableEC2InstanceTypeForRegion("t3.micro", "t2.micro"),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = data.aws_ec2_instance_type_offering.available.instance_type
  subnet_id     = aws_subnet.test.id

  tags = {
    Name = %[1]q
  }

  metadata_options {
    http_endpoint               = "enabled"
    http_protocol_ipv6          = "enabled"
    http_tokens                 = "required"
    http_put_response_hop_limit = 2
    instance_metadata_tags      = "enabled"
  }
}
`, rName))
}

func testAccInstanceConfig_metadataOptionsUpdatedWithOptionalTokensAndDisabledHTTPEndPoint(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		acctest.AvailableEC2InstanceTypeForRegion("t3.micro", "t2.micro"),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = data.aws_ec2_instance_type_offering.available.instance_type
  subnet_id     = aws_subnet.test.id

  tags = {
    Name = %[1]q
  }

  metadata_options {
    http_endpoint               = "disabled"
    http_protocol_ipv6          = "disabled"
    http_tokens                 = "optional"
    http_put_response_hop_limit = 1
    instance_metadata_tags      = "disabled"
  }
}
`, rName))
}

func testAccInstanceConfig_metadataOptionsUpdatedAgain(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		acctest.AvailableEC2InstanceTypeForRegion("t3.micro", "t2.micro"),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = data.aws_ec2_instance_type_offering.available.instance_type
  subnet_id     = aws_subnet.test.id

  tags = {
    Name = %[1]q
  }

  metadata_options {
    http_endpoint               = "enabled"
    http_protocol_ipv6          = "disabled"
    http_tokens                 = "optional"
    http_put_response_hop_limit = 1
    instance_metadata_tags      = "disabled"
  }
}
`, rName))
}

func testAccInstanceConfig_enclaveOptions(rName string, enabled bool) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		acctest.AvailableEC2InstanceTypeForRegion("c5a.xlarge", "c5.xlarge"),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = data.aws_ec2_instance_type_offering.available.instance_type
  subnet_id     = aws_subnet.test.id

  enclave_options {
    enabled = %[2]t
  }

  tags = {
    Name = %[1]q
  }
}
`, rName, enabled))
}

func testAccInstanceConfig_dynamicEBSBlockDevices(rName string) string {
	return acctest.ConfigCompose(acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(), fmt.Sprintf(`
resource "aws_instance" "test" {
  ami = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id

  instance_type = "t2.medium"

  tags = {
    Name = %[1]q
  }

  dynamic "ebs_block_device" {
    for_each = ["b", "c", "d"]
    iterator = device

    content {
      device_name = format("/dev/sd%%s", device.value)
      volume_size = "10"
      volume_type = "gp2"
    }
  }
}
`, rName))
}

func testAccInstanceConfig_capacityReservationSpecificationUnspecified(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		acctest.AvailableEC2InstanceTypeForRegion("t2.micro"),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = data.aws_ec2_instance_type_offering.available.instance_type

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_capacityReservationSpecificationPreference(rName, crPreference string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		acctest.AvailableEC2InstanceTypeForRegion("t2.micro"),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = data.aws_ec2_instance_type_offering.available.instance_type

  capacity_reservation_specification {
    capacity_reservation_preference = %[2]q
  }

  tags = {
    Name = %[1]q
  }
}
`, rName, crPreference))
}

func testAccInstanceConfig_capacityReservationSpecificationTargetID(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		acctest.ConfigAvailableAZsNoOptIn(),
		acctest.AvailableEC2InstanceTypeForRegion("t2.micro"),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = data.aws_ec2_instance_type_offering.available.instance_type

  capacity_reservation_specification {
    capacity_reservation_target {
      capacity_reservation_id = aws_ec2_capacity_reservation.test.id
    }
  }

  tags = {
    Name = %[1]q
  }
}

resource "aws_ec2_capacity_reservation" "test" {
  instance_type     = data.aws_ec2_instance_type_offering.available.instance_type
  instance_platform = %[2]q
  availability_zone = data.aws_availability_zones.available.names[1]
  instance_count    = 10

  tags = {
    Name = %[1]q
  }
}
`, rName, awstypes.CapacityReservationInstancePlatformLinuxUnix))
}

func testAccInstanceConfig_capacityReservation_capacityBlocksForML(reservationID, instanceType string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		acctest.ConfigAvailableAZsNoOptIn(),
		acctest.AvailableEC2InstanceTypeForRegion(instanceType),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = data.aws_ec2_instance_type_offering.available.instance_type

  capacity_reservation_specification {
    capacity_reservation_target {
      capacity_reservation_id = %[1]q
    }
  }

  instance_market_options {
    market_type = "capacity-block"
  }
}
`, reservationID, instanceType))
}

func testAccInstanceConfig_templateBasic(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		acctest.AvailableEC2InstanceTypeForRegion("t3.micro", "t2.micro", "t1.micro", "m1.small"),
		fmt.Sprintf(`
resource "aws_launch_template" "test" {
  name          = %[1]q
  image_id      = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = data.aws_ec2_instance_type_offering.available.instance_type
}

resource "aws_instance" "test" {
  launch_template {
    id = aws_launch_template.test.id
  }

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_templateOverrideTemplate(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		acctest.AvailableEC2InstanceTypeForRegionNamed("micro", "t3.micro", "t2.micro", "t1.micro", "m1.small"),
		acctest.AvailableEC2InstanceTypeForRegionNamed("small", "t3.small", "t2.small", "t1.small", "m1.medium"),
		fmt.Sprintf(`
resource "aws_launch_template" "test" {
  name          = %[1]q
  instance_type = data.aws_ec2_instance_type_offering.micro.instance_type
}

resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = data.aws_ec2_instance_type_offering.small.instance_type

  launch_template {
    id = aws_launch_template.test.id
  }

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_templateSpecificVersion(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		acctest.AvailableEC2InstanceTypeForRegion("t3.micro", "t2.micro", "t1.micro", "m1.small"),
		fmt.Sprintf(`
resource "aws_launch_template" "test" {
  name          = %[1]q
  image_id      = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = data.aws_ec2_instance_type_offering.available.instance_type
}

resource "aws_instance" "test" {
  launch_template {
    id      = aws_launch_template.test.id
    version = aws_launch_template.test.default_version
  }

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_templateModifyTemplate(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		acctest.AvailableEC2InstanceTypeForRegion("t3.small", "t2.small", "t1.small", "m1.medium"),
		fmt.Sprintf(`
resource "aws_launch_template" "test" {
  name          = %[1]q
  image_id      = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = data.aws_ec2_instance_type_offering.available.instance_type
}

resource "aws_instance" "test" {
  launch_template {
    id = aws_launch_template.test.id
  }

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_templateUpdateVersion(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		acctest.AvailableEC2InstanceTypeForRegion("t3.small", "t2.small", "t1.small", "m1.medium"),
		fmt.Sprintf(`
resource "aws_launch_template" "test" {
  name          = %[1]q
  image_id      = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = data.aws_ec2_instance_type_offering.available.instance_type

  update_default_version = true
}

resource "aws_instance" "test" {
  launch_template {
    id      = aws_launch_template.test.id
    version = aws_launch_template.test.default_version
  }

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_templateName(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		acctest.AvailableEC2InstanceTypeForRegion("t3.micro", "t2.micro", "t1.micro", "m1.small"),
		fmt.Sprintf(`
resource "aws_launch_template" "test" {
  name          = %[1]q
  image_id      = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = data.aws_ec2_instance_type_offering.available.instance_type
}

resource "aws_instance" "test" {
  launch_template {
    name = aws_launch_template.test.name
  }

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_templateWithIAMInstanceProfile(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		acctest.AvailableEC2InstanceTypeForRegion("t3.micro", "t2.micro", "t1.micro", "m1.small"),
		fmt.Sprintf(`
resource "aws_iam_role" "test" {
  name = %[1]q

  assume_role_policy = <<EOF
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Principal": {
        "Service": [
          "ec2.amazonaws.com"
        ]
      },
      "Action": [
        "sts:AssumeRole"
      ]
    }
  ]
}
EOF
}

resource "aws_iam_instance_profile" "test" {
  name = %[1]q
  role = aws_iam_role.test.name
}

resource "aws_launch_template" "test" {
  name          = %[1]q
  image_id      = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = data.aws_ec2_instance_type_offering.available.instance_type

  iam_instance_profile {
    name = aws_iam_instance_profile.test.name
  }
}

resource "aws_instance" "test" {
  launch_template {
    name = aws_launch_template.test.name
  }

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_templateSpotAndStop(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		acctest.AvailableEC2InstanceTypeForRegion("t3.micro", "t2.micro", "t1.micro", "m1.small"),
		fmt.Sprintf(`
resource "aws_launch_template" "test" {
  name          = %[1]q
  image_id      = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = data.aws_ec2_instance_type_offering.available.instance_type

  instance_market_options {
    market_type = "spot"

    spot_options {
      instance_interruption_behavior = "stop"
      spot_instance_type             = "persistent"
    }
  }
}

resource "aws_instance" "test" {
  launch_template {
    name = aws_launch_template.test.name
  }

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_spot_basic(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSARM64AMI(),
		acctest.AvailableEC2InstanceTypeForRegion("t4g.nano"),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami = data.aws_ami.amzn2-ami-minimal-hvm-ebs-arm64.id

  instance_market_options {
    market_type = "spot"
  }

  instance_type = data.aws_ec2_instance_type_offering.available.instance_type

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_templateWithVPCSecurityGroups(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
		acctest.AvailableEC2InstanceTypeForRegion("t3.micro", "t2.micro", "t1.micro", "m1.small"),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		fmt.Sprintf(`
resource "aws_iam_role" "test" {
  name = %[1]q

  assume_role_policy = <<EOF
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Principal": {
        "Service": [
          "ec2.amazonaws.com"
        ]
      },
      "Action": [
        "sts:AssumeRole"
      ]
    }
  ]
}
EOF
}

resource "aws_iam_instance_profile" "test" {
  name = %[1]q
  role = aws_iam_role.test.name
}

resource "aws_security_group" "test" {
  vpc_id = aws_vpc.test.id
  name   = %[1]q

  tags = {
    Name = %[1]q
  }
}

resource "aws_launch_template" "test" {
  name          = %[1]q
  image_id      = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = data.aws_ec2_instance_type_offering.available.instance_type

  iam_instance_profile {
    name = aws_iam_instance_profile.test.name
  }

  vpc_security_group_ids = [aws_security_group.test.id]
}

resource "aws_instance" "test" {
  subnet_id = aws_subnet.test.id

  launch_template {
    name = aws_launch_template.test.name
  }

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_spot_instanceMarketOptions(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSARM64AMI(),
		acctest.AvailableEC2InstanceTypeForRegion("t4g.nano"),
		fmt.Sprintf(`
resource "aws_instance" "test" {
  ami = data.aws_ami.amzn2-ami-minimal-hvm-ebs-arm64.id

  instance_market_options {
    market_type = "spot"

    spot_options {
      instance_interruption_behavior = "stop"
      spot_instance_type             = "persistent"
    }
  }

  instance_type = data.aws_ec2_instance_type_offering.available.instance_type

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccInstanceConfig_spot_placementGroupUpdate(rName, placementGroup string) string {
	return acctest.ConfigCompose(
		acctest.ConfigLatestAmazonLinux2HVMEBSARM64AMI(),
		acctest.AvailableEC2InstanceTypeForRegion("t4g.nano"),
		fmt.Sprintf(`
# Spread placement groups support burstable instance types; cluster placement groups don't.
resource "aws_placement_group" "test" {
  name     = %[1]q
  strategy = "spread"
}

resource "aws_instance" "test" {
  ami = data.aws_ami.amzn2-ami-minimal-hvm-ebs-arm64.id

  instance_market_options {
    market_type = "spot"
  }

  instance_type   = data.aws_ec2_instance_type_offering.available.instance_type
  placement_group = %[2]s

  depends_on = [aws_placement_group.test]

  tags = {
    Name = %[1]q
  }
}
`, rName, placementGroup))
}

func testAccInstanceConfig_secondaryNetworkInterface_multiple(rName, instanceType string) string {
	return acctest.ConfigCompose(
		testAccLatestAmazonLinux2023AMIConfig(),
		testAccInstanceConfig_vpcBase(rName, false, 0),
		acctest.AvailableEC2InstanceTypeForRegion("t3.micro", "t2.micro", "t1.micro", "m1.small"),
		fmt.Sprintf(`
data "aws_subnet" "selected" {
  id = aws_subnet.test.id
}

resource "aws_ec2_secondary_network" "test" {
  ipv4_cidr_block = "10.0.0.0/16"
  network_type    = "rdma"

  tags = {
    Name = %[1]q
  }
}

resource "aws_ec2_secondary_subnet" "test" {
  secondary_network_id = aws_ec2_secondary_network.test.id
  ipv4_cidr_block      = "10.0.1.0/24"
  availability_zone    = data.aws_subnet.selected.availability_zone

  tags = {
    Name = "%[1]s-1"
  }
}

resource "aws_network_interface" "test" {
  subnet_id = aws_subnet.test.id

  tags = {
    Name = %[1]q
  }
}

resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn-linux-2023-ami.id
  instance_type = %[2]q
  network_interface {
    network_interface_id = aws_network_interface.test.id
    device_index         = 0
  }
  availability_zone = data.aws_subnet.selected.availability_zone

  secondary_network_interface {
    network_card_index       = 1
    device_index             = 0
    interface_type           = "secondary"
    delete_on_termination    = true
    private_ip_address_count = 1
    secondary_subnet_id      = aws_ec2_secondary_subnet.test.id
  }

  secondary_network_interface {
    network_card_index       = 2
    device_index             = 0
    interface_type           = "secondary"
    delete_on_termination    = true
    private_ip_address_count = 2
    secondary_subnet_id      = aws_ec2_secondary_subnet.test.id
  }

  secondary_network_interface {
    network_card_index       = 3
    device_index             = 0
    interface_type           = "secondary"
    delete_on_termination    = true
    private_ip_address_count = 2
    secondary_subnet_id      = aws_ec2_secondary_subnet.test.id
  }
  secondary_network_interface {
    network_card_index       = 4
    device_index             = 0
    interface_type           = "secondary"
    delete_on_termination    = true
    private_ip_address_count = 2
    secondary_subnet_id      = aws_ec2_secondary_subnet.test.id
  }
  tags = {
    Name = %[1]q
  }
}
`, rName, instanceType))
}

// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ecs_test

import (
	"context"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	ec2types "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/aws/aws-sdk-go-v2/service/ecs"
	awstypes "github.com/aws/aws-sdk-go-v2/service/ecs/types"
	"github.com/aws/aws-sdk-go-v2/service/iam"
	iamtypes "github.com/aws/aws-sdk-go-v2/service/iam/types"
	"github.com/hashicorp/aws-sdk-go-base/v2/tfawserr"
	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/internal/create"
	"github.com/hashicorp/terraform-provider-aws/internal/enum"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/flex"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfecs "github.com/hashicorp/terraform-provider-aws/internal/service/ecs"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccECSGatewayClusterAssociation_basic(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_ecs_gateway_cluster_association.test"
	var gatewayARN string
	vars := config.Variables{}

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckPartitionHasService(t, names.ECSEndpointID)
			testAccPreCheckGateways(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ECSServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckGatewayClusterAssociationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				PreConfig: func() {
					gatewayARN = testAccCreateGateway(ctx, t, rName, acctest.Region())
					vars["gateway_arn"] = config.StringVariable(gatewayARN)
				},
				Config:          testAccGatewayClusterAssociationConfig_basic(rName),
				ConfigVariables: vars,
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckGatewayClusterAssociationExists(ctx, t, resourceName),
					resource.TestCheckResourceAttrPtr(resourceName, "gateway_arn", &gatewayARN),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("cluster_arn"), "aws_ecs_cluster.test", tfjsonpath.New(names.AttrARN), compare.ValuesSame()),
				},
			},
			{
				ConfigVariables:                      vars,
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrsImportStateIdFunc(resourceName, flex.ResourceIdSeparator, "gateway_arn", "cluster_arn"),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "gateway_arn",
			},
		},
	})
}

func TestAccECSGatewayClusterAssociation_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_ecs_gateway_cluster_association.test"
	vars := config.Variables{}

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckPartitionHasService(t, names.ECSEndpointID)
			testAccPreCheckGateways(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ECSServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckGatewayClusterAssociationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				PreConfig: func() {
					gatewayARN := testAccCreateGateway(ctx, t, rName, acctest.Region())
					vars["gateway_arn"] = config.StringVariable(gatewayARN)
				},
				Config:          testAccGatewayClusterAssociationConfig_basic(rName),
				ConfigVariables: vars,
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckGatewayClusterAssociationExists(ctx, t, resourceName),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfecs.ResourceGatewayClusterAssociation, resourceName),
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

func testAccPreCheckGateways(ctx context.Context, t *testing.T) {
	testAccPreCheckGatewaysRegion(ctx, t, acctest.Region())
}

func testAccPreCheckGatewaysRegion(ctx context.Context, t *testing.T, region string) {
	conn := acctest.ProviderMeta(ctx, t).ECSClient(ctx)

	input := ecs.ListGatewaysInput{}
	_, err := conn.ListGateways(ctx, &input, func(o *ecs.Options) {
		o.Region = region
	})

	if acctest.PreCheckSkipError(err) || errs.IsA[*awstypes.UnsupportedFeatureException](err) {
		t.Skipf("skipping acceptance testing: %s", err)
	}
	if err != nil {
		t.Fatalf("unexpected PreCheck error: %s", err)
	}
}

func testAccCreateGateway(ctx context.Context, t *testing.T, rName, region string) string {
	t.Helper()

	meta := acctest.ProviderMeta(ctx, t)
	ec2Conn := meta.EC2Client(ctx)
	iamConn := meta.IAMClient(ctx)
	ecsConn := meta.ECSClient(ctx)

	ec2RegionOpt := func(o *ec2.Options) {
		o.Region = region
	}
	ecsRegionOpt := func(o *ecs.Options) {
		o.Region = region
	}

	azOut, err := ec2Conn.DescribeAvailabilityZones(ctx, &ec2.DescribeAvailabilityZonesInput{
		Filters: []ec2types.Filter{
			{
				Name:   aws.String(names.AttrState),
				Values: []string{"available"},
			},
			{
				Name:   aws.String("opt-in-status"),
				Values: []string{"opt-in-not-required"},
			},
		},
	}, ec2RegionOpt)
	if err != nil {
		t.Fatalf("describing availability zones in %s: %s", region, err)
	}

	excludedZoneIDs := []string{"usw2-az4", "usgw1-az2"}
	var azNames []string
	for _, az := range azOut.AvailabilityZones {
		if slices.Contains(excludedZoneIDs, aws.ToString(az.ZoneId)) {
			continue
		}
		if name := aws.ToString(az.ZoneName); name != "" {
			azNames = append(azNames, name)
		}
		if len(azNames) == 2 {
			break
		}
	}
	if len(azNames) < 2 {
		t.Fatalf("need at least 2 available availability zones in %s, found %d", region, len(azNames))
	}

	vpcOut, err := ec2Conn.CreateVpc(ctx, &ec2.CreateVpcInput{
		CidrBlock: aws.String("10.0.0.0/16"),
		TagSpecifications: []ec2types.TagSpecification{
			{
				ResourceType: ec2types.ResourceTypeVpc,
				Tags: []ec2types.Tag{
					{
						Key:   aws.String("Name"),
						Value: aws.String(rName),
					},
				},
			},
		},
	}, ec2RegionOpt)
	if err != nil {
		t.Fatalf("creating VPC in %s: %s", region, err)
	}
	vpcID := aws.ToString(vpcOut.Vpc.VpcId)
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Minute)
		defer cancel()

		_, err := tfresource.RetryWhen(cleanupCtx, 5*time.Minute, func(ctx context.Context) (*ec2.DeleteVpcOutput, error) {
			return ec2Conn.DeleteVpc(ctx, &ec2.DeleteVpcInput{
				VpcId: aws.String(vpcID),
			}, ec2RegionOpt)
		}, func(err error) (bool, error) {
			return tfawserr.ErrCodeEquals(err, "DependencyViolation"), err
		})
		if err != nil && !tfawserr.ErrCodeEquals(err, "InvalidVpcID.NotFound") {
			t.Errorf("cleaning up VPC %s: %s", vpcID, err)
		}
	})

	subnetIDs := make([]string, 0, 2)
	for i, azName := range azNames {
		subnetOut, err := ec2Conn.CreateSubnet(ctx, &ec2.CreateSubnetInput{
			AvailabilityZone: aws.String(azName),
			CidrBlock:        aws.String(fmt.Sprintf("10.0.%d.0/24", i)),
			VpcId:            aws.String(vpcID),
			TagSpecifications: []ec2types.TagSpecification{
				{
					ResourceType: ec2types.ResourceTypeSubnet,
					Tags: []ec2types.Tag{
						{
							Key:   aws.String("Name"),
							Value: aws.String(rName),
						},
					},
				},
			},
		}, ec2RegionOpt)
		if err != nil {
			t.Fatalf("creating subnet %d in %s: %s", i, region, err)
		}
		subnetID := aws.ToString(subnetOut.Subnet.SubnetId)
		subnetIDs = append(subnetIDs, subnetID)
		t.Cleanup(func() {
			cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Minute)
			defer cancel()

			_, err := tfresource.RetryWhen(cleanupCtx, 5*time.Minute, func(ctx context.Context) (*ec2.DeleteSubnetOutput, error) {
				return ec2Conn.DeleteSubnet(ctx, &ec2.DeleteSubnetInput{
					SubnetId: aws.String(subnetID),
				}, ec2RegionOpt)
			}, func(err error) (bool, error) {
				return tfawserr.ErrCodeEquals(err, "DependencyViolation"), err
			})
			if err != nil && !tfawserr.ErrCodeEquals(err, "InvalidSubnetID.NotFound") {
				t.Errorf("cleaning up subnet %s: %s", subnetID, err)
			}
		})
	}

	assumeRolePolicy := fmt.Sprintf(`{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Principal": {
        "Service": "ecs.%s"
      },
      "Action": "sts:AssumeRole"
    }
  ]
}`, acctest.PartitionDNSSuffix())
	roleOut, err := iamConn.CreateRole(ctx, &iam.CreateRoleInput{
		AssumeRolePolicyDocument: aws.String(assumeRolePolicy),
		RoleName:                 aws.String(rName),
	})
	if err != nil {
		t.Fatalf("creating IAM role %s: %s", rName, err)
	}
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Minute)
		defer cancel()

		_, err := iamConn.DeleteRole(cleanupCtx, &iam.DeleteRoleInput{
			RoleName: aws.String(rName),
		})
		if err != nil && !errs.IsA[*iamtypes.NoSuchEntityException](err) {
			t.Errorf("cleaning up IAM role %s: %s", rName, err)
		}
	})

	policyARN := fmt.Sprintf("arn:%s:iam::aws:policy/AmazonECSInfrastructureRoleForGatewayHostSharedALB", acctest.Partition())
	if _, err := iamConn.AttachRolePolicy(ctx, &iam.AttachRolePolicyInput{
		PolicyArn: aws.String(policyARN),
		RoleName:  aws.String(rName),
	}); err != nil {
		t.Fatalf("attaching policy to IAM role %s: %s", rName, err)
	}
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Minute)
		defer cancel()

		_, err := iamConn.DetachRolePolicy(cleanupCtx, &iam.DetachRolePolicyInput{
			PolicyArn: aws.String(policyARN),
			RoleName:  aws.String(rName),
		})
		if err != nil && !errs.IsA[*iamtypes.NoSuchEntityException](err) {
			t.Errorf("detaching policy from IAM role %s: %s", rName, err)
		}
	})

	createInput := ecs.CreateGatewayInput{
		ClientToken:           aws.String(create.UniqueId(ctx)),
		DeletionProtection:    aws.Bool(false),
		InfrastructureRoleArn: roleOut.Role.Arn,
		Name:                  aws.String(rName),
		Configuration: &awstypes.GatewayConfigurationMemberHostSharedAlb{
			Value: awstypes.HostSharedAlbConfiguration{
				NetworkConfiguration: &awstypes.GatewayElbNetworkConfiguration{
					Subnets: subnetIDs,
				},
			},
		},
	}

	gatewayOut, err := tfresource.RetryWhen(ctx, 2*time.Minute, func(ctx context.Context) (*ecs.CreateGatewayOutput, error) {
		return ecsConn.CreateGateway(ctx, &createInput, ecsRegionOpt)
	}, func(err error) (bool, error) {
		if errs.IsAErrorMessageContains[*awstypes.AccessDeniedException](err, "Could not assume the infrastructure role") ||
			errs.IsAErrorMessageContains[*awstypes.AccessDeniedException](err, "AWS was not able to validate the provided access credentials") ||
			errs.IsAErrorMessageContains[*awstypes.InvalidParameterException](err, "could not be assumed") ||
			errs.IsAErrorMessageContains[*awstypes.ClientException](err, "/ECSGateway is not authorized to perform") {
			return true, err
		}
		return false, err
	})
	if err != nil {
		t.Fatalf("creating ECS gateway %s in %s: %s", rName, region, err)
	}

	gatewayARN := aws.ToString(gatewayOut.GatewayArn)
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Minute)
		defer cancel()

		_, err := ecsConn.DeleteGateway(cleanupCtx, &ecs.DeleteGatewayInput{
			Gateway: aws.String(gatewayARN),
		}, ecsRegionOpt)
		if err != nil && !testAccIsGatewayNotFoundError(err) {
			t.Errorf("cleaning up ECS gateway %s: %s", gatewayARN, err)
			return
		}

		stateConf := &retry.StateChangeConf{
			Pending: enum.Slice(
				awstypes.GatewayStatusActive,
				awstypes.GatewayStatusUpdateInProgress,
				awstypes.GatewayStatusUpdateComplete,
				awstypes.GatewayStatusUpdateFailed,
			),
			Target:  []string{},
			Refresh: testAccStatusGateway(ecsConn, gatewayARN, ecsRegionOpt),
			Timeout: 5 * time.Minute,
		}
		if _, err := stateConf.WaitForStateContext(cleanupCtx); err != nil {
			t.Errorf("waiting for ECS gateway %s deletion: %s", gatewayARN, err)
		}
	})

	stateConf := &retry.StateChangeConf{
		Pending:                   enum.Slice(awstypes.GatewayStatusUpdateInProgress),
		Target:                    enum.Slice(awstypes.GatewayStatusActive, awstypes.GatewayStatusUpdateComplete),
		Refresh:                   testAccStatusGateway(ecsConn, gatewayARN, ecsRegionOpt),
		Timeout:                   5 * time.Minute,
		ContinuousTargetOccurence: 2,
	}
	if _, err := stateConf.WaitForStateContext(ctx); err != nil {
		t.Fatalf("waiting for ECS gateway %s to become active: %s", gatewayARN, err)
	}

	return gatewayARN
}

func testAccIsGatewayNotFoundError(err error) bool {
	return errs.IsA[*awstypes.GatewayNotFoundException](err) ||
		errs.IsAErrorMessageContains[*awstypes.ClientException](err, "No gateway found")
}

func testAccStatusGateway(conn *ecs.Client, arn string, optFns ...func(*ecs.Options)) retry.StateRefreshFunc {
	return func(ctx context.Context) (any, string, error) {
		output, err := conn.DescribeGateway(ctx, &ecs.DescribeGatewayInput{
			Gateway: aws.String(arn),
		}, optFns...)
		if testAccIsGatewayNotFoundError(err) {
			return nil, "", nil
		}
		if err != nil {
			return nil, "", err
		}
		if output == nil || output.Gateway == nil || output.Gateway.Status == awstypes.GatewayStatusDeleted {
			return nil, "", nil
		}

		return output.Gateway, string(output.Gateway.Status), nil
	}
}

func testAccCheckGatewayClusterAssociationDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).ECSClient(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_ecs_gateway_cluster_association" {
				continue
			}

			gatewayARN, clusterARN := rs.Primary.Attributes["gateway_arn"], rs.Primary.Attributes["cluster_arn"]
			_, err := tfecs.FindGatewayClusterAssociationByTwoPartKey(ctx, conn, gatewayARN, clusterARN)
			if retry.NotFound(err) {
				continue
			}
			if err != nil {
				return err
			}

			return fmt.Errorf("ECS Gateway Cluster Association %s,%s still exists", gatewayARN, clusterARN)
		}

		return nil
	}
}

func testAccCheckGatewayClusterAssociationExists(ctx context.Context, t *testing.T, n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).ECSClient(ctx)

		_, err := tfecs.FindGatewayClusterAssociationByTwoPartKey(ctx, conn, rs.Primary.Attributes["gateway_arn"], rs.Primary.Attributes["cluster_arn"])

		return err
	}
}

func testAccGatewayClusterAssociationConfig_basic(rName string) string {
	return fmt.Sprintf(`
variable "gateway_arn" {
  type = string
}

resource "aws_ecs_cluster" "test" {
  name = %[1]q
}

resource "aws_ecs_gateway_cluster_association" "test" {
  gateway_arn = var.gateway_arn
  cluster_arn = aws_ecs_cluster.test.arn
}
`, rName)
}

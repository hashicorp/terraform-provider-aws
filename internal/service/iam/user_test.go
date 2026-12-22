// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package iam_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/iam"
	awstypes "github.com/aws/aws-sdk-go-v2/service/iam/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfiam "github.com/hashicorp/terraform-provider-aws/internal/service/iam"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
	"github.com/pquerna/otp/totp"
)

func TestAccIAMUser_basic(t *testing.T) {
	ctx := acctest.Context(t)
	var conf awstypes.User

	name1 := fmt.Sprintf("test-user-%d", acctest.RandInt(t))
	resourceName := "aws_iam_user.user"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.IAMServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckUserDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccUserConfig_basic(name1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckUserExists(ctx, t, resourceName, &conf),
					acctest.CheckResourceAttrGlobalARNFormat(ctx, resourceName, names.AttrARN, "iam", "user{path}{name}"),
					resource.TestCheckResourceAttr(resourceName, names.AttrForceDestroy, acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, names.AttrName, name1),
					resource.TestCheckResourceAttr(resourceName, names.AttrPath, "/"),
					resource.TestCheckResourceAttr(resourceName, "permissions_boundary", ""),
					resource.TestCheckResourceAttrSet(resourceName, "unique_id"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					names.AttrForceDestroy,
				},
			},
		},
	})
}

func TestAccIAMUser_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	var user awstypes.User

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_iam_user.user"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.IAMServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckUserDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccUserConfig_basic(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckUserExists(ctx, t, resourceName, &user),
					acctest.CheckSDKResourceDisappears(ctx, t, tfiam.ResourceUser(), resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestAccIAMUser_ForceDestroy_accessKey(t *testing.T) {
	ctx := acctest.Context(t)
	var user awstypes.User

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_iam_user.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.IAMServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckUserDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccUserConfig_forceDestroy(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckUserExists(ctx, t, resourceName, &user),
					testAccCheckUserCreatesAccessKey(ctx, t, &user),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					names.AttrForceDestroy},
			},
		},
	})
}

func TestAccIAMUser_ForceDestroy_loginProfile(t *testing.T) {
	ctx := acctest.Context(t)
	var user awstypes.User

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_iam_user.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.IAMServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckUserDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccUserConfig_forceDestroy(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckUserExists(ctx, t, resourceName, &user),
					testAccCheckUserCreatesLoginProfile(ctx, t, &user),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					names.AttrForceDestroy},
			},
		},
	})
}

func TestAccIAMUser_ForceDestroy_mfaDevice(t *testing.T) {
	ctx := acctest.Context(t)
	var user awstypes.User

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_iam_user.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.IAMServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckUserDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccUserConfig_forceDestroy(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckUserExists(ctx, t, resourceName, &user),
					testAccCheckUserCreatesMFADevice(ctx, t, &user),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					names.AttrForceDestroy},
			},
		},
	})
}

func TestAccIAMUser_ForceDestroy_sshKey(t *testing.T) {
	ctx := acctest.Context(t)
	var user awstypes.User

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_iam_user.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.IAMServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckUserDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccUserConfig_forceDestroy(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckUserExists(ctx, t, resourceName, &user),
					testAccCheckUserUploadsSSHKey(ctx, t, &user),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy},
			},
		},
	})
}

func TestAccIAMUser_ForceDestroy_serviceSpecificCred(t *testing.T) {
	ctx := acctest.Context(t)
	var user awstypes.User

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_iam_user.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.IAMServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckUserDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccUserConfig_forceDestroy(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckUserExists(ctx, t, resourceName, &user),
					testAccCheckUserServiceSpecificCredential(ctx, t, &user),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy},
			},
		},
	})
}

func TestAccIAMUser_ForceDestroy_signingCertificate(t *testing.T) {
	ctx := acctest.Context(t)
	var user awstypes.User

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_iam_user.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.IAMServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckUserDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccUserConfig_forceDestroy(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckUserExists(ctx, t, resourceName, &user),
					testAccCheckUserUploadSigningCertificate(ctx, t, &user),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					names.AttrForceDestroy},
			},
		},
	})
}

func TestAccIAMUser_ForceDestroy_policyAttached(t *testing.T) {
	ctx := acctest.Context(t)
	var user awstypes.User

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_iam_user.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.IAMServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckUserDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccUserConfig_forceDestroy(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckUserExists(ctx, t, resourceName, &user),
					testAccCheckUserAttachPolicy(ctx, t, &user), // externally attach a policy
				),
			},
		},
	})
}

func TestAccIAMUser_ForceDestroy_policyInline(t *testing.T) {
	ctx := acctest.Context(t)
	var user awstypes.User

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_iam_user.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.IAMServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckUserDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccUserConfig_forceDestroy(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckUserExists(ctx, t, resourceName, &user),
					testAccCheckUserInlinePolicy(ctx, t, &user), // externally put an inline policy
				),
			},
		},
	})
}

func TestAccIAMUser_ForceDestroy_policyInlineAttached(t *testing.T) {
	ctx := acctest.Context(t)
	var user awstypes.User

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_iam_user.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.IAMServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckUserDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccUserConfig_forceDestroy(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckUserExists(ctx, t, resourceName, &user),
					testAccCheckUserInlinePolicy(ctx, t, &user), // externally put an inline policy
					testAccCheckUserAttachPolicy(ctx, t, &user), // externally attach a policy
				),
			},
		},
	})
}

func TestAccIAMUser_nameChange(t *testing.T) {
	ctx := acctest.Context(t)
	var conf awstypes.User

	name1 := fmt.Sprintf("test-user-%d", acctest.RandInt(t))
	name2 := fmt.Sprintf("test-user-%d", acctest.RandInt(t))
	resourceName := "aws_iam_user.user"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.IAMServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckUserDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccUserConfig_basic(name1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckUserExists(ctx, t, resourceName, &conf),
					acctest.CheckResourceAttrGlobalARNFormat(ctx, resourceName, names.AttrARN, "iam", "user{path}{name}"),
					resource.TestCheckResourceAttr(resourceName, names.AttrName, name1),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					names.AttrForceDestroy,
				},
			},
			{
				Config: testAccUserConfig_basic(name2),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckUserExists(ctx, t, resourceName, &conf),
					acctest.CheckResourceAttrGlobalARNFormat(ctx, resourceName, names.AttrARN, "iam", "user{path}{name}"),
					resource.TestCheckResourceAttr(resourceName, names.AttrName, name2),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
						plancheck.ExpectUnknownValue(resourceName, tfjsonpath.New(names.AttrARN)),
					},
				},
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					names.AttrForceDestroy,
				},
			},
		},
	})
}

func TestAccIAMUser_pathChange(t *testing.T) {
	ctx := acctest.Context(t)
	var conf awstypes.User

	name := fmt.Sprintf("test-user-%d", acctest.RandInt(t))
	path1 := "/"
	path2 := "/updated/"
	resourceName := "aws_iam_user.user"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.IAMServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckUserDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccUserConfig_path(name, path1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckUserExists(ctx, t, resourceName, &conf),
					acctest.CheckResourceAttrGlobalARNFormat(ctx, resourceName, names.AttrARN, "iam", "user{path}{name}"),
					resource.TestCheckResourceAttr(resourceName, names.AttrPath, path1),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					names.AttrForceDestroy,
				},
			},
			{
				Config: testAccUserConfig_path(name, path2),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckUserExists(ctx, t, resourceName, &conf),
					acctest.CheckResourceAttrGlobalARNFormat(ctx, resourceName, names.AttrARN, "iam", "user{path}{name}"),
					resource.TestCheckResourceAttr(resourceName, names.AttrPath, path2),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
						plancheck.ExpectUnknownValue(resourceName, tfjsonpath.New(names.AttrARN)),
					},
				},
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					names.AttrForceDestroy,
				},
			},
		},
	})
}

// Values derived from the user's ARN must be planned as unknown when the user is renamed.
// Otherwise, a resource created in the same apply fails with "Provider produced inconsistent final plan".
func TestAccIAMUser_nameChangeARNReference(t *testing.T) {
	ctx := acctest.Context(t)
	var conf awstypes.User

	rName1 := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	rName2 := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_iam_user.user"
	policyResourceName := "aws_iam_policy.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.IAMServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckUserDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccUserConfig_basic(rName1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckUserExists(ctx, t, resourceName, &conf),
				),
			},
			{
				Config: testAccUserConfig_arnReference(rName2),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckUserExists(ctx, t, resourceName, &conf),
					resource.TestCheckResourceAttrPair(policyResourceName, names.AttrDescription, resourceName, names.AttrARN),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
						plancheck.ExpectResourceAction(policyResourceName, plancheck.ResourceActionCreate),
					},
				},
			},
		},
	})
}

func TestAccIAMUser_permissionsBoundary(t *testing.T) {
	ctx := acctest.Context(t)
	var user awstypes.User

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_iam_user.user"

	permissionsBoundary1 := fmt.Sprintf("arn:%s:iam::aws:policy/AdministratorAccess", acctest.Partition())
	permissionsBoundary2 := fmt.Sprintf("arn:%s:iam::aws:policy/ReadOnlyAccess", acctest.Partition())

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.IAMServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckUserDestroy(ctx, t),
		Steps: []resource.TestStep{
			// Test creation
			{
				Config: testAccUserConfig_permissionsBoundary(rName, permissionsBoundary1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckUserExists(ctx, t, resourceName, &user),
					resource.TestCheckResourceAttr(resourceName, "permissions_boundary", permissionsBoundary1),
					testAccCheckUserPermissionsBoundary(&user, permissionsBoundary1),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					names.AttrForceDestroy},
			},
			// Test update
			{
				Config: testAccUserConfig_permissionsBoundary(rName, permissionsBoundary2),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckUserExists(ctx, t, resourceName, &user),
					resource.TestCheckResourceAttr(resourceName, "permissions_boundary", permissionsBoundary2),
					testAccCheckUserPermissionsBoundary(&user, permissionsBoundary2),
				),
			},
			// Test import
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy},
			},
			// Test removal
			{
				Config: testAccUserConfig_basic(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckUserExists(ctx, t, resourceName, &user),
					resource.TestCheckResourceAttr(resourceName, "permissions_boundary", ""),
					testAccCheckUserPermissionsBoundary(&user, ""),
				),
			},
			// Test addition
			{
				Config: testAccUserConfig_permissionsBoundary(rName, permissionsBoundary1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckUserExists(ctx, t, resourceName, &user),
					resource.TestCheckResourceAttr(resourceName, "permissions_boundary", permissionsBoundary1),
					testAccCheckUserPermissionsBoundary(&user, permissionsBoundary1),
				),
			},
			// Test drift detection
			{
				PreConfig: func() {
					// delete the boundary manually
					conn := acctest.ProviderMeta(ctx, t).IAMClient(ctx)
					input := &iam.DeleteUserPermissionsBoundaryInput{
						UserName: user.UserName,
					}
					_, err := conn.DeleteUserPermissionsBoundary(ctx, input)
					if err != nil {
						t.Fatalf("Failed to delete permission_boundary from user (%s): %s", aws.ToString(user.UserName), err)
					}
				},
				Config: testAccUserConfig_permissionsBoundary(rName, permissionsBoundary1),
				// check the boundary was restored
				Check: resource.ComposeTestCheckFunc(
					testAccCheckUserExists(ctx, t, resourceName, &user),
					resource.TestCheckResourceAttr(resourceName, "permissions_boundary", permissionsBoundary1),
					testAccCheckUserPermissionsBoundary(&user, permissionsBoundary1),
				),
			},
			// Test empty value
			{
				Config: testAccUserConfig_permissionsBoundary(rName, ""),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckUserExists(ctx, t, resourceName, &user),
					resource.TestCheckResourceAttr(resourceName, "permissions_boundary", ""),
					testAccCheckUserPermissionsBoundary(&user, ""),
				),
			},
		},
	})
}

// Verify behavior when name and tags are updated simultaneously
func TestAccIAMUser_nameAndTags(t *testing.T) {
	ctx := acctest.Context(t)
	var u awstypes.User

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	rNameUpdated := rName + "-updated"
	resourceName := "aws_iam_user.user"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.IAMServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckUserDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccUserConfig_nameAndTags(rName, acctest.CtKey1, acctest.CtValue1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckUserExists(ctx, t, "aws_iam_user.user", &u),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrName), knownvalue.StringExact(rName)),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrTags), knownvalue.MapExact(map[string]knownvalue.Check{
							acctest.CtKey1: knownvalue.StringExact(acctest.CtValue1),
						})),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrName), knownvalue.StringExact(rName)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrTags), knownvalue.MapExact(map[string]knownvalue.Check{
						acctest.CtKey1: knownvalue.StringExact(acctest.CtValue1),
					})),
				},
			},
			{
				Config: testAccUserConfig_nameAndTags(rNameUpdated, acctest.CtKey1, acctest.CtValue1Updated),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckUserExists(ctx, t, "aws_iam_user.user", &u),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrName), knownvalue.StringExact(rNameUpdated)),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrTags), knownvalue.MapExact(map[string]knownvalue.Check{
							acctest.CtKey1: knownvalue.StringExact(acctest.CtValue1Updated),
						})),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrName), knownvalue.StringExact(rNameUpdated)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrTags), knownvalue.MapExact(map[string]knownvalue.Check{
						acctest.CtKey1: knownvalue.StringExact(acctest.CtValue1Updated),
					})),
				},
			},
		},
	})
}

func testAccCheckUserDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).IAMClient(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_iam_user" {
				continue
			}

			_, err := tfiam.FindUserByName(ctx, conn, rs.Primary.ID)

			if retry.NotFound(err) {
				continue
			}

			if err != nil {
				return err
			}

			return fmt.Errorf("IAM User %s still exists", rs.Primary.ID)
		}

		return nil
	}
}

func testAccCheckUserExists(ctx context.Context, t *testing.T, n string, v *awstypes.User) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		if rs.Primary.ID == "" {
			return fmt.Errorf("No IAM User ID is set")
		}

		conn := acctest.ProviderMeta(ctx, t).IAMClient(ctx)

		output, err := tfiam.FindUserByName(ctx, conn, rs.Primary.ID)

		if err != nil {
			return err
		}

		*v = *output

		return nil
	}
}

func testAccCheckUserPermissionsBoundary(user *awstypes.User, expectedPermissionsBoundaryArn string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		actualPermissionsBoundaryArn := ""

		if user.PermissionsBoundary != nil {
			actualPermissionsBoundaryArn = *user.PermissionsBoundary.PermissionsBoundaryArn
		}

		if actualPermissionsBoundaryArn != expectedPermissionsBoundaryArn {
			return fmt.Errorf("PermissionsBoundary: '%q', expected '%q'.", actualPermissionsBoundaryArn, expectedPermissionsBoundaryArn)
		}

		return nil
	}
}

func testAccCheckUserCreatesAccessKey(ctx context.Context, t *testing.T, user *awstypes.User) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).IAMClient(ctx)

		input := &iam.CreateAccessKeyInput{
			UserName: user.UserName,
		}

		if _, err := conn.CreateAccessKey(ctx, input); err != nil {
			return fmt.Errorf("error creating IAM User (%s) Access Key: %w", aws.ToString(user.UserName), err)
		}

		return nil
	}
}

func testAccCheckUserCreatesLoginProfile(ctx context.Context, t *testing.T, user *awstypes.User) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).IAMClient(ctx)
		password, err := tfiam.GeneratePassword(32)
		if err != nil {
			return err
		}
		input := &iam.CreateLoginProfileInput{
			Password: aws.String(password),
			UserName: user.UserName,
		}

		if _, err := conn.CreateLoginProfile(ctx, input); err != nil {
			return fmt.Errorf("error creating IAM User (%s) Login Profile: %w", aws.ToString(user.UserName), err)
		}

		return nil
	}
}

func testAccCheckUserCreatesMFADevice(ctx context.Context, t *testing.T, user *awstypes.User) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).IAMClient(ctx)

		createVirtualMFADeviceInput := &iam.CreateVirtualMFADeviceInput{
			Path:                 user.Path,
			VirtualMFADeviceName: user.UserName,
		}

		createVirtualMFADeviceOutput, err := conn.CreateVirtualMFADevice(ctx, createVirtualMFADeviceInput)
		if err != nil {
			return fmt.Errorf("error creating IAM User (%s) Virtual MFA Device: %w", aws.ToString(user.UserName), err)
		}

		secret := string(createVirtualMFADeviceOutput.VirtualMFADevice.Base32StringSeed)
		authenticationCode1, err := totp.GenerateCode(secret, time.Now().Add(-30*time.Second))
		if err != nil {
			return fmt.Errorf("error generating Virtual MFA Device authentication code 1: %w", err)
		}
		authenticationCode2, err := totp.GenerateCode(secret, time.Now())
		if err != nil {
			return fmt.Errorf("error generating Virtual MFA Device authentication code 2: %w", err)
		}

		enableVirtualMFADeviceInput := &iam.EnableMFADeviceInput{
			AuthenticationCode1: aws.String(authenticationCode1),
			AuthenticationCode2: aws.String(authenticationCode2),
			SerialNumber:        createVirtualMFADeviceOutput.VirtualMFADevice.SerialNumber,
			UserName:            user.UserName,
		}

		if _, err := conn.EnableMFADevice(ctx, enableVirtualMFADeviceInput); err != nil {
			return fmt.Errorf("error enabling IAM User (%s) Virtual MFA Device: %w", aws.ToString(user.UserName), err)
		}

		return nil
	}
}

// Creates an IAM User SSH Key outside of Terraform to verify that it is deleted when `force_destroy` is set
func testAccCheckUserUploadsSSHKey(ctx context.Context, t *testing.T, user *awstypes.User) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		publicKey, _, err := RandSSHKeyPairSize(2048, acctest.DefaultEmailAddress)
		if err != nil {
			return fmt.Errorf("error generating random SSH key: %w", err)
		}

		conn := acctest.ProviderMeta(ctx, t).IAMClient(ctx)

		input := &iam.UploadSSHPublicKeyInput{
			UserName:         user.UserName,
			SSHPublicKeyBody: aws.String(publicKey),
		}

		_, err = conn.UploadSSHPublicKey(ctx, input)
		if err != nil {
			return fmt.Errorf("error uploading IAM User (%s) SSH key: %w", aws.ToString(user.UserName), err)
		}

		return nil
	}
}

// Creates an IAM User Service Specific Credential outside of Terraform to verify that it is deleted when `force_destroy` is set
func testAccCheckUserServiceSpecificCredential(ctx context.Context, t *testing.T, user *awstypes.User) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).IAMClient(ctx)

		input := &iam.CreateServiceSpecificCredentialInput{
			UserName:    user.UserName,
			ServiceName: aws.String("codecommit.amazonaws.com"),
		}

		_, err := conn.CreateServiceSpecificCredential(ctx, input)
		if err != nil {
			return fmt.Errorf("error uploading IAM User (%s) Service Specifc Credential: %w", aws.ToString(user.UserName), err)
		}

		return nil
	}
}

func testAccCheckUserUploadSigningCertificate(ctx context.Context, t *testing.T, user *awstypes.User) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).IAMClient(ctx)

		key := acctest.TLSRSAPrivateKeyPEM(t, 2048)
		certificate := acctest.TLSRSAX509SelfSignedCertificatePEM(t, key, "example.com")

		input := &iam.UploadSigningCertificateInput{
			CertificateBody: aws.String(certificate),
			UserName:        user.UserName,
		}

		if _, err := conn.UploadSigningCertificate(ctx, input); err != nil {
			return fmt.Errorf("error uploading IAM User (%s) Signing Certificate : %w", aws.ToString(user.UserName), err)
		}

		return nil
	}
}

func testAccCheckUserAttachPolicy(ctx context.Context, t *testing.T, user *awstypes.User) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).IAMClient(ctx)

		doc := `{"Version":"2012-10-17","Statement":[{"Action":["iam:ChangePassword"],"Resource":"*","Effect":"Allow"}]}`

		input := &iam.CreatePolicyInput{
			PolicyDocument: aws.String(doc),
			PolicyName:     user.UserName,
		}

		output, err := conn.CreatePolicy(ctx, input)
		if err != nil {
			return fmt.Errorf("externally creating IAM Policy (%s): %w", aws.ToString(user.UserName), err)
		}

		_, err = tfresource.RetryWhenNewResourceNotFound(ctx, 2*time.Minute, func(ctx context.Context) (any, error) {
			return tfiam.FindPolicyByARN(ctx, conn, aws.ToString(output.Policy.Arn))
		}, true)
		if err != nil {
			return fmt.Errorf("waiting for external creation of IAM Policy (%s): %w", aws.ToString(user.UserName), err)
		}

		if err := tfiam.AttachPolicyToUser(ctx, conn, aws.ToString(user.UserName), aws.ToString(output.Policy.Arn)); err != nil {
			return fmt.Errorf("externally attaching IAM User (%s) to policy (%s): %w", aws.ToString(user.UserName), aws.ToString(output.Policy.Arn), err)
		}

		return nil
	}
}

func testAccCheckUserInlinePolicy(ctx context.Context, t *testing.T, user *awstypes.User) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).IAMClient(ctx)

		doc := `{"Version":"2012-10-17","Statement":{"Effect":"Allow","Action":["ec2:DescribeElasticGpus","ec2:DescribeFastSnapshotRestores","ec2:DescribeScheduledInstances","ec2:DescribeScheduledInstanceAvailability"],"Resource":"*"}}`

		input := &iam.PutUserPolicyInput{
			PolicyDocument: aws.String(doc),
			PolicyName:     user.UserName,
			UserName:       user.UserName,
		}

		_, err := conn.PutUserPolicy(ctx, input)
		if err != nil {
			return fmt.Errorf("externally putting IAM User (%s) policy: %w", aws.ToString(user.UserName), err)
		}

		_, err = tfresource.RetryWhenNotFound(ctx, 2*time.Minute, func(ctx context.Context) (any, error) {
			return tfiam.FindUserPolicyByTwoPartKey(ctx, conn, aws.ToString(user.UserName), aws.ToString(user.UserName))
		})
		if err != nil {
			return fmt.Errorf("waiting for external creation of inline IAM User Policy (%s): %w", aws.ToString(user.UserName), err)
		}

		return nil
	}
}

func testAccUserConfig_basic(rName string) string {
	return fmt.Sprintf(`
resource "aws_iam_user" "user" {
  name = %[1]q
}
`, rName)
}

func testAccUserConfig_arnReference(rName string) string {
	return acctest.ConfigCompose(testAccUserConfig_basic(rName), fmt.Sprintf(`
resource "aws_iam_policy" "test" {
  name        = %[1]q
  description = aws_iam_user.user.arn

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Action   = "iam:GetUser"
      Effect   = "Allow"
      Resource = aws_iam_user.user.arn
    }]
  })
}
`, rName))
}

func testAccUserConfig_path(rName, path string) string {
	return fmt.Sprintf(`
resource "aws_iam_user" "user" {
  name = %[1]q
  path = %[2]q
}
`, rName, path)
}

func testAccUserConfig_permissionsBoundary(rName, permissionsBoundary string) string {
	return fmt.Sprintf(`
resource "aws_iam_user" "user" {
  name                 = %[1]q
  permissions_boundary = %[2]q
}
`, rName, permissionsBoundary)
}

func testAccUserConfig_forceDestroy(rName string) string {
	return fmt.Sprintf(`
resource "aws_iam_user" "test" {
  force_destroy = true
  name          = %[1]q
}
`, rName)
}

func testAccUserConfig_nameAndTags(rName, key1, value1 string) string {
	return fmt.Sprintf(`
resource "aws_iam_user" "user" {
  name = %[1]q

  tags = {
    %[2]s = %[3]q
  }
}
`, rName, key1, value1)
}

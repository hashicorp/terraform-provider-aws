// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package redshift_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/YakDriver/regexache"
	"github.com/aws/aws-sdk-go-v2/aws"
	awstypes "github.com/aws/aws-sdk-go-v2/service/redshift/types"
	"github.com/aws/aws-sdk-go-v2/service/ssoadmin"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	tfknownvalue "github.com/hashicorp/terraform-provider-aws/internal/acctest/knownvalue"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/fwdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfredshift "github.com/hashicorp/terraform-provider-aws/internal/service/redshift"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccRedshiftIDCApplication_basic(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_redshift_idc_application.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); acctest.PreCheckSSOAdminInstances(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.RedshiftServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckIDCApplicationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccIdcApplicationConfig_basic(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIDCApplicationExists(ctx, t, resourceName),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("application_type"), tfknownvalue.StringExact(awstypes.ApplicationTypeNone)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("authorized_token_issuer"), knownvalue.ListSizeExact(0)),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New(names.AttrIAMRoleARN), "aws_iam_role.test", tfjsonpath.New(names.AttrARN), compare.ValuesSame()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("idc_display_name"), knownvalue.StringExact(rName)),
					statecheck.CompareValueCollection("data.aws_ssoadmin_instances.test", []tfjsonpath.Path{tfjsonpath.New(names.AttrARNs)}, resourceName, tfjsonpath.New("idc_instance_arn"), compare.ValuesSame()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("idc_managed_application_arn"), tfknownvalue.GlobalARNRegexp("sso", regexache.MustCompile(`application/ssoins-[0-9a-z]{16}/apl-[0-9a-z]{16}`))),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("identity_namespace"), tfknownvalue.StringNotEmpty()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("redshift_idc_application_arn"), tfknownvalue.RegionalARNRegexp("redshift", regexache.MustCompile(`redshiftidcapplication:[0-9a-f-]+`))),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("redshift_idc_application_name"), knownvalue.StringExact(rName)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("service_integration"), knownvalue.SetSizeExact(0)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrTags), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrTagsAll), knownvalue.MapSizeExact(0)),
				},
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "redshift_idc_application_arn"),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "redshift_idc_application_arn",
			},
		},
	})
}

func TestAccRedshiftIDCApplication_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_redshift_idc_application.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); acctest.PreCheckSSOAdminInstances(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.RedshiftServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckIDCApplicationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccIdcApplicationConfig_basic(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIDCApplicationExists(ctx, t, resourceName),
					acctest.CheckFrameworkResourceDisappearsWithStateFunc(ctx, t, tfredshift.ResourceIdcApplication, resourceName, IDCApplicationDisappearsStateFunc),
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

func TestAccRedshiftIDCApplication_IdentityNamespace(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_redshift_idc_application.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	namespace1 := rName + "-1"
	namespace2 := rName + "-2"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); acctest.PreCheckSSOAdminInstances(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.RedshiftServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckIDCApplicationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccIdcApplicationConfig_identityNamespace(rName, namespace1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIDCApplicationExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "identity_namespace", namespace1),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "redshift_idc_application_arn"),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "redshift_idc_application_arn",
			},
			{
				Config: testAccIdcApplicationConfig_identityNamespace(rName, namespace2),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIDCApplicationExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "identity_namespace", namespace2),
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

func TestAccRedshiftIDCApplication_IDCDisplayName(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_redshift_idc_application.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); acctest.PreCheckSSOAdminInstances(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.RedshiftServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckIDCApplicationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccIdcApplicationConfig_displayName(rName, rName+"-1"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIDCApplicationExists(ctx, t, resourceName),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("idc_display_name"), knownvalue.StringExact(rName+"-1")),
				},
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "redshift_idc_application_arn"),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "redshift_idc_application_arn",
			},
			{
				Config: testAccIdcApplicationConfig_displayName(rName, rName+"-2"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIDCApplicationExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("idc_display_name"), knownvalue.StringExact(rName+"-2")),
				},
			},
		},
	})
}

func TestAccRedshiftIDCApplication_IAMRoleARN(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_redshift_idc_application.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); acctest.PreCheckSSOAdminInstances(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.RedshiftServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckIDCApplicationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccIdcApplicationConfig_iamRoleARN(rName, "test"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIDCApplicationExists(ctx, t, resourceName),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New(names.AttrIAMRoleARN), "aws_iam_role.test", tfjsonpath.New(names.AttrARN), compare.ValuesSame()),
				},
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "redshift_idc_application_arn"),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "redshift_idc_application_arn",
			},
			{
				Config: testAccIdcApplicationConfig_iamRoleARN(rName, "updated"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIDCApplicationExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New(names.AttrIAMRoleARN), "aws_iam_role.updated", tfjsonpath.New(names.AttrARN), compare.ValuesSame()),
				},
			},
		},
	})
}

func TestAccRedshiftIDCApplication_Name(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_redshift_idc_application.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); acctest.PreCheckSSOAdminInstances(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.RedshiftServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckIDCApplicationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccIdcApplicationConfig_name(rName, rName+"-1"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIDCApplicationExists(ctx, t, resourceName),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("redshift_idc_application_name"), knownvalue.StringExact(rName+"-1")),
				},
			},
			{
				Config: testAccIdcApplicationConfig_name(rName, rName+"-2"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIDCApplicationExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionReplace),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("redshift_idc_application_name"), knownvalue.StringExact(rName+"-2")),
				},
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "redshift_idc_application_arn"),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "redshift_idc_application_arn",
			},
		},
	})
}

func TestAccRedshiftIDCApplication_ApplicationType_none(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_redshift_idc_application.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); acctest.PreCheckSSOAdminInstances(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.RedshiftServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckIDCApplicationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccIdcApplicationConfig_applicationType(rName, awstypes.ApplicationTypeNone),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIDCApplicationExists(ctx, t, resourceName),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("application_type"), tfknownvalue.StringExact(awstypes.ApplicationTypeNone)),
				},
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "redshift_idc_application_arn"),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "redshift_idc_application_arn",
			},
		},
	})
}

func TestAccRedshiftIDCApplication_ApplicationType_lakehouse(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_redshift_idc_application.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.Test(ctx, t, resource.TestCase{ // nosemgrep:ci.semgrep.acctest.testcase-use-paralleltest
		PreCheck:                 func() { acctest.PreCheck(ctx, t); acctest.PreCheckSSOAdminInstances(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.RedshiftServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckIDCApplicationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccIdcApplicationConfig_applicationType(rName, awstypes.ApplicationTypeLakehouse),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIDCApplicationExists(ctx, t, resourceName),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("application_type"), tfknownvalue.StringExact(awstypes.ApplicationTypeLakehouse)),
				},
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "redshift_idc_application_arn"),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "redshift_idc_application_arn",
			},
		},
	})
}

func TestAccRedshiftIDCApplication_ApplicationType_modify(t *testing.T) {
	testCases := map[string]struct {
		initial awstypes.ApplicationType
		updated awstypes.ApplicationType
	}{
		"none-to-lakehouse": {
			initial: awstypes.ApplicationTypeNone,
			updated: awstypes.ApplicationTypeLakehouse,
		},
		"lakehouse-to-none": {
			initial: awstypes.ApplicationTypeLakehouse,
			updated: awstypes.ApplicationTypeNone,
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			ctx := acctest.Context(t)
			resourceName := "aws_redshift_idc_application.test"
			rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

			acctest.Test(ctx, t, resource.TestCase{ // nosemgrep:ci.semgrep.acctest.testcase-use-paralleltest
				PreCheck:                 func() { acctest.PreCheck(ctx, t); acctest.PreCheckSSOAdminInstances(ctx, t) },
				ErrorCheck:               acctest.ErrorCheck(t, names.RedshiftServiceID),
				ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
				CheckDestroy:             testAccCheckIDCApplicationDestroy(ctx, t),
				Steps: []resource.TestStep{
					{
						Config: testAccIdcApplicationConfig_applicationType(rName, testCase.initial),
						Check: resource.ComposeTestCheckFunc(
							testAccCheckIDCApplicationExists(ctx, t, resourceName),
						),
						ConfigStateChecks: []statecheck.StateCheck{
							statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("application_type"), tfknownvalue.StringExact(testCase.initial)),
						},
					},
					{
						Config: testAccIdcApplicationConfig_applicationType(rName, testCase.updated),
						Check: resource.ComposeTestCheckFunc(
							testAccCheckIDCApplicationExists(ctx, t, resourceName),
						),
						ConfigPlanChecks: resource.ConfigPlanChecks{
							PreApply: []plancheck.PlanCheck{
								plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionReplace),
							},
						},
						ConfigStateChecks: []statecheck.StateCheck{
							statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("application_type"), tfknownvalue.StringExact(testCase.updated)),
						},
					},
				},
			})
		})
	}
}

func TestAccRedshiftIDCApplication_AuthorizedTokenIssuer_single(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_redshift_idc_application.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	domain := acctest.RandomDomainName(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); acctest.PreCheckSSOAdminInstances(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.RedshiftServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckIDCApplicationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccIdcApplicationConfig_authorizedTokenIssuer_single(rName, domain),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIDCApplicationExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "redshift_idc_application_name", rName),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("authorized_token_issuer"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"authorized_audiences_list": knownvalue.ListExact([]knownvalue.Check{
								knownvalue.StringExact("client_id"), // nosemgrep:ci.literal-client_id-string-constant
							}),
							"trusted_token_issuer_arn": knownvalue.NotNull(),
						}),
					})),
					statecheck.CompareValuePairs(
						resourceName, tfjsonpath.New("authorized_token_issuer").AtSliceIndex(0).AtMapKey("trusted_token_issuer_arn"),
						"aws_ssoadmin_trusted_token_issuer.test", tfjsonpath.New(names.AttrARN),
						compare.ValuesSame(),
					),
				},
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "redshift_idc_application_arn"),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "redshift_idc_application_arn",
			},
		},
	})
}

func TestAccRedshiftIDCApplication_AuthorizedTokenIssuer_multiple(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_redshift_idc_application.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	domain := acctest.RandomDomainName(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); acctest.PreCheckSSOAdminInstances(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.RedshiftServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckIDCApplicationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccIdcApplicationConfig_authorizedTokenIssuer_multiple(rName, domain),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIDCApplicationExists(ctx, t, resourceName),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("authorized_token_issuer"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"authorized_audiences_list": knownvalue.ListExact([]knownvalue.Check{
								knownvalue.StringExact("client_id0"),
							}),
							"trusted_token_issuer_arn": knownvalue.NotNull(),
						}),
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"authorized_audiences_list": knownvalue.ListExact([]knownvalue.Check{
								knownvalue.StringExact("client_id1"),
							}),
							"trusted_token_issuer_arn": knownvalue.NotNull(),
						}),
					})),
					statecheck.CompareValueCollection(
						resourceName, []tfjsonpath.Path{tfjsonpath.New("authorized_token_issuer"), tfjsonpath.New("trusted_token_issuer_arn")},
						"aws_ssoadmin_trusted_token_issuer.test0", tfjsonpath.New(names.AttrARN),
						compare.ValuesSame(),
					),
					statecheck.CompareValueCollection(
						resourceName, []tfjsonpath.Path{tfjsonpath.New("authorized_token_issuer"), tfjsonpath.New("trusted_token_issuer_arn")},
						"aws_ssoadmin_trusted_token_issuer.test1", tfjsonpath.New(names.AttrARN),
						compare.ValuesSame(),
					),
				},
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "redshift_idc_application_arn"),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "redshift_idc_application_arn",
			},
		},
	})
}

func TestAccRedshiftIDCApplication_AuthorizedTokenIssuer_update(t *testing.T) {
	t.Parallel()

	type issuerConfig struct {
		audience0 string
		audience1 string
	}
	testCases := map[string]struct {
		initial issuerConfig
		updated issuerConfig
	}{
		"add-first": {
			updated: issuerConfig{audience0: "client_id0"},
		},
		"add-second": {
			initial: issuerConfig{audience0: "client_id0"},
			updated: issuerConfig{audience0: "client_id0", audience1: "client_id1"},
		},
		"change-audience": {
			initial: issuerConfig{audience0: "client_id0"},
			updated: issuerConfig{audience0: "client_id0-updated"},
		},
		"remove-one": {
			initial: issuerConfig{audience0: "client_id0", audience1: "client_id1"},
			updated: issuerConfig{audience0: "client_id0"},
		},
		"remove-all": {
			initial: issuerConfig{audience0: "client_id0"},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			ctx := acctest.Context(t)
			resourceName := "aws_redshift_idc_application.test"
			rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
			domain := acctest.RandomDomainName(t)

			acctest.ParallelTest(ctx, t, resource.TestCase{
				PreCheck:                 func() { acctest.PreCheck(ctx, t); acctest.PreCheckSSOAdminInstances(ctx, t) },
				ErrorCheck:               acctest.ErrorCheck(t, names.RedshiftServiceID),
				ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
				CheckDestroy:             testAccCheckIDCApplicationDestroy(ctx, t),
				Steps: []resource.TestStep{
					{
						Config: testAccIdcApplicationConfig_authorizedTokenIssuerUpdate(rName, domain, testCase.initial.audience0, testCase.initial.audience1),
						Check: resource.ComposeTestCheckFunc(
							testAccCheckIDCApplicationExists(ctx, t, resourceName),
						),
						ConfigStateChecks: []statecheck.StateCheck{
							statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("authorized_token_issuer"), testAccIDCApplicationIssuerValues(testCase.initial.audience0, testCase.initial.audience1)),
						},
					},
					{
						Config: testAccIdcApplicationConfig_authorizedTokenIssuerUpdate(rName, domain, testCase.updated.audience0, testCase.updated.audience1),
						Check: resource.ComposeTestCheckFunc(
							testAccCheckIDCApplicationExists(ctx, t, resourceName),
						),
						ConfigPlanChecks: resource.ConfigPlanChecks{
							PreApply: []plancheck.PlanCheck{
								plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
							},
							PostApplyPostRefresh: []plancheck.PlanCheck{
								plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
							},
						},
						ConfigStateChecks: []statecheck.StateCheck{
							statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("authorized_token_issuer"), testAccIDCApplicationIssuerValues(testCase.updated.audience0, testCase.updated.audience1)),
						},
					},
					{
						ResourceName:                         resourceName,
						ImportState:                          true,
						ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "redshift_idc_application_arn"),
						ImportStateVerify:                    true,
						ImportStateVerifyIdentifierAttribute: "redshift_idc_application_arn",
					},
				},
			})
		})
	}
}

func testAccIDCApplicationIssuerValues(audiences ...string) knownvalue.Check {
	var checks []knownvalue.Check
	for _, audience := range audiences {
		if audience == "" {
			continue
		}
		checks = append(checks, knownvalue.ObjectExact(map[string]knownvalue.Check{
			"authorized_audiences_list": knownvalue.ListExact([]knownvalue.Check{knownvalue.StringExact(audience)}),
			"trusted_token_issuer_arn":  knownvalue.NotNull(),
		}))
	}
	return knownvalue.ListExact(checks)
}

func TestAccRedshiftIDCApplication_ServiceIntegrations_lakeFormation(t *testing.T) {
	testAccIDCApplicationServiceIntegration(t, testAccIdcApplicationConfig_serviceIntegrationsLakeFormation, "lake_formation", "lake_formation_query", "lakeformation:query")
}

func TestAccRedshiftIDCApplication_ServiceIntegrations_redshift(t *testing.T) {
	testAccIDCApplicationServiceIntegration(t, testAccIdcApplicationConfig_serviceIntegrationsRedshift, "redshift", "connect", "redshift:connect")
}

func TestAccRedshiftIDCApplication_ServiceIntegrations_s3AccessGrants(t *testing.T) {
	testAccIDCApplicationServiceIntegration(t, testAccIdcApplicationConfig_serviceIntegrationsS3AccessGrants, "s3_access_grants", "read_write_access", "s3:access_grants:read_write")
}

func testAccIDCApplicationServiceIntegration(t *testing.T, config func(string, awstypes.ServiceAuthorization) string, integration, scope, accessScope string) {
	t.Parallel()

	testCases := map[string]struct {
		authorization awstypes.ServiceAuthorization
		scopes        []string
	}{
		"enabled": { // nosemgrep:ci.literal-enabled-string-constant
			authorization: awstypes.ServiceAuthorizationEnabled,
			scopes:        []string{accessScope},
		},
		"disabled": {
			authorization: awstypes.ServiceAuthorizationDisabled,
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			ctx := acctest.Context(t)
			resourceName := "aws_redshift_idc_application.test"
			rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
			integrationCheck := map[string]knownvalue.Check{
				"lake_formation":   knownvalue.ListSizeExact(0),
				"redshift":         knownvalue.ListSizeExact(0),
				"s3_access_grants": knownvalue.ListSizeExact(0),
			}
			integrationCheck[integration] = knownvalue.ListExact([]knownvalue.Check{
				knownvalue.ObjectExact(map[string]knownvalue.Check{
					scope: knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"authorization": tfknownvalue.StringExact(testCase.authorization),
						}),
					}),
				}),
			})

			steps := []resource.TestStep{
				{
					Config: config(rName, testCase.authorization),
					Check: resource.ComposeTestCheckFunc(
						testAccCheckIDCApplicationExists(ctx, t, resourceName),
						testAccCheckIDCApplicationAccessScopes(ctx, t, resourceName, testCase.scopes...),
					),
					ConfigPlanChecks: resource.ConfigPlanChecks{
						PreApply: []plancheck.PlanCheck{
							plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
						},
						PostApplyPostRefresh: []plancheck.PlanCheck{
							plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
						},
					},
					ConfigStateChecks: []statecheck.StateCheck{
						statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("application_type"), tfknownvalue.StringExact(awstypes.ApplicationTypeNone)),
						statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("redshift_idc_application_name"), knownvalue.StringExact(rName)),
						statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("service_integration"), knownvalue.SetExact([]knownvalue.Check{knownvalue.ObjectExact(integrationCheck)})),
					},
				},
			}
			importStep := resource.TestStep{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "redshift_idc_application_arn"),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "redshift_idc_application_arn",
			}
			if testCase.authorization == awstypes.ServiceAuthorizationDisabled {
				// Redshift omits disabled integrations; an empty imported set is equivalent.
				importStep.ImportStateVerifyIgnore = []string{"service_integration"}
				importStep.ImportStateCheck = acctest.ImportCheckResourceAttr("service_integration.#", "0")
			}
			steps = append(steps, importStep)

			acctest.ParallelTest(ctx, t, resource.TestCase{
				PreCheck:                 func() { acctest.PreCheck(ctx, t); acctest.PreCheckSSOAdminInstances(ctx, t) },
				ErrorCheck:               acctest.ErrorCheck(t, names.RedshiftServiceID),
				ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
				CheckDestroy:             testAccCheckIDCApplicationDestroy(ctx, t),
				Steps:                    steps,
			})
		})
	}
}

func TestAccRedshiftIDCApplication_ServiceIntegrations_multiple(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_redshift_idc_application.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); acctest.PreCheckSSOAdminInstances(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.RedshiftServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckIDCApplicationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccIdcApplicationConfig_serviceIntegrations_multiple(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckIDCApplicationExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "redshift_idc_application_name", rName),
					testAccCheckIDCApplicationAccessScopes(ctx, t, resourceName, "lakeformation:query", "redshift:connect", "s3:access_grants:read_write"),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("service_integration"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"lake_formation": knownvalue.ListExact([]knownvalue.Check{
								knownvalue.ObjectExact(map[string]knownvalue.Check{
									"lake_formation_query": knownvalue.ListExact([]knownvalue.Check{
										knownvalue.ObjectExact(map[string]knownvalue.Check{
											"authorization": tfknownvalue.StringExact(awstypes.ServiceAuthorizationEnabled),
										}),
									}),
								}),
							}),
							"redshift":         knownvalue.ListSizeExact(0),
							"s3_access_grants": knownvalue.ListSizeExact(0),
						}),
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"lake_formation": knownvalue.ListSizeExact(0),
							"redshift": knownvalue.ListExact([]knownvalue.Check{
								knownvalue.ObjectExact(map[string]knownvalue.Check{
									"connect": knownvalue.ListExact([]knownvalue.Check{
										knownvalue.ObjectExact(map[string]knownvalue.Check{
											"authorization": tfknownvalue.StringExact(awstypes.ServiceAuthorizationEnabled),
										}),
									}),
								}),
							}),
							"s3_access_grants": knownvalue.ListSizeExact(0),
						}),
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"lake_formation": knownvalue.ListSizeExact(0),
							"redshift":       knownvalue.ListSizeExact(0),
							"s3_access_grants": knownvalue.ListExact([]knownvalue.Check{
								knownvalue.ObjectExact(map[string]knownvalue.Check{
									"read_write_access": knownvalue.ListExact([]knownvalue.Check{
										knownvalue.ObjectExact(map[string]knownvalue.Check{
											"authorization": tfknownvalue.StringExact(awstypes.ServiceAuthorizationEnabled),
										}),
									}),
								}),
							}),
						}),
					})),
				},
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "redshift_idc_application_arn"),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "redshift_idc_application_arn",
			},
		},
	})
}

func TestAccRedshiftIDCApplication_ServiceIntegrations_update(t *testing.T) {
	t.Parallel()

	redshiftEnabled := knownvalue.ObjectExact(map[string]knownvalue.Check{
		"lake_formation": knownvalue.ListSizeExact(0),
		"redshift": knownvalue.ListExact([]knownvalue.Check{
			knownvalue.ObjectExact(map[string]knownvalue.Check{
				"connect": knownvalue.ListExact([]knownvalue.Check{
					knownvalue.ObjectExact(map[string]knownvalue.Check{
						"authorization": tfknownvalue.StringExact(awstypes.ServiceAuthorizationEnabled),
					}),
				}),
			}),
		}),
		"s3_access_grants": knownvalue.ListSizeExact(0),
	})
	redshiftDisabled := knownvalue.ObjectExact(map[string]knownvalue.Check{
		"lake_formation": knownvalue.ListSizeExact(0),
		"redshift": knownvalue.ListExact([]knownvalue.Check{
			knownvalue.ObjectExact(map[string]knownvalue.Check{
				"connect": knownvalue.ListExact([]knownvalue.Check{
					knownvalue.ObjectExact(map[string]knownvalue.Check{
						"authorization": tfknownvalue.StringExact(awstypes.ServiceAuthorizationDisabled),
					}),
				}),
			}),
		}),
		"s3_access_grants": knownvalue.ListSizeExact(0),
	})
	s3Enabled := knownvalue.ObjectExact(map[string]knownvalue.Check{
		"lake_formation": knownvalue.ListSizeExact(0),
		"redshift":       knownvalue.ListSizeExact(0),
		"s3_access_grants": knownvalue.ListExact([]knownvalue.Check{
			knownvalue.ObjectExact(map[string]knownvalue.Check{
				"read_write_access": knownvalue.ListExact([]knownvalue.Check{
					knownvalue.ObjectExact(map[string]knownvalue.Check{
						"authorization": tfknownvalue.StringExact(awstypes.ServiceAuthorizationEnabled),
					}),
				}),
			}),
		}),
	})
	s3Disabled := knownvalue.ObjectExact(map[string]knownvalue.Check{
		"lake_formation": knownvalue.ListSizeExact(0),
		"redshift":       knownvalue.ListSizeExact(0),
		"s3_access_grants": knownvalue.ListExact([]knownvalue.Check{
			knownvalue.ObjectExact(map[string]knownvalue.Check{
				"read_write_access": knownvalue.ListExact([]knownvalue.Check{
					knownvalue.ObjectExact(map[string]knownvalue.Check{
						"authorization": tfknownvalue.StringExact(awstypes.ServiceAuthorizationDisabled),
					}),
				}),
			}),
		}),
	})

	type integrationState struct {
		redshiftAuthorization awstypes.ServiceAuthorization
		s3Authorization       awstypes.ServiceAuthorization
		integrations          []knownvalue.Check
		scopes                []string
	}
	withRedshift := integrationState{
		redshiftAuthorization: awstypes.ServiceAuthorizationEnabled,
		integrations:          []knownvalue.Check{redshiftEnabled},
		scopes:                []string{"redshift:connect"},
	}
	withBoth := integrationState{
		redshiftAuthorization: awstypes.ServiceAuthorizationEnabled,
		s3Authorization:       awstypes.ServiceAuthorizationEnabled,
		integrations:          []knownvalue.Check{redshiftEnabled, s3Enabled},
		scopes:                []string{"redshift:connect", "s3:access_grants:read_write"},
	}
	testCases := map[string]struct {
		initial integrationState
		updated integrationState
	}{
		"add-first": {
			updated: withRedshift,
		},
		"add-second": {
			initial: withRedshift,
			updated: withBoth,
		},
		"modify-authorization": {
			initial: withBoth,
			updated: integrationState{
				redshiftAuthorization: awstypes.ServiceAuthorizationDisabled,
				s3Authorization:       awstypes.ServiceAuthorizationEnabled,
				integrations:          []knownvalue.Check{redshiftDisabled, s3Enabled},
				scopes:                []string{"s3:access_grants:read_write"},
			},
		},
		"enable-authorization": {
			initial: integrationState{
				redshiftAuthorization: awstypes.ServiceAuthorizationDisabled,
				s3Authorization:       awstypes.ServiceAuthorizationEnabled,
				integrations:          []knownvalue.Check{redshiftDisabled, s3Enabled},
				scopes:                []string{"s3:access_grants:read_write"},
			},
			updated: withBoth,
		},
		"modify-s3-authorization": {
			initial: withBoth,
			updated: integrationState{
				redshiftAuthorization: awstypes.ServiceAuthorizationEnabled,
				s3Authorization:       awstypes.ServiceAuthorizationDisabled,
				integrations:          []knownvalue.Check{redshiftEnabled, s3Disabled},
				scopes:                []string{"redshift:connect"},
			},
		},
		"remove-s3": {
			initial: withBoth,
			updated: withRedshift,
		},
		"remove-one": {
			initial: withBoth,
			updated: integrationState{
				s3Authorization: awstypes.ServiceAuthorizationEnabled,
				integrations:    []knownvalue.Check{s3Enabled},
				scopes:          []string{"s3:access_grants:read_write"},
			},
		},
		"remove-all": {
			initial: withRedshift,
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			ctx := acctest.Context(t)
			resourceName := "aws_redshift_idc_application.test"
			rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

			acctest.ParallelTest(ctx, t, resource.TestCase{
				PreCheck:                 func() { acctest.PreCheck(ctx, t); acctest.PreCheckSSOAdminInstances(ctx, t) },
				ErrorCheck:               acctest.ErrorCheck(t, names.RedshiftServiceID),
				ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
				CheckDestroy:             testAccCheckIDCApplicationDestroy(ctx, t),
				Steps: []resource.TestStep{
					{
						Config: testAccIdcApplicationConfig_serviceIntegrationsUpdate(rName, testCase.initial.redshiftAuthorization, testCase.initial.s3Authorization),
						Check: resource.ComposeTestCheckFunc(
							testAccCheckIDCApplicationExists(ctx, t, resourceName),
							testAccCheckIDCApplicationAccessScopes(ctx, t, resourceName, testCase.initial.scopes...),
						),
						ConfigStateChecks: []statecheck.StateCheck{
							statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("service_integration"), knownvalue.SetExact(testCase.initial.integrations)),
						},
					},
					{
						Config: testAccIdcApplicationConfig_serviceIntegrationsUpdate(rName, testCase.updated.redshiftAuthorization, testCase.updated.s3Authorization),
						Check: resource.ComposeTestCheckFunc(
							testAccCheckIDCApplicationExists(ctx, t, resourceName),
							testAccCheckIDCApplicationAccessScopes(ctx, t, resourceName, testCase.updated.scopes...),
						),
						ConfigPlanChecks: resource.ConfigPlanChecks{
							PreApply: []plancheck.PlanCheck{
								plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
							},
						},
						ConfigStateChecks: []statecheck.StateCheck{
							statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("service_integration"), knownvalue.SetExact(testCase.updated.integrations)),
						},
					},
				},
			})
		})
	}
}

func TestAccRedshiftIDCApplication_tags(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_redshift_idc_application.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); acctest.PreCheckSSOAdminInstances(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.RedshiftServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckIDCApplicationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccIdcApplicationConfig_tags(rName, acctest.CtKey1, acctest.CtValue1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckIDCApplicationExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "1"),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsKey1, acctest.CtValue1),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "redshift_idc_application_arn"),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "redshift_idc_application_arn",
			},
			{
				Config: testAccIdcApplicationConfig_tags(rName, acctest.CtKey2, acctest.CtValue2),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckIDCApplicationExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "1"),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsKey2, acctest.CtValue2),
				),
			},
		},
	})
}

// testAccCheckIDCApplicationAccessScopes verifies the access scopes on the IAM Identity Center
// managed application, which Redshift configures from the `service_integration` blocks.
func testAccCheckIDCApplicationAccessScopes(ctx context.Context, t *testing.T, name string, expected ...string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return fmt.Errorf("not found: %s", name)
		}

		conn := acctest.ProviderMeta(ctx, t).SSOAdminClient(ctx)

		input := ssoadmin.ListApplicationAccessScopesInput{
			ApplicationArn: aws.String(rs.Primary.Attributes["idc_managed_application_arn"]),
		}
		var actual []string
		pages := ssoadmin.NewListApplicationAccessScopesPaginator(conn, &input)
		for pages.HasMorePages() {
			page, err := pages.NextPage(ctx)
			if err != nil {
				return err
			}
			for _, v := range page.Scopes {
				actual = append(actual, aws.ToString(v.Scope))
			}
		}

		slices.Sort(actual)
		expected = slices.Sorted(slices.Values(expected))
		if !slices.Equal(actual, expected) {
			return fmt.Errorf("IAM Identity Center application access scopes: expected %q, got %q", expected, actual)
		}

		return nil
	}
}

func testAccCheckIDCApplicationDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).RedshiftClient(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_redshift_idc_application" {
				continue
			}

			arn := rs.Primary.Attributes["redshift_idc_application_arn"]

			_, err := tfredshift.FindRedshiftIDCApplicationByARN(ctx, conn, arn)

			if retry.NotFound(err) {
				continue
			}

			if err != nil {
				return err
			}

			return fmt.Errorf("Redshift IDC Application %s still exists", rs.Primary.ID)
		}

		return nil
	}
}

func testAccCheckIDCApplicationExists(ctx context.Context, t *testing.T, name string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return fmt.Errorf("not found: %s", name)
		}

		arn := rs.Primary.Attributes["redshift_idc_application_arn"]

		if arn == "" {
			return fmt.Errorf("Redshift IDC Application is not set")
		}

		conn := acctest.ProviderMeta(ctx, t).RedshiftClient(ctx)

		_, err := tfredshift.FindRedshiftIDCApplicationByARN(ctx, conn, arn)

		return err
	}
}

func IDCApplicationDisappearsStateFunc(ctx context.Context, state *tfsdk.State, is *terraform.InstanceState) error {
	v, ok := is.Attributes["redshift_idc_application_arn"]
	if !ok {
		return errors.New(`Identifying attribute "redshift_idc_application_arn" not defined`)
	}

	if err := fwdiag.DiagnosticsError(state.SetAttribute(ctx, path.Root("redshift_idc_application_arn"), v)); err != nil {
		return err
	}

	return nil
}

func testAccIdcApplicationConfig_baseIAMRole(rName string) string {
	return fmt.Sprintf(`
resource "aws_iam_role" "test" {
  name = %[1]q
  path = "/service-role/"

  assume_role_policy = <<EOF
{
    "Version": "2012-10-17",
    "Statement": [
        {
            "Effect": "Allow",
            "Principal": {
                "Service": [
                    "redshift-serverless.amazonaws.com",
                    "redshift.amazonaws.com"
                ]
            },
            "Action": "sts:AssumeRole"
        }
    ]
}
EOF
}

data "aws_partition" "current" {}

resource "aws_iam_role_policy_attachment" "test1" {
  role       = aws_iam_role.test.name
  policy_arn = "arn:${data.aws_partition.current.partition}:iam::aws:policy/AWSSSOMemberAccountAdministrator"
}

resource "aws_iam_role_policy_attachment" "test2" {
  role       = aws_iam_role.test.name
  policy_arn = "arn:${data.aws_partition.current.partition}:iam::aws:policy/AmazonRedshiftFullAccess"
}

`, rName)
}

func testAccIdcApplicationConfig_basic(rName string) string {
	return acctest.ConfigCompose(testAccIdcApplicationConfig_baseIAMRole(rName), fmt.Sprintf(`
data "aws_ssoadmin_instances" "test" {}

resource "aws_redshift_idc_application" "test" {
  iam_role_arn                  = aws_iam_role.test.arn
  idc_display_name              = %[1]q
  idc_instance_arn              = tolist(data.aws_ssoadmin_instances.test.arns)[0]
  redshift_idc_application_name = %[1]q
}
`, rName))
}

func testAccIdcApplicationConfig_identityNamespace(rName, identityNamespace string) string {
	return acctest.ConfigCompose(testAccIdcApplicationConfig_baseIAMRole(rName), fmt.Sprintf(`
data "aws_ssoadmin_instances" "test" {}

resource "aws_redshift_idc_application" "test" {
  iam_role_arn                  = aws_iam_role.test.arn
  idc_display_name              = %[1]q
  idc_instance_arn              = tolist(data.aws_ssoadmin_instances.test.arns)[0]
  identity_namespace            = %[2]q
  redshift_idc_application_name = %[1]q
}
`, rName, identityNamespace))
}

func testAccIdcApplicationConfig_displayName(rName, displayName string) string {
	return acctest.ConfigCompose(testAccIdcApplicationConfig_baseIAMRole(rName), fmt.Sprintf(`
resource "aws_redshift_idc_application" "test" {
  iam_role_arn                  = aws_iam_role.test.arn
  idc_display_name              = %[2]q
  idc_instance_arn              = tolist(data.aws_ssoadmin_instances.test.arns)[0]
  redshift_idc_application_name = %[1]q
}

data "aws_ssoadmin_instances" "test" {}
`, rName, displayName))
}

func testAccIdcApplicationConfig_iamRoleARN(rName, roleName string) string {
	return acctest.ConfigCompose(testAccIdcApplicationConfig_baseIAMRole(rName), fmt.Sprintf(`
resource "aws_redshift_idc_application" "test" {
  iam_role_arn                  = aws_iam_role.%[2]s.arn
  idc_display_name              = %[1]q
  idc_instance_arn              = tolist(data.aws_ssoadmin_instances.test.arns)[0]
  redshift_idc_application_name = %[1]q
}

resource "aws_iam_role" "updated" {
  name               = "%[1]s-updated"
  path               = "/service-role/"
  assume_role_policy = aws_iam_role.test.assume_role_policy
}

resource "aws_iam_role_policy_attachment" "updated1" {
  role       = aws_iam_role.updated.name
  policy_arn = "arn:${data.aws_partition.current.partition}:iam::aws:policy/AWSSSOMemberAccountAdministrator"
}

resource "aws_iam_role_policy_attachment" "updated2" {
  role       = aws_iam_role.updated.name
  policy_arn = "arn:${data.aws_partition.current.partition}:iam::aws:policy/AmazonRedshiftFullAccess"
}

data "aws_ssoadmin_instances" "test" {}
`, rName, roleName))
}

func testAccIdcApplicationConfig_name(rName, applicationName string) string {
	return acctest.ConfigCompose(testAccIdcApplicationConfig_baseIAMRole(rName), fmt.Sprintf(`
resource "aws_redshift_idc_application" "test" {
  iam_role_arn                  = aws_iam_role.test.arn
  idc_display_name              = %[1]q
  idc_instance_arn              = tolist(data.aws_ssoadmin_instances.test.arns)[0]
  redshift_idc_application_name = %[2]q
}

data "aws_ssoadmin_instances" "test" {}
`, rName, applicationName))
}

func testAccIdcApplicationConfig_applicationType(rName string, applicationType awstypes.ApplicationType) string {
	return acctest.ConfigCompose(testAccIdcApplicationConfig_baseIAMRole(rName), fmt.Sprintf(`
resource "aws_redshift_idc_application" "test" {
  application_type              = %[2]q
  iam_role_arn                  = aws_iam_role.test.arn
  idc_display_name              = %[1]q
  idc_instance_arn              = tolist(data.aws_ssoadmin_instances.test.arns)[0]
  redshift_idc_application_name = %[1]q

  service_integration {
    lake_formation {
      lake_formation_query {
        authorization = "Enabled"
      }
    }
  }

  service_integration {
    redshift {
      connect {
        authorization = "Enabled"
      }
    }
  }
}

data "aws_ssoadmin_instances" "test" {}
`, rName, applicationType))
}

func testAccIdcApplicationConfig_authorizedTokenIssuer_single(rName, domain string) string {
	return acctest.ConfigCompose(testAccIdcApplicationConfig_baseIAMRole(rName), fmt.Sprintf(`
resource "aws_redshift_idc_application" "test" {
  iam_role_arn                  = aws_iam_role.test.arn
  idc_display_name              = %[1]q
  idc_instance_arn              = tolist(data.aws_ssoadmin_instances.test.arns)[0]
  redshift_idc_application_name = %[1]q

  authorized_token_issuer {
    authorized_audiences_list = ["client_id"]
    trusted_token_issuer_arn  = aws_ssoadmin_trusted_token_issuer.test.arn
  }
}

resource "aws_ssoadmin_trusted_token_issuer" "test" {
  name                      = %[1]q
  instance_arn              = tolist(data.aws_ssoadmin_instances.test.arns)[0]
  trusted_token_issuer_type = "OIDC_JWT"

  trusted_token_issuer_configuration {
    oidc_jwt_configuration {
      claim_attribute_path          = "email"
      identity_store_attribute_path = "emails.value"
      issuer_url                    = "https://%[2]s"
      jwks_retrieval_option         = "OPEN_ID_DISCOVERY"
    }
  }
}

data "aws_ssoadmin_instances" "test" {}
`, rName, domain))
}

func testAccIdcApplicationConfig_authorizedTokenIssuer_multiple(rName, domain string) string {
	return acctest.ConfigCompose(testAccIdcApplicationConfig_baseIAMRole(rName), fmt.Sprintf(`
resource "aws_redshift_idc_application" "test" {
  iam_role_arn                  = aws_iam_role.test.arn
  idc_display_name              = %[1]q
  idc_instance_arn              = tolist(data.aws_ssoadmin_instances.test.arns)[0]
  redshift_idc_application_name = %[1]q

  authorized_token_issuer {
    authorized_audiences_list = ["client_id0"]
    trusted_token_issuer_arn  = aws_ssoadmin_trusted_token_issuer.test0.arn
  }
  authorized_token_issuer {
    authorized_audiences_list = ["client_id1"]
    trusted_token_issuer_arn  = aws_ssoadmin_trusted_token_issuer.test1.arn
  }
}

resource "aws_ssoadmin_trusted_token_issuer" "test0" {
  name                      = "%[1]s-0"
  instance_arn              = tolist(data.aws_ssoadmin_instances.test.arns)[0]
  trusted_token_issuer_type = "OIDC_JWT"

  trusted_token_issuer_configuration {
    oidc_jwt_configuration {
      claim_attribute_path          = "email"
      identity_store_attribute_path = "emails.value"
      issuer_url                    = "https://sub-0.%[2]s"
      jwks_retrieval_option         = "OPEN_ID_DISCOVERY"
    }
  }
}

resource "aws_ssoadmin_trusted_token_issuer" "test1" {
  name                      = "%[1]s-1"
  instance_arn              = tolist(data.aws_ssoadmin_instances.test.arns)[0]
  trusted_token_issuer_type = "OIDC_JWT"

  trusted_token_issuer_configuration {
    oidc_jwt_configuration {
      claim_attribute_path          = "email"
      identity_store_attribute_path = "emails.value"
      issuer_url                    = "https://sub-1.%[2]s"
      jwks_retrieval_option         = "OPEN_ID_DISCOVERY"
    }
  }

  # Serialize to prevent ConflictException errors
  # https://github.com/hashicorp/terraform-provider-aws/issues/51400
  depends_on = [aws_ssoadmin_trusted_token_issuer.test0]
}

data "aws_ssoadmin_instances" "test" {}
`, rName, domain))
}

func testAccIdcApplicationConfig_authorizedTokenIssuerUpdate(rName, domain, audience0, audience1 string) string {
	var issuers string
	if audience0 != "" {
		issuers += fmt.Sprintf(`
  authorized_token_issuer {
    authorized_audiences_list = [%[1]q]
    trusted_token_issuer_arn  = aws_ssoadmin_trusted_token_issuer.test0.arn
  }
`, audience0)
	}
	if audience1 != "" {
		issuers += fmt.Sprintf(`
  authorized_token_issuer {
    authorized_audiences_list = [%[1]q]
    trusted_token_issuer_arn  = aws_ssoadmin_trusted_token_issuer.test1.arn
  }
`, audience1)
	}

	return acctest.ConfigCompose(testAccIdcApplicationConfig_baseIAMRole(rName), fmt.Sprintf(`
resource "aws_redshift_idc_application" "test" {
  iam_role_arn                  = aws_iam_role.test.arn
  idc_display_name              = %[1]q
  idc_instance_arn              = tolist(data.aws_ssoadmin_instances.test.arns)[0]
  redshift_idc_application_name = %[1]q
%[3]s
}

resource "aws_ssoadmin_trusted_token_issuer" "test0" {
  name                      = "%[1]s-0"
  instance_arn              = tolist(data.aws_ssoadmin_instances.test.arns)[0]
  trusted_token_issuer_type = "OIDC_JWT"

  trusted_token_issuer_configuration {
    oidc_jwt_configuration {
      claim_attribute_path          = "email"
      identity_store_attribute_path = "emails.value"
      issuer_url                    = "https://sub-0.%[2]s"
      jwks_retrieval_option         = "OPEN_ID_DISCOVERY"
    }
  }
}

resource "aws_ssoadmin_trusted_token_issuer" "test1" {
  name                      = "%[1]s-1"
  instance_arn              = tolist(data.aws_ssoadmin_instances.test.arns)[0]
  trusted_token_issuer_type = "OIDC_JWT"

  trusted_token_issuer_configuration {
    oidc_jwt_configuration {
      claim_attribute_path          = "email"
      identity_store_attribute_path = "emails.value"
      issuer_url                    = "https://sub-1.%[2]s"
      jwks_retrieval_option         = "OPEN_ID_DISCOVERY"
    }
  }

  # Serialize to prevent ConflictException errors.
  depends_on = [aws_ssoadmin_trusted_token_issuer.test0]
}

data "aws_ssoadmin_instances" "test" {}
`, rName, domain, issuers))
}

func testAccIdcApplicationConfig_serviceIntegrationsLakeFormation(rName string, authorization awstypes.ServiceAuthorization) string {
	return acctest.ConfigCompose(testAccIdcApplicationConfig_baseIAMRole(rName), fmt.Sprintf(`
data "aws_ssoadmin_instances" "test" {}

resource "aws_redshift_idc_application" "test" {
  iam_role_arn                  = aws_iam_role.test.arn
  idc_display_name              = %[1]q
  idc_instance_arn              = tolist(data.aws_ssoadmin_instances.test.arns)[0]
  redshift_idc_application_name = %[1]q
  service_integration {
    lake_formation {
      lake_formation_query {
        authorization = %[2]q
      }
    }
  }
}
`, rName, authorization))
}

func testAccIdcApplicationConfig_serviceIntegrationsRedshift(rName string, authorization awstypes.ServiceAuthorization) string { // nosemgrep:ci.redshift-in-func-name
	return acctest.ConfigCompose(testAccIdcApplicationConfig_baseIAMRole(rName), fmt.Sprintf(`
data "aws_ssoadmin_instances" "test" {}

resource "aws_redshift_idc_application" "test" {
  iam_role_arn                  = aws_iam_role.test.arn
  idc_display_name              = %[1]q
  idc_instance_arn              = tolist(data.aws_ssoadmin_instances.test.arns)[0]
  redshift_idc_application_name = %[1]q
  service_integration {
    redshift {
      connect {
        authorization = %[2]q
      }
    }
  }
}
`, rName, authorization))
}

func testAccIdcApplicationConfig_serviceIntegrationsS3AccessGrants(rName string, authorization awstypes.ServiceAuthorization) string {
	return acctest.ConfigCompose(testAccIdcApplicationConfig_baseIAMRole(rName), fmt.Sprintf(`
data "aws_ssoadmin_instances" "test" {}

resource "aws_redshift_idc_application" "test" {
  iam_role_arn                  = aws_iam_role.test.arn
  idc_display_name              = %[1]q
  idc_instance_arn              = tolist(data.aws_ssoadmin_instances.test.arns)[0]
  redshift_idc_application_name = %[1]q
  service_integration {
    s3_access_grants {
      read_write_access {
        authorization = %[2]q
      }
    }
  }
}
`, rName, authorization))
}

func testAccIdcApplicationConfig_serviceIntegrations_multiple(rName string) string {
	return acctest.ConfigCompose(testAccIdcApplicationConfig_baseIAMRole(rName), fmt.Sprintf(`
data "aws_ssoadmin_instances" "test" {}

resource "aws_redshift_idc_application" "test" {
  iam_role_arn                  = aws_iam_role.test.arn
  idc_display_name              = %[1]q
  idc_instance_arn              = tolist(data.aws_ssoadmin_instances.test.arns)[0]
  redshift_idc_application_name = %[1]q

  service_integration {
    s3_access_grants {
      read_write_access {
        authorization = "Enabled"
      }
    }
  }

  service_integration {
    redshift {
      connect {
        authorization = "Enabled"
      }
    }
  }

  service_integration {
    lake_formation {
      lake_formation_query {
        authorization = "Enabled"
      }
    }
  }
}
`, rName))
}

func testAccIdcApplicationConfig_serviceIntegrationsUpdate(rName string, redshiftAuthorization, s3Authorization awstypes.ServiceAuthorization) string {
	var integrations string
	if redshiftAuthorization != "" {
		integrations += fmt.Sprintf(`
  service_integration {
    redshift {
      connect {
        authorization = %[1]q
      }
    }
  }
`, redshiftAuthorization)
	}
	if s3Authorization != "" {
		integrations += fmt.Sprintf(`
  service_integration {
    s3_access_grants {
      read_write_access {
        authorization = %[1]q
      }
    }
  }
`, s3Authorization)
	}

	return acctest.ConfigCompose(testAccIdcApplicationConfig_baseIAMRole(rName), fmt.Sprintf(`
resource "aws_redshift_idc_application" "test" {
  iam_role_arn                  = aws_iam_role.test.arn
  idc_display_name              = %[1]q
  idc_instance_arn              = tolist(data.aws_ssoadmin_instances.test.arns)[0]
  redshift_idc_application_name = %[1]q
%[2]s
}

data "aws_ssoadmin_instances" "test" {}
`, rName, integrations))
}

func testAccIdcApplicationConfig_tags(rName, tagKey1, tagValue1 string) string {
	return acctest.ConfigCompose(testAccIdcApplicationConfig_baseIAMRole(rName), fmt.Sprintf(`
data "aws_ssoadmin_instances" "test" {}

resource "aws_redshift_idc_application" "test" {
  iam_role_arn                  = aws_iam_role.test.arn
  idc_display_name              = %[1]q
  idc_instance_arn              = tolist(data.aws_ssoadmin_instances.test.arns)[0]
  identity_namespace            = %[1]q
  redshift_idc_application_name = %[1]q

  tags = {
    %[2]q = %[3]q
  }
}
`, rName, tagKey1, tagValue1))
}

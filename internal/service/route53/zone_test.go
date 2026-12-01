// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package route53_test

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/YakDriver/regexache"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/route53"
	awstypes "github.com/aws/aws-sdk-go-v2/service/route53/types"
	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	tfknownvalue "github.com/hashicorp/terraform-provider-aws/internal/acctest/knownvalue"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfroute53 "github.com/hashicorp/terraform-provider-aws/internal/service/route53"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestValidateZoneFeatures(t *testing.T) {
	t.Parallel()

	enabled := func(name awstypes.ChangeGuardrailName) awstypes.ChangeGuardrail {
		return awstypes.ChangeGuardrail{Name: name, Status: awstypes.ChangeGuardrailStatusEnabled}
	}
	disabled := func(name awstypes.ChangeGuardrailName) awstypes.ChangeGuardrail {
		return awstypes.ChangeGuardrail{Name: name, Status: awstypes.ChangeGuardrailStatusDisabled}
	}

	testCases := map[string]struct {
		tier              awstypes.HostedZoneTier
		guardrails        []awstypes.ChangeGuardrail
		publicDNSFallback bool
		privateZone       bool
		wantErr           string
	}{
		"standard, nothing": {
			tier: awstypes.HostedZoneTierStandard,
		},
		"standard, ns occlusion enabled": {
			tier:       awstypes.HostedZoneTierStandard,
			guardrails: []awstypes.ChangeGuardrail{enabled(awstypes.ChangeGuardrailNameNsOcclusionCheck)},
		},
		"standard, active checks disabled": {
			tier:       awstypes.HostedZoneTierStandard,
			guardrails: []awstypes.ChangeGuardrail{disabled(awstypes.ChangeGuardrailNameActiveRecordCheck), disabled(awstypes.ChangeGuardrailNameActiveDelegationCheck)},
		},
		"standard, alias target enabled": {
			tier:       awstypes.HostedZoneTierStandard,
			guardrails: []awstypes.ChangeGuardrail{enabled(awstypes.ChangeGuardrailNameAliasTargetCheck)},
			wantErr:    "change guardrail ALIAS_TARGET_CHECK is set by the tier",
		},
		"standard, alias target disabled": {
			tier:       awstypes.HostedZoneTierStandard,
			guardrails: []awstypes.ChangeGuardrail{disabled(awstypes.ChangeGuardrailNameAliasTargetCheck)},
			wantErr:    "change guardrail ALIAS_TARGET_CHECK is set by the tier",
		},
		"standard, active delegation enabled": {
			tier:       awstypes.HostedZoneTierStandard,
			guardrails: []awstypes.ChangeGuardrail{disabled(awstypes.ChangeGuardrailNameActiveRecordCheck), enabled(awstypes.ChangeGuardrailNameActiveDelegationCheck)},
			wantErr:    "change guardrail ACTIVE_DELEGATION_CHECK requires",
		},
		"standard, private, fallback": {
			tier:              awstypes.HostedZoneTierStandard,
			publicDNSFallback: true,
			privateZone:       true,
			wantErr:           "enable_public_dns_fallback requires",
		},
		"advanced, all enabled": {
			tier:       awstypes.HostedZoneTierAdvanced,
			guardrails: []awstypes.ChangeGuardrail{enabled(awstypes.ChangeGuardrailNameNsOcclusionCheck), enabled(awstypes.ChangeGuardrailNameAliasTargetCheck), enabled(awstypes.ChangeGuardrailNameActiveRecordCheck), enabled(awstypes.ChangeGuardrailNameActiveDelegationCheck)},
		},
		"advanced, private, fallback": {
			tier:              awstypes.HostedZoneTierAdvanced,
			publicDNSFallback: true,
			privateZone:       true,
		},
		"advanced, public, fallback": {
			tier:              awstypes.HostedZoneTierAdvanced,
			publicDNSFallback: true,
			wantErr:           "supported only for private hosted zones",
		},
		"advanced, duplicate guardrail": {
			tier:       awstypes.HostedZoneTierAdvanced,
			guardrails: []awstypes.ChangeGuardrail{enabled(awstypes.ChangeGuardrailNameAliasTargetCheck), disabled(awstypes.ChangeGuardrailNameAliasTargetCheck)},
			wantErr:    "configured more than once",
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			err := tfroute53.ValidateZoneFeatures(testCase.tier, testCase.guardrails, testCase.publicDNSFallback, testCase.privateZone)

			if testCase.wantErr == "" {
				if err != nil {
					t.Errorf("unexpected error: %s", err)
				}
				return
			}

			if err == nil || !strings.Contains(err.Error(), testCase.wantErr) {
				t.Errorf("got error %v, want one containing %q", err, testCase.wantErr)
			}
		})
	}
}

func TestFlattenChangeGuardrails(t *testing.T) {
	t.Parallel()

	apiObjects := []awstypes.ChangeGuardrail{
		{Name: awstypes.ChangeGuardrailNameNsFormatCheck, Status: awstypes.ChangeGuardrailStatusEnabled},
		{Name: awstypes.ChangeGuardrailNameNsDelegationAuthorityCheck, Status: awstypes.ChangeGuardrailStatusEnabled},
		{Name: awstypes.ChangeGuardrailNameNsOcclusionCheck, Status: awstypes.ChangeGuardrailStatusDisabled},
		{Name: awstypes.ChangeGuardrailNameAliasTargetCheck, Status: awstypes.ChangeGuardrailStatusEnabled},
		{Name: awstypes.ChangeGuardrailNameActiveRecordCheck, Status: awstypes.ChangeGuardrailStatusDisabled},
		{Name: awstypes.ChangeGuardrailNameActiveDelegationCheck, Status: awstypes.ChangeGuardrailStatusDisabled},
	}

	testCases := map[string]struct {
		apiObjects   []awstypes.ChangeGuardrail
		managedNames []awstypes.ChangeGuardrailName
		want         []string
	}{
		"none managed records every optional guardrail": {
			apiObjects: apiObjects,
			want:       []string{"NS_OCCLUSION_CHECK=DISABLED", "ALIAS_TARGET_CHECK=ENABLED", "ACTIVE_RECORD_CHECK=DISABLED", "ACTIVE_DELEGATION_CHECK=DISABLED"},
		},
		"managed subset": {
			apiObjects:   apiObjects,
			managedNames: []awstypes.ChangeGuardrailName{awstypes.ChangeGuardrailNameAliasTargetCheck},
			want:         []string{"ALIAS_TARGET_CHECK=ENABLED"},
		},
		"always-on guardrails are never recorded": {
			apiObjects:   apiObjects,
			managedNames: []awstypes.ChangeGuardrailName{awstypes.ChangeGuardrailNameNsFormatCheck, awstypes.ChangeGuardrailNameNsOcclusionCheck},
			want:         []string{"NS_OCCLUSION_CHECK=DISABLED"},
		},
		"managed guardrail not reported is disabled": {
			apiObjects:   apiObjects[:3],
			managedNames: []awstypes.ChangeGuardrailName{awstypes.ChangeGuardrailNameNsOcclusionCheck, awstypes.ChangeGuardrailNameActiveRecordCheck},
			want:         []string{"NS_OCCLUSION_CHECK=DISABLED", "ACTIVE_RECORD_CHECK=DISABLED"},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var got []string
			for _, v := range tfroute53.FlattenChangeGuardrails(testCase.apiObjects, testCase.managedNames) {
				tfMap := v.(map[string]any)
				got = append(got, fmt.Sprintf("%s=%s", tfMap[names.AttrName], tfMap[names.AttrStatus]))
			}

			if !slices.Equal(got, testCase.want) {
				t.Errorf("got %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestAccRoute53Zone_basic(t *testing.T) {
	ctx := acctest.Context(t)
	var zone route53.GetHostedZoneOutput
	resourceName := "aws_route53_zone.test"
	zoneName := acctest.RandomDomainName(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckZoneDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccZoneConfig_basic(zoneName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckZoneExists(ctx, t, resourceName, &zone),
					acctest.MatchResourceAttrGlobalARNNoAccount(resourceName, names.AttrARN, "route53", regexache.MustCompile("hostedzone/.+")),
					resource.TestCheckResourceAttr(resourceName, names.AttrName, zoneName),
					resource.TestCheckResourceAttr(resourceName, "name_servers.#", "4"),
					resource.TestCheckResourceAttrSet(resourceName, "primary_name_server"),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "0"),
					resource.TestCheckResourceAttr(resourceName, "vpc.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "enable_accelerated_recovery", acctest.CtFalse),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("hosted_zone_tier"), tfknownvalue.StringExact(awstypes.HostedZoneTierStandard)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("change_history_status"), tfknownvalue.StringExact(awstypes.FeatureEnablementDisabled)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("change_history_retention_starts_at"), knownvalue.StringExact("")),
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy},
			},
			// Test import using an ID with "/hosrtezone/" prefix.
			// https://github.com/hashicorp/terraform-provider-aws/issues/37817.
			{
				ResourceName: resourceName,
				ImportState:  true,
				ImportStateIdFunc: func(v *route53.GetHostedZoneOutput) resource.ImportStateIdFunc {
					return func(s *terraform.State) (string, error) {
						return aws.ToString(v.HostedZone.Id), nil
					}
				}(&zone),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "zone_id",
				ImportStateVerifyIgnore:              []string{names.AttrForceDestroy, names.AttrID},
			},
		},
	})
}

func TestAccRoute53Zone_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	var zone route53.GetHostedZoneOutput
	resourceName := "aws_route53_zone.test"
	zoneName := acctest.RandomDomainName(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckZoneDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccZoneConfig_basic(zoneName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckZoneExists(ctx, t, resourceName, &zone),
					acctest.CheckSDKResourceDisappears(ctx, t, tfroute53.ResourceZone(), resourceName),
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

func TestAccRoute53Zone_multiple(t *testing.T) {
	ctx := acctest.Context(t)
	var zone0, zone1, zone2, zone3, zone4 route53.GetHostedZoneOutput
	domainName := acctest.RandomDomainName(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckZoneDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccZoneConfig_multiple(domainName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckZoneExists(ctx, t, "aws_route53_zone.test.0", &zone0),
					testAccCheckDomainName(&zone0, fmt.Sprintf("subdomain0.%s.", domainName)),
					testAccCheckZoneExists(ctx, t, "aws_route53_zone.test.1", &zone1),
					testAccCheckDomainName(&zone1, fmt.Sprintf("subdomain1.%s.", domainName)),
					testAccCheckZoneExists(ctx, t, "aws_route53_zone.test.2", &zone2),
					testAccCheckDomainName(&zone2, fmt.Sprintf("subdomain2.%s.", domainName)),
					testAccCheckZoneExists(ctx, t, "aws_route53_zone.test.3", &zone3),
					testAccCheckDomainName(&zone3, fmt.Sprintf("subdomain3.%s.", domainName)),
					testAccCheckZoneExists(ctx, t, "aws_route53_zone.test.4", &zone4),
					testAccCheckDomainName(&zone4, fmt.Sprintf("subdomain4.%s.", domainName)),
				),
			},
		},
	})
}

func TestAccRoute53Zone_comment(t *testing.T) {
	ctx := acctest.Context(t)
	var zone route53.GetHostedZoneOutput
	resourceName := "aws_route53_zone.test"
	zoneName := acctest.RandomDomainName(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckZoneDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccZoneConfig_comment(zoneName, "comment1"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckZoneExists(ctx, t, resourceName, &zone),
					resource.TestCheckResourceAttr(resourceName, names.AttrComment, "comment1"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
			},
			{
				Config: testAccZoneConfig_comment(zoneName, "comment2"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckZoneExists(ctx, t, resourceName, &zone),
					resource.TestCheckResourceAttr(resourceName, names.AttrComment, "comment2"),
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
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy},
			},
		},
	})
}

func TestAccRoute53Zone_delegationSetID(t *testing.T) {
	ctx := acctest.Context(t)
	var zone route53.GetHostedZoneOutput
	delegationSetResourceName := "aws_route53_delegation_set.test"
	resourceName := "aws_route53_zone.test"
	zoneName := acctest.RandomDomainName(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckZoneDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccZoneConfig_delegationSetID(zoneName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckZoneExists(ctx, t, resourceName, &zone),
					resource.TestCheckResourceAttrPair(resourceName, "delegation_set_id", delegationSetResourceName, names.AttrID),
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

func TestAccRoute53Zone_forceDestroy(t *testing.T) {
	ctx := acctest.Context(t)
	var zone route53.GetHostedZoneOutput
	resourceName := "aws_route53_zone.test"
	zoneName := acctest.RandomDomainName(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckZoneDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccZoneConfig_forceDestroy(zoneName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckZoneExists(ctx, t, resourceName, &zone),
					// Add >100 records to verify pagination works ok
					testAccCreateRandomRecordsInZoneID(ctx, t, &zone, 100),
					testAccCreateRandomRecordsInZoneID(ctx, t, &zone, 5),
				),
			},
		},
	})
}

func TestAccRoute53Zone_ForceDestroy_trailingPeriod(t *testing.T) {
	ctx := acctest.Context(t)
	var zone route53.GetHostedZoneOutput
	resourceName := "aws_route53_zone.test"
	zoneName := acctest.RandomDomainName(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckZoneDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccZoneConfig_forceDestroyTrailingPeriod(zoneName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckZoneExists(ctx, t, resourceName, &zone),
					// Add >100 records to verify pagination works ok
					testAccCreateRandomRecordsInZoneID(ctx, t, &zone, 100),
					testAccCreateRandomRecordsInZoneID(ctx, t, &zone, 5),
				),
			},
		},
	})
}

func TestAccRoute53Zone_tags(t *testing.T) {
	ctx := acctest.Context(t)
	var zone route53.GetHostedZoneOutput
	resourceName := "aws_route53_zone.test"
	zoneName := acctest.RandomDomainName(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckZoneDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccZoneConfig_tags1(zoneName, acctest.CtKey1, acctest.CtValue1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckZoneExists(ctx, t, resourceName, &zone),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrTags), knownvalue.MapExact(map[string]knownvalue.Check{
						acctest.CtKey1: knownvalue.StringExact(acctest.CtValue1),
					})),
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy},
			},
			{
				Config: testAccZoneConfig_tags2(zoneName, acctest.CtKey1, acctest.CtValue1Updated, acctest.CtKey2, acctest.CtValue2),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckZoneExists(ctx, t, resourceName, &zone),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrTags), knownvalue.MapExact(map[string]knownvalue.Check{
						acctest.CtKey1: knownvalue.StringExact(acctest.CtValue1Updated),
						acctest.CtKey2: knownvalue.StringExact(acctest.CtValue2),
					})),
				},
			},
			{
				Config: testAccZoneConfig_tags1(zoneName, acctest.CtKey2, acctest.CtValue2),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckZoneExists(ctx, t, resourceName, &zone),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrTags), knownvalue.MapExact(map[string]knownvalue.Check{
						acctest.CtKey2: knownvalue.StringExact(acctest.CtValue2),
					})),
				},
			},
		},
	})
}

func TestAccRoute53Zone_VPC_single(t *testing.T) {
	ctx := acctest.Context(t)
	var zone route53.GetHostedZoneOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_route53_zone.test"
	vpcResourceName := "aws_vpc.test1"
	zoneName := acctest.RandomDomainName(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckZoneDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccZoneConfig_vpcSingle(rName, zoneName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckZoneExists(ctx, t, resourceName, &zone),
					resource.TestCheckResourceAttr(resourceName, "vpc.#", "1"),
					testAccCheckZoneAssociatesVPC(vpcResourceName, &zone),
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

func TestAccRoute53Zone_VPC_multiple(t *testing.T) {
	ctx := acctest.Context(t)
	var zone route53.GetHostedZoneOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_route53_zone.test"
	vpcResourceName1 := "aws_vpc.test1"
	vpcResourceName2 := "aws_vpc.test2"
	zoneName := acctest.RandomDomainName(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckZoneDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccZoneConfig_vpcMultiple(rName, zoneName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckZoneExists(ctx, t, resourceName, &zone),
					resource.TestCheckResourceAttr(resourceName, "vpc.#", "2"),
					testAccCheckZoneAssociatesVPC(vpcResourceName1, &zone),
					testAccCheckZoneAssociatesVPC(vpcResourceName2, &zone),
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

func TestAccRoute53Zone_VPC_updates(t *testing.T) {
	ctx := acctest.Context(t)
	var zone route53.GetHostedZoneOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_route53_zone.test"
	vpcResourceName1 := "aws_vpc.test1"
	vpcResourceName2 := "aws_vpc.test2"
	zoneName := acctest.RandomDomainName(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckZoneDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccZoneConfig_vpcSingle(rName, zoneName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckZoneExists(ctx, t, resourceName, &zone),
					resource.TestCheckResourceAttr(resourceName, "vpc.#", "1"),
					testAccCheckZoneAssociatesVPC(vpcResourceName1, &zone),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
			},
			{
				Config: testAccZoneConfig_vpcMultiple(rName, zoneName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckZoneExists(ctx, t, resourceName, &zone),
					resource.TestCheckResourceAttr(resourceName, "vpc.#", "2"),
					testAccCheckZoneAssociatesVPC(vpcResourceName1, &zone),
					testAccCheckZoneAssociatesVPC(vpcResourceName2, &zone),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
			},
			{
				Config: testAccZoneConfig_vpcSingle(rName, zoneName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckZoneExists(ctx, t, resourceName, &zone),
					resource.TestCheckResourceAttr(resourceName, "vpc.#", "1"),
					testAccCheckZoneAssociatesVPC(vpcResourceName1, &zone),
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

// Excercises exception handling during forced destruction in partitions
// which do no support DNSSEC (e.g. GovCloud).
//
// Ref: https://github.com/hashicorp/terraform-provider-aws/issues/22334
func TestAccRoute53Zone_VPC_single_forceDestroy(t *testing.T) {
	ctx := acctest.Context(t)
	var zone route53.GetHostedZoneOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_route53_zone.test"
	vpcResourceName := "aws_vpc.test1"
	zoneName := acctest.RandomDomainName(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckZoneDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccZoneConfig_vpcSingle_forceDestroy(rName, zoneName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckZoneExists(ctx, t, resourceName, &zone),
					resource.TestCheckResourceAttr(resourceName, "vpc.#", "1"),
					testAccCheckZoneAssociatesVPC(vpcResourceName, &zone),
					// Add >100 records to verify pagination works ok
					testAccCreateRandomRecordsInZoneID(ctx, t, &zone, 100),
					testAccCreateRandomRecordsInZoneID(ctx, t, &zone, 5),
				),
			},
		},
	})
}

func TestAccRoute53Zone_escapedCharacter(t *testing.T) {
	ctx := acctest.Context(t)
	var zone route53.GetHostedZoneOutput
	resourceName := "aws_route53_zone.test"
	domainName := acctest.RandomDomainName(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckZoneDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				// "a%b.<RandomDomainName>".
				// Double escaped due to use of 'fmt.Sprintf'.
				Config: testAccZoneConfig_basic("a\\\\044b." + domainName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckZoneExists(ctx, t, resourceName, &zone),
					resource.TestCheckResourceAttr(resourceName, names.AttrName, "a\\044b."+domainName),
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

func TestAccRoute53Zone_classlessDelegation(t *testing.T) {
	ctx := acctest.Context(t)
	var zone route53.GetHostedZoneOutput
	resourceName := "aws_route53_zone.test"
	// https://datatracker.ietf.org/doc/html/rfc2317.
	zoneName := "1.0/25.2.0.192.in-addr.arpa"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckZoneDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccZoneConfig_basic(zoneName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckZoneExists(ctx, t, resourceName, &zone),
				),
			},
		},
	})
}

func TestAccRoute53Zone_escapedSlash(t *testing.T) {
	ctx := acctest.Context(t)
	var zone route53.GetHostedZoneOutput
	resourceName := "aws_route53_zone.test"
	zoneName := "0/24." + acctest.RandomDomainName(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckZoneDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccZoneConfig_basic(zoneName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckZoneExists(ctx, t, resourceName, &zone),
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

func TestAccRoute53Zone_escapedSpace(t *testing.T) {
	ctx := acctest.Context(t)
	var zone route53.GetHostedZoneOutput
	resourceName := "aws_route53_zone.test"
	// double-escape is required for templating the tf resource
	zoneName := "a\\\\040b." + acctest.RandomDomainName(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckZoneDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccZoneConfig_basic(zoneName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckZoneExists(ctx, t, resourceName, &zone),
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

func TestAccRoute53Zone_enableAcceleratedRecovery(t *testing.T) {
	ctx := acctest.Context(t)
	var zone1, zone2 route53.GetHostedZoneOutput
	resourceName1 := "aws_route53_zone.test1"
	resourceName2 := "aws_route53_zone.test2"
	zoneName1 := acctest.RandomDomainName(t)
	zoneName2 := acctest.RandomDomainName(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckZoneDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccZoneConfig_enableAcceleratedRecovery(zoneName1, zoneName2, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckZoneExists(ctx, t, resourceName1, &zone1),
					testAccCheckZoneExists(ctx, t, resourceName2, &zone2),
					resource.TestCheckResourceAttr(resourceName1, "enable_accelerated_recovery", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName2, "enable_accelerated_recovery", acctest.CtTrue),
				),
			},
			{
				ResourceName:            resourceName1,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy},
			},
			{
				ResourceName:            resourceName2,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy},
			},
			{
				// Disable accelerated recovery
				Config: testAccZoneConfig_enableAcceleratedRecovery(zoneName1, zoneName2, false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckZoneExists(ctx, t, resourceName1, &zone1),
					testAccCheckZoneExists(ctx, t, resourceName2, &zone2),
					resource.TestCheckResourceAttr(resourceName1, "enable_accelerated_recovery", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName2, "enable_accelerated_recovery", acctest.CtFalse),
				),
			},
			{
				// Re-enable accelerated recovery
				// Check a resource can be destroyed with it enabled
				Config: testAccZoneConfig_enableAcceleratedRecovery(zoneName1, zoneName2, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckZoneExists(ctx, t, resourceName1, &zone1),
					testAccCheckZoneExists(ctx, t, resourceName2, &zone2),
					resource.TestCheckResourceAttr(resourceName1, "enable_accelerated_recovery", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName2, "enable_accelerated_recovery", acctest.CtTrue),
				),
			},
		},
	})
}

func TestAccRoute53Zone_hostedZoneTier(t *testing.T) {
	ctx := acctest.Context(t)
	var zone route53.GetHostedZoneOutput
	resourceName := "aws_route53_zone.test"
	zoneName := acctest.RandomDomainName(t)
	retentionStartsAtDiffer := statecheck.CompareValue(compare.ValuesDiffer())

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckZoneDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccZoneConfig_hostedZoneTier(zoneName, awstypes.HostedZoneTierAdvanced),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckZoneExists(ctx, t, resourceName, &zone),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("hosted_zone_tier"), tfknownvalue.StringExact(awstypes.HostedZoneTierAdvanced)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("change_history_status"), tfknownvalue.StringExact(awstypes.FeatureEnablementEnabled)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("change_history_retention_starts_at"), tfknownvalue.StringNotEmpty()),
					retentionStartsAtDiffer.AddStateValue(resourceName, tfjsonpath.New("change_history_retention_starts_at")),
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy},
			},
			{
				Config: testAccZoneConfig_hostedZoneTier(zoneName, awstypes.HostedZoneTierStandard),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckZoneExists(ctx, t, resourceName, &zone),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
						plancheck.ExpectUnknownValue(resourceName, tfjsonpath.New("change_history_status")),
						plancheck.ExpectUnknownValue(resourceName, tfjsonpath.New("change_history_retention_starts_at")),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("hosted_zone_tier"), tfknownvalue.StringExact(awstypes.HostedZoneTierStandard)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("change_history_status"), tfknownvalue.StringExact(awstypes.FeatureEnablementDisabled)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("change_history_retention_starts_at"), knownvalue.StringExact("")),
				},
			},
			{
				// Moving back to ADVANCED starts a new change history.
				Config: testAccZoneConfig_hostedZoneTier(zoneName, awstypes.HostedZoneTierAdvanced),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckZoneExists(ctx, t, resourceName, &zone),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
						plancheck.ExpectUnknownValue(resourceName, tfjsonpath.New("change_history_status")),
						plancheck.ExpectUnknownValue(resourceName, tfjsonpath.New("change_history_retention_starts_at")),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("hosted_zone_tier"), tfknownvalue.StringExact(awstypes.HostedZoneTierAdvanced)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("change_history_status"), tfknownvalue.StringExact(awstypes.FeatureEnablementEnabled)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("change_history_retention_starts_at"), tfknownvalue.StringNotEmpty()),
					retentionStartsAtDiffer.AddStateValue(resourceName, tfjsonpath.New("change_history_retention_starts_at")),
				},
			},
			{
				// Removing the argument must not downgrade the zone.
				Config: testAccZoneConfig_basic(zoneName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("hosted_zone_tier"), tfknownvalue.StringExact(awstypes.HostedZoneTierAdvanced)),
				},
			},
		},
	})
}

func TestAccRoute53Zone_changeGuardrails(t *testing.T) {
	ctx := acctest.Context(t)
	var zone route53.GetHostedZoneOutput
	resourceName := "aws_route53_zone.test"
	zoneName := acctest.RandomDomainName(t)
	nsOcclusion := awstypes.ChangeGuardrailNameNsOcclusionCheck
	activeRecord, activeDelegation := awstypes.ChangeGuardrailNameActiveRecordCheck, awstypes.ChangeGuardrailNameActiveDelegationCheck
	enabled, disabled := awstypes.ChangeGuardrailStatusEnabled, awstypes.ChangeGuardrailStatusDisabled

	// Accounts owned by AWS can't disable NS_OCCLUSION_CHECK or ALIAS_TARGET_CHECK, and Route 53 rejects a tier change while an
	// explicitly enabled ALIAS_TARGET_CHECK is still on, so ALIAS_TARGET_CHECK is left to the tier and only ACTIVE_* are disabled.
	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckZoneDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccZoneConfig_changeGuardrails(zoneName, awstypes.HostedZoneTierAdvanced,
					awstypes.ChangeGuardrail{Name: nsOcclusion, Status: enabled},
					awstypes.ChangeGuardrail{Name: activeRecord, Status: enabled},
					awstypes.ChangeGuardrail{Name: activeDelegation, Status: enabled},
				),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckZoneExists(ctx, t, resourceName, &zone),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("change_guardrail"), knownvalue.SetExact([]knownvalue.Check{
						testAccChangeGuardrailValue(nsOcclusion, enabled),
						testAccChangeGuardrailValue(activeRecord, enabled),
						testAccChangeGuardrailValue(activeDelegation, enabled),
					})),
				},
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				// Import records every optional guardrail, including the unmanaged ALIAS_TARGET_CHECK.
				ImportStateVerifyIgnore: []string{"change_guardrail", names.AttrForceDestroy},
			},
			{
				Config: testAccZoneConfig_changeGuardrails(zoneName, awstypes.HostedZoneTierAdvanced,
					awstypes.ChangeGuardrail{Name: nsOcclusion, Status: enabled},
					awstypes.ChangeGuardrail{Name: activeRecord, Status: disabled},
					awstypes.ChangeGuardrail{Name: activeDelegation, Status: enabled},
				),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckZoneExists(ctx, t, resourceName, &zone),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("change_guardrail"), knownvalue.SetExact([]knownvalue.Check{
						testAccChangeGuardrailValue(nsOcclusion, enabled),
						testAccChangeGuardrailValue(activeRecord, disabled),
						testAccChangeGuardrailValue(activeDelegation, enabled),
					})),
				},
			},
			{
				// A configured ADVANCED-only guardrail that is still enabled blocks the downgrade.
				Config: testAccZoneConfig_changeGuardrails(zoneName, awstypes.HostedZoneTierStandard,
					awstypes.ChangeGuardrail{Name: nsOcclusion, Status: enabled},
					awstypes.ChangeGuardrail{Name: activeRecord, Status: disabled},
					awstypes.ChangeGuardrail{Name: activeDelegation, Status: enabled},
				),
				ExpectError: regexache.MustCompile(`change guardrail ACTIVE_DELEGATION_CHECK requires hosted_zone_tier`),
			},
			{
				// Disabling it and downgrading in one apply. The unmanaged ALIAS_TARGET_CHECK follows the tier.
				Config: testAccZoneConfig_changeGuardrails(zoneName, awstypes.HostedZoneTierStandard,
					awstypes.ChangeGuardrail{Name: nsOcclusion, Status: enabled},
					awstypes.ChangeGuardrail{Name: activeRecord, Status: disabled},
					awstypes.ChangeGuardrail{Name: activeDelegation, Status: disabled},
				),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckZoneExists(ctx, t, resourceName, &zone),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("hosted_zone_tier"), tfknownvalue.StringExact(awstypes.HostedZoneTierStandard)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("change_guardrail"), knownvalue.SetExact([]knownvalue.Check{
						testAccChangeGuardrailValue(nsOcclusion, enabled),
						testAccChangeGuardrailValue(activeRecord, disabled),
						testAccChangeGuardrailValue(activeDelegation, disabled),
					})),
				},
			},
		},
	})
}

func TestAccRoute53Zone_ChangeGuardrails_standard(t *testing.T) {
	ctx := acctest.Context(t)
	var zone route53.GetHostedZoneOutput
	resourceName := "aws_route53_zone.test"
	zoneName := acctest.RandomDomainName(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckZoneDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccZoneConfig_changeGuardrail(zoneName, awstypes.ChangeGuardrailNameNsOcclusionCheck, awstypes.ChangeGuardrailStatusEnabled),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckZoneExists(ctx, t, resourceName, &zone),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("hosted_zone_tier"), tfknownvalue.StringExact(awstypes.HostedZoneTierStandard)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("change_guardrail"), knownvalue.SetExact([]knownvalue.Check{
						testAccChangeGuardrailValue(awstypes.ChangeGuardrailNameNsOcclusionCheck, awstypes.ChangeGuardrailStatusEnabled),
					})),
				},
			},
			{
				// Import records every optional guardrail, not only the configured one.
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"change_guardrail", names.AttrForceDestroy},
			},
			{
				// Removing the block stops managing the guardrail and leaves it as it is.
				Config: testAccZoneConfig_basic(zoneName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("change_guardrail"), knownvalue.SetExact([]knownvalue.Check{
						testAccChangeGuardrailValue(awstypes.ChangeGuardrailNameNsOcclusionCheck, awstypes.ChangeGuardrailStatusEnabled),
					})),
				},
			},
			{
				Config:      testAccZoneConfig_changeGuardrail(zoneName, awstypes.ChangeGuardrailNameAliasTargetCheck, awstypes.ChangeGuardrailStatusEnabled),
				ExpectError: regexache.MustCompile(`change guardrail ALIAS_TARGET_CHECK is set by the tier`),
			},
			{
				Config:      testAccZoneConfig_changeGuardrail(zoneName, awstypes.ChangeGuardrailNameAliasTargetCheck, awstypes.ChangeGuardrailStatusDisabled),
				ExpectError: regexache.MustCompile(`change guardrail ALIAS_TARGET_CHECK is set by the tier`),
			},
			{
				// Route 53 rejects any write of an ADVANCED-only guardrail on STANDARD, so DISABLED ones are recorded but not sent.
				Config: testAccZoneConfig_changeGuardrails(zoneName, awstypes.HostedZoneTierStandard,
					awstypes.ChangeGuardrail{Name: awstypes.ChangeGuardrailNameNsOcclusionCheck, Status: awstypes.ChangeGuardrailStatusEnabled},
					awstypes.ChangeGuardrail{Name: awstypes.ChangeGuardrailNameActiveRecordCheck, Status: awstypes.ChangeGuardrailStatusDisabled},
					awstypes.ChangeGuardrail{Name: awstypes.ChangeGuardrailNameActiveDelegationCheck, Status: awstypes.ChangeGuardrailStatusDisabled},
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("change_guardrail"), knownvalue.SetExact([]knownvalue.Check{
						testAccChangeGuardrailValue(awstypes.ChangeGuardrailNameNsOcclusionCheck, awstypes.ChangeGuardrailStatusEnabled),
						testAccChangeGuardrailValue(awstypes.ChangeGuardrailNameActiveRecordCheck, awstypes.ChangeGuardrailStatusDisabled),
						testAccChangeGuardrailValue(awstypes.ChangeGuardrailNameActiveDelegationCheck, awstypes.ChangeGuardrailStatusDisabled),
					})),
				},
			},
		},
	})
}

func TestAccRoute53Zone_ChangeGuardrails_standardCreateDisabled(t *testing.T) {
	ctx := acctest.Context(t)
	var zone route53.GetHostedZoneOutput
	resourceName := "aws_route53_zone.test"
	zoneName := acctest.RandomDomainName(t)
	activeRecord, activeDelegation := awstypes.ChangeGuardrailNameActiveRecordCheck, awstypes.ChangeGuardrailNameActiveDelegationCheck
	disabled := awstypes.ChangeGuardrailStatusDisabled

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckZoneDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				// Route 53 rejects ADVANCED-only guardrails in CreateHostedZone on STANDARD, even DISABLED ones.
				Config: testAccZoneConfig_changeGuardrails(zoneName, awstypes.HostedZoneTierStandard,
					awstypes.ChangeGuardrail{Name: activeRecord, Status: disabled},
					awstypes.ChangeGuardrail{Name: activeDelegation, Status: disabled},
				),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckZoneExists(ctx, t, resourceName, &zone),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("hosted_zone_tier"), tfknownvalue.StringExact(awstypes.HostedZoneTierStandard)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("change_guardrail"), knownvalue.SetExact([]knownvalue.Check{
						testAccChangeGuardrailValue(activeRecord, disabled),
						testAccChangeGuardrailValue(activeDelegation, disabled),
					})),
				},
			},
		},
	})
}

func TestAccRoute53Zone_ForceDestroy_changeGuardrails(t *testing.T) {
	ctx := acctest.Context(t)
	var zone route53.GetHostedZoneOutput
	resourceName := "aws_route53_zone.test"
	zoneName := acctest.RandomDomainName(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckZoneDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccZoneConfig_forceDestroyChangeGuardrails(zoneName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckZoneExists(ctx, t, resourceName, &zone),
					// 99 records sort before the alias target, so force_destroy deletes the
					// target in the first batch of 100 while the alias is still there.
					testAccCreateRandomRecordsInZoneID(ctx, t, &zone, 99),
					testAccCreateAliasRecordPairInZoneID(ctx, t, &zone),
				),
			},
			{
				// A guardrail rejection is surfaced, not worked around.
				Config:      testAccZoneConfig_forceDestroyChangeGuardrails(zoneName),
				Destroy:     true,
				ExpectError: regexache.MustCompile(`deleting Route53 Hosted Zone \(.+\) resource record sets`),
			},
			{
				// ALIAS_TARGET_CHECK can't be disabled by accounts owned by AWS, so remove the alias for the final destroy.
				PreConfig: testAccDeleteAliasRecordInZoneID(ctx, t, &zone),
				Config:    testAccZoneConfig_forceDestroyChangeGuardrails(zoneName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckZoneExists(ctx, t, resourceName, &zone),
				),
			},
		},
	})
}

func TestAccRoute53Zone_publicDNSFallback(t *testing.T) {
	ctx := acctest.Context(t)
	var zone route53.GetHostedZoneOutput
	resourceName := "aws_route53_zone.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	zoneName := acctest.RandomDomainName(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckZoneDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config:      testAccZoneConfig_publicDNSFallbackPublicZone(zoneName),
				ExpectError: regexache.MustCompile(`enable_public_dns_fallback is supported only for private hosted zones`),
			},
			{
				Config: testAccZoneConfig_publicDNSFallback(rName, zoneName, awstypes.HostedZoneTierAdvanced, acctest.CtTrue),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckZoneExists(ctx, t, resourceName, &zone),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("enable_public_dns_fallback"), knownvalue.Bool(true)),
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrForceDestroy},
			},
			{
				// Fallback is on in state; moving to STANDARD without turning it off fails at plan.
				Config:      testAccZoneConfig_publicDNSFallback(rName, zoneName, awstypes.HostedZoneTierStandard, "null"),
				ExpectError: regexache.MustCompile(`enable_public_dns_fallback requires hosted_zone_tier`),
			},
			{
				// Turning fallback off and downgrading in one apply.
				Config: testAccZoneConfig_publicDNSFallback(rName, zoneName, awstypes.HostedZoneTierStandard, acctest.CtFalse),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckZoneExists(ctx, t, resourceName, &zone),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("hosted_zone_tier"), tfknownvalue.StringExact(awstypes.HostedZoneTierStandard)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("enable_public_dns_fallback"), knownvalue.Bool(false)),
				},
			},
		},
	})
}

func TestAccRoute53Zone_nameUpdate(t *testing.T) {
	ctx := acctest.Context(t)
	var zone1, zone2 route53.GetHostedZoneOutput
	resourceName := "aws_route53_zone.test"
	zoneName1 := acctest.RandomDomainName(t)
	zoneName2 := acctest.RandomDomainName(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckZoneDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccZoneConfig_basic(zoneName1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckZoneExists(ctx, t, resourceName, &zone1),
					resource.TestCheckResourceAttr(resourceName, names.AttrName, zoneName1),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
			},
			{
				Config: testAccZoneConfig_basic(zoneName2),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckZoneExists(ctx, t, resourceName, &zone2),
					resource.TestCheckResourceAttr(resourceName, names.AttrName, zoneName2),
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

func testAccCheckZoneDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).Route53Client(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_route53_zone" {
				continue
			}

			_, err := tfroute53.FindHostedZoneByID(ctx, conn, rs.Primary.ID)

			if retry.NotFound(err) {
				continue
			}

			if err != nil {
				return err
			}

			return fmt.Errorf("Route53 Hosted Zone %s still exists", rs.Primary.ID)
		}

		return nil
	}
}

func testAccCreateRandomRecordsInZoneID(ctx context.Context, t *testing.T, zone *route53.GetHostedZoneOutput, recordsCount int) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).Route53Client(ctx)

		var changes []awstypes.Change
		if recordsCount > 100 {
			return fmt.Errorf("Route53 API only allows 100 record sets in a single batch")
		}
		for range recordsCount {
			changes = append(changes, awstypes.Change{
				Action: awstypes.ChangeActionUpsert,
				ResourceRecordSet: &awstypes.ResourceRecordSet{
					Name: aws.String(fmt.Sprintf("%d-tf-acc-random.%s", acctest.RandInt(t), *zone.HostedZone.Name)),
					Type: awstypes.RRTypeCname,
					ResourceRecords: []awstypes.ResourceRecord{
						{Value: aws.String(fmt.Sprintf("random.%s", *zone.HostedZone.Name))},
					},
					TTL: aws.Int64(30),
				},
			})
		}

		input := &route53.ChangeResourceRecordSetsInput{
			HostedZoneId: zone.HostedZone.Id,
			ChangeBatch: &awstypes.ChangeBatch{
				Comment: aws.String("Generated by Terraform"),
				Changes: changes,
			},
		}
		output, err := conn.ChangeResourceRecordSets(ctx, input)

		if err != nil {
			return err
		}

		timeout := 30 * time.Minute
		if output.ChangeInfo != nil {
			if _, err := tfroute53.WaitChangeInsync(ctx, conn, aws.ToString(output.ChangeInfo.Id), timeout); err != nil {
				return err
			}
		}

		return nil
	}
}

func testAccCheckZoneExists(ctx context.Context, t *testing.T, n string, v *route53.GetHostedZoneOutput) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).Route53Client(ctx)

		output, err := tfroute53.FindHostedZoneByID(ctx, conn, rs.Primary.ID)

		if err != nil {
			return err
		}

		*v = *output

		return nil
	}
}

func testAccCheckZoneAssociatesVPC(n string, zone *route53.GetHostedZoneOutput) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		for _, vpc := range zone.VPCs {
			if aws.ToString(vpc.VPCId) == rs.Primary.ID {
				return nil
			}
		}

		return fmt.Errorf("VPC: %s is not associated to Zone: %v", n, tfroute53.CleanZoneID(aws.ToString(zone.HostedZone.Id)))
	}
}

func testAccCheckDomainName(zone *route53.GetHostedZoneOutput, domain string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if zone.HostedZone.Name == nil {
			return fmt.Errorf("Empty name in HostedZone for domain %s", domain)
		}

		if aws.ToString(zone.HostedZone.Name) == domain {
			return nil
		}

		return fmt.Errorf("Invalid domain name. Expected %s is %s", domain, *zone.HostedZone.Name)
	}
}

func testAccZoneConfig_basic(zoneName string) string {
	return fmt.Sprintf(`
resource "aws_route53_zone" "test" {
  name = "%[1]s."
}
`, zoneName)
}

func testAccZoneConfig_multiple(domainName string) string {
	return fmt.Sprintf(`
resource "aws_route53_zone" "test" {
  count = 5

  name = "subdomain${count.index}.%[1]s"
}
`, domainName)
}

func testAccZoneConfig_comment(zoneName, comment string) string {
	return fmt.Sprintf(`
resource "aws_route53_zone" "test" {
  comment = %[1]q
  name    = "%[2]s."
}
`, comment, zoneName)
}

func testAccZoneConfig_delegationSetID(zoneName string) string {
	return fmt.Sprintf(`
resource "aws_route53_delegation_set" "test" {}

resource "aws_route53_zone" "test" {
  delegation_set_id = aws_route53_delegation_set.test.id
  name              = "%[1]s."
}
`, zoneName)
}

func testAccZoneConfig_forceDestroy(zoneName string) string {
	return fmt.Sprintf(`
resource "aws_route53_zone" "test" {
  force_destroy = true
  name          = "%[1]s"
}
`, zoneName)
}

func testAccZoneConfig_forceDestroyTrailingPeriod(zoneName string) string {
	return fmt.Sprintf(`
resource "aws_route53_zone" "test" {
  force_destroy = true
  name          = "%[1]s."
}
`, zoneName)
}

func testAccZoneConfig_tags1(zoneName, tag1Key, tag1Value string) string {
	return fmt.Sprintf(`
resource "aws_route53_zone" "test" {
  name = "%[1]s."

  tags = {
    %[2]q = %[3]q
  }
}
`, zoneName, tag1Key, tag1Value)
}

func testAccZoneConfig_tags2(zoneName, tag1Key, tag1Value, tag2Key, tag2Value string) string {
	return fmt.Sprintf(`
resource "aws_route53_zone" "test" {
  name = "%[1]s."

  tags = {
    %[2]q = %[3]q
    %[4]q = %[5]q
  }
}
`, zoneName, tag1Key, tag1Value, tag2Key, tag2Value)
}

func testAccZoneConfig_vpcSingle(rName, zoneName string) string {
	return fmt.Sprintf(`
resource "aws_vpc" "test1" {
  cidr_block = "10.1.0.0/16"

  tags = {
    Name = %[1]q
  }
}

resource "aws_route53_zone" "test" {
  name = "%[2]s."

  vpc {
    vpc_id = aws_vpc.test1.id
  }
}
`, rName, zoneName)
}

func testAccZoneConfig_vpcMultiple(rName, zoneName string) string {
	return fmt.Sprintf(`
resource "aws_vpc" "test1" {
  cidr_block = "10.1.0.0/16"

  tags = {
    Name = %[1]q
  }
}

resource "aws_vpc" "test2" {
  cidr_block = "10.2.0.0/16"

  tags = {
    Name = %[1]q
  }
}

resource "aws_route53_zone" "test" {
  name = "%[2]s."

  vpc {
    vpc_id = aws_vpc.test1.id
  }

  vpc {
    vpc_id = aws_vpc.test2.id
  }
}
`, rName, zoneName)
}

func testAccZoneConfig_vpcSingle_forceDestroy(rName, zoneName string) string {
	return fmt.Sprintf(`
resource "aws_vpc" "test1" {
  cidr_block = "10.1.0.0/16"

  tags = {
    Name = %[1]q
  }
}

resource "aws_route53_zone" "test" {
  force_destroy = true
  name          = "%[2]s."

  vpc {
    vpc_id = aws_vpc.test1.id
  }
}
`, rName, zoneName)
}

func testAccZoneConfig_hostedZoneTier(zoneName string, tier awstypes.HostedZoneTier) string {
	return fmt.Sprintf(`
resource "aws_route53_zone" "test" {
  name = "%[1]s."

  hosted_zone_tier = %[2]q
}
`, zoneName, tier)
}

func testAccZoneConfig_enableAcceleratedRecovery(zoneName1, zoneName2 string, enableAcceleratedRecovery bool) string {
	return fmt.Sprintf(`
resource "aws_route53_zone" "test1" {
  name = "%[1]s."

  enable_accelerated_recovery = %[3]t
}
resource "aws_route53_zone" "test2" {
  name = "%[2]s."

  enable_accelerated_recovery = %[3]t
}
`, zoneName1, zoneName2, enableAcceleratedRecovery)
}

func testAccChangeGuardrailValue(name awstypes.ChangeGuardrailName, status awstypes.ChangeGuardrailStatus) knownvalue.Check {
	return knownvalue.ObjectExact(map[string]knownvalue.Check{
		names.AttrName:   tfknownvalue.StringExact(name),
		names.AttrStatus: tfknownvalue.StringExact(status),
	})
}

const (
	testAccAliasTargetRecordPrefix = "zzz-target."
	testAccAliasRecordPrefix       = "zzzz-alias."
)

// testAccDeleteAliasRecordInZoneID deletes the alias record created by testAccCreateAliasRecordPairInZoneID.
func testAccDeleteAliasRecordInZoneID(ctx context.Context, t *testing.T, zone *route53.GetHostedZoneOutput) func() {
	return func() {
		conn := acctest.ProviderMeta(ctx, t).Route53Client(ctx)

		zoneName := aws.ToString(zone.HostedZone.Name)
		input := route53.ChangeResourceRecordSetsInput{
			HostedZoneId: zone.HostedZone.Id,
			ChangeBatch: &awstypes.ChangeBatch{
				Comment: aws.String("Deleted by Terraform"),
				Changes: []awstypes.Change{
					{
						Action: awstypes.ChangeActionDelete,
						ResourceRecordSet: &awstypes.ResourceRecordSet{
							Name: aws.String(testAccAliasRecordPrefix + zoneName),
							Type: awstypes.RRTypeA,
							AliasTarget: &awstypes.AliasTarget{
								DNSName:              aws.String(testAccAliasTargetRecordPrefix + zoneName),
								EvaluateTargetHealth: false,
								HostedZoneId:         aws.String(tfroute53.CleanZoneID(aws.ToString(zone.HostedZone.Id))),
							},
						},
					},
				},
			},
		}
		output, err := conn.ChangeResourceRecordSets(ctx, &input)

		if err != nil {
			t.Fatalf("deleting alias record: %s", err)
		}

		if output.ChangeInfo != nil {
			if _, err := tfroute53.WaitChangeInsync(ctx, conn, aws.ToString(output.ChangeInfo.Id), 30*time.Minute); err != nil {
				t.Fatalf("waiting for alias record deletion: %s", err)
			}
		}
	}
}

// testAccCreateAliasRecordPairInZoneID creates an A record and an alias A record pointing at it.
// Route 53 lists record sets in ASCII order of the reversed labels, so the target sorts after
// numeric-prefixed names and the alias sorts after the target.
func testAccCreateAliasRecordPairInZoneID(ctx context.Context, t *testing.T, zone *route53.GetHostedZoneOutput) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).Route53Client(ctx)

		zoneName := aws.ToString(zone.HostedZone.Name)
		targetName := testAccAliasTargetRecordPrefix + zoneName
		input := route53.ChangeResourceRecordSetsInput{
			HostedZoneId: zone.HostedZone.Id,
			ChangeBatch: &awstypes.ChangeBatch{
				Comment: aws.String("Generated by Terraform"),
				Changes: []awstypes.Change{
					{
						Action: awstypes.ChangeActionUpsert,
						ResourceRecordSet: &awstypes.ResourceRecordSet{
							Name: aws.String(targetName),
							Type: awstypes.RRTypeA,
							ResourceRecords: []awstypes.ResourceRecord{
								{Value: aws.String("192.0.2.1")},
							},
							TTL: aws.Int64(30),
						},
					},
					{
						Action: awstypes.ChangeActionUpsert,
						ResourceRecordSet: &awstypes.ResourceRecordSet{
							Name: aws.String(testAccAliasRecordPrefix + zoneName),
							Type: awstypes.RRTypeA,
							AliasTarget: &awstypes.AliasTarget{
								DNSName:              aws.String(targetName),
								EvaluateTargetHealth: false,
								HostedZoneId:         aws.String(tfroute53.CleanZoneID(aws.ToString(zone.HostedZone.Id))),
							},
						},
					},
				},
			},
		}
		output, err := conn.ChangeResourceRecordSets(ctx, &input)

		if err != nil {
			return err
		}

		if output.ChangeInfo != nil {
			if _, err := tfroute53.WaitChangeInsync(ctx, conn, aws.ToString(output.ChangeInfo.Id), 30*time.Minute); err != nil {
				return err
			}
		}

		return nil
	}
}

func testAccZoneConfig_changeGuardrails(zoneName string, tier awstypes.HostedZoneTier, guardrails ...awstypes.ChangeGuardrail) string {
	var blocks strings.Builder
	for _, v := range guardrails {
		fmt.Fprintf(&blocks, `
  change_guardrail {
    name   = %[1]q
    status = %[2]q
  }
`, v.Name, v.Status)
	}

	return fmt.Sprintf(`
resource "aws_route53_zone" "test" {
  name = "%[1]s."

  hosted_zone_tier = %[2]q

%[3]s
}
`, zoneName, tier, blocks.String())
}

func testAccZoneConfig_changeGuardrail(zoneName string, name awstypes.ChangeGuardrailName, status awstypes.ChangeGuardrailStatus) string {
	return fmt.Sprintf(`
resource "aws_route53_zone" "test" {
  name = "%[1]s."

  change_guardrail {
    name   = %[2]q
    status = %[3]q
  }
}
`, zoneName, name, status)
}

func testAccZoneConfig_forceDestroyChangeGuardrails(zoneName string) string {
	return fmt.Sprintf(`
resource "aws_route53_zone" "test" {
  force_destroy = true
  name          = "%[1]s."

  hosted_zone_tier = "ADVANCED"

  change_guardrail {
    name   = "ALIAS_TARGET_CHECK"
    status = "ENABLED"
  }
}
`, zoneName)
}

func testAccZoneConfig_publicDNSFallbackPublicZone(zoneName string) string {
	return fmt.Sprintf(`
resource "aws_route53_zone" "test" {
  name = "%[1]s."

  hosted_zone_tier           = "ADVANCED"
  enable_public_dns_fallback = true
}
`, zoneName)
}

func testAccZoneConfig_publicDNSFallback(rName, zoneName string, tier awstypes.HostedZoneTier, publicDNSFallback string) string {
	return fmt.Sprintf(`
resource "aws_vpc" "test1" {
  cidr_block = "10.1.0.0/16"

  tags = {
    Name = %[1]q
  }
}

resource "aws_route53_zone" "test" {
  name = "%[2]s."

  hosted_zone_tier           = %[3]q
  enable_public_dns_fallback = %[4]s

  vpc {
    vpc_id = aws_vpc.test1.id
  }
}
`, rName, zoneName, tier, publicDNSFallback)
}

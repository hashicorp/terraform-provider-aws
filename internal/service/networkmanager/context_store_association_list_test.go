// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package networkmanager_test

import (
	"testing"

	"github.com/YakDriver/regexache"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/querycheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	tfknownvalue "github.com/hashicorp/terraform-provider-aws/internal/acctest/knownvalue"
	tfquerycheck "github.com/hashicorp/terraform-provider-aws/internal/acctest/querycheck"
	tfqueryfilter "github.com/hashicorp/terraform-provider-aws/internal/acctest/queryfilter"
	tfstatecheck "github.com/hashicorp/terraform-provider-aws/internal/acctest/statecheck"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func testAccContextStoreAssociation_listSerial(t *testing.T) {
	t.Helper()

	testCases := map[string]func(t *testing.T){
		acctest.CtBasic:   testAccContextStoreAssociation_List_basic,
		"includeResource": testAccContextStoreAssociation_List_includeResource,
	}

	acctest.RunSerialTests1Level(t, testCases, 0)
}

func testAccContextStoreAssociation_List_basic(t *testing.T) {
	ctx := acctest.Context(t)

	resourceName1 := "aws_networkmanager_context_store_association.test[0]"
	resourceName2 := "aws_networkmanager_context_store_association.test[1]"
	listResourceName := "aws_networkmanager_context_store_association.test"

	identity1 := tfstatecheck.Identity()
	identity2 := tfstatecheck.Identity()

	transitGatewayARNRegexp := tfknownvalue.RegionalARNRegexp("ec2", regexache.MustCompile(`transit-gateway/tgw-[0-9a-f]+`))

	acctest.Test(ctx, t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.NetworkManagerServiceID),
		CheckDestroy:             testAccCheckContextStoreAssociationDestroy(ctx, t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		Steps: []resource.TestStep{
			// Step 1: Setup
			{
				ConfigDirectory: config.StaticDirectory("testdata/ContextStoreAssociation/list_basic/"),
				ConfigVariables: config.Variables{
					"resource_count": config.IntegerVariable(2),
				},
				ConfigStateChecks: []statecheck.StateCheck{
					identity1.GetIdentity(resourceName1),
					identity2.GetIdentity(resourceName2),
				},
			},

			// Step 2: Query
			{
				Query:           true,
				ConfigDirectory: config.StaticDirectory("testdata/ContextStoreAssociation/list_basic/"),
				ConfigVariables: config.Variables{
					"resource_count": config.IntegerVariable(2),
				},
				QueryResultChecks: []querycheck.QueryResultCheck{
					querycheck.ExpectLength(listResourceName, 2),

					tfquerycheck.ExpectIdentityFunc(listResourceName, identity1.Checks()),
					querycheck.ExpectResourceDisplayName(listResourceName, tfqueryfilter.ByResourceIdentityFunc(identity1.Checks()), transitGatewayARNRegexp),
					tfquerycheck.ExpectNoResourceObject(listResourceName, tfqueryfilter.ByResourceIdentityFunc(identity1.Checks())),

					tfquerycheck.ExpectIdentityFunc(listResourceName, identity2.Checks()),
					querycheck.ExpectResourceDisplayName(listResourceName, tfqueryfilter.ByResourceIdentityFunc(identity2.Checks()), transitGatewayARNRegexp),
					tfquerycheck.ExpectNoResourceObject(listResourceName, tfqueryfilter.ByResourceIdentityFunc(identity2.Checks())),
				},
			},
		},
	})
}

func testAccContextStoreAssociation_List_includeResource(t *testing.T) {
	ctx := acctest.Context(t)

	resourceName1 := "aws_networkmanager_context_store_association.test[0]"
	listResourceName := "aws_networkmanager_context_store_association.test"

	identity1 := tfstatecheck.Identity()

	transitGatewayARNRegexp := tfknownvalue.RegionalARNRegexp("ec2", regexache.MustCompile(`transit-gateway/tgw-[0-9a-f]+`))

	acctest.Test(ctx, t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.NetworkManagerServiceID),
		CheckDestroy:             testAccCheckContextStoreAssociationDestroy(ctx, t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		Steps: []resource.TestStep{
			// Step 1: Setup
			{
				ConfigDirectory: config.StaticDirectory("testdata/ContextStoreAssociation/list_include_resource/"),
				ConfigVariables: config.Variables{
					"resource_count": config.IntegerVariable(1),
				},
				ConfigStateChecks: []statecheck.StateCheck{
					identity1.GetIdentity(resourceName1),
				},
			},

			// Step 2: Query
			{
				Query:           true,
				ConfigDirectory: config.StaticDirectory("testdata/ContextStoreAssociation/list_include_resource/"),
				ConfigVariables: config.Variables{
					"resource_count": config.IntegerVariable(1),
				},
				QueryResultChecks: []querycheck.QueryResultCheck{
					tfquerycheck.ExpectIdentityFunc(listResourceName, identity1.Checks()),
					querycheck.ExpectResourceDisplayName(listResourceName, tfqueryfilter.ByResourceIdentityFunc(identity1.Checks()), transitGatewayARNRegexp),
					querycheck.ExpectResourceKnownValues(listResourceName, tfqueryfilter.ByResourceIdentityFunc(identity1.Checks()), []querycheck.KnownValueCheck{
						tfquerycheck.KnownValueCheck(tfjsonpath.New("context_store_id"), knownvalue.StringRegexp(regexache.MustCompile(`^context-store-[0-9a-f]+$`))),
						tfquerycheck.KnownValueCheck(tfjsonpath.New(names.AttrCreatedAt), knownvalue.NotNull()),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("transit_gateway_arn"), transitGatewayARNRegexp),
					}),
				},
			},
		},
	})
}

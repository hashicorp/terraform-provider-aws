// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cognitoidp_test

import (
	"fmt"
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

func TestAccCognitoIDPUserPoolClientSessionConfiguration_List_basic(t *testing.T) {
	ctx := acctest.Context(t)

	resourceName1 := "aws_cognito_user_pool_client_session_configuration.test[0]"
	resourceName2 := "aws_cognito_user_pool_client_session_configuration.test[1]"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	identity1 := tfstatecheck.Identity()
	identity2 := tfstatecheck.Identity()
	liteUserPoolID := tfstatecheck.StateValue()
	liteClientID := tfstatecheck.StateValue()

	acctest.ParallelTest(ctx, t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.CognitoIDPServiceID),
		CheckDestroy:             testAccCheckUserPoolClientSessionConfigurationDestroy(ctx, t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		Steps: []resource.TestStep{
			// Step 1: Setup
			{
				ConfigDirectory: config.StaticDirectory("testdata/UserPoolClientSessionConfiguration/list_basic/"),
				ConfigVariables: config.Variables{
					acctest.CtRName:  config.StringVariable(rName),
					"resource_count": config.IntegerVariable(2),
				},
				ConfigStateChecks: []statecheck.StateCheck{
					identity1.GetIdentity(resourceName1),
					statecheck.ExpectKnownValue(resourceName1, tfjsonpath.New(names.AttrClientID), knownvalue.NotNull()),

					identity2.GetIdentity(resourceName2),
					statecheck.ExpectKnownValue(resourceName2, tfjsonpath.New(names.AttrClientID), knownvalue.NotNull()),

					liteUserPoolID.GetStateValue("aws_cognito_user_pool.lite", tfjsonpath.New(names.AttrID)),
					liteClientID.GetStateValue("aws_cognito_user_pool_client.lite", tfjsonpath.New(names.AttrID)),
				},
			},

			// Step 2: Query
			{
				Query:           true,
				ConfigDirectory: config.StaticDirectory("testdata/UserPoolClientSessionConfiguration/list_basic/"),
				ConfigVariables: config.Variables{
					acctest.CtRName:  config.StringVariable(rName),
					"resource_count": config.IntegerVariable(2),
				},
				QueryResultChecks: []querycheck.QueryResultCheck{
					tfquerycheck.ExpectIdentityFunc("aws_cognito_user_pool_client_session_configuration.test", identity1.Checks()),
					querycheck.ExpectResourceDisplayName("aws_cognito_user_pool_client_session_configuration.test", tfqueryfilter.ByResourceIdentityFunc(identity1.Checks()), knownvalue.StringRegexp(regexache.MustCompile(fmt.Sprintf(`^%s-0 \([0-9a-z]+\)$`, rName)))),
					tfquerycheck.ExpectNoResourceObject("aws_cognito_user_pool_client_session_configuration.test", tfqueryfilter.ByResourceIdentityFunc(identity1.Checks())),

					tfquerycheck.ExpectIdentityFunc("aws_cognito_user_pool_client_session_configuration.test", identity2.Checks()),
					querycheck.ExpectResourceDisplayName("aws_cognito_user_pool_client_session_configuration.test", tfqueryfilter.ByResourceIdentityFunc(identity2.Checks()), knownvalue.StringRegexp(regexache.MustCompile(fmt.Sprintf(`^%s-1 \([0-9a-z]+\)$`, rName)))),
					tfquerycheck.ExpectNoResourceObject("aws_cognito_user_pool_client_session_configuration.test", tfqueryfilter.ByResourceIdentityFunc(identity2.Checks())),

					// The session configuration of an app client in a user pool on the Lite feature plan can't be changed, so it must not be listed.
					querycheck.ExpectNoIdentity("aws_cognito_user_pool_client_session_configuration.test", map[string]knownvalue.Check{
						names.AttrAccountID:  tfknownvalue.AccountID(),
						names.AttrRegion:     knownvalue.StringExact(acctest.Region()),
						names.AttrUserPoolID: liteUserPoolID.ValueCheck(),
						names.AttrClientID:   liteClientID.ValueCheck(),
					}),
				},
			},
		},
	})
}

func TestAccCognitoIDPUserPoolClientSessionConfiguration_List_includeResource(t *testing.T) {
	ctx := acctest.Context(t)

	resourceName1 := "aws_cognito_user_pool_client_session_configuration.test[0]"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	identity1 := tfstatecheck.Identity()
	userPoolID1 := tfstatecheck.StateValue()
	clientID1 := tfstatecheck.StateValue()

	acctest.ParallelTest(ctx, t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.CognitoIDPServiceID),
		CheckDestroy:             testAccCheckUserPoolClientSessionConfigurationDestroy(ctx, t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		Steps: []resource.TestStep{
			// Step 1: Setup
			{
				ConfigDirectory: config.StaticDirectory("testdata/UserPoolClientSessionConfiguration/list_include_resource/"),
				ConfigVariables: config.Variables{
					acctest.CtRName:  config.StringVariable(rName),
					"resource_count": config.IntegerVariable(1),
				},
				ConfigStateChecks: []statecheck.StateCheck{
					identity1.GetIdentity(resourceName1),
					userPoolID1.GetStateValue(resourceName1, tfjsonpath.New(names.AttrUserPoolID)),
					clientID1.GetStateValue(resourceName1, tfjsonpath.New(names.AttrClientID)),
				},
			},

			// Step 2: Query
			{
				Query:           true,
				ConfigDirectory: config.StaticDirectory("testdata/UserPoolClientSessionConfiguration/list_include_resource/"),
				ConfigVariables: config.Variables{
					acctest.CtRName:  config.StringVariable(rName),
					"resource_count": config.IntegerVariable(1),
				},
				QueryResultChecks: []querycheck.QueryResultCheck{
					tfquerycheck.ExpectIdentityFunc("aws_cognito_user_pool_client_session_configuration.test", identity1.Checks()),
					querycheck.ExpectResourceKnownValues("aws_cognito_user_pool_client_session_configuration.test", tfqueryfilter.ByResourceIdentityFunc(identity1.Checks()), []querycheck.KnownValueCheck{
						tfquerycheck.KnownValueCheck(tfjsonpath.New(names.AttrRegion), knownvalue.StringExact(acctest.Region())),
						tfquerycheck.KnownValueCheck(tfjsonpath.New(names.AttrUserPoolID), userPoolID1.ValueCheck()),
						tfquerycheck.KnownValueCheck(tfjsonpath.New(names.AttrClientID), clientID1.ValueCheck()),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("sso_session"), knownvalue.ListExact([]knownvalue.Check{
							knownvalue.ObjectExact(map[string]knownvalue.Check{
								"max_validity_minutes": knownvalue.Int32Exact(30),
							}),
						})),
					}),
				},
			},
		},
	})
}

func TestAccCognitoIDPUserPoolClientSessionConfiguration_List_regionOverride(t *testing.T) {
	ctx := acctest.Context(t)

	resourceName1 := "aws_cognito_user_pool_client_session_configuration.test[0]"
	resourceName2 := "aws_cognito_user_pool_client_session_configuration.test[1]"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	identity1 := tfstatecheck.Identity()
	identity2 := tfstatecheck.Identity()

	acctest.ParallelTest(ctx, t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.CognitoIDPServiceID),
		CheckDestroy:             acctest.CheckDestroyNoop,
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		Steps: []resource.TestStep{
			// Step 1: Setup
			{
				ConfigDirectory: config.StaticDirectory("testdata/UserPoolClientSessionConfiguration/list_region_override/"),
				ConfigVariables: config.Variables{
					acctest.CtRName:  config.StringVariable(rName),
					"resource_count": config.IntegerVariable(2),
					"region":         config.StringVariable(acctest.AlternateRegion()),
				},
				ConfigStateChecks: []statecheck.StateCheck{
					identity1.GetIdentity(resourceName1),
					statecheck.ExpectKnownValue(resourceName1, tfjsonpath.New(names.AttrRegion), knownvalue.StringExact(acctest.AlternateRegion())),

					identity2.GetIdentity(resourceName2),
					statecheck.ExpectKnownValue(resourceName2, tfjsonpath.New(names.AttrRegion), knownvalue.StringExact(acctest.AlternateRegion())),
				},
			},

			// Step 2: Query
			{
				Query:           true,
				ConfigDirectory: config.StaticDirectory("testdata/UserPoolClientSessionConfiguration/list_region_override/"),
				ConfigVariables: config.Variables{
					acctest.CtRName:  config.StringVariable(rName),
					"resource_count": config.IntegerVariable(2),
					"region":         config.StringVariable(acctest.AlternateRegion()),
				},
				QueryResultChecks: []querycheck.QueryResultCheck{
					tfquerycheck.ExpectIdentityFunc("aws_cognito_user_pool_client_session_configuration.test", identity1.Checks()),

					tfquerycheck.ExpectIdentityFunc("aws_cognito_user_pool_client_session_configuration.test", identity2.Checks()),
				},
			},
		},
	})
}

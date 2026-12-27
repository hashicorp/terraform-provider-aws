// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package context_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/YakDriver/regexache"
	awscontext "github.com/aws/aws-sdk-go-v2/service/context"
	awstypes "github.com/aws/aws-sdk-go-v2/service/context/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	tfknownvalue "github.com/hashicorp/terraform-provider-aws/internal/acctest/knownvalue"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfcontext "github.com/hashicorp/terraform-provider-aws/internal/service/context"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccContextOntology_basic(t *testing.T) {
	ctx := acctest.Context(t)
	var v awscontext.GetOntologyOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_context_ontology.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ContextServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckOntologyDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccOntologyConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckOntologyExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrARN), tfknownvalue.RegionalARNRegexp("context", regexache.MustCompile(`ontology/.+`))),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrName), knownvalue.StringExact(rName)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("ontology_id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("source_format"), tfknownvalue.StringExact(awstypes.OntologySourceFormatTurtle)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrStatus), tfknownvalue.StringExact(awstypes.OntologyStatusPublished)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrTags), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrVersion), knownvalue.NotNull()),
					statecheck.ExpectIdentityValueMatchesState(resourceName, tfjsonpath.New("ontology_id")),
				},
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "ontology_id"),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "ontology_id",
			},
		},
	})
}

func TestAccContextOntology_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	var v awscontext.GetOntologyOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_context_ontology.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ContextServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckOntologyDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccOntologyConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckOntologyExists(ctx, t, resourceName, &v),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfcontext.ResourceOntology, resourceName),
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

func TestAccContextOntology_description(t *testing.T) {
	ctx := acctest.Context(t)
	var v awscontext.GetOntologyOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_context_ontology.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ContextServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckOntologyDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccOntologyConfig_description(rName, "first"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckOntologyExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.StringExact("first")),
				},
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "ontology_id"),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "ontology_id",
			},
			{
				Config: testAccOntologyConfig_description(rName, "second"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckOntologyExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionReplace),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.StringExact("second")),
				},
			},
		},
	})
}

func testAccCheckOntologyDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).ContextClient(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_context_ontology" {
				continue
			}

			_, err := tfcontext.FindOntologyByID(ctx, conn, rs.Primary.Attributes["ontology_id"])

			if retry.NotFound(err) {
				continue
			}

			if err != nil {
				return err
			}

			return fmt.Errorf("Context Ontology %s still exists", rs.Primary.Attributes["ontology_id"])
		}

		return nil
	}
}

func testAccCheckOntologyExists(ctx context.Context, t *testing.T, n string, v *awscontext.GetOntologyOutput) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).ContextClient(ctx)

		output, err := tfcontext.FindOntologyByID(ctx, conn, rs.Primary.Attributes["ontology_id"])

		if err != nil {
			return err
		}

		*v = *output

		return nil
	}
}

func testAccPreCheck(ctx context.Context, t *testing.T) {
	conn := acctest.ProviderMeta(ctx, t).ContextClient(ctx)

	var input awscontext.ListOntologiesInput
	_, err := conn.ListOntologies(ctx, &input)

	if acctest.PreCheckSkipError(err) {
		t.Skipf("skipping acceptance testing: %s", err)
	}

	if err != nil {
		t.Fatalf("unexpected PreCheck error: %s", err)
	}
}

const testAccOntologySource = `
    @prefix owl: <http://www.w3.org/2002/07/owl#> .
    @prefix rdfs: <http://www.w3.org/2000/01/rdf-schema#> .
    @prefix ex: <http://example.com/ontology#> .

    <http://example.com/ontology> a owl:Ontology .

    ex:Customer a owl:Class ;
      rdfs:label "Customer" .
`

func testAccOntologyConfig_basic(rName string) string {
	return fmt.Sprintf(`
resource "aws_context_ontology" "test" {
  name   = %[1]q
  source = <<-EOT
%[2]s
  EOT
}
`, rName, testAccOntologySource)
}

func testAccOntologyConfig_description(rName, description string) string {
	return fmt.Sprintf(`
resource "aws_context_ontology" "test" {
  name        = %[1]q
  description = %[3]q
  source      = <<-EOT
%[2]s
  EOT
}
`, rName, testAccOntologySource, description)
}

// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package athena_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfathena "github.com/hashicorp/terraform-provider-aws/internal/service/athena"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccAthenaDataCatalog_basic(t *testing.T) {
	ctx := acctest.Context(t)
	rName := "tf-test-" + acctest.RandString(t, 8)
	resourceName := "aws_athena_data_catalog.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AthenaServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckDataCatalogDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccDataCatalogConfig_basic(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDataCatalogExists(ctx, t, resourceName),
					acctest.CheckResourceAttrRegionalARN(ctx, resourceName, names.AttrARN, "athena", fmt.Sprintf("datacatalog/%s", rName)),
					resource.TestCheckResourceAttr(resourceName, names.AttrName, rName),
					resource.TestCheckResourceAttr(resourceName, names.AttrType, "LAMBDA"),
					resource.TestCheckResourceAttr(resourceName, names.AttrDescription, "A test data catalog"),
					resource.TestCheckResourceAttr(resourceName, "parameters.%", "1"),
					resource.TestCheckResourceAttr(resourceName, "parameters.function", "arn:aws:lambda:us-east-1:123456789012:function:test-function"), //lintignore:AWSAT003,AWSAT005
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "0"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrParameters},
			},
		},
	})
}

func TestAccAthenaDataCatalog_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	rName := "tf-test-" + acctest.RandString(t, 8)
	resourceName := "aws_athena_data_catalog.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AthenaServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckDataCatalogDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccDataCatalogConfig_basic(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDataCatalogExists(ctx, t, resourceName),
					acctest.CheckSDKResourceDisappears(ctx, t, tfathena.ResourceDataCatalog(), resourceName),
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

func TestAccAthenaDataCatalog_tags(t *testing.T) {
	ctx := acctest.Context(t)
	rName := "tf-test-" + acctest.RandString(t, 8)
	resourceName := "aws_athena_data_catalog.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AthenaServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckDataCatalogDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccDataCatalogConfig_tags1(rName, acctest.CtKey1, acctest.CtValue1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDataCatalogExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "1"),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsKey1, acctest.CtValue1),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrParameters},
			},
			{
				Config: testAccDataCatalogConfig_tags2(rName, acctest.CtKey1, acctest.CtValue1Updated, acctest.CtKey2, acctest.CtValue2),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDataCatalogExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "2"),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsKey1, acctest.CtValue1Updated),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsKey2, acctest.CtValue2),
				),
			},
			{
				Config: testAccDataCatalogConfig_tags1(rName, acctest.CtKey2, acctest.CtValue2),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDataCatalogExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "1"),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsKey2, acctest.CtValue2),
				),
			},
		},
	})
}

func TestAccAthenaDataCatalog_type_lambda(t *testing.T) {
	ctx := acctest.Context(t)
	rName := "tf-test-" + acctest.RandString(t, 8)
	resourceName := "aws_athena_data_catalog.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AthenaServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckDataCatalogDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccDataCatalogConfig_typeLambda(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDataCatalogExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, names.AttrDescription, "A test data catalog using Lambda"),
					resource.TestCheckResourceAttr(resourceName, names.AttrType, "LAMBDA"),
					resource.TestCheckResourceAttr(resourceName, "parameters.%", "2"),
					resource.TestCheckResourceAttr(resourceName, "parameters.metadata-function", "arn:aws:lambda:us-east-1:123456789012:function:test-function"), //lintignore:AWSAT003,AWSAT005
					resource.TestCheckResourceAttr(resourceName, "parameters.record-function", "arn:aws:lambda:us-east-1:123456789012:function:test-function"),   //lintignore:AWSAT003,AWSAT005
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrParameters},
			},
		},
	})
}

func TestAccAthenaDataCatalog_type_hive(t *testing.T) {
	ctx := acctest.Context(t)
	rName := "tf-test-" + acctest.RandString(t, 8)
	resourceName := "aws_athena_data_catalog.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AthenaServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckDataCatalogDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccDataCatalogConfig_typeHive(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDataCatalogExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, names.AttrDescription, "A test data catalog using Hive"),
					resource.TestCheckResourceAttr(resourceName, names.AttrType, "HIVE"),
					resource.TestCheckResourceAttr(resourceName, "parameters.%", "1"),
					resource.TestCheckResourceAttr(resourceName, "parameters.metadata-function", "arn:aws:lambda:us-east-1:123456789012:function:test-function"), //lintignore:AWSAT003,AWSAT005
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrParameters},
			},
		},
	})
}

func TestAccAthenaDataCatalog_type_glue(t *testing.T) {
	ctx := acctest.Context(t)
	rName := "tf-test-" + acctest.RandString(t, 8)
	resourceName := "aws_athena_data_catalog.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AthenaServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckDataCatalogDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccDataCatalogConfig_typeGlue(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDataCatalogExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, names.AttrDescription, "A test data catalog using Glue"),
					resource.TestCheckResourceAttr(resourceName, names.AttrType, "GLUE"),
					resource.TestCheckResourceAttr(resourceName, "parameters.%", "1"),
					resource.TestCheckResourceAttr(resourceName, "parameters.catalog-id", acctest.Ct12Digit),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrParameters},
			},
		},
	})
}

func TestAccAthenaDataCatalog_type_federated(t *testing.T) {
	ctx := acctest.Context(t)
	rName := "tf-test-" + acctest.RandString(t, 8)
	resourceName := "aws_athena_data_catalog.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AthenaServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckDataCatalogDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccDataCatalogConfig_typeFederated(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDataCatalogExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, names.AttrDescription, "A test data catalog using a federated connector"),
					resource.TestCheckResourceAttr(resourceName, names.AttrType, "FEDERATED"),
					resource.TestCheckResourceAttr(resourceName, "parameters.%", "2"),
					resource.TestCheckResourceAttr(resourceName, "parameters.connection-type", "DYNAMODB"),
					resource.TestCheckResourceAttr(resourceName, "parameters.connection-properties", fmt.Sprintf(`{"spill_bucket":%q,"spill_prefix":"athena-spill"}`, rName)),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrParameters},
			},
		},
	})
}

func TestAccAthenaDataCatalog_parameters(t *testing.T) {
	ctx := acctest.Context(t)
	rName := "tf-test-" + acctest.RandString(t, 8)
	resourceName := "aws_athena_data_catalog.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AthenaServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckDataCatalogDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccDataCatalogConfig_parameters(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDataCatalogExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "parameters.%", "1"),
					resource.TestCheckResourceAttr(resourceName, "parameters.function", "arn:aws:lambda:us-east-1:123456789012:function:test-function-1"), //lintignore:AWSAT003,AWSAT005
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrParameters},
			},
			{
				Config: testAccDataCatalogConfig_parametersUpdated(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDataCatalogExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "parameters.%", "2"),
					resource.TestCheckResourceAttr(resourceName, "parameters.metadata-function", "arn:aws:lambda:us-east-1:123456789012:function:test-function-2"), //lintignore:AWSAT003,AWSAT005
					resource.TestCheckResourceAttr(resourceName, "parameters.record-function", "arn:aws:lambda:us-east-1:123456789012:function:test-function-2"),   //lintignore:AWSAT003,AWSAT005
				),
			},
		},
	})
}

func testAccCheckDataCatalogExists(ctx context.Context, t *testing.T, n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).AthenaClient(ctx)

		_, err := tfathena.FindDataCatalogByName(ctx, conn, rs.Primary.ID)

		return err
	}
}

func testAccCheckDataCatalogDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).AthenaClient(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_athena_data_catalog" {
				continue
			}

			_, err := tfathena.FindDataCatalogByName(ctx, conn, rs.Primary.ID)

			if retry.NotFound(err) {
				continue
			}

			if err != nil {
				return err
			}

			return fmt.Errorf("Athena Data Catalog %s still exists", rs.Primary.ID)
		}

		return nil
	}
}

func testAccDataCatalogConfig_basic(rName string) string {
	//lintignore:AWSAT003,AWSAT005
	return fmt.Sprintf(`
resource "aws_athena_data_catalog" "test" {
  name        = %[1]q
  description = "A test data catalog"
  type        = "LAMBDA"

  parameters = {
    "function" = "arn:aws:lambda:us-east-1:123456789012:function:test-function"
  }
}
`, rName)
}

func testAccDataCatalogConfig_tags1(rName, tagKey1, tagValue1 string) string {
	//lintignore:AWSAT003,AWSAT005
	return fmt.Sprintf(`
resource "aws_athena_data_catalog" "test" {
  name = %[1]q
  type = "LAMBDA"

  description = "Testing tags"

  parameters = {
    "function" = "arn:aws:lambda:us-east-1:123456789012:function:test-function"
  }

  tags = {
    %[2]q = %[3]q
  }
}
`, rName, tagKey1, tagValue1)
}

func testAccDataCatalogConfig_tags2(rName, tagKey1, tagValue1, tagKey2, tagValue2 string) string {
	//lintignore:AWSAT003,AWSAT005
	return fmt.Sprintf(`
resource "aws_athena_data_catalog" "test" {
  name = %[1]q
  type = "LAMBDA"

  description = "Testing tags"

  parameters = {
    "function" = "arn:aws:lambda:us-east-1:123456789012:function:test-function"
  }

  tags = {
    %[2]q = %[3]q
    %[4]q = %[5]q
  }
}
`, rName, tagKey1, tagValue1, tagKey2, tagValue2)
}

func testAccDataCatalogConfig_typeLambda(rName string) string {
	//lintignore:AWSAT003,AWSAT005
	return fmt.Sprintf(`
resource "aws_athena_data_catalog" "test" {
  name        = %[1]q
  description = "A test data catalog using Lambda"
  type        = "LAMBDA"

  parameters = {
    "metadata-function" = "arn:aws:lambda:us-east-1:123456789012:function:test-function"
    "record-function"   = "arn:aws:lambda:us-east-1:123456789012:function:test-function"
  }
}
`, rName)
}

func testAccDataCatalogConfig_typeHive(rName string) string {
	//lintignore:AWSAT003,AWSAT005
	return fmt.Sprintf(`
resource "aws_athena_data_catalog" "test" {
  name        = %[1]q
  description = "A test data catalog using Hive"
  type        = "HIVE"

  parameters = {
    "metadata-function" = "arn:aws:lambda:us-east-1:123456789012:function:test-function"
  }
}
`, rName)
}

func testAccDataCatalogConfig_typeGlue(rName string) string {
	return fmt.Sprintf(`
resource "aws_athena_data_catalog" "test" {
  name        = %[1]q
  description = "A test data catalog using Glue"
  type        = "GLUE"

  parameters = {
    "catalog-id" = "123456789012"
  }
}
`, rName)
}

func testAccDataCatalogConfig_typeFederated(rName string) string {
	return fmt.Sprintf(`
resource "aws_athena_data_catalog" "test" {
  name        = %[1]q
  description = "A test data catalog using a federated connector"
  type        = "FEDERATED"

  parameters = {
    "connection-type" = "DYNAMODB"
    "connection-properties" = jsonencode({
      spill_bucket = aws_s3_bucket.test.bucket
      spill_prefix = "athena-spill"
    })
  }
}

resource "aws_s3_bucket" "test" {
  bucket        = %[1]q
  force_destroy = true
}
`, rName)
}

func testAccDataCatalogConfig_parameters(rName string) string {
	//lintignore:AWSAT003,AWSAT005
	return fmt.Sprintf(`
resource "aws_athena_data_catalog" "test" {
  name        = %[1]q
  description = "Testing parameters attribute"
  type        = "LAMBDA"

  parameters = {
    "function" = "arn:aws:lambda:us-east-1:123456789012:function:test-function-1"
  }
}
`, rName)
}

func testAccDataCatalogConfig_parametersUpdated(rName string) string {
	//lintignore:AWSAT003,AWSAT005
	return fmt.Sprintf(`
resource "aws_athena_data_catalog" "test" {
  name        = %[1]q
  description = "Testing parameters attribute"
  type        = "LAMBDA"

  parameters = {
    "metadata-function" = "arn:aws:lambda:us-east-1:123456789012:function:test-function-2"
    "record-function"   = "arn:aws:lambda:us-east-1:123456789012:function:test-function-2"
  }
}
`, rName)
}

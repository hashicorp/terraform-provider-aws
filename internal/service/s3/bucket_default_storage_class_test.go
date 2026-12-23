// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package s3_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	awstypes "github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	tfs3 "github.com/hashicorp/terraform-provider-aws/internal/service/s3"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccS3BucketDefaultStorageClass_basic(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	const resourceName = "aws_s3_bucket_default_storage_class.test"
	var config awstypes.DefaultStorageClassConfiguration

	checkClass := func(want awstypes.BucketDefaultStorageClass) resource.TestCheckFunc {
		return resource.ComposeAggregateTestCheckFunc(
			testAccCheckBucketDefaultStorageClassExists(ctx, t, "aws_s3_bucket.test", &config),
			func(*terraform.State) error {
				if config.DefaultStorageClass != want {
					return fmt.Errorf("expected bucket default %s, got %s", want, config.DefaultStorageClass)
				}
				return nil
			},
		)
	}
	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.S3ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckBucketDefaultStorageClassDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccBucketDefaultStorageClassConfig_basic(rName, "STANDARD"),
				Check:  checkClass(awstypes.BucketDefaultStorageClassStandard),
			},
			{
				Config: testAccBucketDefaultStorageClassConfig_basic(rName, "INTELLIGENT_TIERING"),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
				}},
				Check: resource.ComposeAggregateTestCheckFunc(
					checkClass(awstypes.BucketDefaultStorageClassIntelligentTiering),
					resource.TestCheckResourceAttr(resourceName, "default_storage_class", "INTELLIGENT_TIERING"),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, names.AttrBucket),
				ImportStateVerifyIdentifierAttribute: names.AttrBucket,
			},
			{
				Config: testAccBucketConfig_basic(rName),
				Check:  checkClass(awstypes.BucketDefaultStorageClassStandard),
			},
		},
	})
}

// S3 always returns a default for an existing bucket, so only the parent can disappear.
func TestAccS3BucketDefaultStorageClass_disappears_Bucket(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	const resourceName = "aws_s3_bucket_default_storage_class.test"
	var config awstypes.DefaultStorageClassConfiguration

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.S3ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckBucketDefaultStorageClassDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccBucketDefaultStorageClassConfig_basic(rName, "INTELLIGENT_TIERING"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckBucketDefaultStorageClassExists(ctx, t, resourceName, &config),
					acctest.CheckSDKResourceDisappears(ctx, t, tfs3.ResourceBucket(), "aws_s3_bucket.test"),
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

func testAccCheckBucketDefaultStorageClassExists(ctx context.Context, t *testing.T, n string, v *awstypes.DefaultStorageClassConfiguration) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("resource %s missing from state", n)
		}
		bucket := rs.Primary.Attributes[names.AttrBucket]
		out, err := acctest.ProviderMeta(ctx, t).S3Client(ctx).GetBucketDefaultStorageClass(ctx, &s3.GetBucketDefaultStorageClassInput{Bucket: aws.String(bucket)})
		if err != nil {
			return err
		}
		if out.DefaultStorageClassConfiguration == nil {
			return fmt.Errorf("missing default storage class for %s", bucket)
		}
		*v = *out.DefaultStorageClassConfiguration
		return nil
	}
}

func testAccCheckBucketDefaultStorageClassDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return testAccCheckBucketDestroy(ctx, t)
}

func testAccBucketDefaultStorageClassConfig_basic(rName, class string) string {
	return testAccBucketConfig_basic(rName) + fmt.Sprintf(`
resource "aws_s3_bucket_default_storage_class" "test" {
  bucket                = aws_s3_bucket.test.bucket
  default_storage_class = %q
}
`, class)
}

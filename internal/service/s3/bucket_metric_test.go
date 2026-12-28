// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package s3_test

import (
	"context"
	"fmt"
	"math/rand" // nosemgrep: go.lang.security.audit.crypto.math_random.math-random-used -- Test code generating random account IDs
	"testing"

	"github.com/YakDriver/regexache"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/hashicorp/aws-sdk-go-base/v2/endpoints"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfs3 "github.com/hashicorp/terraform-provider-aws/internal/service/s3"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccS3BucketMetric_basic(t *testing.T) {
	ctx := acctest.Context(t)
	var conf types.MetricsConfiguration
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_s3_bucket_metric.test"
	metricName := t.Name()

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.S3ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckBucketMetricDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccBucketMetricConfig_noFilter(rName, metricName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckBucketMetricsExistsConfig(ctx, t, resourceName, &conf),
					resource.TestCheckResourceAttr(resourceName, names.AttrBucket, rName),
					resource.TestCheckResourceAttr(resourceName, "filter.#", "0"),
					resource.TestCheckResourceAttr(resourceName, names.AttrName, metricName),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// Reference: https://github.com/hashicorp/terraform-provider-aws/issues/11813
// Disallow Empty filter block
func TestAccS3BucketMetric_withEmptyFilter(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	metricName := t.Name()

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.S3ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckBucketMetricDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config:      testAccBucketMetricConfig_emptyFilter(rName, metricName),
				ExpectError: regexache.MustCompile(`(?is)one of.*must be specified`),
			},
		},
	})
}

func TestAccS3BucketMetric_withFilterAccessPoint(t *testing.T) {
	ctx := acctest.Context(t)
	var conf types.MetricsConfiguration
	rInt := acctest.RandInt(t)
	resourceName := "aws_s3_bucket_metric.test"
	bucketName := fmt.Sprintf("tf-acc-%d", rInt)
	metricName := t.Name()
	baseAccessPointArn := generateARN("aws:s3", endpoints.UsEast1RegionID, "accesspoint")
	accessPoint := fmt.Sprintf("%s/ap-%d", baseAccessPointArn, rInt)
	accessPointUpdate := fmt.Sprintf("%s/ap-update-%d", baseAccessPointArn, rInt)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.S3ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckBucketMetricDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccBucketMetricConfig_filterAccessPoint(bucketName, metricName, accessPoint),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckBucketMetricsExistsConfig(ctx, t, resourceName, &conf),
					resource.TestCheckResourceAttr(resourceName, "filter.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "filter.0.access_point", accessPoint),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.%", "0"),
				),
			},
			{
				Config: testAccBucketMetricConfig_filterAccessPoint(bucketName, metricName, accessPointUpdate),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckBucketMetricsExistsConfig(ctx, t, resourceName, &conf),
					resource.TestCheckResourceAttr(resourceName, "filter.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "filter.0.access_point", accessPointUpdate),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.%", "0"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccS3BucketMetric_withFilterAccessPointAndPrefixAndMultiTags(t *testing.T) {
	ctx := acctest.Context(t)
	var conf types.MetricsConfiguration
	rInt := acctest.RandInt(t)
	resourceName := "aws_s3_bucket_metric.test"
	bucketName := fmt.Sprintf("tf-acc-%d", rInt)
	metricName := t.Name()
	baseAccessPointArn := generateARN("aws:s3", endpoints.UsEast1RegionID, "accesspoint")
	accessPoint := fmt.Sprintf("%s/ap-%d", baseAccessPointArn, rInt)
	accessPointUpdate := fmt.Sprintf("%s/ap-update-%d", baseAccessPointArn, rInt)
	prefix := fmt.Sprintf("prefix-%d/", rInt)
	prefixUpdate := fmt.Sprintf("prefix-update-%d/", rInt)
	tag1 := fmt.Sprintf("tag1-%d", rInt)
	tag1Update := fmt.Sprintf("tag1-update-%d", rInt)
	tag2 := fmt.Sprintf("tag2-%d", rInt)
	tag2Update := fmt.Sprintf("tag2-update-%d", rInt)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.S3ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckBucketMetricDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccBucketMetricConfig_filterAccessPointAndPrefixAndMultipleTags(bucketName, metricName, accessPoint, prefix, tag1, tag2),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckBucketMetricsExistsConfig(ctx, t, resourceName, &conf),
					resource.TestCheckResourceAttr(resourceName, "filter.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "filter.0.access_point", accessPoint),
					resource.TestCheckResourceAttr(resourceName, "filter.0.prefix", prefix),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.%", "2"),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.tag1", tag1),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.tag2", tag2),
				),
			},
			{
				Config: testAccBucketMetricConfig_filterAccessPointAndPrefixAndMultipleTags(bucketName, metricName, accessPointUpdate, prefixUpdate, tag1Update, tag2Update),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckBucketMetricsExistsConfig(ctx, t, resourceName, &conf),
					resource.TestCheckResourceAttr(resourceName, "filter.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "filter.0.access_point", accessPointUpdate),
					resource.TestCheckResourceAttr(resourceName, "filter.0.prefix", prefixUpdate),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.%", "2"),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.tag1", tag1Update),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.tag2", tag2Update),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccS3BucketMetric_withFilterAccessPointAndPrefixAndSingleTag(t *testing.T) {
	ctx := acctest.Context(t)
	var conf types.MetricsConfiguration
	rInt := acctest.RandInt(t)
	resourceName := "aws_s3_bucket_metric.test"
	bucketName := fmt.Sprintf("tf-acc-%d", rInt)
	metricName := t.Name()
	baseAccessPointArn := generateARN("aws:s3", endpoints.UsEast1RegionID, "accesspoint")
	accessPoint := fmt.Sprintf("%s/ap-%d", baseAccessPointArn, rInt)
	accessPointUpdate := fmt.Sprintf("%s/ap-update-%d", baseAccessPointArn, rInt)
	prefix := fmt.Sprintf("prefix-%d/", rInt)
	prefixUpdate := fmt.Sprintf("prefix-update-%d/", rInt)
	tag1 := fmt.Sprintf("tag-%d", rInt)
	tag1Update := fmt.Sprintf("tag-update-%d", rInt)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.S3ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckBucketMetricDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccBucketMetricConfig_filterAccessPointAndPrefixAndSingleTag(bucketName, metricName, accessPoint, prefix, tag1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckBucketMetricsExistsConfig(ctx, t, resourceName, &conf),
					resource.TestCheckResourceAttr(resourceName, "filter.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "filter.0.access_point", accessPoint),
					resource.TestCheckResourceAttr(resourceName, "filter.0.prefix", prefix),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.%", "1"),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.tag1", tag1),
				),
			},
			{
				Config: testAccBucketMetricConfig_filterAccessPointAndPrefixAndSingleTag(bucketName, metricName, accessPointUpdate, prefixUpdate, tag1Update),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckBucketMetricsExistsConfig(ctx, t, resourceName, &conf),
					resource.TestCheckResourceAttr(resourceName, "filter.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "filter.0.access_point", accessPointUpdate),
					resource.TestCheckResourceAttr(resourceName, "filter.0.prefix", prefixUpdate),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.%", "1"),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.tag1", tag1Update),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccS3BucketMetric_withFilterAccessPointAndPrefix(t *testing.T) {
	ctx := acctest.Context(t)
	var conf types.MetricsConfiguration
	rInt := acctest.RandInt(t)
	resourceName := "aws_s3_bucket_metric.test"
	bucketName := fmt.Sprintf("tf-acc-%d", rInt)
	metricName := t.Name()
	baseAccessPointArn := generateARN("aws:s3", endpoints.UsEast1RegionID, "accesspoint")
	accessPoint := fmt.Sprintf("%s/ap-%d", baseAccessPointArn, rInt)
	accessPointUpdate := fmt.Sprintf("%s/ap-update-%d", baseAccessPointArn, rInt)
	prefix := fmt.Sprintf("prefix-%d/", rInt)
	prefixUpdate := fmt.Sprintf("prefix-update-%d/", rInt)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.S3ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckBucketMetricDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccBucketMetricConfig_filterAccessPointAndPrefix(bucketName, metricName, accessPoint, prefix),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckBucketMetricsExistsConfig(ctx, t, resourceName, &conf),
					resource.TestCheckResourceAttr(resourceName, "filter.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "filter.0.access_point", accessPoint),
					resource.TestCheckResourceAttr(resourceName, "filter.0.prefix", prefix),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.%", "0"),
				),
			},
			{
				Config: testAccBucketMetricConfig_filterAccessPointAndPrefix(bucketName, metricName, accessPointUpdate, prefixUpdate),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckBucketMetricsExistsConfig(ctx, t, resourceName, &conf),
					resource.TestCheckResourceAttr(resourceName, "filter.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "filter.0.access_point", accessPointUpdate),
					resource.TestCheckResourceAttr(resourceName, "filter.0.prefix", prefixUpdate),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.%", "0"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccS3BucketMetric_withFilterAccessPointAndMultipleTags(t *testing.T) {
	ctx := acctest.Context(t)
	var conf types.MetricsConfiguration
	rInt := acctest.RandInt(t)
	resourceName := "aws_s3_bucket_metric.test"
	bucketName := fmt.Sprintf("tf-acc-%d", rInt)
	metricName := t.Name()
	baseAccessPointArn := generateARN("aws:s3", endpoints.UsEast1RegionID, "accesspoint")
	accessPoint := fmt.Sprintf("%s/ap-%d", baseAccessPointArn, rInt)
	accessPointUpdate := fmt.Sprintf("%s/ap-update-%d", baseAccessPointArn, rInt)
	tag1 := fmt.Sprintf("tag1-%d", rInt)
	tag1Update := fmt.Sprintf("tag1-update-%d", rInt)
	tag2 := fmt.Sprintf("tag2-%d", rInt)
	tag2Update := fmt.Sprintf("tag2-update-%d", rInt)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.S3ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckBucketMetricDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccBucketMetricConfig_filterAccessPointAndMultipleTags(bucketName, metricName, accessPoint, tag1, tag2),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckBucketMetricsExistsConfig(ctx, t, resourceName, &conf),
					resource.TestCheckResourceAttr(resourceName, "filter.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "filter.0.access_point", accessPoint),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.%", "2"),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.tag1", tag1),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.tag2", tag2),
				),
			},
			{
				Config: testAccBucketMetricConfig_filterAccessPointAndMultipleTags(bucketName, metricName, accessPointUpdate, tag1Update, tag2Update),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckBucketMetricsExistsConfig(ctx, t, resourceName, &conf),
					resource.TestCheckResourceAttr(resourceName, "filter.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "filter.0.access_point", accessPointUpdate),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.%", "2"),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.tag1", tag1Update),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.tag2", tag2Update),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccS3BucketMetric_withFilterAccessPointAndSingleTag(t *testing.T) {
	ctx := acctest.Context(t)
	var conf types.MetricsConfiguration
	rInt := acctest.RandInt(t)
	resourceName := "aws_s3_bucket_metric.test"
	bucketName := fmt.Sprintf("tf-acc-%d", rInt)
	metricName := t.Name()
	baseAccessPointArn := generateARN("aws:s3", endpoints.UsEast1RegionID, "accesspoint")
	accessPoint := fmt.Sprintf("%s/ap-%d", baseAccessPointArn, rInt)
	accessPointUpdate := fmt.Sprintf("%s/ap-update-%d", baseAccessPointArn, rInt)
	tag1 := fmt.Sprintf("tag-%d", rInt)
	tag1Update := fmt.Sprintf("tag-update-%d", rInt)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.S3ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckBucketMetricDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccBucketMetricConfig_filterAccessPointAndSingleTag(bucketName, metricName, accessPoint, tag1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckBucketMetricsExistsConfig(ctx, t, resourceName, &conf),
					resource.TestCheckResourceAttr(resourceName, "filter.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "filter.0.access_point", accessPoint),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.%", "1"),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.tag1", tag1),
				),
			},
			{
				Config: testAccBucketMetricConfig_filterAccessPointAndSingleTag(bucketName, metricName, accessPointUpdate, tag1Update),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckBucketMetricsExistsConfig(ctx, t, resourceName, &conf),
					resource.TestCheckResourceAttr(resourceName, "filter.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "filter.0.access_point", accessPointUpdate),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.%", "1"),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.tag1", tag1Update),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccS3BucketMetric_withFilterPrefix(t *testing.T) {
	ctx := acctest.Context(t)
	var conf types.MetricsConfiguration
	rInt := acctest.RandInt(t)
	resourceName := "aws_s3_bucket_metric.test"
	bucketName := fmt.Sprintf("tf-acc-%d", rInt)
	metricName := t.Name()
	prefix := fmt.Sprintf("prefix-%d/", rInt)
	prefixUpdate := fmt.Sprintf("prefix-update-%d/", rInt)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.S3ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckBucketMetricDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccBucketMetricConfig_filterPrefix(bucketName, metricName, prefix),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckBucketMetricsExistsConfig(ctx, t, resourceName, &conf),
					resource.TestCheckResourceAttr(resourceName, "filter.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "filter.0.prefix", prefix),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.%", "0"),
				),
			},
			{
				Config: testAccBucketMetricConfig_filterPrefix(bucketName, metricName, prefixUpdate),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckBucketMetricsExistsConfig(ctx, t, resourceName, &conf),
					resource.TestCheckResourceAttr(resourceName, "filter.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "filter.0.prefix", prefixUpdate),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.%", "0"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccS3BucketMetric_withFilterPrefixAndMultipleTags(t *testing.T) {
	ctx := acctest.Context(t)
	var conf types.MetricsConfiguration
	rInt := acctest.RandInt(t)
	resourceName := "aws_s3_bucket_metric.test"
	bucketName := fmt.Sprintf("tf-acc-%d", rInt)
	metricName := t.Name()
	prefix := fmt.Sprintf("prefix-%d/", rInt)
	prefixUpdate := fmt.Sprintf("prefix-update-%d/", rInt)
	tag1 := fmt.Sprintf("tag1-%d", rInt)
	tag1Update := fmt.Sprintf("tag1-update-%d", rInt)
	tag2 := fmt.Sprintf("tag2-%d", rInt)
	tag2Update := fmt.Sprintf("tag2-update-%d", rInt)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.S3ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckBucketMetricDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccBucketMetricConfig_filterPrefixAndMultipleTags(bucketName, metricName, prefix, tag1, tag2),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckBucketMetricsExistsConfig(ctx, t, resourceName, &conf),
					resource.TestCheckResourceAttr(resourceName, "filter.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "filter.0.prefix", prefix),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.%", "2"),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.tag1", tag1),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.tag2", tag2),
				),
			},
			{
				Config: testAccBucketMetricConfig_filterPrefixAndMultipleTags(bucketName, metricName, prefixUpdate, tag1Update, tag2Update),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckBucketMetricsExistsConfig(ctx, t, resourceName, &conf),
					resource.TestCheckResourceAttr(resourceName, "filter.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "filter.0.prefix", prefixUpdate),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.%", "2"),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.tag1", tag1Update),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.tag2", tag2Update),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccS3BucketMetric_withFilterPrefixAndSingleTag(t *testing.T) {
	ctx := acctest.Context(t)
	var conf types.MetricsConfiguration
	rInt := acctest.RandInt(t)
	resourceName := "aws_s3_bucket_metric.test"
	bucketName := fmt.Sprintf("tf-acc-%d", rInt)
	metricName := t.Name()
	prefix := fmt.Sprintf("prefix-%d/", rInt)
	prefixUpdate := fmt.Sprintf("prefix-update-%d/", rInt)
	tag1 := fmt.Sprintf("tag-%d", rInt)
	tag1Update := fmt.Sprintf("tag-update-%d", rInt)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.S3ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckBucketMetricDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccBucketMetricConfig_filterPrefixAndSingleTag(bucketName, metricName, prefix, tag1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckBucketMetricsExistsConfig(ctx, t, resourceName, &conf),
					resource.TestCheckResourceAttr(resourceName, "filter.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "filter.0.prefix", prefix),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.%", "1"),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.tag1", tag1),
				),
			},
			{
				Config: testAccBucketMetricConfig_filterPrefixAndSingleTag(bucketName, metricName, prefixUpdate, tag1Update),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckBucketMetricsExistsConfig(ctx, t, resourceName, &conf),
					resource.TestCheckResourceAttr(resourceName, "filter.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "filter.0.prefix", prefixUpdate),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.%", "1"),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.tag1", tag1Update),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccS3BucketMetric_withFilterMultipleTags(t *testing.T) {
	ctx := acctest.Context(t)
	var conf types.MetricsConfiguration
	rInt := acctest.RandInt(t)
	resourceName := "aws_s3_bucket_metric.test"
	bucketName := fmt.Sprintf("tf-acc-%d", rInt)
	metricName := t.Name()
	tag1 := fmt.Sprintf("tag1-%d", rInt)
	tag1Update := fmt.Sprintf("tag1-update-%d", rInt)
	tag2 := fmt.Sprintf("tag2-%d", rInt)
	tag2Update := fmt.Sprintf("tag2-update-%d", rInt)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.S3ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckBucketMetricDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccBucketMetricConfig_filterMultipleTags(bucketName, metricName, tag1, tag2),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckBucketMetricsExistsConfig(ctx, t, resourceName, &conf),
					resource.TestCheckResourceAttr(resourceName, "filter.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "filter.0.prefix", ""),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.%", "2"),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.tag1", tag1),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.tag2", tag2),
				),
			},
			{
				Config: testAccBucketMetricConfig_filterMultipleTags(bucketName, metricName, tag1Update, tag2Update),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckBucketMetricsExistsConfig(ctx, t, resourceName, &conf),
					resource.TestCheckResourceAttr(resourceName, "filter.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "filter.0.prefix", ""),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.%", "2"),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.tag1", tag1Update),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.tag2", tag2Update),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccS3BucketMetric_withFilterSingleTag(t *testing.T) {
	ctx := acctest.Context(t)
	var conf types.MetricsConfiguration
	rInt := acctest.RandInt(t)
	resourceName := "aws_s3_bucket_metric.test"
	bucketName := fmt.Sprintf("tf-acc-%d", rInt)
	metricName := t.Name()
	tag1 := fmt.Sprintf("tag-%d", rInt)
	tag1Update := fmt.Sprintf("tag-update-%d", rInt)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.S3ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckBucketMetricDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccBucketMetricConfig_filterSingleTag(bucketName, metricName, tag1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckBucketMetricsExistsConfig(ctx, t, resourceName, &conf),
					resource.TestCheckResourceAttr(resourceName, "filter.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "filter.0.prefix", ""),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.%", "1"),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.tag1", tag1),
				),
			},
			{
				Config: testAccBucketMetricConfig_filterSingleTag(bucketName, metricName, tag1Update),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckBucketMetricsExistsConfig(ctx, t, resourceName, &conf),
					resource.TestCheckResourceAttr(resourceName, "filter.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "filter.0.prefix", ""),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.%", "1"),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.tag1", tag1Update),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccS3BucketMetric_directoryBucket(t *testing.T) {
	ctx := acctest.Context(t)
	var conf types.MetricsConfiguration
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_s3_bucket_metric.test"
	metricName := t.Name()

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.S3ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckBucketMetricDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccBucketMetricConfig_directoryBucket(rName, metricName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckBucketMetricsExistsConfig(ctx, t, resourceName, &conf),
					resource.TestCheckResourceAttr(resourceName, "filter.#", "0"),
					resource.TestCheckResourceAttr(resourceName, names.AttrName, metricName),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccS3BucketMetric_directoryBucket_filterPrefix(t *testing.T) {
	ctx := acctest.Context(t)
	var conf types.MetricsConfiguration
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_s3_bucket_metric.test"
	metricName := t.Name()
	prefix := "prefix-1/"
	prefixUpdate := "prefix-2/"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccDirectoryBucketPreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.S3ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckBucketMetricDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccBucketMetricConfig_directoryBucketFilterPrefix(rName, metricName, prefix),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckBucketMetricsExistsConfig(ctx, t, resourceName, &conf),
					resource.TestCheckResourceAttr(resourceName, "filter.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "filter.0.prefix", prefix),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.%", "0"),
				),
			},
			{
				Config: testAccBucketMetricConfig_directoryBucketFilterPrefix(rName, metricName, prefixUpdate),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckBucketMetricsExistsConfig(ctx, t, resourceName, &conf),
					resource.TestCheckResourceAttr(resourceName, "filter.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "filter.0.prefix", prefixUpdate),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.%", "0"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccS3BucketMetric_directoryBucket_filterAccessPoint(t *testing.T) {
	ctx := acctest.Context(t)
	var conf types.MetricsConfiguration
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_s3_bucket_metric.test"
	accessPointResourceName := "aws_s3_access_point.test"
	metricName := t.Name()

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccDirectoryBucketPreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.S3ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckBucketMetricDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccBucketMetricConfig_directoryBucketFilterAccessPoint(rName, metricName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckBucketMetricsExistsConfig(ctx, t, resourceName, &conf),
					resource.TestCheckResourceAttr(resourceName, "filter.#", "1"),
					resource.TestCheckResourceAttrPair(resourceName, "filter.0.access_point", accessPointResourceName, names.AttrARN),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.%", "0"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccS3BucketMetric_directoryBucket_filterAccessPointAndPrefix(t *testing.T) {
	ctx := acctest.Context(t)
	var conf types.MetricsConfiguration
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_s3_bucket_metric.test"
	accessPointResourceName := "aws_s3_access_point.test"
	metricName := t.Name()
	prefix := "prefix-1/"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccDirectoryBucketPreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.S3ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckBucketMetricDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccBucketMetricConfig_directoryBucketFilterAccessPointAndPrefix(rName, metricName, prefix),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckBucketMetricsExistsConfig(ctx, t, resourceName, &conf),
					resource.TestCheckResourceAttr(resourceName, "filter.#", "1"),
					resource.TestCheckResourceAttrPair(resourceName, "filter.0.access_point", accessPointResourceName, names.AttrARN),
					resource.TestCheckResourceAttr(resourceName, "filter.0.prefix", prefix),
					resource.TestCheckResourceAttr(resourceName, "filter.0.tags.%", "0"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccS3BucketMetric_directoryBucket_filterTagsNotSupported(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	metricName := t.Name()

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccDirectoryBucketPreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.S3ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckBucketMetricDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config:      testAccBucketMetricConfig_directoryBucketFilterTags(rName, metricName),
				ExpectError: regexache.MustCompile(`MalformedXML`),
			},
		},
	})
}

func testAccBucketMetricConfig_directoryBucketBase(bucketName string) string {
	return acctest.ConfigCompose(testAccDirectoryBucketConfig_baseAZ(bucketName), `
resource "aws_s3_directory_bucket" "test" {
  bucket = local.bucket

  location {
    name = local.location_name
  }
}
`)
}

func testAccBucketMetricConfig_directoryBucket(bucketName, metricName string) string {
	return acctest.ConfigCompose(testAccBucketMetricConfig_directoryBucketBase(bucketName), fmt.Sprintf(`
resource "aws_s3_bucket_metric" "test" {
  bucket = aws_s3_directory_bucket.test.bucket
  name   = %[1]q
}
`, metricName))
}

func testAccBucketMetricConfig_directoryBucketFilterPrefix(bucketName, metricName, prefix string) string {
	return acctest.ConfigCompose(testAccBucketMetricConfig_directoryBucketBase(bucketName), fmt.Sprintf(`
resource "aws_s3_bucket_metric" "test" {
  bucket = aws_s3_directory_bucket.test.bucket
  name   = %[1]q

  filter {
    prefix = %[2]q
  }
}
`, metricName, prefix))
}

func testAccBucketMetricConfig_directoryBucketAccessPointBase(bucketName string) string {
	return acctest.ConfigCompose(testAccBucketMetricConfig_directoryBucketBase(bucketName), fmt.Sprintf(`
resource "aws_s3_access_point" "test" {
  bucket = aws_s3_directory_bucket.test.bucket
  name   = "%[1]s--${local.location_name}--xa-s3"
}
`, bucketName))
}

func testAccBucketMetricConfig_directoryBucketFilterAccessPoint(bucketName, metricName string) string {
	return acctest.ConfigCompose(testAccBucketMetricConfig_directoryBucketAccessPointBase(bucketName), fmt.Sprintf(`
resource "aws_s3_bucket_metric" "test" {
  bucket = aws_s3_directory_bucket.test.bucket
  name   = %[1]q

  filter {
    access_point = aws_s3_access_point.test.arn
  }
}
`, metricName))
}

func testAccBucketMetricConfig_directoryBucketFilterAccessPointAndPrefix(bucketName, metricName, prefix string) string {
	return acctest.ConfigCompose(testAccBucketMetricConfig_directoryBucketAccessPointBase(bucketName), fmt.Sprintf(`
resource "aws_s3_bucket_metric" "test" {
  bucket = aws_s3_directory_bucket.test.bucket
  name   = %[1]q

  filter {
    access_point = aws_s3_access_point.test.arn
    prefix       = %[2]q
  }
}
`, metricName, prefix))
}

func testAccBucketMetricConfig_directoryBucketFilterTags(bucketName, metricName string) string {
	return acctest.ConfigCompose(testAccBucketMetricConfig_directoryBucketBase(bucketName), fmt.Sprintf(`
resource "aws_s3_bucket_metric" "test" {
  bucket = aws_s3_directory_bucket.test.bucket
  name   = %[1]q

  filter {
    tags = {
      "tag1" = "value1"
    }
  }
}
`, metricName))
}

func testAccCheckBucketMetricDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			conn := acctest.ProviderMeta(ctx, t).S3Client(ctx)

			if rs.Type != "aws_s3_bucket_metric" {
				continue
			}

			bucket, name, err := tfs3.BucketMetricParseID(rs.Primary.ID)
			if err != nil {
				return err
			}

			if tfs3.IsDirectoryBucket(bucket) {
				conn = acctest.ProviderMeta(ctx, t).S3ExpressClient(ctx)
			}

			_, err = tfs3.FindMetricsConfiguration(ctx, conn, bucket, name)

			if retry.NotFound(err) {
				continue
			}

			if err != nil {
				return err
			}

			return fmt.Errorf("S3 Bucket Metric %s still exists", rs.Primary.ID)
		}

		return nil
	}
}

func testAccCheckBucketMetricsExistsConfig(ctx context.Context, t *testing.T, n string, v *types.MetricsConfiguration) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		bucket, name, err := tfs3.BucketMetricParseID(rs.Primary.ID)
		if err != nil {
			return err
		}

		conn := acctest.ProviderMeta(ctx, t).S3Client(ctx)
		if tfs3.IsDirectoryBucket(bucket) {
			conn = acctest.ProviderMeta(ctx, t).S3ExpressClient(ctx)
		}

		output, err := tfs3.FindMetricsConfiguration(ctx, conn, bucket, name)

		if err != nil {
			return err
		}

		*v = *output

		return nil
	}
}

func generateARN(partition, region, resource string) string {
	randAccount := fmt.Sprintf("%012d", rand.Intn(1e12)) //nolint:gosec // Weak RNG OK for tests
	return "arn:" + partition + ":" + region + ":" + randAccount + ":" + resource
}

func testAccBucketMetricConfig_base(bucketName string) string {
	return fmt.Sprintf(`
resource "aws_s3_bucket" "bucket" {
  bucket = %[1]q
}
`, bucketName)
}

func testAccBucketMetricConfig_emptyFilter(bucketName, metricName string) string {
	return acctest.ConfigCompose(testAccBucketMetricConfig_base(bucketName), fmt.Sprintf(`
resource "aws_s3_bucket_metric" "test" {
  bucket = aws_s3_bucket.bucket.id
  name   = %[1]q

  filter {}
}
`, metricName))
}

func testAccBucketMetricConfig_filterAccessPoint(bucketName, metricName, accessPoint string) string {
	return acctest.ConfigCompose(testAccBucketMetricConfig_base(bucketName), fmt.Sprintf(`
resource "aws_s3_bucket_metric" "test" {
  bucket = aws_s3_bucket.bucket.id
  name   = %[1]q

  filter {
    access_point = %[2]q
  }
}
`, metricName, accessPoint))
}

func testAccBucketMetricConfig_filterAccessPointAndPrefixAndMultipleTags(bucketName, metricName, accessPoint, prefix, tag1, tag2 string) string {
	return acctest.ConfigCompose(testAccBucketMetricConfig_base(bucketName), fmt.Sprintf(`
resource "aws_s3_bucket_metric" "test" {
  bucket = aws_s3_bucket.bucket.id
  name   = %[1]q

  filter {
    access_point = %[2]q
    prefix       = %[3]q

    tags = {
      "tag1" = %[4]q
      "tag2" = %[5]q
    }
  }
}
`, metricName, accessPoint, prefix, tag1, tag2))
}

func testAccBucketMetricConfig_filterAccessPointAndPrefixAndSingleTag(bucketName, metricName, accessPoint, prefix, tag string) string {
	return acctest.ConfigCompose(testAccBucketMetricConfig_base(bucketName), fmt.Sprintf(`
resource "aws_s3_bucket_metric" "test" {
  bucket = aws_s3_bucket.bucket.id
  name   = %[1]q

  filter {
    access_point = %[2]q
    prefix       = %[3]q

    tags = {
      "tag1" = %[4]q
    }
  }
}
`, metricName, accessPoint, prefix, tag))
}

func testAccBucketMetricConfig_filterAccessPointAndPrefix(bucketName, metricName, accessPoint, prefix string) string {
	return acctest.ConfigCompose(testAccBucketMetricConfig_base(bucketName), fmt.Sprintf(`
resource "aws_s3_bucket_metric" "test" {
  bucket = aws_s3_bucket.bucket.id
  name   = %[1]q

  filter {
    access_point = %[2]q
    prefix       = %[3]q
  }
}
`, metricName, accessPoint, prefix))
}

func testAccBucketMetricConfig_filterAccessPointAndMultipleTags(bucketName, metricName, accessPoint, tag1, tag2 string) string {
	return acctest.ConfigCompose(testAccBucketMetricConfig_base(bucketName), fmt.Sprintf(`
resource "aws_s3_bucket_metric" "test" {
  bucket = aws_s3_bucket.bucket.id
  name   = %[1]q

  filter {
    access_point = %[2]q

    tags = {
      "tag1" = %[3]q
      "tag2" = %[4]q
    }
  }
}
`, metricName, accessPoint, tag1, tag2))
}

func testAccBucketMetricConfig_filterAccessPointAndSingleTag(bucketName, metricName, accessPoint, tag string) string {
	return acctest.ConfigCompose(testAccBucketMetricConfig_base(bucketName), fmt.Sprintf(`
resource "aws_s3_bucket_metric" "test" {
  bucket = aws_s3_bucket.bucket.id
  name   = %[1]q

  filter {
    access_point = %[2]q

    tags = {
      "tag1" = %[3]q
    }
  }
}
`, metricName, accessPoint, tag))
}

func testAccBucketMetricConfig_filterPrefix(bucketName, metricName, prefix string) string {
	return acctest.ConfigCompose(testAccBucketMetricConfig_base(bucketName), fmt.Sprintf(`
resource "aws_s3_bucket_metric" "test" {
  bucket = aws_s3_bucket.bucket.id
  name   = %[1]q

  filter {
    prefix = %[2]q
  }
}
`, metricName, prefix))
}

func testAccBucketMetricConfig_filterPrefixAndMultipleTags(bucketName, metricName, prefix, tag1, tag2 string) string {
	return acctest.ConfigCompose(testAccBucketMetricConfig_base(bucketName), fmt.Sprintf(`
resource "aws_s3_bucket_metric" "test" {
  bucket = aws_s3_bucket.bucket.id
  name   = %[1]q

  filter {
    prefix = %[2]q

    tags = {
      "tag1" = %[3]q
      "tag2" = %[4]q
    }
  }
}
`, metricName, prefix, tag1, tag2))
}

func testAccBucketMetricConfig_filterPrefixAndSingleTag(bucketName, metricName, prefix, tag string) string {
	return acctest.ConfigCompose(testAccBucketMetricConfig_base(bucketName), fmt.Sprintf(`
resource "aws_s3_bucket_metric" "test" {
  bucket = aws_s3_bucket.bucket.id
  name   = %[1]q

  filter {
    prefix = %[2]q

    tags = {
      "tag1" = %[3]q
    }
  }
}
`, metricName, prefix, tag))
}

func testAccBucketMetricConfig_filterMultipleTags(bucketName, metricName, tag1, tag2 string) string {
	return acctest.ConfigCompose(testAccBucketMetricConfig_base(bucketName), fmt.Sprintf(`
resource "aws_s3_bucket_metric" "test" {
  bucket = aws_s3_bucket.bucket.id
  name   = %[1]q

  filter {
    tags = {
      "tag1" = %[2]q
      "tag2" = %[3]q
    }
  }
}
`, metricName, tag1, tag2))
}

func testAccBucketMetricConfig_filterSingleTag(bucketName, metricName, tag string) string {
	return acctest.ConfigCompose(testAccBucketMetricConfig_base(bucketName), fmt.Sprintf(`
resource "aws_s3_bucket_metric" "test" {
  bucket = aws_s3_bucket.bucket.id
  name   = %[1]q

  filter {
    tags = {
      "tag1" = %[2]q
    }
  }
}
`, metricName, tag))
}

func testAccBucketMetricConfig_noFilter(bucketName, metricName string) string {
	return acctest.ConfigCompose(testAccBucketMetricConfig_base(bucketName), fmt.Sprintf(`
resource "aws_s3_bucket_metric" "test" {
  bucket = aws_s3_bucket.bucket.id
  name   = %[1]q
}
`, metricName))
}

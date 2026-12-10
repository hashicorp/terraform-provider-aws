// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package elasticache_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/YakDriver/regexache"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/elasticache"
	awstypes "github.com/aws/aws-sdk-go-v2/service/elasticache/types"
	"github.com/hashicorp/aws-sdk-go-base/v2/endpoints"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/go-version"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfelasticache "github.com/hashicorp/terraform-provider-aws/internal/service/elasticache"
	tfslices "github.com/hashicorp/terraform-provider-aws/internal/slices"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccElastiCacheReplicationGroup_Redis_basic(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_basic_engine(rName, "redis"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "redis"),
					acctest.CheckResourceAttrRegionalARN(ctx, resourceName, names.AttrARN, "elasticache", fmt.Sprintf("replicationgroup:%s", rName)),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "1"),
					resource.TestCheckResourceAttr(resourceName, "multi_az_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "automatic_failover_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "member_clusters.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "num_node_groups", "1"),
					resource.TestCheckResourceAttr(resourceName, "replicas_per_node_group", "0"),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtFalse),
					testCheckEngineStuffRedisDefault(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, names.AttrAutoMinorVersionUpgrade, acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "data_tiering_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "at_rest_encryption_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_mode", ""),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy"},
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_Redis_basic_v5(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_Redis_v5(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "redis"),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, "5.0.6"),
					resource.TestCheckResourceAttr(resourceName, "engine_version_actual", "5.0.6"),
					// Even though it is ignored, the API returns `true` in this case
					resource.TestCheckResourceAttr(resourceName, names.AttrAutoMinorVersionUpgrade, acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "at_rest_encryption_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_mode", ""),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy"},
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_Valkey_basic(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_basic_engine(rName, "valkey"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "valkey"),
					acctest.CheckResourceAttrRegionalARN(ctx, resourceName, names.AttrARN, "elasticache", fmt.Sprintf("replicationgroup:%s", rName)),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "1"),
					resource.TestCheckResourceAttr(resourceName, "multi_az_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "automatic_failover_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "member_clusters.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "num_node_groups", "1"),
					resource.TestCheckResourceAttr(resourceName, "replicas_per_node_group", "0"),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtFalse),
					testCheckEngineStuffValkeyDefault(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, names.AttrAutoMinorVersionUpgrade, acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "data_tiering_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "at_rest_encryption_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_mode", ""),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy"},
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_Valkey_durability(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg1, rg2 awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckPartitionHasService(t, names.ElastiCacheEndpointID)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_Valkey_durability(rName, string(awstypes.DurabilitySync)),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg1),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "valkey"),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "durability", string(awstypes.DurabilitySync)),
					resource.TestCheckResourceAttr(resourceName, "effective_durability", string(awstypes.EffectiveDurabilitySync)),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy"},
			},
			{
				Config: testAccReplicationGroupConfig_Valkey_durability(rName, string(awstypes.DurabilityAsync)),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg2),
					testAccCheckReplicationGroupNotRecreated(&rg1, &rg2),
					resource.TestCheckResourceAttr(resourceName, "durability", string(awstypes.DurabilityAsync)),
					resource.TestCheckResourceAttr(resourceName, "effective_durability", string(awstypes.EffectiveDurabilityAsync)),
				),
			},
			{
				Config: testAccReplicationGroupConfig_Valkey_durability(rName, string(awstypes.DurabilityDisabled)),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg2),
					testAccCheckReplicationGroupNotRecreated(&rg1, &rg2),
					resource.TestCheckResourceAttr(resourceName, "durability", string(awstypes.DurabilityDisabled)),
					resource.TestCheckResourceAttr(resourceName, "effective_durability", string(awstypes.EffectiveDurabilityDisabled)),
				),
			},
			{
				Config: testAccReplicationGroupConfig_Valkey_durability(rName, string(awstypes.DurabilitySync)),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg2),
					testAccCheckReplicationGroupNotRecreated(&rg1, &rg2),
					resource.TestCheckResourceAttr(resourceName, "durability", string(awstypes.DurabilitySync)),
					resource.TestCheckResourceAttr(resourceName, "effective_durability", string(awstypes.EffectiveDurabilitySync)),
					resource.TestCheckResourceAttr(resourceName, "at_rest_encryption_enabled", acctest.CtTrue),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_Valkey_durabilitySwitchOn(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg1, rg2 awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckPartitionHasService(t, names.ElastiCacheEndpointID)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_Valkey_durability(rName, string(awstypes.DurabilityDisabled)),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg1),
					resource.TestCheckResourceAttr(resourceName, "durability", string(awstypes.DurabilityDisabled)),
					resource.TestCheckResourceAttr(resourceName, "effective_durability", string(awstypes.EffectiveDurabilityDisabled)),
				),
			},
			{
				Config: testAccReplicationGroupConfig_Valkey_durability(rName, string(awstypes.DurabilityAsync)),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
						plancheck.ExpectUnknownValue(resourceName, tfjsonpath.New("effective_durability")),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg2),
					testAccCheckReplicationGroupNotRecreated(&rg1, &rg2),
					resource.TestCheckResourceAttr(resourceName, "durability", string(awstypes.DurabilityAsync)),
					resource.TestCheckResourceAttr(resourceName, "effective_durability", string(awstypes.EffectiveDurabilityAsync)),
					resource.TestCheckResourceAttr(resourceName, "at_rest_encryption_enabled", acctest.CtTrue),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_Valkey_durabilitySwitchOff(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg1, rg2 awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckPartitionHasService(t, names.ElastiCacheEndpointID)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_Valkey_durability(rName, string(awstypes.DurabilityAsync)),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg1),
					resource.TestCheckResourceAttr(resourceName, "durability", string(awstypes.DurabilityAsync)),
				),
			},
			{
				Config: testAccReplicationGroupConfig_Valkey_durability(rName, string(awstypes.DurabilityDisabled)),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg2),
					testAccCheckReplicationGroupNotRecreated(&rg1, &rg2),
					resource.TestCheckResourceAttr(resourceName, "durability", string(awstypes.DurabilityDisabled)),
					resource.TestCheckResourceAttr(resourceName, "effective_durability", string(awstypes.EffectiveDurabilityDisabled)),
				),
			},
			{
				Config: testAccReplicationGroupConfig_Valkey_durability(rName, string(awstypes.DurabilityDisabled)),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
			{
				Config: testAccReplicationGroupConfig_Valkey_durabilityOmitted(rName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_Valkey_durabilityApplyImmediatelyFalse(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg1, rg2 awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckPartitionHasService(t, names.ElastiCacheEndpointID)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_Valkey_durabilityApplyImmediately(rName, string(awstypes.DurabilityAsync), true),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg1),
					resource.TestCheckResourceAttr(resourceName, "durability", string(awstypes.DurabilityAsync)),
				),
			},
			{
				Config: testAccReplicationGroupConfig_Valkey_durabilityApplyImmediately(rName, string(awstypes.DurabilitySync), false),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg2),
					testAccCheckReplicationGroupNotRecreated(&rg1, &rg2),
					resource.TestCheckResourceAttr(resourceName, "durability", string(awstypes.DurabilitySync)),
					resource.TestCheckResourceAttr(resourceName, "effective_durability", string(awstypes.EffectiveDurabilitySync)),
				),
			},
			{
				Config: testAccReplicationGroupConfig_Valkey_durabilityApplyImmediately(rName, string(awstypes.DurabilitySync), false),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_Valkey_durabilityDefaultAlias(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg1, rg2 awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckPartitionHasService(t, names.ElastiCacheEndpointID)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_Valkey_durability(rName, string(awstypes.DurabilitySync)),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg1),
					resource.TestCheckResourceAttr(resourceName, "durability", string(awstypes.DurabilitySync)),
				),
			},
			{
				Config: testAccReplicationGroupConfig_Valkey_durability(rName, string(awstypes.DurabilityDefault)),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg2),
					testAccCheckReplicationGroupNotRecreated(&rg1, &rg2),
					resource.TestCheckResourceAttr(resourceName, "durability", string(awstypes.DurabilityDisabled)),
					resource.TestCheckResourceAttr(resourceName, "effective_durability", string(awstypes.EffectiveDurabilityDisabled)),
				),
			},
			{
				Config: testAccReplicationGroupConfig_Valkey_durability(rName, string(awstypes.DurabilityDefault)),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy"},
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_Valkey_durabilityMixedChange(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg1, rg2 awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckPartitionHasService(t, names.ElastiCacheEndpointID)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_Valkey_durabilityDescription(rName, string(awstypes.DurabilityAsync), "description one"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg1),
					resource.TestCheckResourceAttr(resourceName, "durability", string(awstypes.DurabilityAsync)),
				),
			},
			{
				Config:      testAccReplicationGroupConfig_Valkey_durabilityNodeType(rName, string(awstypes.DurabilityDisabled), "cache.r7g.xlarge", false),
				ExpectError: regexache.MustCompile(`"durability" cannot change in the same apply as a deferred`),
			},
			{
				Config: testAccReplicationGroupConfig_Valkey_durabilityDescription(rName, string(awstypes.DurabilityDisabled), "description two"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg2),
					testAccCheckReplicationGroupNotRecreated(&rg1, &rg2),
					resource.TestCheckResourceAttr(resourceName, names.AttrDescription, "description two"),
					resource.TestCheckResourceAttr(resourceName, "durability", string(awstypes.DurabilityDisabled)),
					resource.TestCheckResourceAttr(resourceName, "effective_durability", string(awstypes.EffectiveDurabilityDisabled)),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_Valkey_durabilityNoTransitEncryption(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckPartitionHasService(t, names.ElastiCacheEndpointID)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_Valkey_durabilityNoTransitEncryption(rName, string(awstypes.DurabilityAsync)),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "durability", string(awstypes.DurabilityAsync)),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtFalse),
				),
			},
			{
				Config:      testAccReplicationGroupConfig_Valkey_durabilityNoTransitEncryption(rName, string(awstypes.DurabilitySync)),
				ExpectError: regexache.MustCompile(`"transit_encryption_enabled" must be true to change "durability" on an existing replication group`),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_Valkey_durabilityAtRestEncryptionDisabled(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckPartitionHasService(t, names.ElastiCacheEndpointID)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config:      testAccReplicationGroupConfig_Valkey_durabilityAtRestEncryptionDisabled(rName, string(awstypes.DurabilitySync)),
				ExpectError: regexache.MustCompile(`"at_rest_encryption_enabled" must not be false when "durability" is "async" or "sync"`),
			},
		},
	})
}

func TestFlattenReplicationGroupDurability(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		input             awstypes.ReplicationGroup
		wantDurability    string
		wantEffectiveMode string
	}{
		"both present": {
			input:             awstypes.ReplicationGroup{Durability: awstypes.DurabilitySync, EffectiveDurability: awstypes.EffectiveDurabilitySync},
			wantDurability:    "sync",
			wantEffectiveMode: "sync",
		},
		"both disabled": {
			input:             awstypes.ReplicationGroup{Durability: awstypes.DurabilityDisabled, EffectiveDurability: awstypes.EffectiveDurabilityDisabled},
			wantDurability:    "disabled",
			wantEffectiveMode: "disabled",
		},
		"both absent after switch off": {
			input:             awstypes.ReplicationGroup{},
			wantDurability:    "disabled",
			wantEffectiveMode: "disabled",
		},
		"durability absent": {
			input:             awstypes.ReplicationGroup{EffectiveDurability: awstypes.EffectiveDurabilityAsync},
			wantDurability:    "disabled",
			wantEffectiveMode: "async",
		},
		"effective durability absent": {
			input:             awstypes.ReplicationGroup{Durability: awstypes.DurabilityDefault},
			wantDurability:    "default",
			wantEffectiveMode: "disabled",
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			durability, effectiveDurability := tfelasticache.FlattenReplicationGroupDurability(&testCase.input)
			if durability != testCase.wantDurability {
				t.Errorf("durability: got %q, want %q", durability, testCase.wantDurability)
			}
			if effectiveDurability != testCase.wantEffectiveMode {
				t.Errorf("effective durability: got %q, want %q", effectiveDurability, testCase.wantEffectiveMode)
			}
		})
	}
}

func TestSuppressDurabilityDefaultAlias(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		old, new string
		want     bool
	}{
		{old: "disabled", new: "default", want: true},
		{old: "", new: "default", want: false},
		{old: "async", new: "default", want: false},
		{old: "sync", new: "default", want: false},
		{old: "default", new: "disabled", want: false},
		{old: "disabled", new: "async", want: false},
		{old: "async", new: "sync", want: false},
		{old: "sync", new: "disabled", want: false},
	}

	for _, testCase := range testCases {
		t.Run(testCase.old+"->"+testCase.new, func(t *testing.T) {
			t.Parallel()

			if got := tfelasticache.SuppressDurabilityDefaultAlias("durability", testCase.old, testCase.new, nil); got != testCase.want {
				t.Errorf("got %t, want %t", got, testCase.want)
			}
		})
	}
}

func TestReplicationGroupDurabilityStatus(t *testing.T) {
	t.Parallel()

	sample := func(status string, durability awstypes.Durability, effective awstypes.EffectiveDurability) awstypes.ReplicationGroup {
		return awstypes.ReplicationGroup{
			Status:              aws.String(status),
			Durability:          durability,
			EffectiveDurability: effective,
		}
	}
	const (
		available = "available"
		modifying = "modifying"
	)

	testCases := map[string]struct {
		target     awstypes.Durability
		samples    []awstypes.ReplicationGroup
		wantDoneAt int
	}{
		"off to async, mode flips before available": {
			target: awstypes.DurabilityAsync,
			samples: []awstypes.ReplicationGroup{
				sample(available, awstypes.DurabilityDisabled, awstypes.EffectiveDurabilityDisabled),
				sample(modifying, awstypes.DurabilityDisabled, awstypes.EffectiveDurabilityDisabled),
				sample(modifying, awstypes.DurabilityAsync, awstypes.EffectiveDurabilityAsync),
				sample(available, awstypes.DurabilityAsync, awstypes.EffectiveDurabilityAsync),
			},
			wantDoneAt: 3,
		},
		"off to sync, mode flips before available": {
			target: awstypes.DurabilitySync,
			samples: []awstypes.ReplicationGroup{
				sample(modifying, awstypes.DurabilityDisabled, awstypes.EffectiveDurabilityDisabled),
				sample(modifying, awstypes.DurabilitySync, awstypes.EffectiveDurabilitySync),
				sample(available, awstypes.DurabilitySync, awstypes.EffectiveDurabilitySync),
			},
			wantDoneAt: 2,
		},
		"async to sync, early available sample with old mode": {
			target: awstypes.DurabilitySync,
			samples: []awstypes.ReplicationGroup{
				sample(available, awstypes.DurabilityAsync, awstypes.EffectiveDurabilityAsync),
				sample(available, awstypes.DurabilityAsync, awstypes.EffectiveDurabilityAsync),
				sample(available, awstypes.DurabilitySync, awstypes.EffectiveDurabilitySync),
			},
			wantDoneAt: 2,
		},
		"sync to async, early available sample with old mode": {
			target: awstypes.DurabilityAsync,
			samples: []awstypes.ReplicationGroup{
				sample(available, awstypes.DurabilitySync, awstypes.EffectiveDurabilitySync),
				sample(available, awstypes.DurabilityAsync, awstypes.EffectiveDurabilityAsync),
			},
			wantDoneAt: 1,
		},
		"sync to off, fields absent when done": {
			target: awstypes.DurabilityDisabled,
			samples: []awstypes.ReplicationGroup{
				sample(modifying, awstypes.DurabilitySync, awstypes.EffectiveDurabilitySync),
				sample(modifying, awstypes.DurabilitySync, awstypes.EffectiveDurabilitySync),
				sample(available, "", ""),
			},
			wantDoneAt: 2,
		},
		"async to off, fields absent when done": {
			target: awstypes.DurabilityDisabled,
			samples: []awstypes.ReplicationGroup{
				sample(available, awstypes.DurabilityAsync, awstypes.EffectiveDurabilityAsync),
				sample(modifying, awstypes.DurabilityAsync, awstypes.EffectiveDurabilityAsync),
				sample(available, "", ""),
			},
			wantDoneAt: 2,
		},
		"off reported as explicit disabled": {
			target: awstypes.DurabilityDisabled,
			samples: []awstypes.ReplicationGroup{
				sample(modifying, awstypes.DurabilityAsync, awstypes.EffectiveDurabilityAsync),
				sample(available, awstypes.DurabilityDisabled, awstypes.EffectiveDurabilityDisabled),
			},
			wantDoneAt: 1,
		},
		"default resolves to off": {
			target: awstypes.DurabilityDefault,
			samples: []awstypes.ReplicationGroup{
				sample(available, awstypes.DurabilitySync, awstypes.EffectiveDurabilitySync),
				sample(modifying, awstypes.DurabilitySync, awstypes.EffectiveDurabilitySync),
				sample(available, "", ""),
			},
			wantDoneAt: 2,
		},
		"durability field alone does not complete": {
			target: awstypes.DurabilitySync,
			samples: []awstypes.ReplicationGroup{
				sample(available, awstypes.DurabilitySync, awstypes.EffectiveDurabilityAsync),
				sample(available, awstypes.DurabilitySync, awstypes.EffectiveDurabilitySync),
			},
			wantDoneAt: 1,
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			for i, rg := range testCase.samples {
				got := tfelasticache.ReplicationGroupDurabilityStatus(&rg, testCase.target)
				if i == testCase.wantDoneAt {
					if got != "available" {
						t.Fatalf("sample %d: got %q, want %q", i, got, "available")
					}
					return
				}
				if got != "modifying" && got != tfelasticache.ReplicationGroupStatusDurabilityPending {
					t.Fatalf("sample %d: got %q, want a pending status", i, got)
				}
			}
			t.Fatalf("no sample reached the target")
		})
	}
}

func testReplicationGroupDescribeServer(t *testing.T, groups ...string) (*httptest.Server, *atomic.Int32) {
	t.Helper()

	var describeCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "text/xml")
		switch action := r.Form.Get("Action"); action {
		case "DescribeReplicationGroups":
			i := int(describeCalls.Add(1)) - 1
			fmt.Fprintf(w, `<DescribeReplicationGroupsResponse><DescribeReplicationGroupsResult><ReplicationGroups>%s</ReplicationGroups></DescribeReplicationGroupsResult></DescribeReplicationGroupsResponse>`, groups[min(i, len(groups)-1)]) //nolint:errcheck // just testing
		case "DescribeEvents":
			fmt.Fprint(w, `<DescribeEventsResponse><DescribeEventsResult><Events><Event><Message>Successfully updated the durability setting to async.</Message></Event></Events></DescribeEventsResult></DescribeEventsResponse>`) //nolint:errcheck // just testing
		default:
			http.Error(w, "unexpected action "+action, http.StatusBadRequest)
		}
	}))
	t.Cleanup(server.Close)

	return server, &describeCalls
}

func testReplicationGroupXML(status, durability, effectiveDurability string) string {
	var fields string
	if durability != "" {
		fields += "<Durability>" + durability + "</Durability>"
	}
	if effectiveDurability != "" {
		fields += "<EffectiveDurability>" + effectiveDurability + "</EffectiveDurability>"
	}

	return "<ReplicationGroup><ReplicationGroupId>tf-test</ReplicationGroupId><Status>" + status + "</Status>" + fields + "</ReplicationGroup>"
}

func testReplicationGroupClient(url string) *elasticache.Client {
	return elasticache.New(elasticache.Options{
		BaseEndpoint:     aws.String(url),
		Credentials:      credentials.NewStaticCredentialsProvider("AKID", "SECRET", "SESSION"),
		Region:           endpoints.UsEast1RegionID,
		RetryMaxAttempts: 1,
	})
}

func TestWaitReplicationGroupDurabilityUpdated(t *testing.T) {
	t.Parallel()

	t.Run("early available sample with old mode", func(t *testing.T) {
		t.Parallel()

		server, describeCalls := testReplicationGroupDescribeServer(t,
			testReplicationGroupXML("available", "async", "async"),
			testReplicationGroupXML("available", "sync", "sync"),
		)

		output, err := tfelasticache.WaitReplicationGroupDurabilityUpdated(t.Context(), testReplicationGroupClient(server.URL), "tf-test", awstypes.DurabilitySync, time.Minute)
		if err != nil {
			t.Fatalf("unexpected error: %s", err)
		}
		if got := output.EffectiveDurability; got != awstypes.EffectiveDurabilitySync {
			t.Errorf("effective durability: got %q, want %q", got, awstypes.EffectiveDurabilitySync)
		}
		if got := describeCalls.Load(); got != 2 {
			t.Errorf("Describe calls: got %d, want 2", got)
		}
	})

	t.Run("timeout reports last state and events", func(t *testing.T) {
		t.Parallel()

		server, _ := testReplicationGroupDescribeServer(t, testReplicationGroupXML("available", "async", "async"))

		_, err := tfelasticache.WaitReplicationGroupDurabilityUpdated(t.Context(), testReplicationGroupClient(server.URL), "tf-test", awstypes.DurabilitySync, 2*time.Second)
		if err == nil {
			t.Fatal("expected an error")
		}
		const want = "status: available, durability: async, effective durability: async, recent events: Successfully updated the durability setting to async."
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not contain %q", err, want)
		}
	})
}

func TestResourceReplicationGroupRead_durabilityAfterWait(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	server, _ := testReplicationGroupDescribeServer(t,
		testReplicationGroupXML("modifying", "sync", "sync"),
		testReplicationGroupXML("available", "", ""),
	)

	r := tfelasticache.ResourceReplicationGroup()
	state, diags := r.RefreshWithoutUpgrade(ctx, &sdkterraform.InstanceState{ID: "tf-test", Attributes: map[string]string{}}, testReplicationGroupProviderClient(t, server.URL))
	if diags.HasError() {
		t.Fatal(diags)
	}

	if got := state.Attributes["durability"]; got != string(awstypes.DurabilityDisabled) {
		t.Errorf("durability: got %q, want %q", got, awstypes.DurabilityDisabled)
	}
	if got := state.Attributes["effective_durability"]; got != string(awstypes.EffectiveDurabilityDisabled) {
		t.Errorf("effective_durability: got %q, want %q", got, awstypes.EffectiveDurabilityDisabled)
	}
}

func testReplicationGroupProviderClient(t *testing.T, url string) *conns.AWSClient {
	t.Helper()
	ctx := t.Context()

	client := new(conns.AWSClient)
	client.SetServicePackages(ctx, map[string]conns.ServicePackage{names.ElastiCache: tfelasticache.ServicePackage(ctx)})
	providerConfig := conns.Config{
		AccessKey:               "test",
		Endpoints:               map[string]string{names.ElastiCache: url},
		MaxRetries:              0,
		Region:                  endpoints.UsEast1RegionID,
		SecretKey:               "test",
		SharedConfigFiles:       []string{},
		SharedCredentialsFiles:  []string{},
		SkipCredsValidation:     true,
		SkipRequestingAccountId: true,
	}
	client, diags := providerConfig.ConfigureProvider(ctx, client)
	if diags.HasError() {
		t.Fatal(diags)
	}

	return client
}

func TestDurabilityCollidesWithDeferredChange(t *testing.T) {
	t.Parallel()

	deferred := []string{names.AttrEngineVersion, "node_type", names.AttrParameterGroupName}

	for _, attr := range deferred {
		t.Run(attr, func(t *testing.T) {
			t.Parallel()

			d := testDurabilityDiffer{changed: []string{"durability", attr}}
			if !tfelasticache.DurabilityCollidesWithDeferredChange(d) {
				t.Errorf("durability + deferred %q: got no collision, want one", attr)
			}
		})
	}

	t.Run("apply_immediately true never collides", func(t *testing.T) {
		t.Parallel()

		for _, attr := range deferred {
			d := testDurabilityDiffer{changed: []string{"durability", attr}, applyImmediately: true}
			if tfelasticache.DurabilityCollidesWithDeferredChange(d) {
				t.Errorf("durability + deferred %q with apply_immediately: got a collision, want none", attr)
			}
		}
	})

	t.Run("no durability change never collides", func(t *testing.T) {
		t.Parallel()

		d := testDurabilityDiffer{changed: []string{"node_type"}}
		if tfelasticache.DurabilityCollidesWithDeferredChange(d) {
			t.Error("node_type alone: got a collision, want none")
		}
	})

	t.Run("durability alone never collides", func(t *testing.T) {
		t.Parallel()

		d := testDurabilityDiffer{changed: []string{"durability"}}
		if tfelasticache.DurabilityCollidesWithDeferredChange(d) {
			t.Error("durability alone: got a collision, want none")
		}
	})
}

type testDurabilityDiffer struct {
	changed          []string
	applyImmediately bool
	durabilityOld    string
	durabilityNew    string
}

func (d testDurabilityDiffer) HasChange(key string) bool { return slices.Contains(d.changed, key) }

func (d testDurabilityDiffer) HasChanges(keys ...string) bool {
	return slices.ContainsFunc(keys, d.HasChange)
}

func (d testDurabilityDiffer) Get(key string) any {
	if key == names.AttrApplyImmediately {
		return d.applyImmediately
	}
	return nil
}

func (d testDurabilityDiffer) GetChange(key string) (any, any) {
	if key == "durability" {
		return d.durabilityOld, d.durabilityNew
	}
	return nil, nil
}
func (d testDurabilityDiffer) GetOk(string) (any, bool) { return nil, false }
func (d testDurabilityDiffer) GetRawConfig() cty.Value  { return cty.NilVal }
func (d testDurabilityDiffer) GetRawPlan() cty.Value    { return cty.NilVal }
func (d testDurabilityDiffer) GetRawState() cty.Value   { return cty.NilVal }
func (d testDurabilityDiffer) Id() string               { return "tf-test" }

func TestAccElastiCacheReplicationGroup_uppercase(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_uppercase(strings.ToUpper(rName)),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "replication_group_id", rName),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy"},
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_Redis_EngineVersion_v7(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_v7(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "redis"),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, "7.0"),
					resource.TestMatchResourceAttr(resourceName, "engine_version_actual", regexache.MustCompile(`^7\.[[:digit:]]+\.[[:digit:]]+$`)),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy"},
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_OutOfBandUpgrade(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var replicationGroup awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_v6(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &replicationGroup),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "redis"),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, "6.x"),
				),
			},
			{
				PreConfig: func() {
					conn := acctest.ProviderMeta(ctx, t).ElastiCacheClient(ctx)
					timeout := 40 * time.Minute
					engineVersion := "7.1"

					// Upgrade to engine version 7.x
					if err := resourceReplicationGroupUpgradeEngineVersion(ctx, conn, rName, engineVersion, timeout); err != nil {
						t.Fatalf("error upgrading cluster: %s", err)
					}
				},
				RefreshState: true,
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &replicationGroup),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, "7.x"),
				),
				ExpectNonEmptyPlan: true,
			},
			{
				Config: testAccReplicationGroupConfig_v7_upgraded(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &replicationGroup),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "redis"),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, "7.1"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						// sets engine_version 7.1 in state
						// no-op on actual cluster
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_EngineVersion_update(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var v1, v2, v3, v4, v5, v6 awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_engineVersion(rName, "4.0.10"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &v1),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, "4.0.10"),
					resource.TestCheckResourceAttr(resourceName, "engine_version_actual", "4.0.10"),
				),
			},
			{
				Config: testAccReplicationGroupConfig_engineVersion(rName, "6.0"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &v2),
					testAccCheckReplicationGroupNotRecreated(&v1, &v2),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, "6.0"),
					resource.TestMatchResourceAttr(resourceName, "engine_version_actual", regexache.MustCompile(`^6\.0\.[[:digit:]]+$`)),
				),
			},
			{
				Config: testAccReplicationGroupConfig_engineVersion(rName, "6.2"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &v3),
					testAccCheckReplicationGroupNotRecreated(&v2, &v3),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, "6.2"),
					resource.TestMatchResourceAttr(resourceName, "engine_version_actual", regexache.MustCompile(`^6\.2\.[[:digit:]]+$`)),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy"},
			},
			{
				Config: testAccReplicationGroupConfig_engineVersion(rName, "5.0.6"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &v4),
					testAccCheckReplicationGroupRecreated(&v3, &v4),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, "5.0.6"),
					resource.TestCheckResourceAttr(resourceName, "engine_version_actual", "5.0.6"),
				),
			},
			{
				Config: testAccReplicationGroupConfig_engineVersion(rName, "6.x"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &v5),
					testAccCheckReplicationGroupNotRecreated(&v4, &v5),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, "6.x"),
					resource.TestMatchResourceAttr(resourceName, "engine_version_actual", regexache.MustCompile(`^6\.[[:digit:]]+\.[[:digit:]]+$`)),
				),
			},
			{
				Config: testAccReplicationGroupConfig_engineVersion(rName, "6.0"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &v6),
					testAccCheckReplicationGroupRecreated(&v5, &v6),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, "6.0"),
					resource.TestMatchResourceAttr(resourceName, "engine_version_actual", regexache.MustCompile(`^6\.0\.[[:digit:]]+$`)),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_EngineVersion_6xToRealVersion(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var v1, v2 awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_engineVersion(rName, "6.x"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &v1),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, "6.x"),
					resource.TestMatchResourceAttr(resourceName, "engine_version_actual", regexache.MustCompile(`^6\.[[:digit:]]+\.[[:digit:]]+$`)),
				),
			},
			{
				// TODO: This will break if there's a Redis 6.x version higher than 6.2.
				// If we create an `aws_elasticache_engine_versions` data source, we can use that to get the expected version
				Config: testAccReplicationGroupConfig_engineVersion(rName, "6.2"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &v2),
					testAccCheckReplicationGroupNotRecreated(&v1, &v2),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, "6.2"),
					resource.TestMatchResourceAttr(resourceName, "engine_version_actual", regexache.MustCompile(`^6\.2\.[[:digit:]]+$`)),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_Engine_RedisToValkey(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var v1, v2 awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_basic_engine(rName, "redis"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &v1),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "redis"),
					resource.TestCheckResourceAttr(resourceName, "at_rest_encryption_enabled", acctest.CtFalse),
				),
			},
			{
				Config:      testAccReplicationGroupConfig_basic_engine(rName, "valkey"),
				ExpectError: regexache.MustCompile("must explicitly set 'engine_version' attribute"),
			},
			{
				Config: testAccReplicationGroupConfig_update_Valkey(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &v2),
					testAccCheckReplicationGroupNotRecreated(&v1, &v2),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "valkey"),
					resource.TestCheckResourceAttr(resourceName, "at_rest_encryption_enabled", acctest.CtFalse),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_basic_engine(rName, "redis"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					acctest.CheckSDKResourceDisappears(ctx, t, tfelasticache.ResourceReplicationGroup(), resourceName),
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

func TestAccElastiCacheReplicationGroup_updateDescription(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_basic_engine(rName, "redis"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "1"),
					resource.TestCheckResourceAttr(resourceName, names.AttrDescription, "test description"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy"},
			},
			{
				Config: testAccReplicationGroupConfig_updatedDescription(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "1"),
					resource.TestCheckResourceAttr(resourceName, names.AttrDescription, "updated description"),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_updateMaintenanceWindow(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_basic_engine(rName, "redis"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "maintenance_window", "tue:06:30-tue:07:30"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy"},
			},
			{
				Config: testAccReplicationGroupConfig_updatedMaintenanceWindow(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "maintenance_window", "wed:03:00-wed:06:00"),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_updateUserGroups(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	userGroup := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_user(rName, userGroup, 0),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					testAccCheckReplicationGroupUserGroup(ctx, t, resourceName, fmt.Sprintf("%s-%d", userGroup, 0)),
					resource.TestCheckTypeSetElemAttr(resourceName, "user_group_ids.*", fmt.Sprintf("%s-%d", userGroup, 0)),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy"},
			},
			{
				Config: testAccReplicationGroupConfig_user(rName, userGroup, 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					testAccCheckReplicationGroupUserGroup(ctx, t, resourceName, fmt.Sprintf("%s-%d", userGroup, 1)),
					resource.TestCheckTypeSetElemAttr(resourceName, "user_group_ids.*", fmt.Sprintf("%s-%d", userGroup, 1)),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_PendingUserGroups(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	userGroup := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_pendingUserGroup(rName, userGroup, 0, true),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckTypeSetElemAttr(resourceName, "user_group_ids.*", fmt.Sprintf("%s-%d", userGroup, 0)),
				),
			},
			{
				// Swap to the second user group with apply_immediately = false. The
				// change is deferred to the maintenance window, so the live value
				// still reports the first user group. This asserts that the pending
				// add/remove delta is reconstructed into state as the second group,
				// and the post-apply, post-refresh plan check confirms this produces
				// no perpetual diff.
				Config: testAccReplicationGroupConfig_pendingUserGroup(rName, userGroup, 1, false),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "user_group_ids.#", "1"),
					resource.TestCheckTypeSetElemAttr(resourceName, "user_group_ids.*", fmt.Sprintf("%s-%d", userGroup, 1)),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_authToRBACMigration(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"
	token1 := acctest.RandString(t, 16)
	userGroup := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	userId := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_authTokenMigrationBase(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy"},
			},
			{
				// When adding an auth_token to a previously passwordless replication
				// group, the SET strategy can be used.
				Config: testAccReplicationGroupConfig_authTokenUpdateStrategyMigration(rName, token1, string(awstypes.AuthTokenUpdateStrategyTypeSet)),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "auth_token", token1),
					resource.TestCheckResourceAttr(resourceName, "auth_token_update_strategy", string(awstypes.AuthTokenUpdateStrategyTypeSet)),
				),
			},
			{
				// To migrate from AUTH to RBAC, modify request should not include the auth_token and
				// need to keep DELETE auth_token_update_strategy
				// Ref: https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/Clusters.RBAC.html#Migrate-From-RBAC-to-Auth
				Config: testAccReplicationGroupConfig_userGroupMigration(rName, userId, userGroup),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					testAccCheckReplicationGroupUserGroup(ctx, t, resourceName, userGroup),
					resource.TestCheckTypeSetElemAttr(resourceName, "user_group_ids.*", userGroup),
					resource.TestCheckResourceAttr(resourceName, "auth_token_update_strategy", string(awstypes.AuthTokenUpdateStrategyTypeDelete)),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_updateNodeSize(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_basic_engine(rName, "redis"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "1"),
					resource.TestCheckResourceAttr(resourceName, "node_type", "cache.t3.small"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy"},
			},
			{
				Config: testAccReplicationGroupConfig_updatedNodeSize(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "1"),
					resource.TestCheckResourceAttr(resourceName, "node_type", "cache.t3.medium"),
				),
			},
		},
	})
}

// This is a test to prove that we panic we get in https://github.com/hashicorp/terraform/issues/9097
func TestAccElastiCacheReplicationGroup_updateParameterGroup(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	parameterGroupResourceName1 := "aws_elasticache_parameter_group.test.0"
	parameterGroupResourceName2 := "aws_elasticache_parameter_group.test.1"
	resourceName := "aws_elasticache_replication_group.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_parameterName(rName, 0),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrParameterGroupName, parameterGroupResourceName1, names.AttrName),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					names.AttrApplyImmediately,
					"auth_token_update_strategy",
					names.AttrEngineVersion, // because we can't ignore the diff between `6.x` and `6.2`
				},
			},
			{
				Config: testAccReplicationGroupConfig_parameterName(rName, 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrParameterGroupName, parameterGroupResourceName2, names.AttrName),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_authToken(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"
	token1 := acctest.RandString(t, 16)
	token2 := acctest.RandString(t, 16)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_authTokenSetup(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy"},
			},
			{
				// When adding an auth_token to a previously passwordless replication
				// group, the SET strategy can be used.
				Config: testAccReplicationGroupConfig_authToken(rName, token1, string(awstypes.AuthTokenUpdateStrategyTypeSet)),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "auth_token", token1),
					resource.TestCheckResourceAttr(resourceName, "auth_token_update_strategy", string(awstypes.AuthTokenUpdateStrategyTypeSet)),
				),
			},
			{
				Config: testAccReplicationGroupConfig_authToken(rName, token2, string(awstypes.AuthTokenUpdateStrategyTypeRotate)),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "auth_token", token2),
					resource.TestCheckResourceAttr(resourceName, "auth_token_update_strategy", string(awstypes.AuthTokenUpdateStrategyTypeRotate)),
				),
			},
			{
				// To explicitly set an auth token and remove the previous one, the modify request
				// should include the auth_token to be kept and the SET auth_token_update_strategy.
				//
				// Ref: https://docs.aws.amazon.com/AmazonElastiCache/latest/red-ug/auth.html#auth-modifyng-token
				Config: testAccReplicationGroupConfig_authToken(rName, token2, string(awstypes.AuthTokenUpdateStrategyTypeSet)),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "auth_token", token2),
					resource.TestCheckResourceAttr(resourceName, "auth_token_update_strategy", string(awstypes.AuthTokenUpdateStrategyTypeSet)),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_authTokenWriteOnly(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"
	token1 := acctest.RandString(t, 16)
	token2 := acctest.RandString(t, 16)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:   func() { acctest.PreCheck(ctx, t) },
		ErrorCheck: acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(version.Must(version.NewVersion("1.11.0"))),
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				// The write-only token value must not be shown in the validation error.
				Config:      testAccReplicationGroupConfig_authTokenWriteOnly(rName, "invalid", 1, string(awstypes.AuthTokenUpdateStrategyTypeSet)),
				ExpectError: regexache.MustCompile(`"auth_token_wo" must contain from 16 to 128 alphanumeric characters or symbols`), // https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/auth.html
			},
			{
				// Set a write-only auth token when creating the replication group.
				Config: testAccReplicationGroupConfig_authTokenWriteOnly(rName, token1, 1, string(awstypes.AuthTokenUpdateStrategyTypeSet)),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "auth_token_update_strategy", string(awstypes.AuthTokenUpdateStrategyTypeSet)),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					// Security guarantee: the write-only token is never persisted to state.
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("auth_token_wo"), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("auth_token_wo_version"), knownvalue.Int64Exact(1)),
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy", "auth_token_wo", "auth_token_wo_version"},
			},
			{
				// Rotate the token by changing auth_token_wo and incrementing the version.
				Config: testAccReplicationGroupConfig_authTokenWriteOnly(rName, token2, 2, string(awstypes.AuthTokenUpdateStrategyTypeRotate)),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "auth_token_update_strategy", string(awstypes.AuthTokenUpdateStrategyTypeRotate)),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("auth_token_wo"), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("auth_token_wo_version"), knownvalue.Int64Exact(2)),
				},
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_authToken_fromResource(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:     func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:   acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		CheckDestroy: testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ExternalProviders: map[string]resource.ExternalProvider{
					"random": {
						Source: "hashicorp/random",
					},
				},
				ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
				Config:                   testAccReplicationGroupConfig_authTokenFromResource(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "auth_token_update_strategy", string(awstypes.AuthTokenUpdateStrategyTypeSet)),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_upgrade_6_0_0(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:     func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:   acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		CheckDestroy: testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ExternalProviders: map[string]resource.ExternalProvider{
					"aws": {
						Source:            "hashicorp/aws",
						VersionConstraint: "5.95.0",
					},
				},
				Config: testAccReplicationGroupConfig_basic_engine(rName, "redis"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
				),
			},
			{
				ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
				Config:                   testAccReplicationGroupConfig_basic_engine(rName, "redis"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

// At v5.26.0 the resource's schema is v1 and auth_token_update_strategy is not an argument
func TestAccElastiCacheReplicationGroup_upgrade_5_27_0(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:     func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:   acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		CheckDestroy: testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ExternalProviders: map[string]resource.ExternalProvider{
					"aws": {
						Source:            "hashicorp/aws",
						VersionConstraint: "5.26.0",
					},
				},
				Config: testAccReplicationGroupConfig_basic_engine(rName, "redis"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
				),
			},
			{
				ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
				Config:                   testAccReplicationGroupConfig_basic_engine(rName, "redis"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

// https://github.com/hashicorp/terraform-provider-aws/issues/38464.
func TestAccElastiCacheReplicationGroup_upgrade_4_68_0(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:     func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:   acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		CheckDestroy: testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ExternalProviders: map[string]resource.ExternalProvider{
					"aws": {
						Source:            "hashicorp/aws",
						VersionConstraint: "4.67.0",
					},
				},
				Config: testAccReplicationGroupConfig_basic_engine(rName, "redis"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
				),
			},
			{
				ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
				Config:                   testAccReplicationGroupConfig_basic_engine(rName, "redis"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_vpc(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	resourceName := "aws_elasticache_replication_group.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_inVPC(rName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("num_cache_clusters"), knownvalue.Int64Exact(1)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("preferred_cache_cluster_azs"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrSecurityGroupIDs), knownvalue.SetSizeExact(1)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("security_group_names"), knownvalue.SetSizeExact(0)),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
				),
			},
			{
				ResourceName: resourceName,
				ImportState:  true,
				ImportStateCheck: acctest.ComposeAggregateImportStateCheckFunc(
					acctest.ImportCheckResourceAttr("security_group_ids.#", "1"),
					acctest.ImportCheckResourceAttr("security_group_names.#", "0"),
				),
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy", "preferred_cache_cluster_azs"},
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_multiAzNotInVPC(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_multiAZNotInVPCPreferredCacheClusterAZsNotRepeated(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "2"),
					resource.TestCheckResourceAttr(resourceName, "multi_az_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "automatic_failover_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "preferred_cache_cluster_azs.#", "2"),
					resource.TestCheckResourceAttrPair(resourceName, "preferred_cache_cluster_azs.0", "data.aws_availability_zones.available", "names.0"),
					resource.TestCheckResourceAttrPair(resourceName, "preferred_cache_cluster_azs.1", "data.aws_availability_zones.available", "names.1"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy", "preferred_cache_cluster_azs"},
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_multiAzNotInVPC_repeated(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_multiAZNotInVPCPreferredCacheClusterAZsRepeated(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "4"),
					resource.TestCheckResourceAttr(resourceName, "multi_az_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "automatic_failover_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "preferred_cache_cluster_azs.#", "4"),
					resource.TestCheckResourceAttrPair(resourceName, "preferred_cache_cluster_azs.0", "data.aws_availability_zones.available", "names.0"),
					resource.TestCheckResourceAttrPair(resourceName, "preferred_cache_cluster_azs.1", "data.aws_availability_zones.available", "names.1"),
					resource.TestCheckResourceAttrPair(resourceName, "preferred_cache_cluster_azs.2", "data.aws_availability_zones.available", "names.0"),
					resource.TestCheckResourceAttrPair(resourceName, "preferred_cache_cluster_azs.3", "data.aws_availability_zones.available", "names.1"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy", "preferred_cache_cluster_azs"},
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_multiAzInVPC(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_multiAZInVPC(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "2"),
					resource.TestCheckResourceAttr(resourceName, "multi_az_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "automatic_failover_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "snapshot_window", "02:00-03:00"),
					resource.TestCheckResourceAttr(resourceName, "snapshot_retention_limit", "7"),
					resource.TestCheckResourceAttrSet(resourceName, "primary_endpoint_address"),
					func(s *terraform.State) error {
						return resource.TestMatchResourceAttr(resourceName, "primary_endpoint_address", regexache.MustCompile(fmt.Sprintf("%s\\..+\\.%s", aws.ToString(rg.ReplicationGroupId), acctest.PartitionDNSSuffix())))(s)
					},
					resource.TestCheckResourceAttrSet(resourceName, "reader_endpoint_address"),
					func(s *terraform.State) error {
						return resource.TestMatchResourceAttr(resourceName, "reader_endpoint_address", regexache.MustCompile(fmt.Sprintf("%s-ro\\..+\\.%s", aws.ToString(rg.ReplicationGroupId), acctest.PartitionDNSSuffix())))(s)
					},
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy", "preferred_cache_cluster_azs"},
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_deprecatedAvailabilityZones_multiAzInVPC(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_multiAZInVPC(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "2"),
					resource.TestCheckResourceAttr(resourceName, "multi_az_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "automatic_failover_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "snapshot_window", "02:00-03:00"),
					resource.TestCheckResourceAttr(resourceName, "snapshot_retention_limit", "7"),
					resource.TestCheckResourceAttrSet(resourceName, "primary_endpoint_address"),
					func(s *terraform.State) error {
						return resource.TestMatchResourceAttr(resourceName, "primary_endpoint_address", regexache.MustCompile(fmt.Sprintf("%s\\..+\\.%s", aws.ToString(rg.ReplicationGroupId), acctest.PartitionDNSSuffix())))(s)
					},
					resource.TestCheckResourceAttrSet(resourceName, "reader_endpoint_address"),
					func(s *terraform.State) error {
						return resource.TestMatchResourceAttr(resourceName, "reader_endpoint_address", regexache.MustCompile(fmt.Sprintf("%s-ro\\..+\\.%s", aws.ToString(rg.ReplicationGroupId), acctest.PartitionDNSSuffix())))(s)
					},
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy", "preferred_cache_cluster_azs"},
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_ValidationMultiAz_noAutomaticFailover(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config:      testAccReplicationGroupConfig_multiAZNoAutomaticFailover(rName),
				ExpectError: regexache.MustCompile("automatic_failover_enabled must be true if multi_az_enabled is true"),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_ipDiscovery(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	resourceName := "aws_elasticache_replication_group.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_ipDiscovery(rName, "ipv6"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, names.AttrPort, "6379"),
					resource.TestCheckResourceAttr(resourceName, "node_type", "cache.t3.small"),
					resource.TestCheckResourceAttr(resourceName, "num_node_groups", "2"),
					resource.TestCheckResourceAttr(resourceName, "replicas_per_node_group", "1"),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "4"),
					resource.TestCheckResourceAttr(resourceName, names.AttrParameterGroupName, "default.redis7.cluster.on"),
					resource.TestCheckResourceAttr(resourceName, "automatic_failover_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "ip_discovery", "ipv6"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy", "preferred_cache_cluster_azs"},
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_networkType(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	resourceName := "aws_elasticache_replication_group.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_networkType(rName, "ipv6", "dual_stack"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, names.AttrPort, "6379"),
					resource.TestCheckResourceAttr(resourceName, "node_type", "cache.t3.small"),
					resource.TestCheckResourceAttr(resourceName, "num_node_groups", "2"),
					resource.TestCheckResourceAttr(resourceName, "replicas_per_node_group", "1"),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "4"),
					resource.TestCheckResourceAttr(resourceName, names.AttrParameterGroupName, "default.redis7.cluster.on"),
					resource.TestCheckResourceAttr(resourceName, "automatic_failover_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "ip_discovery", "ipv6"),
					resource.TestCheckResourceAttr(resourceName, "network_type", "dual_stack"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy", "preferred_cache_cluster_azs"},
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_ClusterMode_basic(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_nativeRedisCluster(rName, 2, 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "num_node_groups", "2"),
					resource.TestCheckResourceAttr(resourceName, "replicas_per_node_group", "1"),
					resource.TestCheckResourceAttr(resourceName, names.AttrPort, "6379"),
					resource.TestCheckResourceAttrSet(resourceName, "configuration_endpoint_address"),
					resource.TestCheckResourceAttr(resourceName, "multi_az_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "automatic_failover_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "4"),
					resource.TestCheckResourceAttr(resourceName, "member_clusters.#", "4"),
					testCheckEngineStuffClusterEnabledDefault(ctx, t, resourceName),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy"},
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_ClusterMode_nonClusteredParameterGroup(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_nativeRedisClusterNonClusteredParameter(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, names.AttrParameterGroupName, "default.redis6.x"),
					resource.TestCheckResourceAttr(resourceName, "num_node_groups", "1"),
					resource.TestCheckResourceAttr(resourceName, "replicas_per_node_group", "1"),
					resource.TestMatchResourceAttr(resourceName, "primary_endpoint_address", regexache.MustCompile(fmt.Sprintf("%s\\..+\\.%s", rName, acctest.PartitionDNSSuffix()))),
					resource.TestCheckNoResourceAttr(resourceName, "configuration_endpoint_address"),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "2"),
					resource.TestCheckResourceAttr(resourceName, "member_clusters.#", "2"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					names.AttrApplyImmediately,
					"auth_token_update_strategy",
					names.AttrEngineVersion, // because we can't ignore the diff between `6.x` and `6.2`
				},
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_ClusterModeUpdateNumNodeGroups_scaleUp(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"
	clusterDataSourcePrefix := "data.aws_elasticache_cluster.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_nativeRedisCluster(rName, 2, 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "4"),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "num_node_groups", "2"),
					resource.TestCheckResourceAttr(resourceName, "replicas_per_node_group", "1"),
					testAccReplicationGroupCheckMemberClusterTags(resourceName, clusterDataSourcePrefix, 4, []kvp{
						{names.AttrKey, names.AttrValue},
					}),
					testCheckEngineStuffClusterEnabledDefault(ctx, t, resourceName),
				),
			},
			{
				Config: testAccReplicationGroupConfig_nativeRedisCluster(rName, 3, 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "num_node_groups", "3"),
					resource.TestCheckResourceAttr(resourceName, "replicas_per_node_group", "1"),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "6"),
					resource.TestCheckResourceAttr(resourceName, "member_clusters.#", "6"),
					testAccReplicationGroupCheckMemberClusterTags(resourceName, clusterDataSourcePrefix, 6, []kvp{
						{names.AttrKey, names.AttrValue},
					}),
					testCheckEngineStuffClusterEnabledDefault(ctx, t, resourceName),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_ClusterModeUpdateNumNodeGroups_scaleDown(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_nativeRedisCluster(rName, 3, 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "num_node_groups", "3"),
					resource.TestCheckResourceAttr(resourceName, "replicas_per_node_group", "1"),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "6"),
					resource.TestCheckResourceAttr(resourceName, "member_clusters.#", "6"),
					testCheckEngineStuffClusterEnabledDefault(ctx, t, resourceName),
				),
			},
			{
				Config: testAccReplicationGroupConfig_nativeRedisCluster(rName, 2, 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "num_node_groups", "2"),
					resource.TestCheckResourceAttr(resourceName, "replicas_per_node_group", "1"),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "4"),
					resource.TestCheckResourceAttr(resourceName, "member_clusters.#", "4"),
					testCheckEngineStuffClusterEnabledDefault(ctx, t, resourceName),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_ClusterMode_updateReplicasPerNodeGroup(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_nativeRedisCluster(rName, 2, 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "num_node_groups", "2"),
					resource.TestCheckResourceAttr(resourceName, "replicas_per_node_group", "1"),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "4"),
					resource.TestCheckResourceAttr(resourceName, "member_clusters.#", "4"),
					testCheckEngineStuffClusterEnabledDefault(ctx, t, resourceName),
				),
			},
			{
				Config: testAccReplicationGroupConfig_nativeRedisCluster(rName, 2, 3),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "num_node_groups", "2"),
					resource.TestCheckResourceAttr(resourceName, "replicas_per_node_group", "3"),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "8"),
					resource.TestCheckResourceAttr(resourceName, "member_clusters.#", "8"),
					testCheckEngineStuffClusterEnabledDefault(ctx, t, resourceName),
				),
			},
			{
				Config: testAccReplicationGroupConfig_nativeRedisCluster(rName, 2, 2),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "num_node_groups", "2"),
					resource.TestCheckResourceAttr(resourceName, "replicas_per_node_group", "2"),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "6"),
					resource.TestCheckResourceAttr(resourceName, "member_clusters.#", "6"),
					testCheckEngineStuffClusterEnabledDefault(ctx, t, resourceName),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_ClusterModeUpdateNumNodeGroupsAndReplicasPerNodeGroup_scaleUp(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_nativeRedisCluster(rName, 2, 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "num_node_groups", "2"),
					resource.TestCheckResourceAttr(resourceName, "replicas_per_node_group", "1"),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "4"),
					resource.TestCheckResourceAttr(resourceName, "member_clusters.#", "4"),
					testCheckEngineStuffClusterEnabledDefault(ctx, t, resourceName),
				),
			},
			{
				Config: testAccReplicationGroupConfig_nativeRedisCluster(rName, 3, 2),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "num_node_groups", "3"),
					resource.TestCheckResourceAttr(resourceName, "replicas_per_node_group", "2"),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "9"),
					resource.TestCheckResourceAttr(resourceName, "member_clusters.#", "9"),
					testCheckEngineStuffClusterEnabledDefault(ctx, t, resourceName),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_ClusterModeUpdateNumNodeGroupsAndReplicasPerNodeGroup_scaleDown(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_nativeRedisCluster(rName, 3, 2),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "num_node_groups", "3"),
					resource.TestCheckResourceAttr(resourceName, "replicas_per_node_group", "2"),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "9"),
					resource.TestCheckResourceAttr(resourceName, "member_clusters.#", "9"),
					testCheckEngineStuffClusterEnabledDefault(ctx, t, resourceName),
				),
			},
			{
				Config: testAccReplicationGroupConfig_nativeRedisCluster(rName, 2, 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "num_node_groups", "2"),
					resource.TestCheckResourceAttr(resourceName, "replicas_per_node_group", "1"),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "4"),
					resource.TestCheckResourceAttr(resourceName, "member_clusters.#", "4"),
					testCheckEngineStuffClusterEnabledDefault(ctx, t, resourceName),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_ClusterMode_singleNode(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_nativeRedisClusterSingleNode(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, names.AttrParameterGroupName, "default.redis6.x.cluster.on"),
					resource.TestCheckResourceAttr(resourceName, "num_node_groups", "1"),
					resource.TestCheckResourceAttr(resourceName, "replicas_per_node_group", "0"),
					resource.TestCheckResourceAttr(resourceName, "multi_az_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "automatic_failover_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "1"),
					resource.TestCheckResourceAttr(resourceName, "member_clusters.#", "1"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					names.AttrApplyImmediately,
					"auth_token_update_strategy",
					names.AttrEngineVersion, // because we can't ignore the diff between `6.x` and `6.2`
				},
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_ClusterMode_nodeGroupConfiguration(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_nodeGroupConfiguration(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "num_node_groups", "2"),
					resource.TestCheckResourceAttr(resourceName, "node_group_configuration.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "node_group_configuration.*", map[string]string{
						"node_group_id": "0001",
						"replica_count": "1",
						"slots":         "0-8191",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "node_group_configuration.*", map[string]string{
						"node_group_id": "0002",
						"replica_count": "1",
						"slots":         "8192-16383",
					}),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy"},
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_ClusterMode_nodeGroupConfiguration_availabilityZones(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_nodeGroupConfigurationAZ(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "num_node_groups", "2"),
					resource.TestCheckResourceAttr(resourceName, "node_group_configuration.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "node_group_configuration.*", map[string]string{
						"node_group_id":                "0001",
						"replica_count":                "1",
						"slots":                        "0-8191",
						"replica_availability_zones.#": "1",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "node_group_configuration.*", map[string]string{
						"node_group_id":                "0002",
						"replica_count":                "1",
						"slots":                        "8192-16383",
						"replica_availability_zones.#": "1",
					}),
					resource.TestCheckTypeSetElemAttrPair(resourceName, "node_group_configuration.*.primary_availability_zone", "data.aws_availability_zones.available", "names.0"),
					resource.TestCheckTypeSetElemAttrPair(resourceName, "node_group_configuration.*.primary_availability_zone", "data.aws_availability_zones.available", "names.1"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy"},
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_ClusterMode_updateFromDisabled_Compatible_Enabled(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroup_ClusterMode_updateFromDisabled_Compatible_Enabled(rName, "disabled", false),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "cluster_mode", "disabled"),
					resource.TestCheckResourceAttr(resourceName, "num_node_groups", "1"),
					resource.TestCheckResourceAttr(resourceName, "replicas_per_node_group", "1"),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "2"),
					resource.TestCheckResourceAttr(resourceName, "member_clusters.#", "2"),
				),
			},
			{
				Config: testAccReplicationGroup_ClusterMode_updateFromDisabled_Compatible_Enabled(rName, "compatible", true),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "cluster_mode", "compatible"),
					resource.TestCheckResourceAttr(resourceName, "num_node_groups", "1"),
					resource.TestCheckResourceAttr(resourceName, "replicas_per_node_group", "1"),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "2"),
					resource.TestCheckResourceAttr(resourceName, "member_clusters.#", "2"),
				),
			},
			{
				Config: testAccReplicationGroup_ClusterMode_updateFromDisabled_Compatible_Enabled(rName, names.AttrEnabled, true),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "cluster_mode", names.AttrEnabled),
					resource.TestCheckResourceAttr(resourceName, "num_node_groups", "1"),
					resource.TestCheckResourceAttr(resourceName, "replicas_per_node_group", "1"),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "2"),
					resource.TestCheckResourceAttr(resourceName, "member_clusters.#", "2"),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_cacheClustersConflictsWithReplicasPerNodeGroup(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config:      testAccReplicationGroupConfig_cacheClustersConflictsWithReplicasPerNodeGroup(rName),
				ExpectError: regexache.MustCompile(`"replicas_per_node_group": conflicts with num_cache_clusters`),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_clusteringAndCacheNodesCausesError(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config:      testAccReplicationGroupConfig_nativeRedisClusterError(rName),
				ExpectError: regexache.MustCompile(`"num_node_groups": conflicts with num_cache_clusters`),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_enableSnapshotting(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_basic_engine(rName, "redis"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "snapshot_retention_limit", "0"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy"},
			},
			{
				Config: testAccReplicationGroupConfig_enableSnapshotting(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "snapshot_retention_limit", "2"),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_transitEncryptionWithAuthToken(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"
	authToken := acctest.RandString(t, 16)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_transitEncryptionWithAuthToken(rName, authToken),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "auth_token", authToken),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_mode", string(awstypes.TransitEncryptionModeRequired)),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token", "auth_token_update_strategy", "preferred_cache_cluster_azs"},
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_transitEncryption5x(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg1, rg2 awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_transitEncryptionEnabled5x(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg1),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_mode", string(awstypes.TransitEncryptionModeRequired)),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token", "auth_token_update_strategy", "preferred_cache_cluster_azs"},
			},
			{
				// With Redis engine versions < 7.0.5, transit_encryption_enabled can only be set
				// during cluster creation. Modifying the argument should force a replacement.
				Config: testAccReplicationGroupConfig_transitEncryptionDisabled5x(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg2),
					testAccCheckReplicationGroupRecreated(&rg1, &rg2),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_mode", ""),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_transitEncryption7x_basic(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_transitEncryption7x(rName, true),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_mode", string(awstypes.TransitEncryptionModeRequired)),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token", "auth_token_update_strategy", "preferred_cache_cluster_azs"},
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_transitEncryption7x_Enable(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg1, rg2, rg3 awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_transitEncryptionDisabled7x(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg1),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_mode", ""),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token", "auth_token_update_strategy", "preferred_cache_cluster_azs"},
			},
			{
				// Before enabling transit encryption, mode must be set to "preferred" first.
				Config: testAccReplicationGroupConfig_transitEncryptionEnabled7x(rName, string(awstypes.TransitEncryptionModePreferred)),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg2),
					testAccCheckReplicationGroupNotRecreated(&rg1, &rg2),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_mode", string(awstypes.TransitEncryptionModePreferred)),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token", "auth_token_update_strategy", "preferred_cache_cluster_azs"},
			},
			{
				// Before disabling transit encryption, mode must be transitioned back to "preferred" first.
				Config: testAccReplicationGroupConfig_transitEncryptionEnabled7x(rName, string(awstypes.TransitEncryptionModeRequired)),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg3),
					testAccCheckReplicationGroupNotRecreated(&rg2, &rg3),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_mode", string(awstypes.TransitEncryptionModeRequired)),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token", "auth_token_update_strategy", "preferred_cache_cluster_azs"},
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_transitEncryption7x_Disable(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg1, rg2, rg3 awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_transitEncryptionEnabled7x(rName, string(awstypes.TransitEncryptionModeRequired)),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg1),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_mode", string(awstypes.TransitEncryptionModeRequired)),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token", "auth_token_update_strategy", "preferred_cache_cluster_azs"},
			},
			{
				// With Redis engine versions >= 7.0.5, transit_encryption_mode can be modified in-place.
				Config: testAccReplicationGroupConfig_transitEncryptionEnabled7x(rName, string(awstypes.TransitEncryptionModePreferred)),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg2),
					testAccCheckReplicationGroupNotRecreated(&rg1, &rg2),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_mode", string(awstypes.TransitEncryptionModePreferred)),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token", "auth_token_update_strategy", "preferred_cache_cluster_azs"},
			},
			{
				// With Redis engine versions >= 7.0.5, transit_encryption_enabled can be modified in-place.
				Config: testAccReplicationGroupConfig_transitEncryptionDisabled7x(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg3),
					testAccCheckReplicationGroupNotRecreated(&rg2, &rg3),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_mode", ""),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token", "auth_token_update_strategy", "preferred_cache_cluster_azs"},
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_Redis_enableAtRestEncryption(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_Redis_enableAtRestEncryption(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "at_rest_encryption_enabled", acctest.CtTrue),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy"},
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_Valkey_disableAtRestEncryption(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_Valkey_disableAtRestEncryption(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "at_rest_encryption_enabled", acctest.CtFalse),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy"},
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_useCMKKMSKeyID(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"
	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_useCMKKMSKeyID(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttrSet(resourceName, names.AttrKMSKeyID),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_NumberCacheClusters_basic(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var replicationGroup awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"
	clusterDataSourcePrefix := "data.aws_elasticache_cluster.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_numberCacheClusters(rName, 2),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &replicationGroup),
					resource.TestCheckResourceAttr(resourceName, "automatic_failover_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "multi_az_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "2"),
					resource.TestCheckResourceAttr(resourceName, "member_clusters.#", "2"),
					testAccReplicationGroupCheckMemberClusterTags(resourceName, clusterDataSourcePrefix, 2, []kvp{
						{names.AttrKey, names.AttrValue},
					}),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy"},
			},
			{
				Config: testAccReplicationGroupConfig_numberCacheClusters(rName, 4),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &replicationGroup),
					resource.TestCheckResourceAttr(resourceName, "automatic_failover_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "multi_az_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "4"),
					resource.TestCheckResourceAttr(resourceName, "member_clusters.#", "4"),
					testAccReplicationGroupCheckMemberClusterTags(resourceName, clusterDataSourcePrefix, 4, []kvp{
						{names.AttrKey, names.AttrValue},
					}),
				),
			},
			{
				Config: testAccReplicationGroupConfig_numberCacheClusters(rName, 2),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &replicationGroup),
					resource.TestCheckResourceAttr(resourceName, "automatic_failover_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "multi_az_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "2"),
					resource.TestCheckResourceAttr(resourceName, "member_clusters.#", "2"),
					testAccReplicationGroupCheckMemberClusterTags(resourceName, clusterDataSourcePrefix, 2, []kvp{
						{names.AttrKey, names.AttrValue},
					}),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_NumberCacheClusters_autoFailoverDisabled(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var replicationGroup awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	autoFailoverEnabled := false
	multiAZEnabled := false

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_failoverMultiAZ(rName, 3, autoFailoverEnabled, multiAZEnabled),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &replicationGroup),
					resource.TestCheckResourceAttr(resourceName, "automatic_failover_enabled", strconv.FormatBool(autoFailoverEnabled)),
					resource.TestCheckResourceAttr(resourceName, "multi_az_enabled", strconv.FormatBool(multiAZEnabled)),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "3"),
					resource.TestCheckResourceAttr(resourceName, "member_clusters.#", "3"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy"},
			},
			{
				PreConfig: func() {
					// Ensure that primary is on the node we are trying to delete
					conn := acctest.ProviderMeta(ctx, t).ElastiCacheClient(ctx)
					timeout := 40 * time.Minute

					if err := resourceReplicationGroupSetPrimaryClusterID(ctx, conn, rName, formatReplicationGroupClusterID(rName, 3), timeout); err != nil {
						t.Fatalf("error changing primary cache cluster: %s", err)
					}
				},
				Config: testAccReplicationGroupConfig_failoverMultiAZ(rName, 2, autoFailoverEnabled, multiAZEnabled),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &replicationGroup),
					resource.TestCheckResourceAttr(resourceName, "automatic_failover_enabled", strconv.FormatBool(autoFailoverEnabled)),
					resource.TestCheckResourceAttr(resourceName, "multi_az_enabled", strconv.FormatBool(multiAZEnabled)),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "2"),
					resource.TestCheckResourceAttr(resourceName, "member_clusters.#", "2"),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_NumberCacheClusters_autoFailoverEnabled(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var replicationGroup awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	autoFailoverEnabled := true
	multiAZEnabled := false

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_failoverMultiAZ(rName, 3, autoFailoverEnabled, multiAZEnabled),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &replicationGroup),
					resource.TestCheckResourceAttr(resourceName, "automatic_failover_enabled", strconv.FormatBool(autoFailoverEnabled)),
					resource.TestCheckResourceAttr(resourceName, "multi_az_enabled", strconv.FormatBool(multiAZEnabled)),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "3"),
					resource.TestCheckResourceAttr(resourceName, "member_clusters.#", "3"),
				),
			},
			{
				PreConfig: func() {
					// Ensure that primary is on the node we are trying to delete
					conn := acctest.ProviderMeta(ctx, t).ElastiCacheClient(ctx)
					timeout := 40 * time.Minute

					// Must disable automatic failover first
					if err := resourceReplicationGroupDisableAutomaticFailover(ctx, conn, rName, timeout); err != nil {
						t.Fatalf("error disabling automatic failover: %s", err)
					}

					// Set primary
					if err := resourceReplicationGroupSetPrimaryClusterID(ctx, conn, rName, formatReplicationGroupClusterID(rName, 3), timeout); err != nil {
						t.Fatalf("error changing primary cache cluster: %s", err)
					}

					// Re-enable automatic failover like nothing ever happened
					if err := resourceReplicationGroupEnableAutomaticFailover(ctx, conn, rName, multiAZEnabled, timeout); err != nil {
						t.Fatalf("error re-enabling automatic failover: %s", err)
					}
				},
				Config: testAccReplicationGroupConfig_failoverMultiAZ(rName, 2, autoFailoverEnabled, multiAZEnabled),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &replicationGroup),
					resource.TestCheckResourceAttr(resourceName, "automatic_failover_enabled", strconv.FormatBool(autoFailoverEnabled)),
					resource.TestCheckResourceAttr(resourceName, "multi_az_enabled", strconv.FormatBool(multiAZEnabled)),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "2"),
					resource.TestCheckResourceAttr(resourceName, "member_clusters.#", "2"),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_autoFailoverEnabled_validateNumberCacheClusters(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	const (
		autoFailoverEnabled = true
		multiAZDisabled     = false
	)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config:      testAccReplicationGroupConfig_failoverMultiAZ(rName, 1, autoFailoverEnabled, multiAZDisabled),
				ExpectError: regexache.MustCompile(`"num_cache_clusters": must be at least 2 if automatic_failover_enabled is true`),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_NumberCacheClusters_multiAZEnabled(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var replicationGroup awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	autoFailoverEnabled := true
	multiAZEnabled := true

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_failoverMultiAZ(rName, 3, autoFailoverEnabled, multiAZEnabled),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &replicationGroup),
					resource.TestCheckResourceAttr(resourceName, "automatic_failover_enabled", strconv.FormatBool(autoFailoverEnabled)),
					resource.TestCheckResourceAttr(resourceName, "multi_az_enabled", strconv.FormatBool(multiAZEnabled)),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "3"),
					resource.TestCheckResourceAttr(resourceName, "member_clusters.#", "3"),
				),
			},
			{
				PreConfig: func() {
					// Ensure that primary is on the node we are trying to delete
					conn := acctest.ProviderMeta(ctx, t).ElastiCacheClient(ctx)
					timeout := 40 * time.Minute

					// Must disable automatic failover first
					if err := resourceReplicationGroupDisableAutomaticFailover(ctx, conn, rName, timeout); err != nil {
						t.Fatalf("error disabling automatic failover: %s", err)
					}

					// Set primary
					if err := resourceReplicationGroupSetPrimaryClusterID(ctx, conn, rName, formatReplicationGroupClusterID(rName, 3), timeout); err != nil {
						t.Fatalf("error changing primary cache cluster: %s", err)
					}

					// Re-enable automatic failover like nothing ever happened
					if err := resourceReplicationGroupEnableAutomaticFailover(ctx, conn, rName, multiAZEnabled, timeout); err != nil {
						t.Fatalf("error re-enabling automatic failover: %s", err)
					}
				},
				Config: testAccReplicationGroupConfig_failoverMultiAZ(rName, 2, autoFailoverEnabled, multiAZEnabled),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &replicationGroup),
					resource.TestCheckResourceAttr(resourceName, "automatic_failover_enabled", strconv.FormatBool(autoFailoverEnabled)),
					resource.TestCheckResourceAttr(resourceName, "multi_az_enabled", strconv.FormatBool(multiAZEnabled)),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "2"),
					resource.TestCheckResourceAttr(resourceName, "member_clusters.#", "2"),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_NumberCacheClustersMemberClusterDisappears_noChange(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var replicationGroup awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_numberCacheClusters(rName, 3),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &replicationGroup),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "3"),
					resource.TestCheckResourceAttr(resourceName, "member_clusters.#", "3"),
				),
			},
			{
				PreConfig: func() {
					// Remove one of the Cache Clusters
					conn := acctest.ProviderMeta(ctx, t).ElastiCacheClient(ctx)
					timeout := 40 * time.Minute

					cacheClusterID := formatReplicationGroupClusterID(rName, 2)

					if err := tfelasticache.DeleteCacheCluster(ctx, conn, cacheClusterID, ""); err != nil {
						t.Fatalf("error deleting Cache Cluster (%s): %s", cacheClusterID, err)
					}

					if _, err := tfelasticache.WaitCacheClusterDeleted(ctx, conn, cacheClusterID, timeout); err != nil {
						t.Fatalf("error deleting Cache Cluster (%s): %s", cacheClusterID, err)
					}
				},
				Config: testAccReplicationGroupConfig_numberCacheClusters(rName, 3),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &replicationGroup),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "3"),
					resource.TestCheckResourceAttr(resourceName, "member_clusters.#", "3"),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_NumberCacheClustersMemberClusterDisappears_addMemberCluster(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var replicationGroup awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_numberCacheClusters(rName, 3),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &replicationGroup),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "3"),
					resource.TestCheckResourceAttr(resourceName, "member_clusters.#", "3"),
				),
			},
			{
				PreConfig: func() {
					// Remove one of the Cache Clusters
					conn := acctest.ProviderMeta(ctx, t).ElastiCacheClient(ctx)
					timeout := 40 * time.Minute

					cacheClusterID := formatReplicationGroupClusterID(rName, 2)

					if err := tfelasticache.DeleteCacheCluster(ctx, conn, cacheClusterID, ""); err != nil {
						t.Fatalf("error deleting Cache Cluster (%s): %s", cacheClusterID, err)
					}

					if _, err := tfelasticache.WaitCacheClusterDeleted(ctx, conn, cacheClusterID, timeout); err != nil {
						t.Fatalf("error deleting Cache Cluster (%s): %s", cacheClusterID, err)
					}
				},
				Config: testAccReplicationGroupConfig_numberCacheClusters(rName, 4),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &replicationGroup),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "4"),
					resource.TestCheckResourceAttr(resourceName, "member_clusters.#", "4"),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_NumberCacheClustersMemberClusterDisappearsRemoveMemberCluster_atTargetSize(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var replicationGroup awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_numberCacheClusters(rName, 3),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &replicationGroup),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "3"),
					resource.TestCheckResourceAttr(resourceName, "member_clusters.#", "3"),
				),
			},
			{
				PreConfig: func() {
					// Remove one of the Cache Clusters
					conn := acctest.ProviderMeta(ctx, t).ElastiCacheClient(ctx)
					timeout := 40 * time.Minute

					cacheClusterID := formatReplicationGroupClusterID(rName, 2)

					if err := tfelasticache.DeleteCacheCluster(ctx, conn, cacheClusterID, ""); err != nil {
						t.Fatalf("error deleting Cache Cluster (%s): %s", cacheClusterID, err)
					}

					if _, err := tfelasticache.WaitCacheClusterDeleted(ctx, conn, cacheClusterID, timeout); err != nil {
						t.Fatalf("error deleting Cache Cluster (%s): %s", cacheClusterID, err)
					}
				},
				Config: testAccReplicationGroupConfig_numberCacheClusters(rName, 2),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &replicationGroup),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "2"),
					resource.TestCheckResourceAttr(resourceName, "member_clusters.#", "2"),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_NumberCacheClustersMemberClusterDisappearsRemoveMemberCluster_scaleDown(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var replicationGroup awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_numberCacheClusters(rName, 4),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &replicationGroup),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "4"),
					resource.TestCheckResourceAttr(resourceName, "member_clusters.#", "4"),
				),
			},
			{
				PreConfig: func() {
					// Remove one of the Cache Clusters
					conn := acctest.ProviderMeta(ctx, t).ElastiCacheClient(ctx)
					timeout := 40 * time.Minute

					cacheClusterID := formatReplicationGroupClusterID(rName, 2)

					if err := tfelasticache.DeleteCacheCluster(ctx, conn, cacheClusterID, ""); err != nil {
						t.Fatalf("error deleting Cache Cluster (%s): %s", cacheClusterID, err)
					}

					if _, err := tfelasticache.WaitCacheClusterDeleted(ctx, conn, cacheClusterID, timeout); err != nil {
						t.Fatalf("error deleting Cache Cluster (%s): %s", cacheClusterID, err)
					}
				},
				Config: testAccReplicationGroupConfig_numberCacheClusters(rName, 2),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &replicationGroup),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "2"),
					resource.TestCheckResourceAttr(resourceName, "member_clusters.#", "2"),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_tags(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"
	clusterDataSourcePrefix := "data.aws_elasticache_cluster.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_tags1(rName, acctest.CtKey1, acctest.CtValue1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					testAccReplicationGroupCheckMemberClusterTags(resourceName, clusterDataSourcePrefix, 2, []kvp{
						{acctest.CtKey1, acctest.CtValue1},
					}),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy"},
			},
			{
				Config: testAccReplicationGroupConfig_tags2(rName, acctest.CtKey1, acctest.CtValue1Updated, acctest.CtKey2, acctest.CtValue2),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					testAccReplicationGroupCheckMemberClusterTags(resourceName, clusterDataSourcePrefix, 2, []kvp{
						{acctest.CtKey1, acctest.CtValue1Updated},
						{acctest.CtKey2, acctest.CtValue2},
					}),
				),
			},
			{
				Config: testAccReplicationGroupConfig_tags1(rName, acctest.CtKey2, acctest.CtValue2),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					testAccReplicationGroupCheckMemberClusterTags(resourceName, clusterDataSourcePrefix, 2, []kvp{
						{acctest.CtKey2, acctest.CtValue2},
					}),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_TagWithOtherModification_version(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"
	clusterDataSourcePrefix := "data.aws_elasticache_cluster.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_tagAndVersion(rName, "6.0", acctest.CtKey1, acctest.CtValue1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, "6.0"),
					testAccReplicationGroupCheckMemberClusterTags(resourceName, clusterDataSourcePrefix, 2, []kvp{
						{acctest.CtKey1, acctest.CtValue1},
					}),
				),
			},
			{
				Config: testAccReplicationGroupConfig_tagAndVersion(rName, "6.2", acctest.CtKey1, acctest.CtValue1Updated),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, "6.2"),
					testAccReplicationGroupCheckMemberClusterTags(resourceName, clusterDataSourcePrefix, 2, []kvp{
						{acctest.CtKey1, acctest.CtValue1Updated},
					}),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_TagWithOtherModification_numCacheClusters(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"
	clusterDataSourcePrefix := "data.aws_elasticache_cluster.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_tagAndNumCacheClusters(rName, 2, acctest.CtKey1, acctest.CtValue1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "2"),
					testAccReplicationGroupCheckMemberClusterTags(resourceName, clusterDataSourcePrefix, 2, []kvp{
						{acctest.CtKey1, acctest.CtValue1},
					}),
				),
			},
			{
				Config: testAccReplicationGroupConfig_tagAndNumCacheClusters(rName, 3, acctest.CtKey1, acctest.CtValue1Updated),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "3"),
					testAccReplicationGroupCheckMemberClusterTags(resourceName, clusterDataSourcePrefix, 3, []kvp{
						{acctest.CtKey1, acctest.CtValue1Updated},
					}),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_finalSnapshot(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_finalSnapshot(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrFinalSnapshotIdentifier, rName),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_autoMinorVersionUpgrade(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckClusterDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_autoMinorVersionUpgrade(rName, false),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrAutoMinorVersionUpgrade, acctest.CtFalse),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy"},
			},
			{
				Config: testAccReplicationGroupConfig_autoMinorVersionUpgrade(rName, true),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrAutoMinorVersionUpgrade, acctest.CtTrue),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_Validation_noNodeType(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5FactoriesMultipleRegions(ctx, t, 2),
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config:      testAccReplicationGroupConfig_validationNoNodeType(rName),
				ExpectError: regexache.MustCompile(`"node_type" is required unless "global_replication_group_id" is set.`),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_Validation_globalReplicationGroupIdAndNodeType(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5FactoriesMultipleRegions(ctx, t, 2),
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config:      testAccReplicationGroupConfig_validationGlobalIdAndNodeType(rName),
				ExpectError: regexache.MustCompile(`"global_replication_group_id": conflicts with node_type`),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_GlobalReplicationGroupID_basic(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	var pg awstypes.CacheParameterGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"
	primaryGroupResourceName := "aws_elasticache_replication_group.primary"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5FactoriesMultipleRegions(ctx, t, 2),
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			testAccCheckReplicationGroupDestroy(ctx, t),
			testAccCheckGlobalReplicationGroupMemberParameterGroupDestroy(ctx, t, &pg),
		),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_globalIDBasic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					testAccCheckReplicationGroupParameterGroupExists(ctx, t, &rg, &pg),
					resource.TestCheckResourceAttrPair(resourceName, "global_replication_group_id", "aws_elasticache_global_replication_group.test", "global_replication_group_id"),
					resource.TestCheckResourceAttrPair(resourceName, "node_type", primaryGroupResourceName, "node_type"),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrEngine, primaryGroupResourceName, names.AttrEngine),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrEngineVersion, primaryGroupResourceName, names.AttrEngineVersion),
					resource.TestMatchResourceAttr(resourceName, names.AttrParameterGroupName, regexache.MustCompile(fmt.Sprintf("^global-datastore-%s-", rName))),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "1"),
					resource.TestCheckResourceAttr(primaryGroupResourceName, "num_cache_clusters", "2"),
				),
			},
			{
				Config:                  testAccReplicationGroupConfig_globalIDBasic(rName),
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy"},
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_GlobalReplicationGroupID_full(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg1, rg2 awstypes.ReplicationGroup
	var pg1, pg2 awstypes.CacheParameterGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"
	primaryGroupResourceName := "aws_elasticache_replication_group.primary"

	initialNumCacheClusters := 2
	updatedNumCacheClusters := 3

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5FactoriesMultipleRegions(ctx, t, 2),
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			testAccCheckReplicationGroupDestroy(ctx, t),
			testAccCheckGlobalReplicationGroupMemberParameterGroupDestroy(ctx, t, &pg1),
			testAccCheckGlobalReplicationGroupMemberParameterGroupDestroy(ctx, t, &pg2),
		),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_globalIDFull(rName, initialNumCacheClusters),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg1),
					testAccCheckReplicationGroupParameterGroupExists(ctx, t, &rg1, &pg1),
					resource.TestCheckResourceAttrPair(resourceName, "global_replication_group_id", "aws_elasticache_global_replication_group.test", "global_replication_group_id"),
					resource.TestCheckResourceAttrPair(resourceName, "node_type", primaryGroupResourceName, "node_type"),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrEngine, primaryGroupResourceName, names.AttrEngine),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrEngineVersion, primaryGroupResourceName, names.AttrEngineVersion),
					resource.TestMatchResourceAttr(resourceName, names.AttrParameterGroupName, regexache.MustCompile(fmt.Sprintf("^global-datastore-%s-", rName))),

					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", strconv.Itoa(initialNumCacheClusters)),
					resource.TestCheckResourceAttrPair(resourceName, "multi_az_enabled", primaryGroupResourceName, "multi_az_enabled"),
					resource.TestCheckResourceAttrPair(resourceName, "automatic_failover_enabled", primaryGroupResourceName, "automatic_failover_enabled"),

					resource.TestCheckResourceAttr(resourceName, names.AttrPort, "16379"),

					resource.TestCheckResourceAttrPair(resourceName, "at_rest_encryption_enabled", primaryGroupResourceName, "at_rest_encryption_enabled"),
					resource.TestCheckResourceAttrPair(resourceName, "transit_encryption_enabled", primaryGroupResourceName, "transit_encryption_enabled"),
				),
			},
			{
				Config:                  testAccReplicationGroupConfig_globalIDBasic(rName),
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy"},
			},
			{
				Config: testAccReplicationGroupConfig_globalIDFull(rName, updatedNumCacheClusters),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg2),
					testAccCheckReplicationGroupParameterGroupExists(ctx, t, &rg2, &pg2),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", strconv.Itoa(updatedNumCacheClusters)),
				),
			},
		},
	})
}

// Test for out-of-band deletion
// Naming to allow grouping all TestAccAWSElastiCacheReplicationGroup_GlobalReplicationGroupID_* tests
func TestAccElastiCacheReplicationGroup_GlobalReplicationGroupID_disappears(t *testing.T) { // nosemgrep:ci.acceptance-test-naming-parent-disappears
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5FactoriesMultipleRegions(ctx, t, 2),
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_globalIDBasic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					acctest.CheckSDKResourceDisappears(ctx, t, tfelasticache.ResourceReplicationGroup(), resourceName),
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

// Regression test to ensure primary and secondary replication groups with the same
// name in different regions do not cause the destroy operation to fail.
//
// Ref: https://github.com/hashicorp/terraform-provider-aws/issues/50810
func TestAccElastiCacheReplicationGroup_GlobalReplicationGroupID_sameIDAsPrimary(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"
	primaryGroupResourceName := "aws_elasticache_replication_group.primary"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_globalIDSameIDAsPrimary(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrID, rName),
					resource.TestCheckResourceAttr(resourceName, names.AttrRegion, acctest.Region()),
					resource.TestCheckResourceAttrPair(resourceName, "global_replication_group_id", "aws_elasticache_global_replication_group.test", "global_replication_group_id"),
					resource.TestCheckResourceAttr(primaryGroupResourceName, names.AttrID, rName),
					resource.TestCheckResourceAttr(primaryGroupResourceName, names.AttrRegion, acctest.AlternateRegion()),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_GlobalReplicationGroupIDClusterMode_basic(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg1, rg2 awstypes.ReplicationGroup
	var pg1, pg2 awstypes.CacheParameterGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"
	primaryGroupResourceName := "aws_elasticache_replication_group.primary"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5FactoriesMultipleRegions(ctx, t, 2),
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			testAccCheckReplicationGroupDestroy(ctx, t),
			testAccCheckGlobalReplicationGroupMemberParameterGroupDestroy(ctx, t, &pg1),
			testAccCheckGlobalReplicationGroupMemberParameterGroupDestroy(ctx, t, &pg2),
		),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_globalIDClusterMode(rName, 2, 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg1),
					testAccCheckReplicationGroupParameterGroupExists(ctx, t, &rg1, &pg1),
					resource.TestCheckResourceAttr(resourceName, "num_node_groups", "2"),
					resource.TestCheckResourceAttr(resourceName, "replicas_per_node_group", "1"),
					resource.TestCheckResourceAttr(resourceName, "automatic_failover_enabled", acctest.CtTrue),
					resource.TestMatchResourceAttr(resourceName, names.AttrParameterGroupName, regexache.MustCompile(fmt.Sprintf("^global-datastore-%s-", rName))),

					resource.TestCheckResourceAttr(primaryGroupResourceName, "num_node_groups", "2"),
					resource.TestCheckResourceAttr(primaryGroupResourceName, "replicas_per_node_group", "2"),
				),
			},
			{
				Config:                  testAccReplicationGroupConfig_globalIDBasic(rName),
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy"},
			},
			{
				Config: testAccReplicationGroupConfig_globalIDClusterMode(rName, 1, 3),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg2),
					testAccCheckReplicationGroupParameterGroupExists(ctx, t, &rg2, &pg2),
					resource.TestCheckResourceAttr(resourceName, "num_node_groups", "2"),
					resource.TestCheckResourceAttr(resourceName, "replicas_per_node_group", "3"),

					resource.TestCheckResourceAttr(primaryGroupResourceName, "num_node_groups", "2"),
					resource.TestCheckResourceAttr(primaryGroupResourceName, "replicas_per_node_group", "1"),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_GlobalReplicationGroupIDClusterModeValidation_numNodeGroupsOnSecondary(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5FactoriesMultipleRegions(ctx, t, 2),
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config:      testAccReplicationGroupConfig_globalIDClusterModeNumNodeOnSecondary(rName),
				ExpectError: regexache.MustCompile(`"global_replication_group_id": conflicts with num_node_groups`),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_dataTiering(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var (
		rg      awstypes.ReplicationGroup
		version awstypes.CacheEngineVersion
	)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_dataTiering(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					testCheckEngineVersionLatest(ctx, t, "redis", &version),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "redis"),
					func(s *terraform.State) error {
						return resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, *version.EngineVersion)(s)
					},
					resource.TestCheckResourceAttr(resourceName, "data_tiering_enabled", acctest.CtTrue),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy"},
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_Engine_Redis_LogDeliveryConfigurations_ClusterMode_Disabled(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, "tf-acc-test")
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_dataSourceEngineRedisLogDeliveryConfigurations(rName, false, true, string(awstypes.DestinationTypeCloudWatchLogs), string(awstypes.LogFormatText), true, string(awstypes.DestinationTypeCloudWatchLogs), string(awstypes.LogFormatText)),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "redis"),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.0.destination", rName),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.0.destination_type", "cloudwatch-logs"),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.0.log_format", "text"),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.0.log_type", "engine-log"),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.1.destination", rName),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.1.destination_type", "cloudwatch-logs"),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.1.log_format", "text"),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.1.log_type", "slow-log"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					names.AttrApplyImmediately,
					"auth_token_update_strategy",
					names.AttrEngineVersion, // because we can't ignore the diff between `6.x` and `6.2`
				},
			},
			{
				Config: testAccReplicationGroupConfig_dataSourceEngineRedisLogDeliveryConfigurations(rName, false, true, string(awstypes.DestinationTypeCloudWatchLogs), string(awstypes.LogFormatText), true, string(awstypes.DestinationTypeKinesisFirehose), string(awstypes.LogFormatJson)),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "redis"),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.0.destination", rName),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.0.destination_type", "cloudwatch-logs"),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.0.log_format", "text"),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.0.log_type", "slow-log"),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.1.destination", rName),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.1.destination_type", "kinesis-firehose"),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.1.log_format", names.AttrJSON),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.1.log_type", "engine-log"),
				),
			},
			{
				Config: testAccReplicationGroupConfig_dataSourceEngineRedisLogDeliveryConfigurations(rName, false, true, string(awstypes.DestinationTypeKinesisFirehose), string(awstypes.LogFormatJson), false, "", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "redis"),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.0.destination", rName),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.0.destination_type", "kinesis-firehose"),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.0.log_format", names.AttrJSON),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.0.log_type", "slow-log"),
					resource.TestCheckNoResourceAttr(resourceName, "log_delivery_configuration.1.destination"),
					resource.TestCheckNoResourceAttr(resourceName, "log_delivery_configuration.1.destination_type"),
					resource.TestCheckNoResourceAttr(resourceName, "log_delivery_configuration.1.log_format"),
					resource.TestCheckNoResourceAttr(resourceName, "log_delivery_configuration.1.log_type"),
				),
			},
			{
				Config: testAccReplicationGroupConfig_dataSourceEngineRedisLogDeliveryConfigurations(rName, false, false, "", "", false, "", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "redis"),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtFalse),
					resource.TestCheckNoResourceAttr(resourceName, "log_delivery_configuration.0.destination"),
					resource.TestCheckNoResourceAttr(resourceName, "log_delivery_configuration.0.destination_type"),
					resource.TestCheckNoResourceAttr(resourceName, "log_delivery_configuration.0.log_format"),
					resource.TestCheckNoResourceAttr(resourceName, "log_delivery_configuration.0.log_type"),
					resource.TestCheckNoResourceAttr(resourceName, "log_delivery_configuration.1.destination"),
					resource.TestCheckNoResourceAttr(resourceName, "log_delivery_configuration.1.destination_type"),
					resource.TestCheckNoResourceAttr(resourceName, "log_delivery_configuration.1.log_format"),
					resource.TestCheckNoResourceAttr(resourceName, "log_delivery_configuration.1.log_type"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					names.AttrApplyImmediately,
					"auth_token_update_strategy",
					names.AttrEngineVersion, // because we can't ignore the diff between `6.x` and `6.2`
				},
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_Engine_Redis_LogDeliveryConfigurations_ClusterMode_Enabled(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, "tf-acc-test")
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_dataSourceEngineRedisLogDeliveryConfigurations(rName, true, true, string(awstypes.DestinationTypeCloudWatchLogs), string(awstypes.LogFormatText), true, string(awstypes.DestinationTypeCloudWatchLogs), string(awstypes.LogFormatText)),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "redis"),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, names.AttrParameterGroupName, "default.redis6.x.cluster.on"),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.0.destination", rName),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.0.destination_type", "cloudwatch-logs"),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.0.log_format", "text"),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.0.log_type", "engine-log"),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.1.destination", rName),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.1.destination_type", "cloudwatch-logs"),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.1.log_format", "text"),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.1.log_type", "slow-log"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					names.AttrApplyImmediately,
					"auth_token_update_strategy",
					names.AttrEngineVersion, // because we can't ignore the diff between `6.x` and `6.2`
				},
			},
			{
				Config: testAccReplicationGroupConfig_dataSourceEngineRedisLogDeliveryConfigurations(rName, true, true, string(awstypes.DestinationTypeCloudWatchLogs), string(awstypes.LogFormatText), true, string(awstypes.DestinationTypeKinesisFirehose), string(awstypes.LogFormatJson)),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "redis"),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, names.AttrParameterGroupName, "default.redis6.x.cluster.on"),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.0.destination", rName),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.0.destination_type", "cloudwatch-logs"),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.0.log_format", "text"),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.0.log_type", "slow-log"),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.1.destination", rName),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.1.destination_type", "kinesis-firehose"),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.1.log_format", names.AttrJSON),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.1.log_type", "engine-log"),
				),
			},
			{
				Config: testAccReplicationGroupConfig_dataSourceEngineRedisLogDeliveryConfigurations(rName, true, true, string(awstypes.DestinationTypeKinesisFirehose), string(awstypes.LogFormatJson), false, "", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "redis"),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, names.AttrParameterGroupName, "default.redis6.x.cluster.on"),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.0.destination", rName),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.0.destination_type", "kinesis-firehose"),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.0.log_format", names.AttrJSON),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.0.log_type", "slow-log"),
					resource.TestCheckNoResourceAttr(resourceName, "log_delivery_configuration.1.destination"),
					resource.TestCheckNoResourceAttr(resourceName, "log_delivery_configuration.1.destination_type"),
					resource.TestCheckNoResourceAttr(resourceName, "log_delivery_configuration.1.log_format"),
					resource.TestCheckNoResourceAttr(resourceName, "log_delivery_configuration.1.log_type"),
				),
			},
			{
				Config: testAccReplicationGroupConfig_dataSourceEngineRedisLogDeliveryConfigurations(rName, true, false, "", "", false, "", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "redis"),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtTrue),
					resource.TestCheckNoResourceAttr(resourceName, "log_delivery_configuration.0.destination"),
					resource.TestCheckNoResourceAttr(resourceName, "log_delivery_configuration.0.destination_type"),
					resource.TestCheckNoResourceAttr(resourceName, "log_delivery_configuration.0.log_format"),
					resource.TestCheckNoResourceAttr(resourceName, "log_delivery_configuration.0.log_type"),
					resource.TestCheckNoResourceAttr(resourceName, "log_delivery_configuration.1.destination"),
					resource.TestCheckNoResourceAttr(resourceName, "log_delivery_configuration.1.destination_type"),
					resource.TestCheckNoResourceAttr(resourceName, "log_delivery_configuration.1.log_format"),
					resource.TestCheckNoResourceAttr(resourceName, "log_delivery_configuration.1.log_type"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					names.AttrApplyImmediately,
					"auth_token_update_strategy",
					names.AttrEngineVersion, // because we can't ignore the diff between `6.x` and `6.2`
				},
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_GlobalReplicationGroupID_engineUpgradeAfterDisassociate(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	primaryGroupResourceName := "aws_elasticache_replication_group.primary"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_globalIDAssociated(rName, tfelasticache.EngineValkey, "7.2", "default.valkey7"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, primaryGroupResourceName, &rg),
					testAccCheckReplicationGroupIsInGlobalGroup(ctx, t, primaryGroupResourceName),
					resource.TestCheckResourceAttr(primaryGroupResourceName, names.AttrEngine, tfelasticache.EngineValkey),
					resource.TestCheckResourceAttr(primaryGroupResourceName, names.AttrEngineVersion, "7.2"),
					resource.TestCheckResourceAttr(primaryGroupResourceName, names.AttrParameterGroupName, "default.valkey7"),
					resource.TestCheckResourceAttr(primaryGroupResourceName, "num_cache_clusters", "1"),
				),
			},
			{
				Config: testAccReplicationGroupConfig_globalIDExcluded(rName, tfelasticache.EngineValkey, "7.2", "default.valkey7"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, primaryGroupResourceName, &rg),
					testAccCheckReplicationGroupIsNotInGlobalGroup(ctx, t, primaryGroupResourceName),
					resource.TestCheckResourceAttr(primaryGroupResourceName, names.AttrEngine, tfelasticache.EngineValkey),
					resource.TestCheckResourceAttr(primaryGroupResourceName, names.AttrEngineVersion, "7.2"),
					resource.TestMatchResourceAttr(primaryGroupResourceName, names.AttrParameterGroupName, regexache.MustCompile(`^global-datastore-.+$`)),
					resource.TestCheckResourceAttr(primaryGroupResourceName, "num_cache_clusters", "1"),
				),
				ExpectNonEmptyPlan: true,
			},
			{
				RefreshState: true,
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, primaryGroupResourceName, &rg),
					testAccCheckReplicationGroupIsNotInGlobalGroup(ctx, t, primaryGroupResourceName),
					resource.TestCheckResourceAttr(primaryGroupResourceName, names.AttrEngine, tfelasticache.EngineValkey),
					resource.TestCheckResourceAttr(primaryGroupResourceName, names.AttrEngineVersion, "7.2"),
					resource.TestMatchResourceAttr(primaryGroupResourceName, names.AttrParameterGroupName, regexache.MustCompile(`^global-datastore-.+$`)),
					resource.TestCheckResourceAttr(primaryGroupResourceName, "num_cache_clusters", "1"),
				),
				ExpectNonEmptyPlan: true,
			},
			{
				Config: testAccReplicationGroupConfig_globalIDExcluded(rName, tfelasticache.EngineValkey, "8.0", "default.valkey8"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, primaryGroupResourceName, &rg),
					testAccCheckReplicationGroupIsNotInGlobalGroup(ctx, t, primaryGroupResourceName),
					resource.TestCheckResourceAttr(primaryGroupResourceName, names.AttrEngine, tfelasticache.EngineValkey),
					resource.TestCheckResourceAttr(primaryGroupResourceName, names.AttrEngineVersion, "8.0"),
					resource.TestCheckResourceAttr(primaryGroupResourceName, names.AttrParameterGroupName, "default.valkey8"),
					resource.TestCheckResourceAttr(primaryGroupResourceName, "num_cache_clusters", "1"),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_RemoveNodeGroups_Valkey7(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_clusterModeWithNumNodeGroups(rName, "valkey", "7.2", 5),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "valkey"),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, "7.2"),
					resource.TestCheckResourceAttr(resourceName, "multi_az_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "automatic_failover_enabled", acctest.CtTrue),
					testAccCheckReplicationGroupNumNodeGroups(ctx, t, resourceName, 5),
					resource.TestCheckResourceAttr(resourceName, "num_node_groups", "5"),
					resource.TestCheckResourceAttr(resourceName, "replicas_per_node_group", "0"),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "at_rest_encryption_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtFalse),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy"},
			},
			{
				PreConfig: func() {
					conn := acctest.ProviderMeta(ctx, t).ElastiCacheClient(ctx)
					timeout := 40 * time.Minute
					nodeGroupsToRemove := []string{"0003", "0005"}

					if err := resourceReplicationGroupShardModifyRemoveNodes(ctx, conn, rName, 3, nodeGroupsToRemove, timeout); err != nil {
						t.Fatalf("error removing nodes: %s", err)
					}
				},
				Config: testAccReplicationGroupConfig_clusterModeWithNumNodeGroups(rName, "valkey", "7.2", 2),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "valkey"),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, "7.2"),
					resource.TestCheckResourceAttr(resourceName, "multi_az_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "automatic_failover_enabled", acctest.CtTrue),
					testAccCheckReplicationGroupNumNodeGroups(ctx, t, resourceName, 2),
					resource.TestCheckResourceAttr(resourceName, "num_node_groups", "2"),
					resource.TestCheckResourceAttr(resourceName, "replicas_per_node_group", "0"),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "at_rest_encryption_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtFalse),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_RemoveNodeGroups_Valkey7_3NodeGroups(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_clusterModeWithNumNodeGroups(rName, "valkey", "7.2", 5),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "valkey"),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, "7.2"),
					resource.TestCheckResourceAttr(resourceName, "multi_az_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "automatic_failover_enabled", acctest.CtTrue),
					testAccCheckReplicationGroupNumNodeGroups(ctx, t, resourceName, 5),
					resource.TestCheckResourceAttr(resourceName, "num_node_groups", "5"),
					resource.TestCheckResourceAttr(resourceName, "replicas_per_node_group", "0"),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "at_rest_encryption_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtFalse),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy"},
			},
			{
				PreConfig: func() {
					conn := acctest.ProviderMeta(ctx, t).ElastiCacheClient(ctx)
					timeout := 40 * time.Minute
					nodeGroupsToRemove := []string{"0003", "0005"}

					if err := resourceReplicationGroupShardModifyRemoveNodes(ctx, conn, rName, 3, nodeGroupsToRemove, timeout); err != nil {
						t.Fatalf("error removing nodes: %s", err)
					}
				},
				Config: testAccReplicationGroupConfig_clusterModeWithNumNodeGroups(rName, "valkey", "8.0", 3),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "valkey"),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, "8.0"),
					resource.TestCheckResourceAttr(resourceName, "multi_az_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "automatic_failover_enabled", acctest.CtTrue),
					testAccCheckReplicationGroupNumNodeGroups(ctx, t, resourceName, 3),
					resource.TestCheckResourceAttr(resourceName, "num_node_groups", "3"),
					resource.TestCheckResourceAttr(resourceName, "replicas_per_node_group", "0"),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "at_rest_encryption_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtFalse),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_RemoveNodeGroups_Valkey8(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_clusterModeWithNumNodeGroups(rName, "valkey", "8.0", 5),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "valkey"),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, "8.0"),
					resource.TestCheckResourceAttr(resourceName, "multi_az_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "automatic_failover_enabled", acctest.CtTrue),
					testAccCheckReplicationGroupNumNodeGroups(ctx, t, resourceName, 5),
					resource.TestCheckResourceAttr(resourceName, "num_node_groups", "5"),
					resource.TestCheckResourceAttr(resourceName, "replicas_per_node_group", "0"),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "at_rest_encryption_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtFalse),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy"},
			},
			{
				PreConfig: func() {
					conn := acctest.ProviderMeta(ctx, t).ElastiCacheClient(ctx)
					timeout := 40 * time.Minute
					nodeGroupsToRemove := []string{"0003", "0005"}

					if err := resourceReplicationGroupShardModifyRemoveNodes(ctx, conn, rName, 3, nodeGroupsToRemove, timeout); err != nil {
						t.Fatalf("error removing nodes: %s", err)
					}
				},
				Config: testAccReplicationGroupConfig_clusterModeWithNumNodeGroups(rName, "valkey", "8.0", 3),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "valkey"),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, "8.0"),
					resource.TestCheckResourceAttr(resourceName, "multi_az_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "automatic_failover_enabled", acctest.CtTrue),
					testAccCheckReplicationGroupNumNodeGroups(ctx, t, resourceName, 3),
					resource.TestCheckResourceAttr(resourceName, "num_node_groups", "3"),
					resource.TestCheckResourceAttr(resourceName, "replicas_per_node_group", "0"),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "at_rest_encryption_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtFalse),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_RemoveNodeGroups_Redis7ToValkey8(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_clusterModeWithNumNodeGroups(rName, "redis", "7.1", 5),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "redis"),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, "7.1"),
					resource.TestCheckResourceAttr(resourceName, "multi_az_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "automatic_failover_enabled", acctest.CtTrue),
					testAccCheckReplicationGroupNumNodeGroups(ctx, t, resourceName, 5),
					resource.TestCheckResourceAttr(resourceName, "num_node_groups", "5"),
					resource.TestCheckResourceAttr(resourceName, "replicas_per_node_group", "0"),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "at_rest_encryption_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtFalse),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy"},
			},
			{
				PreConfig: func() {
					conn := acctest.ProviderMeta(ctx, t).ElastiCacheClient(ctx)
					timeout := 40 * time.Minute
					nodeGroupsToRemove := []string{"0003", "0005"}

					if err := resourceReplicationGroupShardModifyRemoveNodes(ctx, conn, rName, 3, nodeGroupsToRemove, timeout); err != nil {
						t.Fatalf("error removing nodes: %s", err)
					}
				},
				Config: testAccReplicationGroupConfig_clusterModeWithNumNodeGroups(rName, "valkey", "8.0", 2),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "valkey"),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, "8.0"),
					resource.TestCheckResourceAttr(resourceName, "multi_az_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "automatic_failover_enabled", acctest.CtTrue),
					testAccCheckReplicationGroupNumNodeGroups(ctx, t, resourceName, 2),
					resource.TestCheckResourceAttr(resourceName, "num_node_groups", "2"),
					resource.TestCheckResourceAttr(resourceName, "replicas_per_node_group", "0"),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "at_rest_encryption_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtFalse),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_RemoveNodeGroups_Redis7ToValkey8_3NodeGroups(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_clusterModeWithNumNodeGroups(rName, "redis", "7.1", 5),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "redis"),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, "7.1"),
					resource.TestCheckResourceAttr(resourceName, "multi_az_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "automatic_failover_enabled", acctest.CtTrue),
					testAccCheckReplicationGroupNumNodeGroups(ctx, t, resourceName, 5),
					resource.TestCheckResourceAttr(resourceName, "num_node_groups", "5"),
					resource.TestCheckResourceAttr(resourceName, "replicas_per_node_group", "0"),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "at_rest_encryption_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtFalse),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy"},
			},
			{
				PreConfig: func() {
					conn := acctest.ProviderMeta(ctx, t).ElastiCacheClient(ctx)
					timeout := 40 * time.Minute
					nodeGroupsToRemove := []string{"0003", "0005"}

					if err := resourceReplicationGroupShardModifyRemoveNodes(ctx, conn, rName, 3, nodeGroupsToRemove, timeout); err != nil {
						t.Fatalf("error removing nodes: %s", err)
					}
				},
				Config: testAccReplicationGroupConfig_clusterModeWithNumNodeGroups(rName, "valkey", "8.0", 3),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "valkey"),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, "8.0"),
					resource.TestCheckResourceAttr(resourceName, "multi_az_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "automatic_failover_enabled", acctest.CtTrue),
					testAccCheckReplicationGroupNumNodeGroups(ctx, t, resourceName, 3),
					resource.TestCheckResourceAttr(resourceName, "num_node_groups", "3"),
					resource.TestCheckResourceAttr(resourceName, "replicas_per_node_group", "0"),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "at_rest_encryption_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtFalse),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_Snapshot_ClusterModeDisabled_Redis7(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_snapshotDisabledClusterModeDisabled(rName, "redis", "7.1", 3),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "redis"),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, "7.1"),
					resource.TestCheckResourceAttr(resourceName, "multi_az_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "automatic_failover_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "3"),
					resource.TestCheckResourceAttr(resourceName, "member_clusters.#", "3"),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "at_rest_encryption_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "snapshot_retention_limit", "0"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy"},
			},
			{
				PreConfig: func() {
					conn := acctest.ProviderMeta(ctx, t).ElastiCacheClient(ctx)
					timeout := 40 * time.Minute
					oldPrimary := formatReplicationGroupClusterID(rName, 1)
					newPrimary := formatReplicationGroupClusterID(rName, 2)

					if err := resourceReplicationGroupSetPrimaryClusterID(ctx, conn, rName, newPrimary, timeout); err != nil {
						t.Fatalf("error changing primary cache cluster: %s", err)
					}

					if _, err := tfelasticache.WaitCacheClusterAvailable(ctx, conn, oldPrimary, timeout); err != nil {
						t.Fatalf("error Cache Cluster Unavailable (%s): %s", oldPrimary, err)
					}
				},
				Config: testAccReplicationGroupConfig_snapshotDisabledClusterModeDisabled(rName, "redis", "7.1", 3),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "redis"),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, "7.1"),
					resource.TestCheckResourceAttr(resourceName, "multi_az_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "automatic_failover_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "3"),
					resource.TestCheckResourceAttr(resourceName, "member_clusters.#", "3"),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "at_rest_encryption_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "snapshot_retention_limit", "0"),
				),
			},
			{
				PreConfig: func() {
					conn := acctest.ProviderMeta(ctx, t).ElastiCacheClient(ctx)
					timeout := 40 * time.Minute
					cacheClusterToRemove := formatReplicationGroupClusterID(rName, 1)

					if err := tfelasticache.DeleteCacheCluster(ctx, conn, cacheClusterToRemove, ""); err != nil {
						t.Fatalf("error deleting Cache Cluster (%s): %s", cacheClusterToRemove, err)
					}

					if _, err := tfelasticache.WaitCacheClusterDeleted(ctx, conn, cacheClusterToRemove, timeout); err != nil {
						t.Fatalf("error deleting Cache Cluster (%s): %s", cacheClusterToRemove, err)
					}
				},
				Config: testAccReplicationGroupConfig_snapshotDisabledClusterModeDisabled(rName, "redis", "7.1", 2),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "redis"),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, "7.1"),
					resource.TestCheckResourceAttr(resourceName, "multi_az_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "automatic_failover_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "2"),
					resource.TestCheckResourceAttr(resourceName, "member_clusters.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "at_rest_encryption_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "snapshot_retention_limit", "0"),
				),
			},
			{
				Config: testAccReplicationGroupConfig_snapshotEnabledClusterModeDisabled(rName, "redis", "7.1", 2),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "redis"),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, "7.1"),
					resource.TestCheckResourceAttr(resourceName, "multi_az_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "automatic_failover_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "2"),
					resource.TestCheckResourceAttr(resourceName, "member_clusters.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "at_rest_encryption_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "snapshot_retention_limit", "10"),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_Snapshot_ClusterModeDisabled_Valkey7(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_snapshotDisabledClusterModeDisabled(rName, "valkey", "7.2", 3),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "valkey"),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, "7.2"),
					resource.TestCheckResourceAttr(resourceName, "multi_az_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "automatic_failover_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "3"),
					resource.TestCheckResourceAttr(resourceName, "member_clusters.#", "3"),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "at_rest_encryption_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "snapshot_retention_limit", "0"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy"},
			},
			{
				PreConfig: func() {
					conn := acctest.ProviderMeta(ctx, t).ElastiCacheClient(ctx)
					timeout := 40 * time.Minute
					oldPrimary := formatReplicationGroupClusterID(rName, 1)
					newPrimary := formatReplicationGroupClusterID(rName, 2)

					if err := resourceReplicationGroupSetPrimaryClusterID(ctx, conn, rName, newPrimary, timeout); err != nil {
						t.Fatalf("error changing primary cache cluster: %s", err)
					}

					if _, err := tfelasticache.WaitCacheClusterAvailable(ctx, conn, oldPrimary, timeout); err != nil {
						t.Fatalf("error Cache Cluster Unavailable (%s): %s", oldPrimary, err)
					}
				},
				Config: testAccReplicationGroupConfig_snapshotDisabledClusterModeDisabled(rName, "valkey", "7.2", 3),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "valkey"),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, "7.2"),
					resource.TestCheckResourceAttr(resourceName, "multi_az_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "automatic_failover_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "3"),
					resource.TestCheckResourceAttr(resourceName, "member_clusters.#", "3"),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "at_rest_encryption_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "snapshot_retention_limit", "0"),
				),
			},
			{
				PreConfig: func() {
					conn := acctest.ProviderMeta(ctx, t).ElastiCacheClient(ctx)
					timeout := 40 * time.Minute
					cacheClusterToRemove := formatReplicationGroupClusterID(rName, 1)

					if err := tfelasticache.DeleteCacheCluster(ctx, conn, cacheClusterToRemove, ""); err != nil {
						t.Fatalf("error deleting Cache Cluster (%s): %s", cacheClusterToRemove, err)
					}

					if _, err := tfelasticache.WaitCacheClusterDeleted(ctx, conn, cacheClusterToRemove, timeout); err != nil {
						t.Fatalf("error deleting Cache Cluster (%s): %s", cacheClusterToRemove, err)
					}
				},
				Config: testAccReplicationGroupConfig_snapshotDisabledClusterModeDisabled(rName, "valkey", "7.2", 2),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "valkey"),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, "7.2"),
					resource.TestCheckResourceAttr(resourceName, "multi_az_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "automatic_failover_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "2"),
					resource.TestCheckResourceAttr(resourceName, "member_clusters.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "at_rest_encryption_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "snapshot_retention_limit", "0"),
				),
			},
			{
				Config: testAccReplicationGroupConfig_snapshotEnabledClusterModeDisabled(rName, "valkey", "7.2", 2),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "valkey"),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, "7.2"),
					resource.TestCheckResourceAttr(resourceName, "multi_az_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "automatic_failover_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "num_cache_clusters", "2"),
					resource.TestCheckResourceAttr(resourceName, "member_clusters.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "at_rest_encryption_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "snapshot_retention_limit", "10"),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_Snapshot_ClusterModeEnabled_Redis7(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_snapshotDisabledClusterModeEnabled(rName, "redis", "7.1"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "redis"),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, "7.1"),
					resource.TestCheckResourceAttr(resourceName, "multi_az_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "automatic_failover_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "num_node_groups", "2"),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "at_rest_encryption_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "snapshot_retention_limit", "0"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy"},
			},
			{
				Config: testAccReplicationGroupConfig_snapshotEnabledClusterModeEnabled(rName, "redis", "7.1"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "redis"),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, "7.1"),
					resource.TestCheckResourceAttr(resourceName, "multi_az_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "automatic_failover_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "num_node_groups", "2"),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "at_rest_encryption_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "snapshot_retention_limit", "10"),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_Snapshot_ClusterModeEnabled_Valkey7(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_snapshotDisabledClusterModeEnabled(rName, "valkey", "7.2"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "valkey"),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, "7.2"),
					resource.TestCheckResourceAttr(resourceName, "multi_az_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "automatic_failover_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "num_node_groups", "2"),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "at_rest_encryption_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "snapshot_retention_limit", "0"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy"},
			},
			{
				Config: testAccReplicationGroupConfig_snapshotEnabledClusterModeEnabled(rName, "valkey", "7.2"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "valkey"),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, "7.2"),
					resource.TestCheckResourceAttr(resourceName, "multi_az_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "automatic_failover_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "num_node_groups", "2"),
					resource.TestCheckResourceAttr(resourceName, "cluster_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "at_rest_encryption_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "snapshot_retention_limit", "10"),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_PendingNodeType_Redis(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_pendingNodeType(rName, "cache.t3.small", true, "redis"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "node_type", "cache.t3.small"),
				),
			},
			{
				Config: testAccReplicationGroupConfig_pendingNodeType(rName, "cache.t3.medium", false, "redis"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "node_type", "cache.t3.medium"),
				),
				// The modification is deferred to the maintenance window
				// (apply_immediately = false), so the pending node type must be
				// reflected in state. The framework's post-apply, post-refresh plan
				// check confirms this produces no perpetual diff.
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_SlowLog_Redis5ToRedis6(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_Redis_v5(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "redis"),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, "5.0.6"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy"},
			},
			{
				Config: testAccReplicationGroupConfig_slowLog(rName, "redis", "6.0"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "redis"),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, "6.0"),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.0.destination", rName),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.0.destination_type", "cloudwatch-logs"),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.0.log_format", "text"),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.0.log_type", "slow-log"),
				),
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_PendingNodeType_Valkey(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_pendingNodeType(rName, "cache.t3.small", true, "valkey"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "node_type", "cache.t3.small"),
				),
			},
			{
				Config: testAccReplicationGroupConfig_pendingNodeType(rName, "cache.t3.medium", false, "valkey"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, "node_type", "cache.t3.medium"),
				),
				// The modification is deferred to the maintenance window
				// (apply_immediately = false), so the pending node type must be
				// reflected in state. The framework's post-apply, post-refresh plan
				// check confirms this produces no perpetual diff.
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

func TestAccElastiCacheReplicationGroup_SlowLog_Redis5ToValkey7(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var rg awstypes.ReplicationGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elasticache_replication_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ElastiCacheServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckReplicationGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccReplicationGroupConfig_Redis_v5(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "redis"),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, "5.0.6"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{names.AttrApplyImmediately, "auth_token_update_strategy"},
			},
			{
				Config: testAccReplicationGroupConfig_slowLog(rName, "valkey", "7.2"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckReplicationGroupExists(ctx, t, resourceName, &rg),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngine, "valkey"),
					resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, "7.2"),
					resource.TestCheckResourceAttr(resourceName, "transit_encryption_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.0.destination", rName),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.0.destination_type", "cloudwatch-logs"),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.0.log_format", "text"),
					resource.TestCheckResourceAttr(resourceName, "log_delivery_configuration.0.log_type", "slow-log"),
				),
			},
		},
	})
}

func testAccCheckReplicationGroupExists(ctx context.Context, t *testing.T, n string, v *awstypes.ReplicationGroup) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).ElastiCacheClient(ctx)

		output, err := tfelasticache.FindReplicationGroupByID(ctx, conn, rs.Primary.ID)

		if err != nil {
			return err
		}

		*v = *output

		return nil
	}
}

func testAccCheckReplicationGroupDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).ElastiCacheClient(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_elasticache_replication_group" {
				continue
			}

			_, err := tfelasticache.FindReplicationGroupByID(ctx, conn, rs.Primary.ID)

			if retry.NotFound(err) {
				continue
			}

			if err != nil {
				return err
			}

			return fmt.Errorf("ElastiCache Replication Group (%s) still exists", rs.Primary.ID)
		}
		return nil
	}
}

func testAccCheckReplicationGroupIsInGlobalGroup(ctx context.Context, t *testing.T, resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource not found in state: %s", resourceName)
		}

		conn := acctest.ProviderMeta(ctx, t).ElastiCacheClient(ctx)

		rg, err := tfelasticache.FindReplicationGroupByID(ctx, conn, rs.Primary.ID)
		if err != nil {
			if retry.NotFound(err) {
				return fmt.Errorf("expected replication group (%s) to exist but was not found", rs.Primary.ID)
			}
			return err
		}

		if rg.GlobalReplicationGroupInfo == nil {
			return fmt.Errorf(
				"expected replication group (%s) to be part of a global replication group but AWS reports none",
				rs.Primary.ID,
			)
		}
		return nil
	}
}

func testAccCheckReplicationGroupIsNotInGlobalGroup(ctx context.Context, t *testing.T, resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceName)
		}

		conn := acctest.ProviderMeta(ctx, t).ElastiCacheClient(ctx)

		rg, err := tfelasticache.FindReplicationGroupByID(ctx, conn, rs.Primary.ID)
		if err != nil {
			if retry.NotFound(err) {
				return nil
			}
			return err
		}

		if info := rg.GlobalReplicationGroupInfo; info != nil {
			id := aws.ToString(info.GlobalReplicationGroupId)
			if id != "" {
				return fmt.Errorf(
					"expected replication group (%s) NOT to be in any global replication group, but found it in (%s)",
					rs.Primary.ID, id,
				)
			}
		}

		return nil
	}
}

func testAccCheckReplicationGroupNumNodeGroups(ctx context.Context, t *testing.T, n string, count int) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).ElastiCacheClient(ctx)

		id := rs.Primary.ID
		output, err := tfelasticache.FindReplicationGroupByID(ctx, conn, id)

		if err != nil {
			return err
		}
		if len(output.NodeGroups) != count {
			return fmt.Errorf("ElastiCache Replication Group (%s) does not have num_node_groups = %d", id, count)
		}

		return nil
	}
}

func testAccCheckReplicationGroupParameterGroupExists(ctx context.Context, t *testing.T, rg *awstypes.ReplicationGroup, v *awstypes.CacheParameterGroup) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).ElastiCacheClient(ctx)

		cacheClusterID := aws.ToString(rg.NodeGroups[0].NodeGroupMembers[0].CacheClusterId)
		cluster, err := tfelasticache.FindCacheClusterByID(ctx, conn, cacheClusterID)

		if err != nil {
			return fmt.Errorf("reading ElastiCache Cluster (%s): %w", cacheClusterID, err)
		}

		name := aws.ToString(cluster.CacheParameterGroup.CacheParameterGroupName)
		output, err := tfelasticache.FindCacheParameterGroupByName(ctx, conn, name)

		if err != nil {
			return fmt.Errorf("reading ElastiCache Parameter Group (%s): %w", name, err)
		}

		*v = *output

		return nil
	}
}

func testAccCheckGlobalReplicationGroupMemberParameterGroupDestroy(ctx context.Context, t *testing.T, v *awstypes.CacheParameterGroup) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).ElastiCacheClient(ctx)

		name := aws.ToString(v.CacheParameterGroupName)
		_, err := tfelasticache.FindCacheParameterGroupByName(ctx, conn, name)

		if retry.NotFound(err) {
			return nil
		}

		if err != nil {
			return err
		}

		return fmt.Errorf("ElastiCache Parameter Group (%s) still exists", name)
	}
}

func testAccCheckReplicationGroupUserGroup(ctx context.Context, t *testing.T, n, userGroupID string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).ElastiCacheClient(ctx)

		id := rs.Primary.ID
		output, err := tfelasticache.FindReplicationGroupByID(ctx, conn, id)

		if err != nil {
			return err
		}

		if len(output.UserGroupIds) < 1 {
			return fmt.Errorf("ElastiCache Replication Group (%s) was not assigned any User Groups", id)
		}

		if v := output.UserGroupIds[0]; v != userGroupID {
			return fmt.Errorf("ElastiCache Replication Group (%s) was not assigned User Group (%s), User Group was (%s) instead", n, userGroupID, v)
		}

		return nil
	}
}

func testAccCheckReplicationGroupRecreated(i, j *awstypes.ReplicationGroup) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if aws.ToTime(i.ReplicationGroupCreateTime).Equal(aws.ToTime(j.ReplicationGroupCreateTime)) {
			return errors.New("ElastiCache Replication Group not recreated")
		}

		return nil
	}
}

func testAccCheckReplicationGroupNotRecreated(i, j *awstypes.ReplicationGroup) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if !aws.ToTime(i.ReplicationGroupCreateTime).Equal(aws.ToTime(j.ReplicationGroupCreateTime)) {
			return errors.New("ElastiCache Replication Group recreated")
		}

		return nil
	}
}

func testCheckEngineStuffRedisDefault(ctx context.Context, t *testing.T, resourceName string) resource.TestCheckFunc {
	var (
		version        awstypes.CacheEngineVersion
		parameterGroup awstypes.CacheParameterGroup
	)

	checks := []resource.TestCheckFunc{
		testCheckEngineVersionLatest(ctx, t, "redis", &version),
		testCheckParameterGroupDefault(ctx, t, &version, &parameterGroup),
		func(s *terraform.State) error {
			return resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, *version.EngineVersion)(s)
		},
		func(s *terraform.State) error {
			return resource.TestMatchResourceAttr(resourceName, "engine_version_actual", regexache.MustCompile(fmt.Sprintf(`^%s\.[[:digit:]]+$`, *version.EngineVersion)))(s)
		},
		func(s *terraform.State) error {
			return resource.TestCheckResourceAttr(resourceName, names.AttrParameterGroupName, *parameterGroup.CacheParameterGroupName)(s)
		},
	}

	return resource.ComposeAggregateTestCheckFunc(checks...)
}

func testCheckEngineStuffValkeyDefault(ctx context.Context, t *testing.T, resourceName string) resource.TestCheckFunc {
	var (
		version        awstypes.CacheEngineVersion
		parameterGroup awstypes.CacheParameterGroup
	)

	checks := []resource.TestCheckFunc{
		testCheckEngineVersionLatest(ctx, t, "valkey", &version),
		testCheckParameterGroupDefault(ctx, t, &version, &parameterGroup),
		func(s *terraform.State) error {
			return resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, *version.EngineVersion)(s)
		},
		func(s *terraform.State) error {
			return resource.TestMatchResourceAttr(resourceName, "engine_version_actual", regexache.MustCompile(fmt.Sprintf(`^%s\.[[:digit:]]+$`, *version.EngineVersion)))(s)
		},
		func(s *terraform.State) error {
			return resource.TestCheckResourceAttr(resourceName, names.AttrParameterGroupName, *parameterGroup.CacheParameterGroupName)(s)
		},
	}

	return resource.ComposeAggregateTestCheckFunc(checks...)
}

func testCheckEngineVersionLatest(ctx context.Context, t *testing.T, engine string, v *awstypes.CacheEngineVersion) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).ElastiCacheClient(ctx)

		versions, err := conn.DescribeCacheEngineVersions(ctx, &elasticache.DescribeCacheEngineVersionsInput{
			Engine:      aws.String(engine),
			DefaultOnly: aws.Bool(true),
		})
		if err != nil {
			return err
		}
		if versions == nil || len(versions.CacheEngineVersions) == 0 {
			return errors.New("empty result")
		}
		if l := len(versions.CacheEngineVersions); l > 1 {
			return fmt.Errorf("too many results: %d", l)
		}

		*v = versions.CacheEngineVersions[0]

		return nil
	}
}

func testCheckParameterGroupDefault(ctx context.Context, t *testing.T, version *awstypes.CacheEngineVersion, v *awstypes.CacheParameterGroup) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).ElastiCacheClient(ctx)

		output, err := tfelasticache.FindCacheParameterGroup(ctx, conn, &elasticache.DescribeCacheParameterGroupsInput{}, tfslices.PredicateAnd(
			func(v *awstypes.CacheParameterGroup) bool {
				return aws.ToString(v.CacheParameterGroupFamily) == aws.ToString(version.CacheParameterGroupFamily)
			},
			func(v *awstypes.CacheParameterGroup) bool {
				name := aws.ToString(v.CacheParameterGroupName)
				return strings.HasPrefix(name, "default.") && !strings.HasSuffix(name, ".cluster.on")
			},
		))

		if err != nil {
			return err
		}

		*v = *output

		return nil
	}
}

func testCheckEngineStuffClusterEnabledDefault(ctx context.Context, t *testing.T, resourceName string) resource.TestCheckFunc {
	var (
		version        awstypes.CacheEngineVersion
		parameterGroup awstypes.CacheParameterGroup
	)

	checks := []resource.TestCheckFunc{
		testCheckEngineVersionLatest(ctx, t, "redis", &version),
		testCheckRedisParameterGroupClusterEnabledDefault(ctx, t, &version, &parameterGroup),
		func(s *terraform.State) error {
			return resource.TestCheckResourceAttr(resourceName, names.AttrEngineVersion, *version.EngineVersion)(s)
		},
		func(s *terraform.State) error {
			return resource.TestMatchResourceAttr(resourceName, "engine_version_actual", regexache.MustCompile(fmt.Sprintf(`^%s\.[[:digit:]]+$`, *version.EngineVersion)))(s)
		},
		func(s *terraform.State) error {
			return resource.TestCheckResourceAttr(resourceName, names.AttrParameterGroupName, *parameterGroup.CacheParameterGroupName)(s)
		},
	}

	return resource.ComposeAggregateTestCheckFunc(checks...)
}

func testCheckRedisParameterGroupClusterEnabledDefault(ctx context.Context, t *testing.T, version *awstypes.CacheEngineVersion, v *awstypes.CacheParameterGroup) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).ElastiCacheClient(ctx)

		output, err := tfelasticache.FindCacheParameterGroup(ctx, conn, &elasticache.DescribeCacheParameterGroupsInput{}, tfslices.PredicateAnd(
			func(v *awstypes.CacheParameterGroup) bool {
				return aws.ToString(v.CacheParameterGroupFamily) == aws.ToString(version.CacheParameterGroupFamily)
			},
			func(v *awstypes.CacheParameterGroup) bool {
				name := aws.ToString(v.CacheParameterGroupName)
				return strings.HasPrefix(name, "default.") && strings.HasSuffix(name, ".cluster.on")
			},
		))

		if err != nil {
			return err
		}

		*v = *output

		return nil
	}
}

type kvp struct {
	key   string
	value string
}

func testAccReplicationGroupCheckMemberClusterTags(resourceName, dataSourceNamePrefix string, memberCount int, kvs []kvp) resource.TestCheckFunc {
	checks := testAccCheckResourceTags(resourceName, kvs)
	checks = append(checks, resource.TestCheckResourceAttr(resourceName, "member_clusters.#", strconv.Itoa(memberCount))) // sanity check

	for i := range memberCount {
		dataSourceName := fmt.Sprintf("%s.%d", dataSourceNamePrefix, i)
		checks = append(checks, testAccCheckResourceTags(dataSourceName, kvs)...)
	}
	return resource.ComposeAggregateTestCheckFunc(checks...)
}

func testAccCheckResourceTags(resourceName string, kvs []kvp) []resource.TestCheckFunc {
	checks := make([]resource.TestCheckFunc, 1, 1+len(kvs))
	checks[0] = resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, strconv.Itoa(len(kvs)))
	for _, kv := range kvs {
		checks = append(checks, resource.TestCheckResourceAttr(resourceName, fmt.Sprintf("tags.%s", kv.key), kv.value))
	}
	return checks
}

func resourceReplicationGroupShardModifyRemoveNodes(ctx context.Context, conn *elasticache.Client, replicationGroupID string, newNodeGroupCount int, nodeGroupsToRemove []string, timeout time.Duration) error {
	return resourceReplicationGroupShardModify(ctx, conn, timeout, &elasticache.ModifyReplicationGroupShardConfigurationInput{
		ApplyImmediately:   aws.Bool(true),
		NodeGroupCount:     aws.Int32(int32(newNodeGroupCount)),
		ReplicationGroupId: aws.String(replicationGroupID),
		NodeGroupsToRemove: nodeGroupsToRemove,
	})
}

func resourceReplicationGroupDisableAutomaticFailover(ctx context.Context, conn *elasticache.Client, replicationGroupID string, timeout time.Duration) error {
	return resourceReplicationGroupModify(ctx, conn, timeout, &elasticache.ModifyReplicationGroupInput{
		ReplicationGroupId:       aws.String(replicationGroupID),
		ApplyImmediately:         aws.Bool(true),
		AutomaticFailoverEnabled: aws.Bool(false),
		MultiAZEnabled:           aws.Bool(false),
	})
}

func resourceReplicationGroupEnableAutomaticFailover(ctx context.Context, conn *elasticache.Client, replicationGroupID string, multiAZEnabled bool, timeout time.Duration) error {
	return resourceReplicationGroupModify(ctx, conn, timeout, &elasticache.ModifyReplicationGroupInput{
		ReplicationGroupId:       aws.String(replicationGroupID),
		ApplyImmediately:         aws.Bool(true),
		AutomaticFailoverEnabled: aws.Bool(true),
		MultiAZEnabled:           aws.Bool(multiAZEnabled),
	})
}

func resourceReplicationGroupSetPrimaryClusterID(ctx context.Context, conn *elasticache.Client, replicationGroupID, primaryClusterID string, timeout time.Duration) error {
	return resourceReplicationGroupModify(ctx, conn, timeout, &elasticache.ModifyReplicationGroupInput{
		ReplicationGroupId: aws.String(replicationGroupID),
		ApplyImmediately:   aws.Bool(true),
		PrimaryClusterId:   aws.String(primaryClusterID),
	})
}

func resourceReplicationGroupUpgradeEngineVersion(ctx context.Context, conn *elasticache.Client, replicationGroupID, engineVersion string, timeout time.Duration) error {
	return resourceReplicationGroupModify(ctx, conn, timeout, &elasticache.ModifyReplicationGroupInput{
		ReplicationGroupId: aws.String(replicationGroupID),
		ApplyImmediately:   aws.Bool(true),
		EngineVersion:      aws.String(engineVersion),
	})
}

func resourceReplicationGroupModify(ctx context.Context, conn *elasticache.Client, timeout time.Duration, input *elasticache.ModifyReplicationGroupInput) error {
	_, err := conn.ModifyReplicationGroup(ctx, input)
	if err != nil {
		return fmt.Errorf("error requesting modification: %w", err)
	}

	const (
		delay = 30 * time.Second
	)
	_, err = tfelasticache.WaitReplicationGroupAvailable(ctx, conn, aws.ToString(input.ReplicationGroupId), timeout, delay)
	if err != nil {
		return fmt.Errorf("error waiting for modification: %w", err)
	}
	return nil
}

func resourceReplicationGroupShardModify(ctx context.Context, conn *elasticache.Client, timeout time.Duration, input *elasticache.ModifyReplicationGroupShardConfigurationInput) error {
	_, err := conn.ModifyReplicationGroupShardConfiguration(ctx, input)
	if err != nil {
		return fmt.Errorf("error requesting modification: %w", err)
	}

	const (
		delay = 30 * time.Second
	)
	_, err = tfelasticache.WaitReplicationGroupAvailable(ctx, conn, aws.ToString(input.ReplicationGroupId), timeout, delay)
	if err != nil {
		return fmt.Errorf("error waiting for modification: %w", err)
	}
	return nil
}

func formatReplicationGroupClusterID(replicationGroupID string, clusterID int) string {
	return fmt.Sprintf("%s-%03d", replicationGroupID, clusterID)
}

func testAccReplicationGroupConfig_basic_engine(rName string, engine string) string {
	return fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id = %[1]q
  description          = "test description"
  node_type            = "cache.t3.small"
  port                 = 6379
  apply_immediately    = true
  maintenance_window   = "tue:06:30-tue:07:30"
  snapshot_window      = "01:00-02:00"
  engine               = %[2]q
}
`, rName, engine)
}

func testAccReplicationGroupConfig_Valkey_durabilityBase(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigVPCWithSubnets(rName, 2),
		fmt.Sprintf(`
resource "aws_elasticache_subnet_group" "test" {
  name       = %[1]q
  subnet_ids = aws_subnet.test[*].id
}
`, rName),
	)
}

func testAccReplicationGroupConfig_Valkey_durabilitySettings(rName, description, nodeType, settings string) string {
	return acctest.ConfigCompose(
		testAccReplicationGroupConfig_Valkey_durabilityBase(rName),
		fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id       = %[1]q
  description                = %[2]q
  node_type                  = %[3]q
  subnet_group_name          = aws_elasticache_subnet_group.test.name
  multi_az_enabled           = true
  automatic_failover_enabled = true
  transit_encryption_enabled = true
  port                       = 6379
  maintenance_window         = "tue:06:30-tue:07:30"
  snapshot_window            = "01:00-02:00"
  engine                     = "valkey"
  engine_version             = "9.0"
  cluster_mode               = "enabled"
  num_node_groups            = 2
  replicas_per_node_group    = 1

%[4]s

  # Turning durability on or off replaces every node in both shards, which can exceed the 40m default.
  timeouts {
    update = "90m"
  }
}
`, rName, description, nodeType, settings),
	)
}

func testAccReplicationGroupConfig_Valkey_durability(rName, durability string) string {
	return testAccReplicationGroupConfig_Valkey_durabilityApplyImmediately(rName, durability, true)
}

func testAccReplicationGroupConfig_Valkey_durabilityApplyImmediately(rName, durability string, applyImmediately bool) string {
	return testAccReplicationGroupConfig_Valkey_durabilitySettings(rName, "test description", "cache.r7g.large", fmt.Sprintf(`
  apply_immediately = %[1]t
  durability        = %[2]q
`, applyImmediately, durability))
}

func testAccReplicationGroupConfig_Valkey_durabilityDescription(rName, durability, description string) string {
	return testAccReplicationGroupConfig_Valkey_durabilitySettings(rName, description, "cache.r7g.large", fmt.Sprintf(`
  apply_immediately = true
  durability        = %[1]q
`, durability))
}

func testAccReplicationGroupConfig_Valkey_durabilityNodeType(rName, durability, nodeType string, applyImmediately bool) string {
	return testAccReplicationGroupConfig_Valkey_durabilitySettings(rName, "test description", nodeType, fmt.Sprintf(`
  apply_immediately = %[1]t
  durability        = %[2]q
`, applyImmediately, durability))
}

func testAccReplicationGroupConfig_Valkey_durabilityOmitted(rName string) string {
	return testAccReplicationGroupConfig_Valkey_durabilitySettings(rName, "test description", "cache.r7g.large", `
  apply_immediately = true
`)
}

func testAccReplicationGroupConfig_Valkey_durabilityNoTransitEncryption(rName, durability string) string {
	return acctest.ConfigCompose(
		testAccReplicationGroupConfig_Valkey_durabilityBase(rName),
		fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id       = %[1]q
  description                = "test description"
  node_type                  = "cache.r7g.large"
  subnet_group_name          = aws_elasticache_subnet_group.test.name
  multi_az_enabled           = true
  automatic_failover_enabled = true
  port                       = 6379
  engine                     = "valkey"
  engine_version             = "9.0"
  cluster_mode               = "enabled"
  num_node_groups            = 2
  replicas_per_node_group    = 1
  apply_immediately          = true
  durability                 = %[2]q
}
`, rName, durability),
	)
}

func testAccReplicationGroupConfig_Valkey_durabilityAtRestEncryptionDisabled(rName, durability string) string {
	return testAccReplicationGroupConfig_Valkey_durabilitySettings(rName, "test description", "cache.r7g.large", fmt.Sprintf(`
  apply_immediately          = true
  at_rest_encryption_enabled = false
  durability                 = %[1]q
`, durability))
}

func testAccReplicationGroupConfig_slowLog(rName string, engine string, engineVersion string) string {
	return fmt.Sprintf(`
resource "aws_cloudwatch_log_group" "test" {
  name              = "%[1]s"
  retention_in_days = 7
}

resource "aws_elasticache_replication_group" "test" {
  replication_group_id       = %[1]q
  description                = "test description"
  node_type                  = "cache.t3.small"
  port                       = 6379
  apply_immediately          = true
  engine                     = %[2]q
  engine_version             = %[3]q
  cluster_mode               = "disabled"
  transit_encryption_enabled = true

  log_delivery_configuration {
    destination      = aws_cloudwatch_log_group.test.name
    destination_type = "cloudwatch-logs"
    log_format       = "text"
    log_type         = "slow-log"
  }
}
`, rName, engine, engineVersion)
}

func testAccReplicationGroupConfig_clusterModeWithNumNodeGroups(rName string, engine string, engineVersion string, numNodeGroups int) string {
	return testAccReplicationGroupConfig_clusterModeWithNumNodeGroupsReplica(rName, engine, engineVersion, numNodeGroups, 0)
}
func testAccReplicationGroupConfig_clusterModeWithNumNodeGroupsReplica(rName string, engine string, engineVersion string, numNodeGroups int, replicationPerNodeGroup int) string {
	return fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id    = %[1]q
  description             = "test description"
  node_type               = "cache.t3.small"
  port                    = 6379
  apply_immediately       = true
  maintenance_window      = "tue:06:30-tue:07:30"
  snapshot_window         = "01:00-02:00"
  engine                  = %[2]q
  engine_version          = %[3]q
  cluster_mode            = "enabled"
  num_node_groups         = %[4]d
  replicas_per_node_group = %[5]d

  automatic_failover_enabled = true
  multi_az_enabled           = false

  at_rest_encryption_enabled = false
  transit_encryption_enabled = false

}
`, rName, engine, engineVersion, numNodeGroups, replicationPerNodeGroup)
}

func testAccReplicationGroupConfig_snapshotDisabledClusterModeDisabled(rName string, engine string, engineVersion string, numCacheCluster int) string {
	return fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id = %[1]q
  description          = "test description"
  node_type            = "cache.t3.small"
  port                 = 6379
  apply_immediately    = true
  engine               = %[2]q
  engine_version       = %[3]q
  num_cache_clusters   = %[4]d

  automatic_failover_enabled = false
  multi_az_enabled           = false

  at_rest_encryption_enabled = false
  transit_encryption_enabled = false

}
`, rName, engine, engineVersion, numCacheCluster)
}

func testAccReplicationGroupConfig_snapshotEnabledClusterModeDisabled(rName string, engine string, engineVersion string, numCacheCluster int) string {
	return fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id = %[1]q
  description          = "test description"
  node_type            = "cache.t3.small"
  port                 = 6379
  apply_immediately    = true
  engine               = %[2]q
  engine_version       = %[3]q

  num_cache_clusters       = %[4]d
  snapshot_retention_limit = 10
  snapshot_window          = "01:00-02:00"

  automatic_failover_enabled = false
  multi_az_enabled           = false
  at_rest_encryption_enabled = false
  transit_encryption_enabled = false

}
`, rName, engine, engineVersion, numCacheCluster)
}

func testAccReplicationGroupConfig_snapshotDisabledClusterModeEnabled(rName string, engine string, engineVersion string) string {
	return fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id = %[1]q
  description          = "test description"
  node_type            = "cache.t3.small"
  port                 = 6379
  apply_immediately    = true
  engine               = %[2]q
  engine_version       = %[3]q

  cluster_mode            = "enabled"
  replicas_per_node_group = 2
  num_node_groups         = 2

  automatic_failover_enabled = true
  multi_az_enabled           = false
  at_rest_encryption_enabled = false
  transit_encryption_enabled = false

}
`, rName, engine, engineVersion)
}

func testAccReplicationGroupConfig_snapshotEnabledClusterModeEnabled(rName string, engine string, engineVersion string) string {
	return fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id    = %[1]q
  description             = "test description"
  node_type               = "cache.t3.small"
  port                    = 6379
  apply_immediately       = true
  engine                  = %[2]q
  engine_version          = %[3]q
  cluster_mode            = "enabled"
  replicas_per_node_group = 2
  num_node_groups         = 2

  snapshot_retention_limit = 10
  snapshot_window          = "01:00-02:00"

  at_rest_encryption_enabled = false
  transit_encryption_enabled = false
  automatic_failover_enabled = true
  multi_az_enabled           = false

}
`, rName, engine, engineVersion)
}

func testAccReplicationGroupConfig_update_Valkey(rName string) string {
	return fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id = %[1]q
  description          = "test description"
  node_type            = "cache.t3.small"
  port                 = 6379
  apply_immediately    = true
  maintenance_window   = "tue:06:30-tue:07:30"
  snapshot_window      = "01:00-02:00"
  engine               = "valkey"
  engine_version       = "7.2"
  #parameter_group_name = "default.valkey7"
}
`, rName)
}

func testAccReplicationGroupConfig_cacheClustersConflictsWithReplicasPerNodeGroup(rName string) string {
	return fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id = %[1]q
  description          = "test description"
  node_type            = "cache.t3.small"

  automatic_failover_enabled = true
  num_cache_clusters         = 2
  replicas_per_node_group    = 0
}
`, rName)
}

func testAccReplicationGroupConfig_Redis_v5(rName string) string {
	return fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id = %[1]q
  description          = "test description"
  node_type            = "cache.t3.small"
  engine_version       = "5.0.6"
}
`, rName)
}

func testAccReplicationGroupConfig_v6(rName string) string {
	return fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id = %[1]q
  description          = "test description"
  node_type            = "cache.t3.small"
  engine_version       = "6.x"
  engine               = "redis"
}
`, rName)
}

func testAccReplicationGroupConfig_v7_upgraded(rName string) string {
	return fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id = %[1]q
  description          = "test description"
  node_type            = "cache.t3.small"
  engine_version       = "7.1"
  engine               = "redis"
}
`, rName)
}

func testAccReplicationGroupConfig_v7(rName string) string {
	return fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id = %[1]q
  description          = "test description"
  node_type            = "cache.t3.small"
  engine_version       = "7.0"
  parameter_group_name = aws_elasticache_parameter_group.test.name
  engine               = "redis"
}

resource "aws_elasticache_parameter_group" "test" {
  name   = %[1]q
  family = "redis7"
}
`, rName)
}

func testAccReplicationGroupConfig_uppercase(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigVPCWithSubnets(rName, 2),
		fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  node_type            = "cache.t3.micro"
  num_cache_clusters   = 1
  port                 = 6379
  description          = "test description"
  replication_group_id = %[1]q
  subnet_group_name    = aws_elasticache_subnet_group.test.name
}

resource "aws_elasticache_subnet_group" "test" {
  name       = %[1]q
  subnet_ids = aws_subnet.test[*].id
}
`, rName),
	)
}

func testAccReplicationGroupConfig_engineVersion(rName, engineVersion string) string {
	return fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id = %[1]q
  description          = "test description"
  node_type            = "cache.t3.small"
  num_cache_clusters   = 2
  engine_version       = %[2]q
  apply_immediately    = true
  maintenance_window   = "tue:06:30-tue:07:30"
  snapshot_window      = "01:00-02:00"
}
`, rName, engineVersion)
}

func testAccReplicationGroupConfig_enableSnapshotting(rName string) string {
	return fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id     = %[1]q
  description              = "test description"
  node_type                = "cache.t3.small"
  port                     = 6379
  apply_immediately        = true
  maintenance_window       = "tue:06:30-tue:07:30"
  snapshot_window          = "01:00-02:00"
  snapshot_retention_limit = 2
}
`, rName)
}

func testAccReplicationGroupConfig_parameterName(rName string, parameterGroupNameIndex int) string {
	return fmt.Sprintf(`
resource "aws_elasticache_parameter_group" "test" {
  count = 2

  # We do not have a data source for "latest" ElastiCache family
  # so unfortunately we must hardcode this for now
  family = "redis6.x"

  name = "%[1]s-${count.index}"

  parameter {
    name  = "maxmemory-policy"
    value = "allkeys-lru"
  }
}

resource "aws_elasticache_replication_group" "test" {
  apply_immediately    = true
  node_type            = "cache.t3.small"
  num_cache_clusters   = 2
  engine_version       = "6.x"
  parameter_group_name = aws_elasticache_parameter_group.test[%[2]d].name
  description          = "test description"
  replication_group_id = %[1]q
}
`, rName, parameterGroupNameIndex)
}

func testAccReplicationGroupConfig_updatedDescription(rName string) string {
	return fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id = %[1]q
  description          = "updated description"
  node_type            = "cache.t3.small"
  port                 = 6379
  apply_immediately    = true
}
`, rName)
}

func testAccReplicationGroupConfig_updatedMaintenanceWindow(rName string) string {
	return fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id = %[1]q
  description          = "updated description"
  node_type            = "cache.t3.small"
  port                 = 6379
  apply_immediately    = true
  maintenance_window   = "wed:03:00-wed:06:00"
  snapshot_window      = "01:00-02:00"
}
`, rName)
}

func testAccReplicationGroupConfig_updatedNodeSize(rName string) string {
	return fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id = %[1]q
  description          = "updated description"
  node_type            = "cache.t3.medium"
  port                 = 6379
  apply_immediately    = true
}
`, rName)
}

func testAccReplicationGroupConfig_user(rName, userGroup string, flag int) string {
	return fmt.Sprintf(`
resource "aws_elasticache_user" "test" {
  count = 2

  user_id       = "%[2]s-${count.index}"
  user_name     = "default"
  access_string = "on ~app::* -@all +@read +@hash +@bitmap +@geo -setbit -bitfield -hset -hsetnx -hmset -hincrby -hincrbyfloat -hdel -bitop -geoadd -georadius -georadiusbymember"
  engine        = "REDIS"
  passwords     = ["password123456789"]
}

resource "aws_elasticache_user_group" "test" {
  count = 2

  user_group_id = "%[2]s-${count.index}"
  engine        = "REDIS"
  user_ids      = [aws_elasticache_user.test[count.index].user_id]
}

resource "aws_elasticache_replication_group" "test" {
  replication_group_id       = %[1]q
  description                = "test description"
  node_type                  = "cache.t3.small"
  port                       = 6379
  apply_immediately          = true
  maintenance_window         = "tue:06:30-tue:07:30"
  snapshot_window            = "01:00-02:00"
  transit_encryption_enabled = true
  user_group_ids             = [aws_elasticache_user_group.test[%[3]d].id]
}
`, rName, userGroup, flag)
}

func testAccReplicationGroupConfig_pendingUserGroup(rName, userGroup string, groupIndex int, applyImmediately bool) string {
	return fmt.Sprintf(`
resource "aws_elasticache_user" "test" {
  count = 2

  user_id       = "%[2]s-${count.index}"
  user_name     = "default"
  access_string = "on ~app::* -@all +@read +@hash +@bitmap +@geo -setbit -bitfield -hset -hsetnx -hmset -hincrby -hincrbyfloat -hdel -bitop -geoadd -georadius -georadiusbymember"
  engine        = "REDIS"
  passwords     = ["password123456789"]
}

resource "aws_elasticache_user_group" "test" {
  count = 2

  user_group_id = "%[2]s-${count.index}"
  engine        = "REDIS"
  user_ids      = [aws_elasticache_user.test[count.index].user_id]
}

resource "aws_elasticache_replication_group" "test" {
  replication_group_id       = %[1]q
  description                = "test pending user group"
  node_type                  = "cache.t3.small"
  port                       = 6379
  apply_immediately          = %[4]t
  maintenance_window         = "tue:06:30-tue:07:30"
  snapshot_window            = "01:00-02:00"
  transit_encryption_enabled = true
  user_group_ids             = [aws_elasticache_user_group.test[%[3]d].id]
}
`, rName, userGroup, groupIndex, applyImmediately)
}

func testAccReplicationGroupConfig_inVPC(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigVPCWithSubnets(rName, 1),
		fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id        = %[1]q
  description                 = "test description"
  node_type                   = "cache.t3.small"
  num_cache_clusters          = 1
  port                        = 6379
  subnet_group_name           = aws_elasticache_subnet_group.test.name
  security_group_ids          = [aws_security_group.test.id]
  preferred_cache_cluster_azs = [data.aws_availability_zones.available.names[0]]
}

resource "aws_elasticache_subnet_group" "test" {
  name       = %[1]q
  subnet_ids = aws_subnet.test[*].id
}

resource "aws_security_group" "test" {
  name        = %[1]q
  description = "tf-test-security-group-descr"
  vpc_id      = aws_vpc.test.id

  ingress {
    from_port   = -1
    to_port     = -1
    protocol    = "icmp"
    cidr_blocks = ["0.0.0.0/0"]
  }
}
`, rName),
	)
}

func testAccReplicationGroupConfig_multiAZNotInVPCPreferredCacheClusterAZsNotRepeated(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigAvailableAZsNoOptIn(),
		fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id        = %[1]q
  description                 = "test description"
  num_cache_clusters          = 2
  node_type                   = "cache.t3.small"
  automatic_failover_enabled  = true
  multi_az_enabled            = true
  preferred_cache_cluster_azs = slice(data.aws_availability_zones.available.names, 0, 2)
}
`, rName),
	)
}

func testAccReplicationGroupConfig_multiAZNotInVPCPreferredCacheClusterAZsRepeated(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigAvailableAZsNoOptIn(),
		fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id        = %[1]q
  description                 = "test description"
  num_cache_clusters          = 4
  node_type                   = "cache.t3.small"
  automatic_failover_enabled  = true
  multi_az_enabled            = true
  preferred_cache_cluster_azs = concat(slice(data.aws_availability_zones.available.names, 0, 2), slice(data.aws_availability_zones.available.names, 0, 2))
}
`, rName),
	)
}

func testAccReplicationGroupConfig_multiAZInVPC(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigVPCWithSubnets(rName, 2),
		fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id        = %[1]q
  description                 = "test description"
  node_type                   = "cache.t3.small"
  num_cache_clusters          = 2
  port                        = 6379
  subnet_group_name           = aws_elasticache_subnet_group.test.name
  security_group_ids          = [aws_security_group.test.id]
  preferred_cache_cluster_azs = [data.aws_availability_zones.available.names[0], data.aws_availability_zones.available.names[1]]
  automatic_failover_enabled  = true
  multi_az_enabled            = true
  snapshot_window             = "02:00-03:00"
  snapshot_retention_limit    = 7
}

resource "aws_elasticache_subnet_group" "test" {
  name       = %[1]q
  subnet_ids = aws_subnet.test[*].id
}

resource "aws_security_group" "test" {
  name        = %[1]q
  description = "tf-test-security-group-descr"
  vpc_id      = aws_vpc.test.id

  ingress {
    from_port   = -1
    to_port     = -1
    protocol    = "icmp"
    cidr_blocks = ["0.0.0.0/0"]
  }
}
`, rName),
	)
}

func testAccReplicationGroupConfig_ipDiscovery(rName, ipDiscovery string) string {
	return acctest.ConfigCompose(
		acctest.ConfigVPCWithSubnetsIPv6(rName, 2),
		fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id       = %[1]q
  description                = "test description"
  node_type                  = "cache.t3.small"
  num_node_groups            = 2
  replicas_per_node_group    = 1
  port                       = 6379
  parameter_group_name       = "default.redis7.cluster.on"
  automatic_failover_enabled = true
  subnet_group_name          = aws_elasticache_subnet_group.test.name
  ip_discovery               = %[2]q
  network_type               = "dual_stack"
  security_group_ids         = [aws_security_group.test.id]
}

resource "aws_elasticache_subnet_group" "test" {
  name       = %[1]q
  subnet_ids = aws_subnet.test[*].id
}

resource "aws_security_group" "test" {
  name        = %[1]q
  description = "tf-test-security-group-descr"
  vpc_id      = aws_vpc.test.id

  ingress {
    from_port   = -1
    to_port     = -1
    protocol    = "icmp"
    cidr_blocks = ["0.0.0.0/0"]
  }
}
`, rName, ipDiscovery),
	)
}

func testAccReplicationGroupConfig_networkType(rName, ipDiscovery, networkType string) string {
	return acctest.ConfigCompose(
		acctest.ConfigVPCWithSubnetsIPv6(rName, 2),
		fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id       = %[1]q
  description                = "test description"
  node_type                  = "cache.t3.small"
  num_node_groups            = 2
  replicas_per_node_group    = 1
  port                       = 6379
  parameter_group_name       = "default.redis7.cluster.on"
  automatic_failover_enabled = true
  subnet_group_name          = aws_elasticache_subnet_group.test.name
  ip_discovery               = %[2]q
  network_type               = %[3]q
  security_group_ids         = [aws_security_group.test.id]
}

resource "aws_elasticache_subnet_group" "test" {
  name       = %[1]q
  subnet_ids = aws_subnet.test[*].id
}

resource "aws_security_group" "test" {
  name        = %[1]q
  description = "tf-test-security-group-descr"
  vpc_id      = aws_vpc.test.id

  ingress {
    from_port   = -1
    to_port     = -1
    protocol    = "icmp"
    cidr_blocks = ["0.0.0.0/0"]
  }
}
`, rName, ipDiscovery, networkType),
	)
}

func testAccReplicationGroupConfig_multiAZNoAutomaticFailover(rName string) string {
	return fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id       = %[1]q
  description                = "test description"
  num_cache_clusters         = 1
  node_type                  = "cache.t3.small"
  automatic_failover_enabled = false
  multi_az_enabled           = true
}
`, rName)
}

func testAccReplicationGroupConfig_nativeRedisClusterError(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigVPCWithSubnets(rName, 2),
		fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id       = %[1]q
  description                = "test description"
  node_type                  = "cache.t3.micro"
  port                       = 6379
  subnet_group_name          = aws_elasticache_subnet_group.test.name
  security_group_ids         = [aws_security_group.test.id]
  automatic_failover_enabled = true
  replicas_per_node_group    = 1
  num_node_groups            = 2
  num_cache_clusters         = 3
}

resource "aws_elasticache_subnet_group" "test" {
  name       = %[1]q
  subnet_ids = aws_subnet.test[*].id
}

resource "aws_security_group" "test" {
  name        = %[1]q
  description = "tf-test-security-group-descr"
  vpc_id      = aws_vpc.test.id

  ingress {
    from_port   = -1
    to_port     = -1
    protocol    = "icmp"
    cidr_blocks = ["0.0.0.0/0"]
  }
}
`, rName),
	)
}

func testAccReplicationGroupConfig_nativeRedisCluster(rName string, numNodeGroups, replicasPerNodeGroup int) string {
	return acctest.ConfigCompose(
		acctest.ConfigAvailableAZsNoOptIn(),
		testAccReplicationGroupClusterData(numNodeGroups*(1+replicasPerNodeGroup)),
		fmt.Sprintf(`
resource "aws_vpc" "test" {
  cidr_block = "192.168.0.0/16"

  tags = {
    Name = "terraform-testacc-elasticache-replication-group-native-redis-cluster"
  }
}

resource "aws_subnet" "test" {
  vpc_id            = aws_vpc.test.id
  cidr_block        = "192.168.0.0/20"
  availability_zone = data.aws_availability_zones.available.names[0]

  tags = {
    Name = "tf-acc-elasticache-replication-group-native-redis-cluster-test"
  }
}

resource "aws_subnet" "test2" {
  vpc_id            = aws_vpc.test.id
  cidr_block        = "192.168.16.0/20"
  availability_zone = data.aws_availability_zones.available.names[1]

  tags = {
    Name = "tf-acc-elasticache-replication-group-native-redis-cluster-test"
  }
}

resource "aws_elasticache_subnet_group" "test" {
  name        = %[1]q
  description = "tf-test-cache-subnet-group-descr"

  subnet_ids = [
    aws_subnet.test.id,
    aws_subnet.test.id,
  ]
}

resource "aws_security_group" "test" {
  name        = %[1]q
  description = "tf-test-security-group-descr"
  vpc_id      = aws_vpc.test.id

  ingress {
    from_port   = -1
    to_port     = -1
    protocol    = "icmp"
    cidr_blocks = ["0.0.0.0/0"]
  }
}

resource "aws_elasticache_replication_group" "test" {
  replication_group_id       = %[1]q
  description                = "test description"
  node_type                  = "cache.t3.micro"
  port                       = 6379
  subnet_group_name          = aws_elasticache_subnet_group.test.name
  security_group_ids         = [aws_security_group.test.id]
  automatic_failover_enabled = true
  num_node_groups            = %[2]d
  replicas_per_node_group    = %[3]d

  tags = {
    key = "value"
  }
}
`, rName, numNodeGroups, replicasPerNodeGroup),
	)
}

func testAccReplicationGroupConfig_nativeRedisClusterNonClusteredParameter(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigAvailableAZsNoOptIn(),
		fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id       = %[1]q
  description                = "test description"
  node_type                  = "cache.t3.medium"
  automatic_failover_enabled = false
  engine_version             = "6.x"
  parameter_group_name       = "default.redis6.x"
  num_node_groups            = 1
  replicas_per_node_group    = 1
}
`, rName),
	)
}

func testAccReplicationGroupConfig_nativeRedisClusterSingleNode(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigAvailableAZsNoOptIn(),
		fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id       = %[1]q
  description                = "test description"
  node_type                  = "cache.t3.medium"
  automatic_failover_enabled = true
  engine_version             = "6.x"
  parameter_group_name       = "default.redis6.x.cluster.on"
  num_node_groups            = 1
  replicas_per_node_group    = 0
}
`, rName),
	)
}

func testAccReplicationGroup_ClusterMode_updateFromDisabled_Compatible_Enabled(rName, clusterMode string, enableClusterMode bool) string {
	return acctest.ConfigCompose(
		acctest.ConfigAvailableAZsNoOptIn(),
		fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id       = %[1]q
  description                = "test description"
  node_type                  = "cache.t3.medium"
  apply_immediately          = true
  automatic_failover_enabled = true
  cluster_mode               = %[2]q
  engine_version             = "7.1"
  parameter_group_name       = tobool("%[3]t") ? "default.redis7.cluster.on" : "default.redis7"
  num_node_groups            = 1
  replicas_per_node_group    = 1
  timeouts {
    create = "60m"
    update = "60m"
  }
}
`, rName, clusterMode, enableClusterMode),
	)
}

func testAccReplicationGroupConfig_useCMKKMSKeyID(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigVPCWithSubnets(rName, 1),
		fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id       = %[1]q
  description                = "test description"
  node_type                  = "cache.t3.micro"
  num_cache_clusters         = "1"
  port                       = 6379
  subnet_group_name          = aws_elasticache_subnet_group.test.name
  security_group_ids         = [aws_security_group.test.id]
  at_rest_encryption_enabled = true
  kms_key_id                 = aws_kms_key.test.arn
}

resource "aws_elasticache_subnet_group" "test" {
  name       = %[1]q
  subnet_ids = aws_subnet.test[*].id
}

resource "aws_security_group" "test" {
  name        = %[1]q
  description = "tf-test-security-group-descr"
  vpc_id      = aws_vpc.test.id

  ingress {
    from_port   = -1
    to_port     = -1
    protocol    = "icmp"
    cidr_blocks = ["0.0.0.0/0"]
  }
}

resource "aws_kms_key" "test" {
  description             = "tf-test-cmk-kms-key-id"
  deletion_window_in_days = 7
  enable_key_rotation     = true
}
`, rName),
	)
}

func testAccReplicationGroupConfig_Redis_enableAtRestEncryption(rName string) string {
	return acctest.ConfigCompose(
		fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  engine                     = "redis"
  replication_group_id       = %[1]q
  description                = "test description"
  node_type                  = "cache.t4g.small"
  num_cache_clusters         = "1"
  port                       = 6379
  at_rest_encryption_enabled = true
}
`, rName),
	)
}

func testAccReplicationGroupConfig_Valkey_disableAtRestEncryption(rName string) string {
	return acctest.ConfigCompose(
		fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  engine                     = "valkey"
  replication_group_id       = %[1]q
  description                = "test description"
  node_type                  = "cache.t4g.small"
  num_cache_clusters         = "1"
  port                       = 6379
  at_rest_encryption_enabled = false
}
`, rName),
	)
}

// Dependencies shared across all tests exercising the transit_encryption_enabled argument
func testAccReplicationGroupConfig_transitEncryptionBase(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigVPCWithSubnets(rName, 1),
		fmt.Sprintf(`
resource "aws_elasticache_subnet_group" "test" {
  name       = %[1]q
  subnet_ids = aws_subnet.test[*].id
}

resource "aws_security_group" "test" {
  name        = %[1]q
  description = "tf-test-security-group-descr"
  vpc_id      = aws_vpc.test.id

  ingress {
    from_port   = -1
    to_port     = -1
    protocol    = "icmp"
    cidr_blocks = ["0.0.0.0/0"]
  }
}
`, rName),
	)
}

func testAccReplicationGroupConfig_transitEncryptionWithAuthToken(rName, authToken string) string {
	return acctest.ConfigCompose(
		testAccReplicationGroupConfig_transitEncryptionBase(rName),
		fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id       = %[1]q
  description                = "test description"
  node_type                  = "cache.t3.micro"
  num_cache_clusters         = "1"
  port                       = 6379
  subnet_group_name          = aws_elasticache_subnet_group.test.name
  security_group_ids         = [aws_security_group.test.id]
  parameter_group_name       = "default.redis5.0"
  engine_version             = "5.0.6"
  auth_token                 = %[2]q
  transit_encryption_enabled = true
  apply_immediately          = true
}
`, rName, authToken),
	)
}

func testAccReplicationGroupConfig_transitEncryptionEnabled5x(rName string) string {
	return acctest.ConfigCompose(
		testAccReplicationGroupConfig_transitEncryptionBase(rName),
		fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id       = %[1]q
  description                = "test description"
  node_type                  = "cache.t3.micro"
  num_cache_clusters         = "1"
  port                       = 6379
  subnet_group_name          = aws_elasticache_subnet_group.test.name
  security_group_ids         = [aws_security_group.test.id]
  parameter_group_name       = "default.redis5.0"
  engine_version             = "5.0.6"
  transit_encryption_enabled = true
  apply_immediately          = true
}
`, rName),
	)
}

func testAccReplicationGroupConfig_transitEncryptionDisabled5x(rName string) string {
	return acctest.ConfigCompose(
		testAccReplicationGroupConfig_transitEncryptionBase(rName),
		fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id       = %[1]q
  description                = "test description"
  node_type                  = "cache.t3.micro"
  num_cache_clusters         = "1"
  port                       = 6379
  subnet_group_name          = aws_elasticache_subnet_group.test.name
  security_group_ids         = [aws_security_group.test.id]
  parameter_group_name       = "default.redis5.0"
  engine_version             = "5.0.6"
  transit_encryption_enabled = false
  apply_immediately          = true
}
`, rName),
	)
}

func testAccReplicationGroupConfig_transitEncryption7x(rName string, enabled bool) string {
	return acctest.ConfigCompose(
		testAccReplicationGroupConfig_transitEncryptionBase(rName),
		fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id = %[1]q
  description          = "test description"
  node_type            = "cache.t3.micro"
  num_cache_clusters   = "1"
  port                 = 6379
  subnet_group_name    = aws_elasticache_subnet_group.test.name
  security_group_ids   = [aws_security_group.test.id]
  parameter_group_name = "default.redis7"
  engine_version       = "7.0"

  transit_encryption_enabled = %[2]t

  apply_immediately = true
}
`, rName, enabled),
	)
}

func testAccReplicationGroupConfig_transitEncryptionEnabled7x(rName, transitEncryptionMode string) string {
	return acctest.ConfigCompose(
		testAccReplicationGroupConfig_transitEncryptionBase(rName),
		fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id = %[1]q
  description          = "test description"
  node_type            = "cache.t3.micro"
  num_cache_clusters   = "1"
  port                 = 6379
  subnet_group_name    = aws_elasticache_subnet_group.test.name
  security_group_ids   = [aws_security_group.test.id]
  parameter_group_name = "default.redis7"
  engine_version       = "7.0"

  transit_encryption_enabled = true
  transit_encryption_mode    = %[2]q

  apply_immediately = true
}
`, rName, transitEncryptionMode),
	)
}

func testAccReplicationGroupConfig_transitEncryptionDisabled7x(rName string) string {
	return acctest.ConfigCompose(
		testAccReplicationGroupConfig_transitEncryptionBase(rName),
		fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id = %[1]q
  description          = "test description"
  node_type            = "cache.t3.micro"
  num_cache_clusters   = "1"
  port                 = 6379
  subnet_group_name    = aws_elasticache_subnet_group.test.name
  security_group_ids   = [aws_security_group.test.id]
  parameter_group_name = "default.redis7"
  engine_version       = "7.0"

  transit_encryption_enabled = false

  apply_immediately = true
}
`, rName),
	)
}

// Identical to the _authToken configutaion, but with no authorization yet
// configured. This will execercise the case when authorization is added
// to a replication group which previously had none.
func testAccReplicationGroupConfig_authTokenSetup(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigVPCWithSubnets(rName, 1),
		fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id = %[1]q
  description          = "test description"
  node_type            = "cache.t3.micro"
  num_cache_clusters   = "1"
  port                 = 6379
  subnet_group_name    = aws_elasticache_subnet_group.test.name
  security_group_ids   = [aws_security_group.test.id]
  parameter_group_name = "default.redis5.0"
  engine_version       = "5.0.6"
}

resource "aws_elasticache_subnet_group" "test" {
  name       = %[1]q
  subnet_ids = aws_subnet.test[*].id
}

resource "aws_security_group" "test" {
  name        = %[1]q
  description = "tf-test-security-group-descr"
  vpc_id      = aws_vpc.test.id

  ingress {
    from_port   = -1
    to_port     = -1
    protocol    = "icmp"
    cidr_blocks = ["0.0.0.0/0"]
  }
}
`, rName))
}

func testAccReplicationGroupConfig_authToken(rName string, authToken string, updateStrategy string) string {
	return acctest.ConfigCompose(
		acctest.ConfigVPCWithSubnets(rName, 1),
		fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id       = %[1]q
  description                = "test description"
  node_type                  = "cache.t3.micro"
  num_cache_clusters         = "1"
  port                       = 6379
  subnet_group_name          = aws_elasticache_subnet_group.test.name
  security_group_ids         = [aws_security_group.test.id]
  parameter_group_name       = "default.redis5.0"
  engine_version             = "5.0.6"
  transit_encryption_enabled = true
  auth_token                 = %[2]q
  auth_token_update_strategy = %[3]q
}

resource "aws_elasticache_subnet_group" "test" {
  name       = %[1]q
  subnet_ids = aws_subnet.test[*].id
}

resource "aws_security_group" "test" {
  name        = %[1]q
  description = "tf-test-security-group-descr"
  vpc_id      = aws_vpc.test.id

  ingress {
    from_port   = -1
    to_port     = -1
    protocol    = "icmp"
    cidr_blocks = ["0.0.0.0/0"]
  }
}
`, rName, authToken, updateStrategy))
}

func testAccReplicationGroupConfig_authTokenWriteOnly(rName string, authToken string, authTokenVersion int, updateStrategy string) string {
	return acctest.ConfigCompose(
		acctest.ConfigVPCWithSubnets(rName, 1),
		fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id       = %[1]q
  description                = "test description"
  node_type                  = "cache.t3.micro"
  num_cache_clusters         = "1"
  port                       = 6379
  subnet_group_name          = aws_elasticache_subnet_group.test.name
  security_group_ids         = [aws_security_group.test.id]
  parameter_group_name       = "default.redis5.0"
  engine_version             = "5.0.6"
  transit_encryption_enabled = true
  auth_token_wo              = %[2]q
  auth_token_wo_version      = %[3]d
  auth_token_update_strategy = %[4]q
}

resource "aws_elasticache_subnet_group" "test" {
  name       = %[1]q
  subnet_ids = aws_subnet.test[*].id
}

resource "aws_security_group" "test" {
  name        = %[1]q
  description = "tf-test-security-group-descr"
  vpc_id      = aws_vpc.test.id

  ingress {
    from_port   = -1
    to_port     = -1
    protocol    = "icmp"
    cidr_blocks = ["0.0.0.0/0"]
  }
}
`, rName, authToken, authTokenVersion, updateStrategy))
}

func testAccReplicationGroupConfig_authTokenMigrationBase(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigVPCWithSubnets(rName, 1),
		fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id = %[1]q
  description          = "test description"
  node_type            = "cache.t3.micro"
  num_cache_clusters   = "1"
  port                 = 6379
  subnet_group_name    = aws_elasticache_subnet_group.test.name
  security_group_ids   = [aws_security_group.test.id]
  engine_version       = "6.2"
  parameter_group_name = "default.redis6.x"
}

resource "aws_elasticache_subnet_group" "test" {
  name       = %[1]q
  subnet_ids = aws_subnet.test[*].id
}

resource "aws_security_group" "test" {
  name        = %[1]q
  description = "tf-test-security-group-descr"
  vpc_id      = aws_vpc.test.id

  ingress {
    from_port   = -1
    to_port     = -1
    protocol    = "icmp"
    cidr_blocks = ["0.0.0.0/0"]
  }
}
`, rName))
}

func testAccReplicationGroupConfig_authTokenUpdateStrategyMigration(rName string, authToken string, updateStrategy string) string {
	return acctest.ConfigCompose(
		acctest.ConfigVPCWithSubnets(rName, 1),
		fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id       = %[1]q
  description                = "test description"
  node_type                  = "cache.t3.micro"
  num_cache_clusters         = "1"
  port                       = 6379
  subnet_group_name          = aws_elasticache_subnet_group.test.name
  security_group_ids         = [aws_security_group.test.id]
  engine_version             = "6.2"
  parameter_group_name       = "default.redis6.x"
  transit_encryption_enabled = true
  auth_token                 = %[2]q
  auth_token_update_strategy = %[3]q
  apply_immediately          = true
}

resource "aws_elasticache_subnet_group" "test" {
  name       = %[1]q
  subnet_ids = aws_subnet.test[*].id
}

resource "aws_security_group" "test" {
  name        = %[1]q
  description = "tf-test-security-group-descr"
  vpc_id      = aws_vpc.test.id

  ingress {
    from_port   = -1
    to_port     = -1
    protocol    = "icmp"
    cidr_blocks = ["0.0.0.0/0"]
  }
}
`, rName, authToken, updateStrategy))
}

func testAccReplicationGroupConfig_userGroupMigration(rName string, userId string, userGroup string) string {
	return acctest.ConfigCompose(
		acctest.ConfigVPCWithSubnets(rName, 1),
		fmt.Sprintf(`
resource "aws_elasticache_user" "test" {
  user_id       = %[2]q
  user_name     = "default"
  access_string = "on ~app::* -@all +@read +@hash +@bitmap +@geo -setbit -bitfield -hset -hsetnx -hmset -hincrby -hincrbyfloat -hdel -bitop -geoadd -georadius -georadiusbymember"
  engine        = "redis"
  passwords     = ["password123456789"]
}

resource "aws_elasticache_user_group" "test" {
  user_group_id = %[3]q
  engine        = "redis"
  user_ids      = [aws_elasticache_user.test.user_id]
}

resource "aws_elasticache_replication_group" "test" {
  replication_group_id       = %[1]q
  description                = "test description"
  node_type                  = "cache.t3.micro"
  num_cache_clusters         = "1"
  port                       = 6379
  subnet_group_name          = aws_elasticache_subnet_group.test.name
  security_group_ids         = [aws_security_group.test.id]
  engine_version             = "6.2"
  parameter_group_name       = "default.redis6.x"
  transit_encryption_enabled = true
  auth_token_update_strategy = "DELETE"
  user_group_ids             = [aws_elasticache_user_group.test.id]
  apply_immediately          = true
}

resource "aws_elasticache_subnet_group" "test" {
  name       = %[1]q
  subnet_ids = aws_subnet.test[*].id
}

resource "aws_security_group" "test" {
  name        = %[1]q
  description = "tf-test-security-group-descr"
  vpc_id      = aws_vpc.test.id

  ingress {
    from_port   = -1
    to_port     = -1
    protocol    = "icmp"
    cidr_blocks = ["0.0.0.0/0"]
  }
}
`, rName, userId, userGroup))
}

func testAccReplicationGroupConfig_numberCacheClusters(rName string, numberCacheClusters int) string {
	return acctest.ConfigCompose(
		acctest.ConfigVPCWithSubnets(rName, 2),
		testAccReplicationGroupClusterData(numberCacheClusters),
		fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  node_type            = "cache.t3.micro"
  num_cache_clusters   = %[2]d
  replication_group_id = %[1]q
  description          = "test description"
  subnet_group_name    = aws_elasticache_subnet_group.test.name

  tags = {
    key = "value"
  }
}

resource "aws_elasticache_subnet_group" "test" {
  name       = "%[1]s"
  subnet_ids = aws_subnet.test[*].id
}
`, rName, numberCacheClusters),
	)
}

func testAccReplicationGroupConfig_failoverMultiAZ(rName string, numberCacheClusters int, autoFailover, multiAZ bool) string {
	return acctest.ConfigCompose(
		acctest.ConfigVPCWithSubnets(rName, 2),
		fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  # InvalidParameterCombination: Automatic failover is not supported for T1 and T2 cache node types.
  automatic_failover_enabled = %[3]t
  multi_az_enabled           = %[4]t
  node_type                  = "cache.t3.medium"
  num_cache_clusters         = %[2]d
  replication_group_id       = %[1]q
  description                = "test description"
  subnet_group_name          = aws_elasticache_subnet_group.test.name
}

resource "aws_elasticache_subnet_group" "test" {
  name       = %[1]q
  subnet_ids = aws_subnet.test[*].id
}
`, rName, numberCacheClusters, autoFailover, multiAZ),
	)
}

func testAccReplicationGroupConfig_tags1(rName, tagKey1, tagValue1 string) string {
	const clusterCount = 2
	return acctest.ConfigCompose(
		testAccReplicationGroupClusterData(clusterCount),
		fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id = %[1]q
  description          = "test description"
  node_type            = "cache.t3.small"
  num_cache_clusters   = %[2]d
  port                 = 6379
  apply_immediately    = true
  maintenance_window   = "tue:06:30-tue:07:30"
  snapshot_window      = "01:00-02:00"

  tags = {
    %[3]q = %[4]q
  }
}
`, rName, clusterCount, tagKey1, tagValue1),
	)
}

func testAccReplicationGroupConfig_tags2(rName, tagKey1, tagValue1, tagKey2, tagValue2 string) string {
	const clusterCount = 2
	return acctest.ConfigCompose(
		testAccReplicationGroupClusterData(clusterCount),
		fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id = %[1]q
  description          = "test description"
  node_type            = "cache.t3.small"
  num_cache_clusters   = %[2]d
  port                 = 6379
  apply_immediately    = true
  maintenance_window   = "tue:06:30-tue:07:30"
  snapshot_window      = "01:00-02:00"

  tags = {
    %[3]q = %[4]q
    %[5]q = %[6]q
  }
}
`, rName, clusterCount, tagKey1, tagValue1, tagKey2, tagValue2),
	)
}

func testAccReplicationGroupConfig_tagAndVersion(rName, version, tagKey1, tagValue1 string) string {
	const numCacheClusters = 2
	return acctest.ConfigCompose(
		testAccReplicationGroupClusterData(numCacheClusters),
		fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id = %[1]q
  description          = "test description"
  node_type            = "cache.t3.small"
  num_cache_clusters   = %[2]d
  apply_immediately    = true
  engine_version       = %[3]q

  tags = {
    %[4]q = %[5]q
  }
}
`, rName, numCacheClusters, version, tagKey1, tagValue1),
	)
}

func testAccReplicationGroupConfig_tagAndNumCacheClusters(rName string, numCacheClusters int, tagKey1 string, tagValue1 string) string {
	return acctest.ConfigCompose(
		testAccReplicationGroupClusterData(numCacheClusters),
		fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id = %[1]q
  description          = "test description"
  node_type            = "cache.t3.small"
  num_cache_clusters   = %[2]d
  apply_immediately    = true
  engine_version       = 6.2

  tags = {
    %[3]q = %[4]q
  }
}
`, rName, numCacheClusters, tagKey1, tagValue1),
	)
}

func testAccReplicationGroupClusterData(count int) string {
	return fmt.Sprintf(`
data "aws_elasticache_cluster" "test" {
  count = %[1]d

  cluster_id = tolist(aws_elasticache_replication_group.test.member_clusters)[count.index]
}
`, count)
}

func testAccReplicationGroupConfig_finalSnapshot(rName string) string {
	return fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id = %[1]q
  description          = "test description"
  node_type            = "cache.t3.small"
  num_cache_clusters   = 1

  final_snapshot_identifier = %[1]q
}
`, rName)
}

func testAccReplicationGroupConfig_autoMinorVersionUpgrade(rName string, enable bool) string {
	return fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id       = %[1]q
  description                = "test description"
  node_type                  = "cache.t3.small"
  auto_minor_version_upgrade = %[2]t
}
`, rName, enable)
}

func testAccReplicationGroupConfig_validationNoNodeType(rName string) string {
	return fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id = %[1]q
  description          = "test description"
  num_cache_clusters   = 1
}
`, rName)
}

func testAccReplicationGroupConfig_validationGlobalIdAndNodeType(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigMultipleRegionProvider(2),
		testAccVPCBaseWithProvider(rName, "test", acctest.ProviderName, 1),
		testAccVPCBaseWithProvider(rName, "primary", acctest.ProviderNameAlternate, 1),
		fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  provider = aws

  replication_group_id        = "%[1]s-s"
  description                 = "secondary"
  global_replication_group_id = aws_elasticache_global_replication_group.test.global_replication_group_id
  subnet_group_name           = aws_elasticache_subnet_group.test.name
  node_type                   = "cache.m5.large"
  num_cache_clusters          = 1
}

resource "aws_elasticache_global_replication_group" "test" {
  provider = awsalternate

  global_replication_group_id_suffix = %[1]q
  primary_replication_group_id       = aws_elasticache_replication_group.primary.id
}

resource "aws_elasticache_replication_group" "primary" {
  provider = awsalternate

  replication_group_id = "%[1]s-p"
  description          = "primary"
  subnet_group_name    = aws_elasticache_subnet_group.primary.name
  node_type            = "cache.m5.large"
  engine               = "redis"
  engine_version       = "5.0.6"
  num_cache_clusters   = 1
}
`, rName),
	)
}

func testAccReplicationGroupConfig_globalIDBasic(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigMultipleRegionProvider(2),
		testAccVPCBaseWithProvider(rName, "test", acctest.ProviderName, 1),
		testAccVPCBaseWithProvider(rName, "primary", acctest.ProviderNameAlternate, 1),
		fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id        = "%[1]s-s"
  description                 = "secondary"
  global_replication_group_id = aws_elasticache_global_replication_group.test.global_replication_group_id
  subnet_group_name           = aws_elasticache_subnet_group.test.name
}

resource "aws_elasticache_global_replication_group" "test" {
  provider = awsalternate

  global_replication_group_id_suffix = %[1]q
  primary_replication_group_id       = aws_elasticache_replication_group.primary.id
}

resource "aws_elasticache_replication_group" "primary" {
  provider = awsalternate

  replication_group_id = "%[1]s-p"
  description          = "primary"
  subnet_group_name    = aws_elasticache_subnet_group.primary.name
  node_type            = "cache.m5.large"
  engine               = "redis"
  engine_version       = "5.0.6"
  num_cache_clusters   = 2
}
`, rName),
	)
}

func testAccReplicationGroupConfig_globalIDSameIDAsPrimary(rName string) string {
	return fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  region = %[2]q

  replication_group_id        = %[1]q
  description                 = "secondary"
  global_replication_group_id = aws_elasticache_global_replication_group.test.global_replication_group_id
  subnet_group_name           = aws_elasticache_subnet_group.test.name
  num_cache_clusters          = 1
}

resource "aws_elasticache_global_replication_group" "test" {
  region = %[3]q

  global_replication_group_id_suffix = %[1]q
  primary_replication_group_id       = aws_elasticache_replication_group.primary.id
}

resource "aws_elasticache_replication_group" "primary" {
  region = %[3]q

  replication_group_id = %[1]q
  description          = "primary"
  subnet_group_name    = aws_elasticache_subnet_group.primary.name
  node_type            = "cache.m5.large"
  engine               = "valkey"
  engine_version       = "7.2"
  parameter_group_name = "default.valkey7"
  num_cache_clusters   = 1
}

data "aws_availability_zones" "test" {
  region = %[2]q

  state = "available"

  filter {
    name   = "opt-in-status"
    values = ["opt-in-not-required"]
  }
}

resource "aws_vpc" "test" {
  region = %[2]q

  cidr_block = "192.168.0.0/16"
}

resource "aws_subnet" "test" {
  region = %[2]q

  vpc_id            = aws_vpc.test.id
  cidr_block        = "192.168.0.0/24"
  availability_zone = data.aws_availability_zones.test.names[0]
}

resource "aws_elasticache_subnet_group" "test" {
  region = %[2]q

  name       = %[1]q
  subnet_ids = [aws_subnet.test.id]
}

data "aws_availability_zones" "primary" {
  region = %[3]q

  state = "available"

  filter {
    name   = "opt-in-status"
    values = ["opt-in-not-required"]
  }
}

resource "aws_vpc" "primary" {
  region = %[3]q

  cidr_block = "192.168.0.0/16"
}

resource "aws_subnet" "primary" {
  region = %[3]q

  vpc_id            = aws_vpc.primary.id
  cidr_block        = "192.168.0.0/24"
  availability_zone = data.aws_availability_zones.primary.names[0]
}

resource "aws_elasticache_subnet_group" "primary" {
  region = %[3]q

  name       = %[1]q
  subnet_ids = [aws_subnet.primary.id]
}
`, rName, acctest.Region(), acctest.AlternateRegion())
}

func testAccReplicationGroupConfig_globalIDFull(rName string, numCacheClusters int) string {
	return acctest.ConfigCompose(
		acctest.ConfigMultipleRegionProvider(2),
		testAccVPCBaseWithProvider(rName, "test", acctest.ProviderName, 2),
		testAccVPCBaseWithProvider(rName, "primary", acctest.ProviderNameAlternate, 2),
		fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id        = "%[1]s-s"
  description                 = "secondary"
  global_replication_group_id = aws_elasticache_global_replication_group.test.global_replication_group_id
  subnet_group_name           = aws_elasticache_subnet_group.test.name
  num_cache_clusters          = %[2]d
  automatic_failover_enabled  = true
  multi_az_enabled            = true
  port                        = 16379
}

resource "aws_elasticache_global_replication_group" "test" {
  provider = awsalternate

  global_replication_group_id_suffix = %[1]q
  primary_replication_group_id       = aws_elasticache_replication_group.primary.id
}

resource "aws_elasticache_replication_group" "primary" {
  provider = awsalternate

  replication_group_id       = "%[1]s-p"
  description                = "primary"
  subnet_group_name          = aws_elasticache_subnet_group.primary.name
  node_type                  = "cache.m5.large"
  engine                     = "redis"
  engine_version             = "5.0.6"
  num_cache_clusters         = 2
  automatic_failover_enabled = true
  multi_az_enabled           = true

  port = 6379

  at_rest_encryption_enabled = true
  transit_encryption_enabled = true
}
`, rName, numCacheClusters),
	)
}

func testAccReplicationGroupConfig_globalIDClusterMode(rName string, primaryReplicaCount, secondaryReplicaCount int) string {
	return acctest.ConfigCompose(
		acctest.ConfigMultipleRegionProvider(2),
		testAccVPCBaseWithProvider(rName, "test", acctest.ProviderName, 2),
		testAccVPCBaseWithProvider(rName, "primary", acctest.ProviderNameAlternate, 2),
		fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id        = "%[1]s-s"
  description                 = "secondary"
  global_replication_group_id = aws_elasticache_global_replication_group.test.global_replication_group_id
  subnet_group_name           = aws_elasticache_subnet_group.test.name
  automatic_failover_enabled  = true
  replicas_per_node_group     = %[3]d
}

resource "aws_elasticache_global_replication_group" "test" {
  provider = awsalternate

  global_replication_group_id_suffix = %[1]q
  primary_replication_group_id       = aws_elasticache_replication_group.primary.id
}

resource "aws_elasticache_replication_group" "primary" {
  provider = awsalternate

  replication_group_id       = "%[1]s-p"
  description                = "primary"
  subnet_group_name          = aws_elasticache_subnet_group.primary.name
  engine                     = "redis"
  engine_version             = "6.2"
  node_type                  = "cache.m5.large"
  parameter_group_name       = "default.redis6.x.cluster.on"
  automatic_failover_enabled = true
  num_node_groups            = 2
  replicas_per_node_group    = %[2]d
}
`, rName, primaryReplicaCount, secondaryReplicaCount),
	)
}

func testAccReplicationGroupConfig_globalIDClusterModeNumNodeOnSecondary(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigMultipleRegionProvider(2),
		testAccVPCBaseWithProvider(rName, "test", acctest.ProviderName, 2),
		testAccVPCBaseWithProvider(rName, "primary", acctest.ProviderNameAlternate, 2),
		fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id        = "%[1]s-s"
  description                 = "secondary"
  global_replication_group_id = aws_elasticache_global_replication_group.test.global_replication_group_id
  subnet_group_name           = aws_elasticache_subnet_group.test.name
  automatic_failover_enabled  = true
  num_node_groups             = 2
  replicas_per_node_group     = 1
}

resource "aws_elasticache_global_replication_group" "test" {
  provider = awsalternate

  global_replication_group_id_suffix = %[1]q
  primary_replication_group_id       = aws_elasticache_replication_group.primary.id
}

resource "aws_elasticache_replication_group" "primary" {
  provider = awsalternate

  replication_group_id       = "%[1]s-p"
  description                = "primary"
  subnet_group_name          = aws_elasticache_subnet_group.primary.name
  engine                     = "redis"
  engine_version             = "6.2"
  node_type                  = "cache.m5.large"
  parameter_group_name       = "default.redis6.x.cluster.on"
  automatic_failover_enabled = true
  num_node_groups            = 2
  replicas_per_node_group    = 1
}
`, rName),
	)
}

func testAccReplicationGroupConfig_dataTiering(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigVPCWithSubnets(rName, 1),
		fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id = %[1]q
  description          = "test description"
  node_type            = "cache.r6gd.xlarge"
  data_tiering_enabled = true
  port                 = 6379
  subnet_group_name    = aws_elasticache_subnet_group.test.name
  security_group_ids   = [aws_security_group.test.id]
}

resource "aws_elasticache_subnet_group" "test" {
  name       = %[1]q
  subnet_ids = aws_subnet.test[*].id
}

resource "aws_security_group" "test" {
  name        = %[1]q
  description = "tf-test-security-group-descr"
  vpc_id      = aws_vpc.test.id

  ingress {
    from_port   = -1
    to_port     = -1
    protocol    = "icmp"
    cidr_blocks = ["0.0.0.0/0"]
  }
}
`, rName),
	)
}

func testAccReplicationGroupConfig_dataSourceEngineRedisLogDeliveryConfigurations(rName string, enableClusterMode bool, slowLogDeliveryEnabled bool, slowDeliveryDestination string, slowDeliveryFormat string, engineLogDeliveryEnabled bool, engineDeliveryDestination string, engineLogDeliveryFormat string) string {
	return fmt.Sprintf(`
data "aws_iam_policy_document" "p" {
  statement {
    actions = [
      "logs:CreateLogStream",
      "logs:PutLogEvents"
    ]
    resources = ["${aws_cloudwatch_log_group.lg.arn}:log-stream:*"]
    principals {
      identifiers = ["delivery.logs.amazonaws.com"]
      type        = "Service"
    }
  }
}

resource "aws_cloudwatch_log_resource_policy" "rp" {
  policy_document = data.aws_iam_policy_document.p.json
  policy_name     = "%[1]s"
  depends_on = [
    aws_cloudwatch_log_group.lg
  ]
}

resource "aws_cloudwatch_log_group" "lg" {
  retention_in_days = 1
  name              = "%[1]s"
}

resource "aws_s3_bucket" "b" {
  force_destroy = true
}

resource "aws_iam_role" "r" {
  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Action = "sts:AssumeRole"
        Effect = "Allow"
        Sid    = ""
        Principal = {
          Service = "firehose.amazonaws.com"
        }
      },
    ]
  })
  inline_policy {
    name = "my_inline_s3_policy"
    policy = jsonencode({
      Version = "2012-10-17"
      Statement = [
        {
          Action = [
            "s3:AbortMultipartUpload",
            "s3:GetBucketLocation",
            "s3:GetObject",
            "s3:ListBucket",
            "s3:ListBucketMultipartUploads",
            "s3:PutObject",
            "s3:PutObjectAcl",
          ]
          Effect   = "Allow"
          Resource = [aws_s3_bucket.b.arn, "${aws_s3_bucket.b.arn}/*"]
        },
      ]
    })
  }
}

resource "aws_kinesis_firehose_delivery_stream" "ds" {
  name        = "%[1]s"
  destination = "extended_s3"
  extended_s3_configuration {
    role_arn   = aws_iam_role.r.arn
    bucket_arn = aws_s3_bucket.b.arn
  }
  lifecycle {
    ignore_changes = [
      tags["LogDeliveryEnabled"],
    ]
  }
}

resource "aws_elasticache_replication_group" "test" {
  replication_group_id       = "%[1]s"
  description                = "test description"
  node_type                  = "cache.t3.small"
  port                       = 6379
  apply_immediately          = true
  maintenance_window         = "tue:06:30-tue:07:30"
  snapshot_window            = "01:00-02:00"
  engine_version             = "6.x"
  parameter_group_name       = tobool("%[2]t") ? "default.redis6.x.cluster.on" : "default.redis6.x"
  automatic_failover_enabled = tobool("%[2]t")
  num_node_groups            = tobool("%[2]t") ? 1 : null
  replicas_per_node_group    = tobool("%[2]t") ? 0 : null

  dynamic "log_delivery_configuration" {
    for_each = tobool("%[3]t") ? [""] : []
    content {
      destination      = ("%[4]s" == "cloudwatch-logs") ? aws_cloudwatch_log_group.lg.name : (("%[4]s" == "kinesis-firehose") ? aws_kinesis_firehose_delivery_stream.ds.name : null)
      destination_type = "%[4]s"
      log_format       = "%[5]s"
      log_type         = "slow-log"
    }
  }
  dynamic "log_delivery_configuration" {
    for_each = tobool("%[6]t") ? [""] : []
    content {
      destination      = ("%[7]s" == "cloudwatch-logs") ? aws_cloudwatch_log_group.lg.name : (("%[7]s" == "kinesis-firehose") ? aws_kinesis_firehose_delivery_stream.ds.name : null)
      destination_type = "%[7]s"
      log_format       = "%[8]s"
      log_type         = "engine-log"
    }
  }
}

data "aws_elasticache_replication_group" "test" {
  replication_group_id = aws_elasticache_replication_group.test.replication_group_id
}
`, rName, enableClusterMode, slowLogDeliveryEnabled, slowDeliveryDestination, slowDeliveryFormat, engineLogDeliveryEnabled, engineDeliveryDestination, engineLogDeliveryFormat)
}

func testAccReplicationGroupConfig_nodeGroupConfiguration(rName string) string {
	return fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id       = %[1]q
  description                = "test description"
  node_type                  = "cache.t3.micro"
  port                       = 6379
  parameter_group_name       = "default.redis7.cluster.on"
  automatic_failover_enabled = true
  num_node_groups            = 2

  node_group_configuration {
    node_group_id = "0001"
    replica_count = 1
    slots         = "0-8191"
  }

  node_group_configuration {
    node_group_id = "0002"
    replica_count = 1
    slots         = "8192-16383"
  }
}
`, rName)
}

func testAccReplicationGroupConfig_nodeGroupConfigurationAZ(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigAvailableAZsNoOptIn(),
		fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id       = %[1]q
  description                = "test description"
  node_type                  = "cache.t3.micro"
  port                       = 6379
  parameter_group_name       = "default.redis7.cluster.on"
  automatic_failover_enabled = true
  num_node_groups            = 2

  node_group_configuration {
    node_group_id              = "0001"
    primary_availability_zone  = data.aws_availability_zones.available.names[0]
    replica_availability_zones = [data.aws_availability_zones.available.names[1]]
    replica_count              = 1
    slots                      = "0-8191"
  }

  node_group_configuration {
    node_group_id              = "0002"
    primary_availability_zone  = data.aws_availability_zones.available.names[1]
    replica_availability_zones = [data.aws_availability_zones.available.names[0]]
    replica_count              = 1
    slots                      = "8192-16383"
  }
}
`, rName),
	)
}

func testAccReplicationGroupConfig_globalIDAssociated(rName, engine, engineVersion, parameterGroupName string) string {
	return acctest.ConfigCompose(
		testAccVPCBaseWithProvider(rName, "primary", acctest.ProviderName, 1),
		fmt.Sprintf(`
resource "aws_elasticache_global_replication_group" "test" {

  global_replication_group_id_suffix = %[1]q
  primary_replication_group_id       = aws_elasticache_replication_group.primary.id
}

resource "aws_elasticache_replication_group" "primary" {

  replication_group_id = "%[1]s-p"
  description          = "primary"
  subnet_group_name    = aws_elasticache_subnet_group.primary.name
  node_type            = "cache.m5.large"
  engine               = %[2]q
  engine_version       = %[3]q
  num_cache_clusters   = 1
  parameter_group_name = %[4]q
}
`, rName, engine, engineVersion, parameterGroupName),
	)
}

func testAccReplicationGroupConfig_globalIDExcluded(rName, engine, engineVersion, parameterGroupName string) string {
	return acctest.ConfigCompose(
		testAccVPCBaseWithProvider(rName, "primary", acctest.ProviderName, 1),
		fmt.Sprintf(`
resource "aws_elasticache_replication_group" "primary" {

  replication_group_id = "%[1]s-p"
  description          = "primary"
  subnet_group_name    = aws_elasticache_subnet_group.primary.name
  node_type            = "cache.m5.large"
  engine               = %[2]q
  engine_version       = %[3]q
  num_cache_clusters   = 1
  parameter_group_name = %[4]q
  apply_immediately    = true
}
`, rName, engine, engineVersion, parameterGroupName),
	)
}

func testAccReplicationGroupConfig_authTokenFromResource(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigVPCWithSubnets(rName, 1),
		fmt.Sprintf(`
resource "random_password" "auth" {
  length  = 30
  special = false
}

resource "aws_elasticache_replication_group" "test" {
  replication_group_id       = %[1]q
  description                = "test description"
  node_type                  = "cache.t3.micro"
  num_cache_clusters         = "1"
  port                       = 6379
  subnet_group_name          = aws_elasticache_subnet_group.test.name
  security_group_ids         = [aws_security_group.test.id]
  parameter_group_name       = "default.redis5.0"
  engine_version             = "5.0.6"
  transit_encryption_enabled = true
  auth_token                 = random_password.auth.result
  auth_token_update_strategy = "SET"
}

resource "aws_elasticache_subnet_group" "test" {
  name       = %[1]q
  subnet_ids = aws_subnet.test[*].id
}

resource "aws_security_group" "test" {
  name        = %[1]q
  description = "tf-test-security-group-descr"
  vpc_id      = aws_vpc.test.id

  ingress {
    from_port   = -1
    to_port     = -1
    protocol    = "icmp"
    cidr_blocks = ["0.0.0.0/0"]
  }
}
`, rName))
}

func testAccReplicationGroupConfig_pendingNodeType(rName, nodeType string, applyImmediately bool, engineType string) string {
	return fmt.Sprintf(`
resource "aws_elasticache_replication_group" "test" {
  replication_group_id = %[1]q
  description          = "test pending node type"
  node_type            = %[2]q
  port                 = 6379
  apply_immediately    = %[3]t
  maintenance_window   = "sun:05:00-sun:09:00"
  engine               = %[4]q
}
`, rName, nodeType, applyImmediately, engineType)
}

func TestDurabilityModeChanged(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		old, new string
		want     bool
	}{
		"off to async":             {string(awstypes.DurabilityDisabled), string(awstypes.DurabilityAsync), true},
		"async to sync":            {string(awstypes.DurabilityAsync), string(awstypes.DurabilitySync), true},
		"sync to off":              {string(awstypes.DurabilitySync), string(awstypes.DurabilityDisabled), true},
		"sync to default":          {string(awstypes.DurabilitySync), string(awstypes.DurabilityDefault), true},
		"unchanged":                {string(awstypes.DurabilityAsync), string(awstypes.DurabilityAsync), false},
		"off read back as default": {string(awstypes.DurabilityDisabled), string(awstypes.DurabilityDefault), false},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			d := testDurabilityDiffer{durabilityOld: testCase.old, durabilityNew: testCase.new}
			if got := tfelasticache.DurabilityModeChanged(d); got != testCase.want {
				t.Errorf("%s -> %s: got %t, want %t", testCase.old, testCase.new, got, testCase.want)
			}
		})
	}
}

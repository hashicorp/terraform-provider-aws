// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// DONOTCOPY: Copying old resources spreads bad habits. Use skaff instead.

package elasticache

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/elasticache"
	awstypes "github.com/aws/aws-sdk-go-v2/service/elasticache/types"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/go-cty/cty/gocty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/customdiff"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/create"
	"github.com/hashicorp/terraform-provider-aws/internal/enum"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/sdkdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/flex"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/sdkv2"
	"github.com/hashicorp/terraform-provider-aws/internal/sdkv2/types/nullable"
	lazyvalidation "github.com/hashicorp/terraform-provider-aws/internal/sdkv2/validation/lazy"
	"github.com/hashicorp/terraform-provider-aws/internal/semver"
	tfslices "github.com/hashicorp/terraform-provider-aws/internal/slices"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/internal/verify"
	"github.com/hashicorp/terraform-provider-aws/names"
)

const (
	failoverMinNumCacheClusters = 2
)

// @SDKResource("aws_elasticache_replication_group", name="Replication Group")
// @Tags(identifierAttribute="arn")
func resourceReplicationGroup() *schema.Resource {
	//lintignore:R011
	return &schema.Resource{
		CreateWithoutTimeout: resourceReplicationGroupCreate,
		ReadWithoutTimeout:   resourceReplicationGroupRead,
		UpdateWithoutTimeout: resourceReplicationGroupUpdate,
		DeleteWithoutTimeout: resourceReplicationGroupDelete,

		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		SchemaFunc: func() map[string]*schema.Schema {
			return map[string]*schema.Schema{
				names.AttrApplyImmediately: {
					Type:     schema.TypeBool,
					Optional: true,
					Computed: true,
				},
				names.AttrARN: {
					Type:     schema.TypeString,
					Computed: true,
				},
				"at_rest_encryption_enabled": {
					Type:         nullable.TypeNullableBool,
					Optional:     true,
					ForceNew:     true,
					Computed:     true,
					ValidateFunc: nullable.ValidateTypeStringNullableBool,
				},
				"auth_token": {
					Type:          schema.TypeString,
					Optional:      true,
					Sensitive:     true,
					ValidateFunc:  validReplicationGroupAuthToken,
					ConflictsWith: []string{"user_group_ids", "auth_token_wo"},
				},
				"auth_token_wo": {
					Type:          schema.TypeString,
					Optional:      true,
					WriteOnly:     true,
					Sensitive:     true,
					ValidateFunc:  validReplicationGroupAuthToken,
					ConflictsWith: []string{"user_group_ids", "auth_token"},
					RequiredWith:  []string{"auth_token_wo_version"},
				},
				"auth_token_wo_version": {
					Type:         schema.TypeInt,
					Optional:     true,
					RequiredWith: []string{"auth_token_wo"},
				},
				"auth_token_update_strategy": {
					Type:             schema.TypeString,
					Optional:         true,
					ValidateDiagFunc: enum.Validate[awstypes.AuthTokenUpdateStrategyType](),
				},
				names.AttrAutoMinorVersionUpgrade: {
					Type:         nullable.TypeNullableBool,
					Optional:     true,
					Computed:     true,
					ValidateFunc: nullable.ValidateTypeStringNullableBool,
				},
				"automatic_failover_enabled": {
					Type:     schema.TypeBool,
					Optional: true,
					Default:  false,
					DiffSuppressFunc: func(_, old, _ string, d *schema.ResourceData) bool {
						// For members of a global replication group, automatic_failover_enabled
						// is controlled by the global replication group. Suppress diffs on
						// existing members to avoid persistent plan churn and apply errors.
						//
						// Detect "create" via old=="" rather than d.IsNewResource() because
						// IsNewResource is only set during Apply (the CRUD lifecycle) and is
						// always false here, including during plan expansion when a previously
						// unknown global_replication_group_id reference resolves.
						if old == "" {
							return false
						}
						v, ok := d.GetOk("global_replication_group_id")
						return ok && v.(string) != ""
					},
				},
				"cluster_enabled": {
					Type:     schema.TypeBool,
					Computed: true,
				},
				"cluster_mode": {
					Type:             schema.TypeString,
					Optional:         true,
					Computed:         true,
					ValidateDiagFunc: enum.Validate[awstypes.ClusterMode](),
				},
				"configuration_endpoint_address": {
					Type:     schema.TypeString,
					Computed: true,
				},
				"data_tiering_enabled": {
					Type:     schema.TypeBool,
					Optional: true,
					Computed: true,
					ForceNew: true,
				},
				names.AttrDescription: {
					Type:         schema.TypeString,
					Required:     true,
					ValidateFunc: validation.StringIsNotEmpty,
				},
				"durability": {
					Type:             schema.TypeString,
					Optional:         true,
					Computed:         true,
					ValidateDiagFunc: enum.Validate[awstypes.Durability](),
					DiffSuppressFunc: suppressDurabilityDefaultAlias,
				},
				"effective_durability": {
					Type:     schema.TypeString,
					Computed: true,
				},
				names.AttrEngine: {
					Type:     schema.TypeString,
					Optional: true,
					Computed: true,
					ValidateDiagFunc: validation.AllDiag(
						validation.ToDiagFunc(validation.StringInSlice([]string{engineRedis, engineValkey}, true)),
						// While the existing validator makes it technically possible to provide an
						// uppercase engine value, the absence of a diff suppression function makes
						// it impractical to do so (a persistent diff will be present). To be
						// conservative we will still run the deprecation validator to notify
						// practitioners that stricter validation will be enforced in v7.0.0.
						verify.CaseInsensitiveMatchDeprecation([]string{engineRedis, engineValkey}),
					),
				},
				names.AttrEngineVersion: {
					Type:     schema.TypeString,
					Optional: true,
					Computed: true,
					ValidateFunc: validation.Any(
						validRedisVersionString,
						validValkeyVersionString,
					),
				},
				"engine_version_actual": {
					Type:     schema.TypeString,
					Computed: true,
				},
				names.AttrFinalSnapshotIdentifier: {
					Type:     schema.TypeString,
					Optional: true,
				},
				"global_replication_group_id": {
					Type:     schema.TypeString,
					Optional: true,
					ForceNew: true,
					Computed: true,
					ConflictsWith: []string{
						"num_node_groups",
						names.AttrParameterGroupName,
						names.AttrEngine,
						names.AttrEngineVersion,
						"node_type",
						"security_group_names",
						"transit_encryption_enabled",
						"transit_encryption_mode",
						"at_rest_encryption_enabled",
						"snapshot_arns",
						"snapshot_name",
					},
				},
				"ip_discovery": {
					Type:             schema.TypeString,
					Optional:         true,
					Computed:         true,
					ValidateDiagFunc: enum.Validate[awstypes.IpDiscovery](),
				},
				names.AttrKMSKeyID: {
					Type:     schema.TypeString,
					ForceNew: true,
					Optional: true,
				},
				"log_delivery_configuration": {
					Type:     schema.TypeSet,
					Optional: true,
					MaxItems: 2,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"destination_type": {
								Type:             schema.TypeString,
								Required:         true,
								ValidateDiagFunc: enum.Validate[awstypes.DestinationType](),
							},
							names.AttrDestination: {
								Type:     schema.TypeString,
								Required: true,
							},
							"log_format": {
								Type:             schema.TypeString,
								Required:         true,
								ValidateDiagFunc: enum.Validate[awstypes.LogFormat](),
							},
							"log_type": {
								Type:             schema.TypeString,
								Required:         true,
								ValidateDiagFunc: enum.Validate[awstypes.LogType](),
							},
						},
					},
				},
				"maintenance_window": {
					Type:     schema.TypeString,
					Optional: true,
					Computed: true,
					StateFunc: func(val any) string {
						// ElastiCache always changes the maintenance to lowercase
						return strings.ToLower(val.(string))
					},
					ValidateFunc: verify.ValidOnceAWeekWindowFormat,
				},
				"member_clusters": {
					Type:     schema.TypeSet,
					Computed: true,
					Elem:     &schema.Schema{Type: schema.TypeString},
				},
				"multi_az_enabled": {
					Type:     schema.TypeBool,
					Optional: true,
					Default:  false,
				},
				"network_type": {
					Type:             schema.TypeString,
					Optional:         true,
					Computed:         true,
					ForceNew:         true,
					ValidateDiagFunc: enum.Validate[awstypes.NetworkType](),
				},
				"node_group_configuration": {
					Type:     schema.TypeSet,
					Optional: true,
					Computed: true,
					Set: func(v any) int {
						var buf bytes.Buffer
						m := v.(map[string]any)
						if v, ok := m["node_group_id"]; ok {
							fmt.Fprintf(&buf, "%s-", v.(string))
						}
						return create.StringHashcode(buf.String())
					},
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"node_group_id": {
								Type:         schema.TypeString,
								Optional:     true,
								ValidateFunc: lazyvalidation.StringMatch(`^\d{1,4}$`, "must be 1-4 digits"),
							},
							"primary_availability_zone": {
								Type:     schema.TypeString,
								Optional: true,
								Computed: true,
							},
							"primary_outpost_arn": {
								Type:         schema.TypeString,
								Optional:     true,
								Computed:     true,
								ValidateFunc: verify.ValidARN,
							},
							"replica_availability_zones": {
								Type:     schema.TypeList,
								Optional: true,
								Computed: true,
								Elem:     &schema.Schema{Type: schema.TypeString},
							},
							"replica_outpost_arns": {
								Type:     schema.TypeList,
								Optional: true,
								Computed: true,
								Elem:     &schema.Schema{Type: schema.TypeString},
							},
							"replica_count": {
								Type:         schema.TypeInt,
								Optional:     true,
								ValidateFunc: validation.IntAtLeast(0),
							},
							"slots": {
								Type:         schema.TypeString,
								Optional:     true,
								ValidateFunc: lazyvalidation.StringMatch(`^[\d,-]+$`, "must contain only digits, commas, and hyphens"),
							},
						},
					},
					ConflictsWith: []string{"preferred_cache_cluster_azs"},
				},
				"node_type": {
					Type:     schema.TypeString,
					Optional: true,
					Computed: true,
				},
				"notification_topic_arn": {
					Type:         schema.TypeString,
					Optional:     true,
					ValidateFunc: verify.ValidARN,
				},
				"num_cache_clusters": {
					Type:          schema.TypeInt,
					Computed:      true,
					Optional:      true,
					ConflictsWith: []string{"num_node_groups", "replicas_per_node_group"},
				},
				"num_node_groups": {
					Type:          schema.TypeInt,
					Optional:      true,
					Computed:      true,
					ConflictsWith: []string{"num_cache_clusters", "global_replication_group_id"},
				},
				names.AttrParameterGroupName: {
					Type:     schema.TypeString,
					Optional: true,
					Computed: true,
				},
				names.AttrPort: {
					Type:     schema.TypeInt,
					Optional: true,
					ForceNew: true,
					DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
						// Suppress default Redis ports when not defined
						if !d.IsNewResource() && new == "0" && old == defaultRedisPort {
							return true
						}
						return false
					},
				},
				"preferred_cache_cluster_azs": {
					Type:     schema.TypeList,
					Optional: true,
					Elem:     &schema.Schema{Type: schema.TypeString},
				},
				"primary_endpoint_address": {
					Type:     schema.TypeString,
					Computed: true,
				},
				"reader_endpoint_address": {
					Type:     schema.TypeString,
					Computed: true,
				},
				"replicas_per_node_group": {
					Type:          schema.TypeInt,
					Optional:      true,
					Computed:      true,
					ConflictsWith: []string{"num_cache_clusters"},
					ValidateFunc:  validation.IntAtLeast(0),
				},
				"replication_group_id": {
					Type:         schema.TypeString,
					Required:     true,
					ForceNew:     true,
					ValidateFunc: validateReplicationGroupID,
					StateFunc: func(val any) string {
						return strings.ToLower(val.(string))
					},
				},
				"security_group_names": {
					Type:     schema.TypeSet,
					Optional: true,
					Computed: true,
					ForceNew: true,
					Elem:     &schema.Schema{Type: schema.TypeString},
				},
				names.AttrSecurityGroupIDs: {
					Type:     schema.TypeSet,
					Optional: true,
					Computed: true,
					Elem:     &schema.Schema{Type: schema.TypeString},
				},
				"snapshot_arns": {
					Type:     schema.TypeSet,
					Optional: true,
					ForceNew: true,
					// Note: Unlike aws_elasticache_cluster, this does not have a limit of 1 item.
					Elem: &schema.Schema{
						Type: schema.TypeString,
						ValidateFunc: validation.All(
							verify.ValidARN,
							validation.StringDoesNotContainAny(","),
						),
					},
				},
				"snapshot_retention_limit": {
					Type:         schema.TypeInt,
					Optional:     true,
					ValidateFunc: validation.IntAtMost(35),
				},
				"snapshot_window": {
					Type:         schema.TypeString,
					Optional:     true,
					Computed:     true,
					ValidateFunc: verify.ValidOnceADayWindowFormat,
				},
				"snapshot_name": {
					Type:     schema.TypeString,
					Optional: true,
					ForceNew: true,
				},
				"subnet_group_name": {
					Type:     schema.TypeString,
					Optional: true,
					Computed: true,
					ForceNew: true,
				},
				names.AttrTags:    tftags.TagsSchema(),
				names.AttrTagsAll: tftags.TagsSchemaOptionalComputedWarnShouldBeComputedOnly(),
				"transit_encryption_enabled": {
					Type:     schema.TypeBool,
					Optional: true,
					Computed: true,
				},
				"transit_encryption_mode": {
					Type:             schema.TypeString,
					Optional:         true,
					Computed:         true,
					ValidateDiagFunc: enum.Validate[awstypes.TransitEncryptionMode](),
				},
				"user_group_ids": {
					Type:          schema.TypeSet,
					Optional:      true,
					Elem:          &schema.Schema{Type: schema.TypeString},
					ConflictsWith: []string{"auth_token", "auth_token_wo"},
				},
			}
		},

		SchemaVersion: 3,
		// SchemaVersion: 1 did not include any state changes via MigrateState.
		// Perform a no-operation state upgrade for Terraform 0.12 compatibility.
		// Future state migrations should be performed with StateUpgraders.
		MigrateState: func(v int, inst *terraform.InstanceState, meta any) (*terraform.InstanceState, error) {
			return inst, nil
		},

		StateUpgraders: []schema.StateUpgrader{
			// v5.27.0 introduced the auth_token_update_strategy argument with a default
			// value required to preserve backward compatibility. In order to prevent
			// differences and attempted modifications on upgrade, the default value
			// must be written to state via a state upgrader.
			{
				Type:    resourceReplicationGroupConfigV1().CoreConfigSchema().ImpliedType(),
				Upgrade: replicationGroupStateUpgradeFromV1,
				Version: 1,
			},
			// v6.0.0 removed the default auth_token_update_strategy value. To prevent
			// differences, the default value is removed when auth_token is not set.
			{
				Type:    resourceReplicationGroupConfigV2().CoreConfigSchema().ImpliedType(),
				Upgrade: replicationGroupStateUpgradeFromV2,
				Version: 2,
			},
		},

		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(60 * time.Minute),
			Update: schema.DefaultTimeout(40 * time.Minute),
			Delete: schema.DefaultTimeout(45 * time.Minute),
		},

		CustomizeDiff: customdiff.All(
			suppressDiffIfBelongsToGlobalReplicationGroup,
			replicationGroupValidateMultiAZAutomaticFailover,
			customizeDiffEngineVersionForceNewOnDowngrade,
			authTokenUpdateStrategyValidate,
			customizeDiffEngineForceNewOnDowngrade(),
			customdiff.ForceNewIf("node_group_configuration", func(ctx context.Context, d *schema.ResourceDiff, meta any) bool {
				// Only force new if user explicitly configured node_group_configuration and made meaningful changes
				old, new := d.GetChange("node_group_configuration")
				oldSet, newSet := old.(*schema.Set), new.(*schema.Set)

				// If both old and new are empty/computed-only, no force new
				if oldSet.Len() == 0 && newSet.Len() == 0 {
					return false
				}

				// If old was empty but new has explicit config, force new
				if oldSet.Len() == 0 && newSet.Len() > 0 {
					return true
				}

				// If new is empty but old had explicit config, force new
				if oldSet.Len() > 0 && newSet.Len() == 0 {
					return true
				}

				// Both have configs - check for meaningful changes
				return hasSignificantNodeGroupConfigChanges(oldSet, newSet)
			}),
			customdiff.ComputedIf("member_clusters", func(ctx context.Context, diff *schema.ResourceDiff, meta any) bool {
				return diff.HasChange("num_cache_clusters") ||
					diff.HasChange("num_node_groups") ||
					diff.HasChange("replicas_per_node_group")
			}),
			customdiff.ForceNewIf("transit_encryption_enabled", func(_ context.Context, d *schema.ResourceDiff, meta any) bool {
				// For Redis engine versions < 7.0.5, transit_encryption_enabled can only
				// be configured during creation of the cluster.
				return semver.LessThan(d.Get("engine_version_actual").(string), "7.0.5")
			}),
			customdiff.ComputedIf("effective_durability", func(_ context.Context, diff *schema.ResourceDiff, meta any) bool {
				// Without this the plan shows the pre-change mode, since a Computed-only attribute with no config gets no diff entry.
				return diff.HasChange("durability")
			}),
			replicationGroupValidateAutomaticFailoverNumCacheClusters,
			replicationGroupValidateDurabilityAtRestEncryption,
			replicationGroupValidateDurabilityDeferredChange,
			replicationGroupValidateDurabilityTransitEncryption,
		),
	}
}

func resourceReplicationGroupCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).ElastiCacheClient(ctx)
	partition := meta.(*conns.AWSClient).Partition(ctx)

	replicationGroupID := d.Get("replication_group_id").(string)
	input := &elasticache.CreateReplicationGroupInput{
		ReplicationGroupId: aws.String(replicationGroupID),
		Tags:               getTagsIn(ctx),
	}

	if v, ok := d.GetOk("at_rest_encryption_enabled"); ok {
		if v, null, _ := nullable.Bool(v.(string)).ValueBool(); !null {
			input.AtRestEncryptionEnabled = aws.Bool(v)
		}
	}

	if v, ok := d.GetOk("auth_token"); ok {
		input.AuthToken = aws.String(v.(string))
	}

	// Get the write-only auth token value from configuration. It is never
	// persisted to state, so it must be read from the raw config on each apply.
	authTokenWO, di := flex.GetWriteOnlyStringValue(d, cty.GetAttrPath("auth_token_wo"))
	diags = append(diags, di...)
	if diags.HasError() {
		return diags
	}
	if authTokenWO != "" {
		input.AuthToken = aws.String(authTokenWO)
	}

	if v, ok := d.GetOk(names.AttrAutoMinorVersionUpgrade); ok {
		if v, null, _ := nullable.Bool(v.(string)).ValueBool(); !null {
			input.AutoMinorVersionUpgrade = aws.Bool(v)
		}
	}

	if v, ok := d.GetOk("cluster_mode"); ok {
		input.ClusterMode = awstypes.ClusterMode(v.(string))
	}

	if v, ok := d.GetOk("data_tiering_enabled"); ok {
		input.DataTieringEnabled = aws.Bool(v.(bool))
	}

	if v, ok := d.GetOk("durability"); ok {
		input.Durability = awstypes.Durability(v.(string))
	}

	if v, ok := d.GetOk(names.AttrDescription); ok {
		input.ReplicationGroupDescription = aws.String(v.(string))
	}

	if v, ok := d.GetOk(names.AttrEngineVersion); ok {
		input.EngineVersion = aws.String(v.(string))
	}

	if v, ok := d.GetOk("global_replication_group_id"); ok {
		input.GlobalReplicationGroupId = aws.String(v.(string))
	} else {
		// This cannot be handled at plan-time
		nodeType := d.Get("node_type").(string)
		if nodeType == "" {
			return sdkdiag.AppendErrorf(diags, `"node_type" is required unless "global_replication_group_id" is set.`)
		}
		input.AutomaticFailoverEnabled = aws.Bool(d.Get("automatic_failover_enabled").(bool))
		input.CacheNodeType = aws.String(nodeType)
		input.TransitEncryptionEnabled = aws.Bool(d.Get("transit_encryption_enabled").(bool))

		// backwards-compatibility; imply redis engine if empty and not part of global replication group
		if e, ok := d.GetOk(names.AttrEngine); ok {
			input.Engine = aws.String(e.(string))
		} else {
			input.Engine = aws.String(engineRedis)
		}
	}

	if v, ok := d.GetOk("ip_discovery"); ok {
		input.IpDiscovery = awstypes.IpDiscovery(v.(string))
	}

	if v, ok := d.GetOk(names.AttrKMSKeyID); ok {
		input.KmsKeyId = aws.String(v.(string))
	}

	if v, ok := d.GetOk("log_delivery_configuration"); ok && v.(*schema.Set).Len() > 0 {
		for _, tfMapRaw := range v.(*schema.Set).List() {
			tfMap, ok := tfMapRaw.(map[string]any)
			if !ok {
				continue
			}

			apiObject := expandLogDeliveryConfigurationRequests(tfMap)
			input.LogDeliveryConfigurations = append(input.LogDeliveryConfigurations, apiObject)
		}
	}

	if v, ok := d.GetOk("maintenance_window"); ok {
		input.PreferredMaintenanceWindow = aws.String(v.(string))
	}

	if v, ok := d.GetOk("multi_az_enabled"); ok {
		input.MultiAZEnabled = aws.Bool(v.(bool))
	}

	if v, ok := d.GetOk("network_type"); ok {
		input.NetworkType = awstypes.NetworkType(v.(string))
	}

	if v, ok := d.GetOk("notification_topic_arn"); ok {
		input.NotificationTopicArn = aws.String(v.(string))
	}

	if v, ok := d.GetOk("num_cache_clusters"); ok {
		input.NumCacheClusters = aws.Int32(int32(v.(int)))
	}

	if v, ok := d.GetOk("num_node_groups"); ok && v != 0 {
		input.NumNodeGroups = aws.Int32(int32(v.(int)))
	}

	if v, ok := d.GetOk(names.AttrParameterGroupName); ok {
		input.CacheParameterGroupName = aws.String(v.(string))
	}

	if v, ok := d.GetOk(names.AttrPort); ok {
		input.Port = aws.Int32(int32(v.(int)))
	}

	if v, ok := d.GetOk("preferred_cache_cluster_azs"); ok && len(v.([]any)) > 0 {
		input.PreferredCacheClusterAZs = flex.ExpandStringValueList(v.([]any))
	}

	if v, ok := d.GetOk("node_group_configuration"); ok && v.(*schema.Set).Len() > 0 {
		input.NodeGroupConfiguration = expandNodeGroupConfigurations(v.(*schema.Set).List())
	}

	rawConfig := d.GetRawConfig()
	rawReplicasPerNodeGroup := rawConfig.GetAttr("replicas_per_node_group")
	if rawReplicasPerNodeGroup.IsKnown() && !rawReplicasPerNodeGroup.IsNull() {
		var v int32
		err := gocty.FromCtyValue(rawReplicasPerNodeGroup, &v)
		if err != nil {
			path := cty.GetAttrPath("replicas_per_node_group")
			diags = append(diags, errs.NewAttributeErrorDiagnostic(
				path,
				"Invalid Value",
				"An unexpected error occurred while reading configuration values. "+
					"This is always an error in the provider. "+
					"Please report the following to the provider developer:\n\n"+
					fmt.Sprintf(`Reading "%s": %s`, errs.PathString(path), err),
			))
		}
		input.ReplicasPerNodeGroup = aws.Int32(v)
	}

	if v, ok := d.GetOk("subnet_group_name"); ok {
		input.CacheSubnetGroupName = aws.String(v.(string))
	}

	if v, ok := d.GetOk(names.AttrSecurityGroupIDs); ok && v.(*schema.Set).Len() > 0 {
		input.SecurityGroupIds = flex.ExpandStringValueSet(v.(*schema.Set))
	}

	if v, ok := d.GetOk("security_group_names"); ok && v.(*schema.Set).Len() > 0 {
		input.CacheSecurityGroupNames = flex.ExpandStringValueSet(v.(*schema.Set))
	}

	if v, ok := d.GetOk("snapshot_arns"); ok && v.(*schema.Set).Len() > 0 {
		input.SnapshotArns = flex.ExpandStringValueSet(v.(*schema.Set))
	}

	if v, ok := d.GetOk("snapshot_name"); ok {
		input.SnapshotName = aws.String(v.(string))
	}

	if v, ok := d.GetOk("snapshot_retention_limit"); ok {
		input.SnapshotRetentionLimit = aws.Int32(int32(v.(int)))
	}

	if v, ok := d.GetOk("snapshot_window"); ok {
		input.SnapshotWindow = aws.String(v.(string))
	}

	if v, ok := d.GetOk("transit_encryption_mode"); ok {
		input.TransitEncryptionMode = awstypes.TransitEncryptionMode(v.(string))
	}

	if v, ok := d.GetOk("user_group_ids"); ok && v.(*schema.Set).Len() > 0 {
		input.UserGroupIds = flex.ExpandStringValueSet(v.(*schema.Set))
	}

	output, err := conn.CreateReplicationGroup(ctx, input)

	// Some partitions (e.g. ISO) may not support tag-on-create.
	if input.Tags != nil && errs.IsUnsupportedOperationInPartitionError(partition, err) {
		input.Tags = nil

		output, err = conn.CreateReplicationGroup(ctx, input)
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "creating ElastiCache Replication Group (%s): %s", replicationGroupID, err)
	}

	d.SetId(aws.ToString(output.ReplicationGroup.ReplicationGroupId))

	const (
		delay = 30 * time.Second
	)
	if _, err := waitReplicationGroupAvailable(ctx, conn, d.Id(), d.Timeout(schema.TimeoutCreate), delay); err != nil {
		return sdkdiag.AppendErrorf(diags, "waiting for ElastiCache Replication Group (%s) create: %s", d.Id(), err)
	}

	if v, ok := d.GetOk("global_replication_group_id"); ok {
		// When adding a replication group to a global replication group, the replication group can be in the "available"
		// state, but the global replication group can still be in the "modifying" state. Wait for the replication group
		// to be fully added to the global replication group.
		// API calls to the global replication group can be made in any region.
		if _, err := waitGlobalReplicationGroupAvailable(ctx, conn, v.(string), globalReplicationGroupDefaultCreatedTimeout); err != nil {
			return sdkdiag.AppendErrorf(diags, "waiting for ElastiCache Global Replication Group (%s) available: %s", v, err)
		}
	}

	// For partitions not supporting tag-on-create, attempt tag after create.
	if tags := getTagsIn(ctx); input.Tags == nil && len(tags) > 0 {
		err := createTags(ctx, conn, aws.ToString(output.ReplicationGroup.ARN), tags)

		// If default tags only, continue. Otherwise, error.
		if v, ok := d.GetOk(names.AttrTags); (!ok || len(v.(map[string]any)) == 0) && errs.IsUnsupportedOperationInPartitionError(partition, err) {
			return append(diags, resourceReplicationGroupRead(ctx, d, meta)...)
		}

		if err != nil {
			return sdkdiag.AppendErrorf(diags, "setting ElastiCache Replication Group (%s) tags: %s", d.Id(), err)
		}
	}

	return append(diags, resourceReplicationGroupRead(ctx, d, meta)...)
}

func resourceReplicationGroupRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).ElastiCacheClient(ctx)

	rgp, err := findReplicationGroupByID(ctx, conn, d.Id())

	if !d.IsNewResource() && retry.NotFound(err) {
		log.Printf("[WARN] ElastiCache Replication Group (%s) not found, removing from state", d.Id())
		d.SetId("")
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading ElastiCache Replication Group (%s): %s", d.Id(), err)
	}

	if aws.ToString(rgp.Status) == replicationGroupStatusDeleting {
		log.Printf("[WARN] ElastiCache Replication Group (%s) is currently in the `deleting` status, removing from state", d.Id())
		d.SetId("")
		return diags
	}

	// Tags cannot be read when the replication group is not Available, and a durability switch changes the mode while the group is still modifying.
	// Waiting here means every attribute below is read from one converged response rather than a mix of pre- and post-wait snapshots.
	log.Printf("[DEBUG] Waiting for ElastiCache Replication Group (%s) to become available", d.Id())

	const (
		delay = 0 * time.Second
	)
	rg, err := waitReplicationGroupAvailable(ctx, conn, d.Id(), d.Timeout(schema.TimeoutUpdate), delay)
	if err != nil {
		return sdkdiag.AppendErrorf(diags, "waiting for ElastiCache Replication Group (%s) create: %s", aws.ToString(rgp.ARN), err)
	}
	// Keeps the pre-wait response if the waiter returns no output, rather than dereferencing nil below.
	if rg != nil {
		rgp = rg
	}

	if rgp.GlobalReplicationGroupInfo != nil && rgp.GlobalReplicationGroupInfo.GlobalReplicationGroupId != nil {
		d.Set("global_replication_group_id", rgp.GlobalReplicationGroupInfo.GlobalReplicationGroupId)
	} else {
		if _, ok := d.GetOk("global_replication_group_id"); ok {
			d.Set("global_replication_group_id", nil)
		}
	}

	switch rgp.AutomaticFailover {
	case awstypes.AutomaticFailoverStatusDisabled, awstypes.AutomaticFailoverStatusDisabling:
		d.Set("automatic_failover_enabled", false)
	case awstypes.AutomaticFailoverStatusEnabled, awstypes.AutomaticFailoverStatusEnabling:
		d.Set("automatic_failover_enabled", true)
	default:
		log.Printf("Unknown AutomaticFailover state %q", string(rgp.AutomaticFailover))
	}

	switch rgp.MultiAZ {
	case awstypes.MultiAZStatusEnabled:
		d.Set("multi_az_enabled", true)
	case awstypes.MultiAZStatusDisabled:
		d.Set("multi_az_enabled", false)
	default:
		log.Printf("Unknown MultiAZ state %q", string(rgp.MultiAZ))
	}

	d.Set(names.AttrKMSKeyID, rgp.KmsKeyId)
	d.Set(names.AttrDescription, rgp.Description)
	d.Set("num_cache_clusters", len(rgp.MemberClusters))
	if err := d.Set("member_clusters", flex.FlattenStringValueSet(rgp.MemberClusters)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting member_clusters: %s", err)
	}

	d.Set("num_node_groups", len(rgp.NodeGroups))
	if len(rgp.NodeGroups) > 0 {
		d.Set("replicas_per_node_group", len(rgp.NodeGroups[0].NodeGroupMembers)-1)
		if err := d.Set("node_group_configuration", flattenNodeGroupConfigurations(rgp.NodeGroups)); err != nil {
			return sdkdiag.AppendErrorf(diags, "setting node_group_configuration: %s", err)
		}
	}

	d.Set("cluster_enabled", rgp.ClusterEnabled)
	d.Set("cluster_mode", rgp.ClusterMode)
	durability, effectiveDurability := flattenReplicationGroupDurability(rgp)
	d.Set("durability", durability)
	d.Set("effective_durability", effectiveDurability)
	d.Set("replication_group_id", rgp.ReplicationGroupId)
	d.Set(names.AttrARN, rgp.ARN)
	d.Set("data_tiering_enabled", rgp.DataTiering == awstypes.DataTieringStatusEnabled)

	d.Set("ip_discovery", rgp.IpDiscovery)
	d.Set("network_type", rgp.NetworkType)

	d.Set("log_delivery_configuration", flattenLogDeliveryConfigurations(rgp.LogDeliveryConfigurations))
	d.Set("snapshot_window", rgp.SnapshotWindow)
	d.Set("snapshot_retention_limit", rgp.SnapshotRetentionLimit)

	if rgp.ConfigurationEndpoint != nil {
		d.Set(names.AttrPort, rgp.ConfigurationEndpoint.Port)
		d.Set("configuration_endpoint_address", rgp.ConfigurationEndpoint.Address)
	} else if len(rgp.NodeGroups) > 0 {
		log.Printf("[DEBUG] ElastiCache Replication Group (%s) Configuration Endpoint is nil", d.Id())

		if rgp.NodeGroups[0].PrimaryEndpoint != nil {
			log.Printf("[DEBUG] ElastiCache Replication Group (%s) Primary Endpoint is not nil", d.Id())
			d.Set(names.AttrPort, rgp.NodeGroups[0].PrimaryEndpoint.Port)
			d.Set("primary_endpoint_address", rgp.NodeGroups[0].PrimaryEndpoint.Address)
		}

		if rgp.NodeGroups[0].ReaderEndpoint != nil {
			d.Set("reader_endpoint_address", rgp.NodeGroups[0].ReaderEndpoint.Address)
		}
	}

	d.Set("user_group_ids", rgp.UserGroupIds)

	log.Printf("[DEBUG] ElastiCache Replication Group (%s): Checking underlying cache clusters", d.Id())

	// This section reads settings that require checking the underlying cache clusters
	if rgp.NodeGroups != nil && len(rgp.NodeGroups[0].NodeGroupMembers) != 0 {
		cacheCluster := rgp.NodeGroups[0].NodeGroupMembers[0]
		input := &elasticache.DescribeCacheClustersInput{
			CacheClusterId:    cacheCluster.CacheClusterId,
			ShowCacheNodeInfo: aws.Bool(true),
		}

		output, err := conn.DescribeCacheClusters(ctx, input)

		if err != nil {
			return sdkdiag.AppendErrorf(diags, "reading ElastiCache Replication Group (%s): reading Cache Cluster (%s): %s", d.Id(), aws.ToString(cacheCluster.CacheClusterId), err)
		}

		if len(output.CacheClusters) == 0 {
			return diags
		}

		c := output.CacheClusters[0]

		if err := setFromCacheCluster(d, &c); err != nil {
			return sdkdiag.AppendErrorf(diags, "reading ElastiCache Replication Group (%s): reading Cache Cluster (%s): %s", d.Id(), aws.ToString(cacheCluster.CacheClusterId), err)
		}

		d.Set("at_rest_encryption_enabled", strconv.FormatBool(aws.ToBool(c.AtRestEncryptionEnabled)))
		// `aws_elasticache_cluster` resource doesn't define `security_group_names`, but `aws_elasticache_replication_group` does.
		// The value for that comes from []CacheSecurityGroupMembership which is part of CacheCluster object in AWS API.
		// We need to set it here, as it is not set in setFromCacheCluster, and we cannot add it to that function
		// without adding `security_group_names` property to `aws_elasticache_cluster` resource.
		// This fixes the issue when importing `aws_elasticache_replication_group` where Terraform decides to recreate the imported cluster,
		// because of `security_group_names` is not set and is "(known after apply)"
		d.Set("security_group_names", flattenSecurityGroupNames(c.CacheSecurityGroups))
		d.Set("transit_encryption_enabled", c.TransitEncryptionEnabled)
		d.Set("transit_encryption_mode", c.TransitEncryptionMode)

		if err := applyReplicationGroupPendingModifications(d, rgp, &c); err != nil {
			return sdkdiag.AppendErrorf(diags, "reading ElastiCache Replication Group (%s): applying pending modifications: %s", d.Id(), err)
		}

		if c.AuthTokenEnabled != nil && !aws.ToBool(c.AuthTokenEnabled) {
			// Do not clear auth_token if a pending auth token change is in progress
			// (SETTING or ROTATING), as the token is being modified and will be applied
			// during the next maintenance window.
			if c.PendingModifiedValues == nil || c.PendingModifiedValues.AuthTokenStatus == "" {
				d.Set("auth_token", nil)
			}
		}
	}

	return diags
}

func applyReplicationGroupPendingModifications(d *schema.ResourceData, rgp *awstypes.ReplicationGroup, c *awstypes.CacheCluster) error {
	if c.PendingModifiedValues != nil {
		nodeType := aws.ToString(c.PendingModifiedValues.CacheNodeType)
		if nodeType != "" {
			d.Set("node_type", nodeType)
		}

		if c.PendingModifiedValues.EngineVersion != nil {
			switch aws.ToString(c.Engine) {
			case engineRedis:
				if err := setEngineVersionRedis(d, c.PendingModifiedValues.EngineVersion); err != nil {
					return err
				}
			case engineValkey:
				if err := setEngineVersionValkey(d, c.PendingModifiedValues.EngineVersion); err != nil {
					return err
				}
			}
		}

		if c.PendingModifiedValues.TransitEncryptionEnabled != nil {
			transitEncryptionEnabled := aws.ToBool(c.PendingModifiedValues.TransitEncryptionEnabled)
			d.Set("transit_encryption_enabled", transitEncryptionEnabled)
		}

		if c.PendingModifiedValues.TransitEncryptionMode != "" {
			d.Set("transit_encryption_mode", c.PendingModifiedValues.TransitEncryptionMode)
		}
	}

	if rgp.PendingModifiedValues != nil {
		if rgp.PendingModifiedValues.AutomaticFailoverStatus != "" {
			switch rgp.PendingModifiedValues.AutomaticFailoverStatus {
			case awstypes.PendingAutomaticFailoverStatusEnabled:
				d.Set("automatic_failover_enabled", true)
			case awstypes.PendingAutomaticFailoverStatusDisabled:
				d.Set("automatic_failover_enabled", false)
			}
		}

		if rgp.PendingModifiedValues.ClusterMode != "" {
			d.Set("cluster_mode", rgp.PendingModifiedValues.ClusterMode)
		}

		// transit_encryption_enabled and transit_encryption_mode are written up to
		// three times, and this ordering is intentional: first from the live cache
		// cluster values in the Read function, then from the cache cluster's pending
		// values above, and finally from the replication group's pending values here.
		// The replication group-level pending values are authoritative, so they are
		// applied last (last write wins). Do not reorder these writes.
		if rgp.PendingModifiedValues.TransitEncryptionEnabled != nil {
			transitEncryptionEnabled := aws.ToBool(rgp.PendingModifiedValues.TransitEncryptionEnabled)
			d.Set("transit_encryption_enabled", transitEncryptionEnabled)
		}

		if rgp.PendingModifiedValues.TransitEncryptionMode != "" {
			d.Set("transit_encryption_mode", rgp.PendingModifiedValues.TransitEncryptionMode)
		}

		// user_group_ids pending changes are expressed as add/remove deltas against
		// the live UserGroupIds (see UserGroupsUpdateStatus), not as a full target
		// set. Reconstruct the resulting set so state matches configuration while the
		// change is applied during the next maintenance window.
		if ug := rgp.PendingModifiedValues.UserGroups; ug != nil {
			remove := make(map[string]struct{}, len(ug.UserGroupIdsToRemove))
			for _, id := range ug.UserGroupIdsToRemove {
				remove[id] = struct{}{}
			}

			userGroupIDs := make([]string, 0, len(rgp.UserGroupIds)+len(ug.UserGroupIdsToAdd))
			for _, id := range rgp.UserGroupIds {
				if _, ok := remove[id]; !ok {
					userGroupIDs = append(userGroupIDs, id)
				}
			}
			userGroupIDs = append(userGroupIDs, ug.UserGroupIdsToAdd...)

			d.Set("user_group_ids", userGroupIDs)
		}
	}

	return nil
}

func resourceReplicationGroupUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).ElastiCacheClient(ctx)

	if d.HasChangesExcept(names.AttrTags, names.AttrTagsAll) {
		// updateFuncs collects all update operations to be performed so they can be executed
		// in the appropriate order. An update may involve one or more operations, but
		// the order should always be:
		//
		// 1. Shard configuration changes
		// 2. Replica count increases
		// 3. Standard updates
		// 4. Auth token changes
		// 5. Replica count decreases
		var updateFuncs []func() error

		o, n := d.GetChange("num_cache_clusters")
		oldCacheClusterCount, newCacheClusterCount := o.(int), n.(int)

		if d.HasChanges("num_node_groups", "replicas_per_node_group") {
			updateFuncs = append(updateFuncs, func() error {
				return modifyReplicationGroupShardConfiguration(ctx, conn, d)
			})
		} else if d.HasChange("num_cache_clusters") {
			if newCacheClusterCount > oldCacheClusterCount {
				updateFuncs = append(updateFuncs, func() error {
					return increaseReplicationGroupReplicaCount(ctx, conn, d.Id(), newCacheClusterCount, d.Timeout(schema.TimeoutUpdate))
				})
			} // Replica count decreases are deferred until after all other modifications are made.
		}

		requestUpdate := false
		input := elasticache.ModifyReplicationGroupInput{
			ApplyImmediately:   aws.Bool(d.Get(names.AttrApplyImmediately).(bool)),
			ReplicationGroupId: aws.String(d.Id()),
		}

		if d.HasChange(names.AttrAutoMinorVersionUpgrade) {
			if v, ok := d.GetOk(names.AttrAutoMinorVersionUpgrade); ok {
				if v, null, _ := nullable.Bool(v.(string)).ValueBool(); !null {
					input.AutoMinorVersionUpgrade = aws.Bool(v)
					requestUpdate = true
				}
			}
		}

		if d.HasChange("automatic_failover_enabled") {
			if _, isMember := d.GetOk("global_replication_group_id"); !isMember {
				input.AutomaticFailoverEnabled = aws.Bool(d.Get("automatic_failover_enabled").(bool))
				requestUpdate = true
			}
		}

		if d.HasChange(names.AttrDescription) {
			input.ReplicationGroupDescription = aws.String(d.Get(names.AttrDescription).(string))
			requestUpdate = true
		}

		if d.HasChange("cluster_mode") {
			input.ClusterMode = awstypes.ClusterMode(d.Get("cluster_mode").(string))
			requestUpdate = true
		}

		if old, new := d.GetChange(names.AttrEngine); old.(string) != new.(string) && new.(string) == engineValkey {
			if !d.HasChange(names.AttrEngineVersion) {
				return sdkdiag.AppendErrorf(diags, "must explicitly set '%s' attribute for Replication Group (%s) when updating engine to 'valkey'", names.AttrEngineVersion, d.Id())
			}
			input.Engine = aws.String(d.Get(names.AttrEngine).(string))
			requestUpdate = true
		}

		if d.HasChange(names.AttrEngineVersion) {
			input.EngineVersion = aws.String(d.Get(names.AttrEngineVersion).(string))
			if input.Engine == nil {
				// backwards-compatibility; imply redis engine if just given engine version
				if e, ok := d.GetOk(names.AttrEngine); ok {
					input.Engine = aws.String(e.(string))
				} else {
					input.Engine = aws.String(engineRedis)
				}
			}
			if d.HasChange("log_delivery_configuration") {
				_, n := d.GetChange("log_delivery_configuration")
				nSet, ok := n.(*schema.Set)
				if ok && checkIfLogTypeSlowLog(nSet.List()) &&
					checkIfEngineSupportsSlowLog(input.Engine, input.EngineVersion) {
					// log_type slow-log is supported in redis >= 6.0 and valkey >= 7.x .
					// Apply the engine/engine_version change in a separate ModifyReplicationGroup
					// call so that it completes before the subsequent update that adds the
					// slow-log log_delivery_configuration. ApplyImmediately must be true here
					// regardless of the user's apply_immediately setting; otherwise the engine
					// upgrade is deferred to the next maintenance window and the immediately
					// following log_delivery_configuration modification would fail because the
					// running engine still does not support slow-log delivery.
					engineVersionInput := elasticache.ModifyReplicationGroupInput{
						ApplyImmediately:   aws.Bool(true),
						Engine:             input.Engine,
						EngineVersion:      input.EngineVersion,
						ReplicationGroupId: aws.String(d.Id()),
					}
					updateFuncs = append(updateFuncs, func() error {
						_, err := conn.ModifyReplicationGroup(ctx, &engineVersionInput)
						if errs.IsAErrorMessageContains[*awstypes.InvalidParameterCombinationException](err, "No modifications were requested") {
							return nil
						}

						if err != nil {
							return fmt.Errorf("modifying ElastiCache Replication Group (%s) engine version: %w", d.Id(), err)
						}
						return nil
					})
				}
			} else {
				requestUpdate = true
			}
		}

		if d.HasChange("ip_discovery") {
			input.IpDiscovery = awstypes.IpDiscovery(d.Get("ip_discovery").(string))
			requestUpdate = true
		}

		if d.HasChange("log_delivery_configuration") {
			o, n := d.GetChange("log_delivery_configuration")

			input.LogDeliveryConfigurations = []awstypes.LogDeliveryConfigurationRequest{}
			logTypesToSubmit := make(map[awstypes.LogType]bool)

			currentLogDeliveryConfig := n.(*schema.Set).List()
			for _, current := range currentLogDeliveryConfig {
				logDeliveryConfigurationRequest := expandLogDeliveryConfigurationRequests(current.(map[string]any))
				logTypesToSubmit[logDeliveryConfigurationRequest.LogType] = true
				input.LogDeliveryConfigurations = append(input.LogDeliveryConfigurations, logDeliveryConfigurationRequest)
			}

			previousLogDeliveryConfig := o.(*schema.Set).List()
			for _, previous := range previousLogDeliveryConfig {
				logDeliveryConfigurationRequest := expandEmptyLogDeliveryConfigurationRequest(previous.(map[string]any))
				//if something was removed, send an empty request
				if !logTypesToSubmit[logDeliveryConfigurationRequest.LogType] {
					input.LogDeliveryConfigurations = append(input.LogDeliveryConfigurations, logDeliveryConfigurationRequest)
				}
			}

			requestUpdate = true
		}

		if d.HasChange("maintenance_window") {
			input.PreferredMaintenanceWindow = aws.String(d.Get("maintenance_window").(string))
			requestUpdate = true
		}

		if d.HasChange("multi_az_enabled") {
			input.MultiAZEnabled = aws.Bool(d.Get("multi_az_enabled").(bool))
			requestUpdate = true
		}

		if d.HasChange("network_type") {
			input.IpDiscovery = awstypes.IpDiscovery(d.Get("network_type").(string))
			requestUpdate = true
		}

		if d.HasChange("node_type") {
			input.CacheNodeType = aws.String(d.Get("node_type").(string))
			requestUpdate = true
		}

		if d.HasChange("notification_topic_arn") {
			input.NotificationTopicArn = aws.String(d.Get("notification_topic_arn").(string))
			requestUpdate = true
		}

		if d.HasChange(names.AttrParameterGroupName) {
			input.CacheParameterGroupName = aws.String(d.Get(names.AttrParameterGroupName).(string))
			requestUpdate = true
		}

		if d.HasChange(names.AttrSecurityGroupIDs) {
			if v, ok := d.GetOk(names.AttrSecurityGroupIDs); ok && v.(*schema.Set).Len() > 0 {
				input.SecurityGroupIds = flex.ExpandStringValueSet(v.(*schema.Set))
				requestUpdate = true
			}
		}

		if d.HasChange("security_group_names") {
			if v, ok := d.GetOk("security_group_names"); ok && v.(*schema.Set).Len() > 0 {
				input.CacheSecurityGroupNames = flex.ExpandStringValueSet(v.(*schema.Set))
				requestUpdate = true
			}
		}

		if d.HasChange("snapshot_retention_limit") {
			// When transitioning from disabled (0) to enabled, SnapshottingClusterId
			// must identify the primary cluster. The primary is not always "-001"
			// (e.g., after a manual failover), so detect it dynamically.
			o, _ := d.GetChange("snapshot_retention_limit")
			if o.(int) == 0 {
				rg, err := findReplicationGroupByID(ctx, conn, d.Id())
				if err != nil {
					return sdkdiag.AppendErrorf(diags, "reading ElastiCache Replication Group (%s): %s", d.Id(), err)
				}

				// SnapshottingClusterId is not valid for cluster-mode-enabled
				// replication groups. ElastiCache snapshots each shard's primary
				// automatically, so the parameter must be omitted in that case.
				if !aws.ToBool(rg.ClusterEnabled) && len(rg.NodeGroups) > 0 {
					for _, m := range rg.NodeGroups[0].NodeGroupMembers {
						if aws.ToString(m.CurrentRole) == "primary" {
							input.SnapshottingClusterId = aws.String(aws.ToString(m.CacheClusterId))
							break
						}
					}
				}
			}
			input.SnapshotRetentionLimit = aws.Int32(int32(d.Get("snapshot_retention_limit").(int)))
			requestUpdate = true
		}

		if d.HasChange("snapshot_window") {
			input.SnapshotWindow = aws.String(d.Get("snapshot_window").(string))
			requestUpdate = true
		}

		if d.HasChange("transit_encryption_enabled") {
			input.TransitEncryptionEnabled = aws.Bool(d.Get("transit_encryption_enabled").(bool))
			requestUpdate = true
		}

		if d.HasChange("transit_encryption_mode") {
			input.TransitEncryptionMode = awstypes.TransitEncryptionMode(d.Get("transit_encryption_mode").(string))
			requestUpdate = true
		}

		if d.HasChange("user_group_ids") {
			o, n := d.GetChange("user_group_ids")
			ns, os := n.(*schema.Set), o.(*schema.Set)
			add, del := ns.Difference(os), os.Difference(ns)

			if add.Len() > 0 {
				if d.HasChanges("auth_token", "auth_token_wo_version", "auth_token_update_strategy") && awstypes.AuthTokenUpdateStrategyType(d.Get("auth_token_update_strategy").(string)) == awstypes.AuthTokenUpdateStrategyTypeDelete {
					// Transitioning to RBAC.
					input.AuthTokenUpdateStrategy = awstypes.AuthTokenUpdateStrategyType(d.Get("auth_token_update_strategy").(string))
				}
				input.UserGroupIdsToAdd = flex.ExpandStringValueSet(add)
				requestUpdate = true
			}

			if del.Len() > 0 {
				input.UserGroupIdsToRemove = flex.ExpandStringValueSet(del)
				requestUpdate = true
			}
		}

		if requestUpdate {
			updateFuncs = append(updateFuncs, func() error {
				_, err := conn.ModifyReplicationGroup(ctx, &input)
				// modifying to match out of band operations may result in this error
				if errs.IsAErrorMessageContains[*awstypes.InvalidParameterCombinationException](err, "No modifications were requested") {
					return nil
				}

				if err != nil {
					return fmt.Errorf("modifying ElastiCache Replication Group (%s): %w", d.Id(), err)
				}
				return nil
			})
		}

		if d.HasChanges("auth_token", "auth_token_wo_version", "auth_token_update_strategy") {
			// AuthTokenUpdateStrategyTypeDelete only supported while transitioning to RBAC.
			if awstypes.AuthTokenUpdateStrategyType(d.Get("auth_token_update_strategy").(string)) != awstypes.AuthTokenUpdateStrategyTypeDelete {
				authToken := d.Get("auth_token").(string)

				// When the write-only token version changes, source the new token
				// from the write-only argument in configuration.
				if d.HasChange("auth_token_wo_version") {
					authTokenWO, di := flex.GetWriteOnlyStringValue(d, cty.GetAttrPath("auth_token_wo"))
					diags = append(diags, di...)
					if diags.HasError() {
						return diags
					}
					if authTokenWO != "" {
						authToken = authTokenWO
					}
				}

				authInput := elasticache.ModifyReplicationGroupInput{
					ApplyImmediately:        aws.Bool(true),
					AuthToken:               aws.String(authToken),
					AuthTokenUpdateStrategy: awstypes.AuthTokenUpdateStrategyType(d.Get("auth_token_update_strategy").(string)),
					ReplicationGroupId:      aws.String(d.Id()),
				}

				updateFuncs = append(updateFuncs, func() error {
					_, err := conn.ModifyReplicationGroup(ctx, &authInput)
					// modifying to match out of band operations may result in this error
					if errs.IsAErrorMessageContains[*awstypes.InvalidParameterCombinationException](err, "No modifications were requested") {
						return nil
					}

					if err != nil {
						return fmt.Errorf("modifying ElastiCache Replication Group (%s) authentication: %w", d.Id(), err)
					}
					return nil
				})
			}
		}

		if d.HasChange("num_cache_clusters") {
			if newCacheClusterCount < oldCacheClusterCount {
				updateFuncs = append(updateFuncs, func() error {
					return decreaseReplicationGroupReplicaCount(ctx, conn, d.Id(), newCacheClusterCount, d.Timeout(schema.TimeoutUpdate))
				})
			}
		}

		// The service rejects a durability change combined with any other
		// modification, so it runs last, on its own.
		if d.HasChange("durability") {
			updateFuncs = append(updateFuncs, func() error {
				return modifyReplicationGroupDurability(ctx, conn, d.Id(), awstypes.Durability(d.Get("durability").(string)), d.Timeout(schema.TimeoutUpdate))
			})
		}

		const delay = 0 * time.Second
		for _, fn := range updateFuncs {
			// tagging may cause this resource to not yet be available, so wrap each update operation
			// in a waiter
			if _, err := waitReplicationGroupAvailable(ctx, conn, d.Id(), d.Timeout(schema.TimeoutUpdate), delay); err != nil {
				return sdkdiag.AppendErrorf(diags, "waiting for ElastiCache Replication Group (%s) to become available: %s", d.Id(), err)
			}

			if err := fn(); err != nil {
				return sdkdiag.AppendFromErr(diags, err)
			}

			if _, err := waitReplicationGroupAvailable(ctx, conn, d.Id(), d.Timeout(schema.TimeoutUpdate), delay); err != nil {
				return sdkdiag.AppendErrorf(diags, "waiting for ElastiCache Replication Group (%s) update: %s", d.Id(), err)
			}
		}
	}

	return append(diags, resourceReplicationGroupRead(ctx, d, meta)...)
}

func resourceReplicationGroupDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).ElastiCacheClient(ctx)

	v, hasGlobalReplicationGroupID := d.GetOk("global_replication_group_id")
	if hasGlobalReplicationGroupID {
		if err := disassociateReplicationGroup(ctx, conn, v.(string), d.Id(), meta.(*conns.AWSClient).Region(ctx), d.Timeout(schema.TimeoutDelete)); err != nil {
			return sdkdiag.AppendFromErr(diags, err)
		}
	}

	input := &elasticache.DeleteReplicationGroupInput{
		ReplicationGroupId: aws.String(d.Id()),
	}

	if v, ok := d.GetOk(names.AttrFinalSnapshotIdentifier); ok {
		input.FinalSnapshotIdentifier = aws.String(v.(string))
	}

	// Cache Cluster is creating/deleting or Replication Group is snapshotting
	// InvalidReplicationGroupState: Cache cluster tf-acc-test-uqhe-003 is not in a valid state to be deleted
	const (
		timeout = 10 * time.Minute // 10 minutes should give any creating/deleting cache clusters or snapshots time to complete.
	)
	log.Printf("[INFO] Deleting ElastiCache Replication Group: %s", d.Id())
	_, err := tfresource.RetryWhenIsA[any, *awstypes.InvalidReplicationGroupStateFault](ctx, timeout, func(ctx context.Context) (any, error) {
		return conn.DeleteReplicationGroup(ctx, input)
	})

	switch {
	case errs.IsA[*awstypes.ReplicationGroupNotFoundFault](err):
	case err != nil:
		return sdkdiag.AppendErrorf(diags, "deleting ElastiCache Replication Group (%s): %s", d.Id(), err)
	default:
		if _, err := waitReplicationGroupDeleted(ctx, conn, d.Id(), d.Timeout(schema.TimeoutDelete)); err != nil {
			return sdkdiag.AppendErrorf(diags, "waiting for ElastiCache Replication Group (%s) delete: %s", d.Id(), err)
		}
	}

	if hasGlobalReplicationGroupID {
		if paramGroupName := d.Get(names.AttrParameterGroupName).(string); paramGroupName != "" {
			if err := deleteParameterGroup(ctx, conn, paramGroupName); err != nil {
				return sdkdiag.AppendFromErr(diags, err)
			}
		}
	}

	return diags
}

func disassociateReplicationGroup(ctx context.Context, conn *elasticache.Client, globalReplicationGroupID, replicationGroupID, region string, timeout time.Duration) error {
	input := &elasticache.DisassociateGlobalReplicationGroupInput{
		GlobalReplicationGroupId: aws.String(globalReplicationGroupID),
		ReplicationGroupId:       aws.String(replicationGroupID),
		ReplicationGroupRegion:   aws.String(region),
	}

	_, err := tfresource.RetryWhenIsA[any, *awstypes.InvalidGlobalReplicationGroupStateFault](ctx, timeout, func(ctx context.Context) (any, error) {
		return conn.DisassociateGlobalReplicationGroup(ctx, input)
	})

	if errs.IsA[*awstypes.GlobalReplicationGroupNotFoundFault](err) {
		return nil
	}

	if errs.IsAErrorMessageContains[*awstypes.InvalidParameterValueException](err, "is not associated with Global Replication Group") {
		return nil
	}

	if err != nil {
		return fmt.Errorf("disassociating ElastiCache Replication Group (%s) from Global Replication Group (%s): %w", replicationGroupID, globalReplicationGroupID, err)
	}

	if _, err := waitGlobalReplicationGroupMemberDetached(ctx, conn, globalReplicationGroupID, replicationGroupID, region, timeout); err != nil {
		return fmt.Errorf("waiting for ElastiCache Replication Group (%s) detach: %w", replicationGroupID, err)
	}

	return nil
}

func modifyReplicationGroupShardConfiguration(ctx context.Context, conn *elasticache.Client, d *schema.ResourceData) error {
	if d.HasChange("num_node_groups") {
		if err := modifyReplicationGroupShardConfigurationNumNodeGroups(ctx, conn, d, "num_node_groups"); err != nil {
			return err
		}
	}

	if d.HasChange("replicas_per_node_group") {
		if err := modifyReplicationGroupShardConfigurationReplicasPerNodeGroup(ctx, conn, d, "replicas_per_node_group"); err != nil {
			return err
		}
	}

	return nil
}

func modifyReplicationGroupShardConfigurationNumNodeGroups(ctx context.Context, conn *elasticache.Client, d *schema.ResourceData, argument string) error {
	o, n := d.GetChange(argument)
	oldNodeGroupCount, newNodeGroupCount := o.(int), n.(int)

	input := &elasticache.ModifyReplicationGroupShardConfigurationInput{
		ApplyImmediately:   aws.Bool(true),
		NodeGroupCount:     aws.Int32(int32(newNodeGroupCount)),
		ReplicationGroupId: aws.String(d.Id()),
	}

	if oldNodeGroupCount > newNodeGroupCount {
		// Scaling down scenario.

		nodeGroupIDs := []string{}
		rg, err := findReplicationGroupByID(ctx, conn, d.Id())

		if err != nil {
			return fmt.Errorf("modifying ElastiCache Replication Group (%s) shard configuration: %w", d.Id(), err)
		}

		for _, ng := range rg.NodeGroups {
			if ng.NodeGroupId != nil {
				nodeGroupIDs = append(nodeGroupIDs, *ng.NodeGroupId)
			}
		}
		lengthOfNodeGroupIDs := len(nodeGroupIDs)

		if lengthOfNodeGroupIDs > newNodeGroupCount {
			slices.Sort(nodeGroupIDs)

			nodeGroupsToRemove := []string{}

			for i := lengthOfNodeGroupIDs; i > newNodeGroupCount; i-- {
				nodeGroupsToRemove = append(nodeGroupsToRemove, nodeGroupIDs[i-1])
			}

			input.NodeGroupsToRemove = nodeGroupsToRemove
		}
	}

	if _, err := conn.ModifyReplicationGroupShardConfiguration(ctx, input); err != nil {
		return fmt.Errorf("modifying ElastiCache Replication Group (%s) shard configuration: %w", d.Id(), err)
	}

	const (
		delay = 30 * time.Second
	)
	if _, err := waitReplicationGroupAvailable(ctx, conn, d.Id(), d.Timeout(schema.TimeoutUpdate), delay); err != nil {
		return fmt.Errorf("waiting for ElastiCache Replication Group (%s) update: %w", d.Id(), err)
	}

	return nil
}

func modifyReplicationGroupShardConfigurationReplicasPerNodeGroup(ctx context.Context, conn *elasticache.Client, d *schema.ResourceData, argument string) error {
	o, n := d.GetChange(argument)
	oldReplicaCount, newReplicaCount := o.(int), n.(int)

	if newReplicaCount > oldReplicaCount {
		input := &elasticache.IncreaseReplicaCountInput{
			ApplyImmediately:   aws.Bool(true),
			NewReplicaCount:    aws.Int32(int32(newReplicaCount)),
			ReplicationGroupId: aws.String(d.Id()),
		}

		_, err := conn.IncreaseReplicaCount(ctx, input)

		if err != nil {
			return fmt.Errorf("increasing ElastiCache Replication Group (%s) replica count (%d): %w", d.Id(), newReplicaCount, err)
		}

		const (
			delay = 30 * time.Second
		)
		if _, err := waitReplicationGroupAvailable(ctx, conn, d.Id(), d.Timeout(schema.TimeoutUpdate), delay); err != nil {
			return fmt.Errorf("waiting for ElastiCache Replication Group (%s) update: %w", d.Id(), err)
		}
	} else if newReplicaCount < oldReplicaCount {
		input := &elasticache.DecreaseReplicaCountInput{
			ApplyImmediately:   aws.Bool(true),
			NewReplicaCount:    aws.Int32(int32(newReplicaCount)),
			ReplicationGroupId: aws.String(d.Id()),
		}

		_, err := conn.DecreaseReplicaCount(ctx, input)

		if err != nil {
			return fmt.Errorf("decreasing ElastiCache Replication Group (%s) replica count (%d): %w", d.Id(), newReplicaCount, err)
		}

		const (
			delay = 30 * time.Second
		)
		if _, err := waitReplicationGroupAvailable(ctx, conn, d.Id(), d.Timeout(schema.TimeoutUpdate), delay); err != nil {
			return fmt.Errorf("waiting for ElastiCache Replication Group (%s) update: %w", d.Id(), err)
		}
	}

	return nil
}

func increaseReplicationGroupReplicaCount(ctx context.Context, conn *elasticache.Client, replicationGroupID string, newReplicaCount int, timeout time.Duration) error {
	input := &elasticache.IncreaseReplicaCountInput{
		ApplyImmediately:   aws.Bool(true),
		NewReplicaCount:    aws.Int32(int32(newReplicaCount - 1)),
		ReplicationGroupId: aws.String(replicationGroupID),
	}

	_, err := conn.IncreaseReplicaCount(ctx, input)

	if err != nil {
		return fmt.Errorf("increasing ElastiCache Replication Group (%s) replica count (%d): %w", replicationGroupID, newReplicaCount-1, err)
	}

	if _, err := waitReplicationGroupMemberClustersAvailable(ctx, conn, replicationGroupID, timeout); err != nil {
		return fmt.Errorf("waiting for ElastiCache Replication Group (%s) member cluster update: %w", replicationGroupID, err)
	}

	return nil
}

func decreaseReplicationGroupReplicaCount(ctx context.Context, conn *elasticache.Client, replicationGroupID string, newReplicaCount int, timeout time.Duration) error {
	input := &elasticache.DecreaseReplicaCountInput{
		ApplyImmediately:   aws.Bool(true),
		NewReplicaCount:    aws.Int32(int32(newReplicaCount - 1)),
		ReplicationGroupId: aws.String(replicationGroupID),
	}

	_, err := conn.DecreaseReplicaCount(ctx, input)

	if err != nil {
		return fmt.Errorf("decreasing ElastiCache Replication Group (%s) replica count (%d): %w", replicationGroupID, newReplicaCount-1, err)
	}

	if _, err := waitReplicationGroupMemberClustersAvailable(ctx, conn, replicationGroupID, timeout); err != nil {
		return fmt.Errorf("waiting for ElastiCache Replication Group (%s) member cluster update: %w", replicationGroupID, err)
	}

	return nil
}

func modifyReplicationGroupDurability(ctx context.Context, conn *elasticache.Client, replicationGroupID string, durability awstypes.Durability, timeout time.Duration) error {
	input := &elasticache.ModifyReplicationGroupInput{
		// A deferred async<->sync change is not visible in any response field, so the waiter could not tell it was queued.
		ApplyImmediately:   aws.Bool(true),
		Durability:         durability,
		ReplicationGroupId: aws.String(replicationGroupID),
	}

	if _, err := conn.ModifyReplicationGroup(ctx, input); err != nil {
		return fmt.Errorf("modifying ElastiCache Replication Group (%s) durability (%s): %w", replicationGroupID, durability, err)
	}

	if _, err := waitReplicationGroupDurabilityUpdated(ctx, conn, replicationGroupID, durability, timeout); err != nil {
		return fmt.Errorf("waiting for ElastiCache Replication Group (%s) durability (%s): %w", replicationGroupID, durability, err)
	}

	return nil
}

func findReplicationGroupByID(ctx context.Context, conn *elasticache.Client, id string) (*awstypes.ReplicationGroup, error) {
	input := &elasticache.DescribeReplicationGroupsInput{
		ReplicationGroupId: aws.String(id),
	}

	return findReplicationGroup(ctx, conn, input, tfslices.PredicateTrue[*awstypes.ReplicationGroup]())
}

func findReplicationGroup(ctx context.Context, conn *elasticache.Client, input *elasticache.DescribeReplicationGroupsInput, filter tfslices.Predicate[*awstypes.ReplicationGroup]) (*awstypes.ReplicationGroup, error) {
	output, err := findReplicationGroups(ctx, conn, input, filter)

	if err != nil {
		return nil, err
	}

	return tfresource.AssertSingleValueResult(output)
}

func findReplicationGroups(ctx context.Context, conn *elasticache.Client, input *elasticache.DescribeReplicationGroupsInput, filter tfslices.Predicate[*awstypes.ReplicationGroup]) ([]awstypes.ReplicationGroup, error) {
	var output []awstypes.ReplicationGroup

	pages := elasticache.NewDescribeReplicationGroupsPaginator(conn, input)

	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)

		if errs.IsA[*awstypes.ReplicationGroupNotFoundFault](err) {
			return nil, &retry.NotFoundError{
				LastError: err,
			}
		}

		if err != nil {
			return nil, err
		}

		for _, v := range page.ReplicationGroups {
			if filter(&v) {
				output = append(output, v)
			}
		}
	}

	return output, nil
}

func statusReplicationGroup(conn *elasticache.Client, replicationGroupID string) retry.StateRefreshFunc {
	return func(ctx context.Context) (any, string, error) {
		output, err := findReplicationGroupByID(ctx, conn, replicationGroupID)

		if retry.NotFound(err) {
			return nil, "", nil
		}

		if err != nil {
			return nil, "", err
		}

		return output, aws.ToString(output.Status), nil
	}
}

const (
	replicationGroupStatusAvailable    = "available"
	replicationGroupStatusCreateFailed = "create-failed"
	replicationGroupStatusCreating     = "creating"
	replicationGroupStatusDeleting     = "deleting"
	replicationGroupStatusModifying    = "modifying"
	replicationGroupStatusSnapshotting = "snapshotting"
)

func waitReplicationGroupAvailable(ctx context.Context, conn *elasticache.Client, replicationGroupID string, timeout time.Duration, delay time.Duration) (*awstypes.ReplicationGroup, error) {
	stateConf := &retry.StateChangeConf{
		Pending: []string{
			replicationGroupStatusCreating,
			replicationGroupStatusModifying,
			replicationGroupStatusSnapshotting,
		},
		Target:     []string{replicationGroupStatusAvailable},
		Refresh:    statusReplicationGroup(conn, replicationGroupID),
		Timeout:    timeout,
		MinTimeout: 10 * time.Second,
		Delay:      delay,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)

	if output, ok := outputRaw.(*awstypes.ReplicationGroup); ok {
		return output, err
	}

	return nil, err
}

// replicationGroupStatusDurabilityPending is not an ElastiCache status. The
// durability waiter reports it for an available group whose effective mode
// does not match the request yet.
const replicationGroupStatusDurabilityPending = "durability-pending"

// replicationGroupDurabilityStatus requires both an available group and the
// requested effective mode. During a switch on, the mode changes minutes before
// the group is available again. After an immediate async<->sync change, the
// group can report available with the old mode before it converges. A completed
// switch off omits EffectiveDurability.
func replicationGroupDurabilityStatus(rg *awstypes.ReplicationGroup, target awstypes.Durability) string {
	status := aws.ToString(rg.Status)
	if status != replicationGroupStatusAvailable {
		return status
	}

	effective := rg.EffectiveDurability
	switch target {
	case awstypes.DurabilityAsync, awstypes.DurabilitySync:
		if string(effective) == string(target) {
			return status
		}
	default:
		// Covers `disabled` and `default`, which resolves to off on Valkey 9.0. Returning on `available` alone instead would report the old mode when a switch has not started yet.
		if effective == "" || effective == awstypes.EffectiveDurabilityDisabled {
			return status
		}
	}

	return replicationGroupStatusDurabilityPending
}

func waitReplicationGroupDurabilityUpdated(ctx context.Context, conn *elasticache.Client, replicationGroupID string, target awstypes.Durability, timeout time.Duration) (*awstypes.ReplicationGroup, error) {
	var last *awstypes.ReplicationGroup
	stateConf := &retry.StateChangeConf{
		Pending: []string{
			replicationGroupStatusCreating,
			replicationGroupStatusDurabilityPending,
			replicationGroupStatusModifying,
			replicationGroupStatusSnapshotting,
		},
		Target: []string{replicationGroupStatusAvailable},
		Refresh: func(ctx context.Context) (any, string, error) {
			output, err := findReplicationGroupByID(ctx, conn, replicationGroupID)

			if retry.NotFound(err) {
				return nil, "", nil
			}

			if err != nil {
				return nil, "", err
			}

			last = output
			return output, replicationGroupDurabilityStatus(output, target), nil
		},
		Timeout:    timeout,
		MinTimeout: 10 * time.Second,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)

	if err != nil && last != nil {
		// The final refresh usually fails with the wait deadline, which fills the
		// timeout error's LastError, so the state is added by wrapping instead.
		err = fmt.Errorf("%w (status: %s, durability: %s, effective durability: %s%s)",
			err, aws.ToString(last.Status), last.Durability, last.EffectiveDurability, recentReplicationGroupEvents(ctx, conn, replicationGroupID))
	}

	if output, ok := outputRaw.(*awstypes.ReplicationGroup); ok {
		return output, err
	}

	return nil, err
}

// recentReplicationGroupEvents returns the latest event messages as error context.
// It is best effort: a failure to read events returns an empty string.
func recentReplicationGroupEvents(ctx context.Context, conn *elasticache.Client, replicationGroupID string) string {
	const maxEvents = 3
	input := elasticache.DescribeEventsInput{
		Duration:         aws.Int32(60),
		SourceIdentifier: aws.String(replicationGroupID),
		SourceType:       awstypes.SourceTypeReplicationGroup,
	}

	output, err := conn.DescribeEvents(ctx, &input)
	if err != nil || len(output.Events) == 0 {
		return ""
	}

	// DescribeEvents documents no ordering, so sort newest first rather than assuming it.
	events := slices.Clone(output.Events)
	slices.SortFunc(events, func(a, b awstypes.Event) int {
		return aws.ToTime(b.Date).Compare(aws.ToTime(a.Date))
	})

	var messages []string
	for _, v := range events[:min(len(events), maxEvents)] {
		messages = append(messages, aws.ToString(v.Message))
	}

	return ", recent events: " + strings.Join(messages, "; ")
}

func waitReplicationGroupDeleted(ctx context.Context, conn *elasticache.Client, replicationGroupID string, timeout time.Duration) (*awstypes.ReplicationGroup, error) {
	stateConf := &retry.StateChangeConf{
		Pending: []string{
			replicationGroupStatusCreating,
			replicationGroupStatusAvailable,
			replicationGroupStatusDeleting,
		},
		Target:     []string{},
		Refresh:    statusReplicationGroup(conn, replicationGroupID),
		Timeout:    timeout,
		MinTimeout: 10 * time.Second,
		Delay:      30 * time.Second,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)

	if output, ok := outputRaw.(*awstypes.ReplicationGroup); ok {
		return output, err
	}

	return nil, err
}

func findReplicationGroupMemberClustersByID(ctx context.Context, conn *elasticache.Client, id string) ([]awstypes.CacheCluster, error) {
	rg, err := findReplicationGroupByID(ctx, conn, id)

	if err != nil {
		return nil, err
	}
	ids := rg.MemberClusters
	clusters, err := findCacheClusters(ctx, conn, &elasticache.DescribeCacheClustersInput{}, func(v *awstypes.CacheCluster) bool {
		return slices.Contains(ids, aws.ToString(v.CacheClusterId))
	})

	if err != nil {
		return nil, err
	}

	if len(clusters) == 0 {
		return nil, tfresource.NewEmptyResultError()
	}

	return clusters, nil
}

// statusReplicationGroupMemberClusters fetches the Replication Group's Member Clusters and either "available" or the first non-"available" status.
// NOTE: This function assumes that the intended end-state is to have all member clusters in "available" status.
func statusReplicationGroupMemberClusters(conn *elasticache.Client, replicationGroupID string) retry.StateRefreshFunc {
	return func(ctx context.Context) (any, string, error) {
		output, err := findReplicationGroupMemberClustersByID(ctx, conn, replicationGroupID)

		if retry.NotFound(err) {
			return nil, "", nil
		}

		if err != nil {
			return nil, "", err
		}

		status := cacheClusterStatusAvailable
		for _, v := range output {
			if clusterStatus := aws.ToString(v.CacheClusterStatus); clusterStatus != cacheClusterStatusAvailable {
				status = clusterStatus
				break
			}
		}

		return output, status, nil
	}
}

func waitReplicationGroupMemberClustersAvailable(ctx context.Context, conn *elasticache.Client, replicationGroupID string, timeout time.Duration) ([]*awstypes.CacheCluster, error) { //nolint:unparam
	stateConf := &retry.StateChangeConf{
		Pending: []string{
			cacheClusterStatusCreating,
			cacheClusterStatusDeleting,
			cacheClusterStatusModifying,
			cacheClusterStatusSnapshotting,
		},
		Target:     []string{cacheClusterStatusAvailable},
		Refresh:    statusReplicationGroupMemberClusters(conn, replicationGroupID),
		Timeout:    timeout,
		MinTimeout: 10 * time.Second,
		Delay:      30 * time.Second,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)

	if output, ok := outputRaw.([]*awstypes.CacheCluster); ok {
		return output, err
	}

	return nil, err
}

var validateReplicationGroupID schema.SchemaValidateFunc = validation.All(
	validation.StringLenBetween(1, 40),
	lazyvalidation.StringMatch(`^[0-9A-Za-z-]+$`, "must contain only alphanumeric characters and hyphens"),
	lazyvalidation.StringMatch(`^[A-Za-z]`, "must begin with a letter"),
	lazyvalidation.StringDoesNotMatch(`--`, "cannot contain two consecutive hyphens"),
	lazyvalidation.StringDoesNotMatch(`-$`, "cannot end with a hyphen"),
)

// replicationGroupValidateMultiAZAutomaticFailover validates that `automatic_failover_enabled` is set when `multi_az_enabled` is true
func replicationGroupValidateMultiAZAutomaticFailover(_ context.Context, diff *schema.ResourceDiff, v any) error {
	if v := diff.Get("multi_az_enabled").(bool); !v {
		return nil
	}
	if v := diff.Get("automatic_failover_enabled").(bool); !v {
		return errors.New(`automatic_failover_enabled must be true if multi_az_enabled is true`)
	}
	return nil
}

// replicationGroupValidateAutomaticFailoverNumCacheClusters validates that `automatic_failover_enabled` is set when `multi_az_enabled` is true
func replicationGroupValidateAutomaticFailoverNumCacheClusters(_ context.Context, diff *schema.ResourceDiff, v any) error {
	if v := diff.Get("automatic_failover_enabled").(bool); !v {
		return nil
	}
	raw := diff.GetRawConfig().GetAttr("num_cache_clusters")
	if !raw.IsKnown() || raw.IsNull() {
		return nil
	}
	if raw.GreaterThanOrEqualTo(cty.NumberIntVal(failoverMinNumCacheClusters)).True() {
		return nil
	}
	return errors.New(`"num_cache_clusters": must be at least 2 if automatic_failover_enabled is true`)
}

// replicationGroupValidateDurabilityAtRestEncryption rejects a durable mode with
// at-rest encryption explicitly disabled. Turning durability on enables at-rest
// encryption, and at_rest_encryption_enabled forces replacement, so the next plan
// would destroy the replication group. Skipped for an unrelated plan of an existing
// group, where tightening validation would make an applied configuration unplannable.
func replicationGroupValidateDurabilityAtRestEncryption(_ context.Context, diff *schema.ResourceDiff, _ any) error {
	if diff.Id() != "" && !diff.HasChange("durability") {
		return nil
	}

	switch awstypes.Durability(diff.Get("durability").(string)) {
	case awstypes.DurabilityAsync, awstypes.DurabilitySync:
	default:
		return nil
	}

	raw := diff.GetRawConfig().GetAttr("at_rest_encryption_enabled")
	if !raw.IsKnown() || raw.IsNull() {
		return nil
	}
	v, null, err := nullable.Bool(raw.AsString()).ValueBool()
	if err != nil {
		return err
	}
	if null || v {
		return nil
	}

	return errors.New(`"at_rest_encryption_enabled" must not be false when "durability" is "async" or "sync"`)
}

// durabilityCollidesWithDeferredChange reports whether a durability change shares an
// apply with a modification ElastiCache defers to the maintenance window. The
// ModifyReplicationGroup reference documents CacheParameterGroupName as applied only
// when ApplyImmediately is true, and the flag as deferring node changes otherwise.
func durabilityCollidesWithDeferredChange(d sdkv2.ResourceDiffer) bool {
	return d.HasChange("durability") &&
		!d.Get(names.AttrApplyImmediately).(bool) &&
		d.HasChanges(names.AttrEngine, names.AttrEngineVersion, "node_type", names.AttrParameterGroupName)
}

// replicationGroupValidateDurabilityDeferredChange fails at plan time rather than
// letting Update submit every other change and then fail on the durability call.
func replicationGroupValidateDurabilityDeferredChange(_ context.Context, diff *schema.ResourceDiff, _ any) error {
	if diff.Id() == "" || !durabilityCollidesWithDeferredChange(diff) {
		return nil
	}

	return errors.New(`"durability" cannot change in the same apply as a deferred "engine", "engine_version", "node_type" or "parameter_group_name" change; set "apply_immediately" to true, or apply the changes separately`)
}

// replicationGroupValidateDurabilityTransitEncryption rejects a durability change on
// a replication group without in-transit encryption. AWS allows creating a durable
// group without TLS but requires TLS to change the mode afterwards.
func replicationGroupValidateDurabilityTransitEncryption(_ context.Context, diff *schema.ResourceDiff, _ any) error {
	if diff.Id() == "" || !diff.HasChange("durability") {
		return nil
	}

	// Computed, so this reads the planned value and covers enabling TLS in the same apply.
	if diff.Get("transit_encryption_enabled").(bool) {
		return nil
	}

	return errors.New(`"transit_encryption_enabled" must be true to change "durability" on an existing replication group`)
}

// suppressDurabilityDefaultAlias treats a configured `default` as equal to an
// observed `disabled`, which is what `default` currently resolves to.
func suppressDurabilityDefaultAlias(_, old, new string, _ *schema.ResourceData) bool {
	return old == string(awstypes.DurabilityDisabled) && new == string(awstypes.DurabilityDefault)
}

// flattenReplicationGroupDurability maps each absent field to `disabled`:
// after durability is switched off, the response omits both fields.
func flattenReplicationGroupDurability(rg *awstypes.ReplicationGroup) (string, string) {
	durability, effectiveDurability := string(rg.Durability), string(rg.EffectiveDurability)
	if durability == "" {
		durability = string(awstypes.DurabilityDisabled)
	}
	if effectiveDurability == "" {
		effectiveDurability = string(awstypes.EffectiveDurabilityDisabled)
	}

	return durability, effectiveDurability
}

func authTokenUpdateStrategyValidate(_ context.Context, diff *schema.ResourceDiff, _ any) error {
	strategy, strategyOk := diff.GetOk("auth_token_update_strategy")
	// Use GetRawConfig to check if auth_token or auth_token_wo is configured, even if unknown at plan time
	rawConfig := diff.GetRawConfig()
	tokenConfigured := !rawConfig.GetAttr("auth_token").IsNull() || !rawConfig.GetAttr("auth_token_wo").IsNull()

	if strategyOk && awstypes.AuthTokenUpdateStrategyType(strategy.(string)) == awstypes.AuthTokenUpdateStrategyTypeDelete {
		if tokenConfigured {
			return errors.New(`"auth_token"/"auth_token_wo" must not be specified when "auth_token_update_strategy" is "DELETE"`)
		}
		return nil
	}
	if strategyOk && !tokenConfigured {
		return errors.New(`"auth_token_update_strategy": "auth_token" or "auth_token_wo" must be specified`)
	}

	return nil
}

func suppressDiffIfBelongsToGlobalReplicationGroup(_ context.Context, diff *schema.ResourceDiff, v any) error {
	val, ok := diff.GetOk("global_replication_group_id")
	belongs := ok && val.(string) != ""

	if belongs {
		for _, attr := range []string{names.AttrEngine, names.AttrEngineVersion, names.AttrParameterGroupName} {
			if diff.HasChange(attr) {
				old, _ := diff.GetChange(attr)
				if err := diff.SetNew(attr, old); err != nil {
					return fmt.Errorf("unable to set %q: %w", attr, err)
				}
			}
		}
	}
	return nil
}

func checkIfEngineSupportsSlowLog(engine, engineVersion *string) bool {
	versionStr := aws.ToString(engineVersion)
	major, _, _ := strings.Cut(versionStr, ".")
	majorVersion, err := strconv.Atoi(major)
	if err != nil {
		return false
	}
	return (majorVersion >= 6 && aws.ToString(engine) == engineRedis) ||
		(majorVersion >= 7 && aws.ToString(engine) == engineValkey)
}

func checkIfLogTypeSlowLog(currentLogDeliveryConfig []any) bool {
	logTypeSlowLogExists := false

	for _, current := range currentLogDeliveryConfig {
		logDeliveryConfigurationRequest := expandLogDeliveryConfigurationRequests(current.(map[string]any))
		if logDeliveryConfigurationRequest.LogType == awstypes.LogTypeSlowLog {
			logTypeSlowLogExists = true
			break
		}
	}
	return logTypeSlowLogExists
}

func expandNodeGroupConfigurations(tfList []any) []awstypes.NodeGroupConfiguration {
	var apiObjects []awstypes.NodeGroupConfiguration

	for _, tfMapRaw := range tfList {
		tfMap := tfMapRaw.(map[string]any)
		apiObject := awstypes.NodeGroupConfiguration{}

		if v, ok := tfMap["node_group_id"].(string); ok && v != "" {
			apiObject.NodeGroupId = aws.String(v)
		}
		if v, ok := tfMap["primary_availability_zone"].(string); ok && v != "" {
			apiObject.PrimaryAvailabilityZone = aws.String(v)
		}
		if v, ok := tfMap["primary_outpost_arn"].(string); ok && v != "" {
			apiObject.PrimaryOutpostArn = aws.String(v)
		}
		if v, ok := tfMap["replica_availability_zones"].([]any); ok && len(v) > 0 {
			apiObject.ReplicaAvailabilityZones = flex.ExpandStringValueList(v)
		}
		if v, ok := tfMap["replica_outpost_arns"].([]any); ok && len(v) > 0 {
			apiObject.ReplicaOutpostArns = flex.ExpandStringValueList(v)
		}
		if v, ok := tfMap["replica_count"].(int); ok {
			apiObject.ReplicaCount = aws.Int32(int32(v))
		}
		if v, ok := tfMap["slots"].(string); ok && v != "" {
			apiObject.Slots = aws.String(v)
		}

		apiObjects = append(apiObjects, apiObject)
	}

	return apiObjects
}

func flattenNodeGroupConfigurations(apiObjects []awstypes.NodeGroup) []any {
	var tfList []any

	for _, apiObject := range apiObjects {
		tfMap := map[string]any{}

		if v := apiObject.NodeGroupId; v != nil {
			tfMap["node_group_id"] = aws.ToString(v)
		}
		if len(apiObject.NodeGroupMembers) > 1 {
			tfMap["replica_count"] = len(apiObject.NodeGroupMembers) - 1
		}
		if v := apiObject.Slots; v != nil {
			tfMap["slots"] = aws.ToString(v)
		}

		// Extract availability zones and outpost ARNs from node group members
		// Since CurrentRole is not reliably set by AWS API, use member position
		// First member is typically the primary, rest are replicas
		var primaryAZ string
		var primaryOutpostArn string
		var replicaAZs []string
		var replicaOutpostArns []string

		for j, member := range apiObject.NodeGroupMembers {
			if j == 0 {
				// First member is primary
				if member.PreferredAvailabilityZone != nil {
					primaryAZ = aws.ToString(member.PreferredAvailabilityZone)
				}
				if member.PreferredOutpostArn != nil {
					primaryOutpostArn = aws.ToString(member.PreferredOutpostArn)
				}
			} else {
				// Remaining members are replicas
				if member.PreferredAvailabilityZone != nil {
					replicaAZs = append(replicaAZs, aws.ToString(member.PreferredAvailabilityZone))
				}
				if member.PreferredOutpostArn != nil {
					replicaOutpostArns = append(replicaOutpostArns, aws.ToString(member.PreferredOutpostArn))
				}
			}
		}

		// Always set computed fields to ensure consistent state during import
		tfMap["primary_availability_zone"] = primaryAZ
		tfMap["primary_outpost_arn"] = primaryOutpostArn
		tfMap["replica_availability_zones"] = replicaAZs
		tfMap["replica_outpost_arns"] = replicaOutpostArns

		tfList = append(tfList, tfMap)
	}

	return tfList
}

// hasSignificantNodeGroupConfigChanges determines if node group configuration changes require ForceNew
func hasSignificantNodeGroupConfigChanges(oldSet, newSet *schema.Set) bool {
	// Convert sets to maps for easier comparison
	oldConfigs := make(map[string]map[string]any)
	newConfigs := make(map[string]map[string]any)

	for _, item := range oldSet.List() {
		config := item.(map[string]any)
		nodeGroupID := config["node_group_id"].(string)
		oldConfigs[nodeGroupID] = config
	}

	for _, item := range newSet.List() {
		config := item.(map[string]any)
		nodeGroupID := config["node_group_id"].(string)
		newConfigs[nodeGroupID] = config
	}

	// Check if node groups were added or removed
	if len(oldConfigs) != len(newConfigs) {
		return true
	}

	// Check each node group for significant changes
	for nodeGroupID, oldConfig := range oldConfigs {
		newConfig, exists := newConfigs[nodeGroupID]
		if !exists {
			return true // Node group removed
		}

		// Check for changes in fields that require ForceNew
		significantFields := []string{"node_group_id", "replica_count", "slots"}
		for _, field := range significantFields {
			if oldConfig[field] != newConfig[field] {
				return true
			}
		}

		// Check AZ changes only if they were explicitly set in old config
		if oldPrimaryAZ, ok := oldConfig["primary_availability_zone"].(string); ok && oldPrimaryAZ != "" {
			if newPrimaryAZ, ok := newConfig["primary_availability_zone"].(string); ok && oldPrimaryAZ != newPrimaryAZ {
				return true
			}
		}

		if oldReplicaAZs, ok := oldConfig["replica_availability_zones"].([]any); ok && len(oldReplicaAZs) > 0 {
			newReplicaAZs, _ := newConfig["replica_availability_zones"].([]any)
			if !slices.Equal(oldReplicaAZs, newReplicaAZs) {
				return true
			}
		}
	}

	return false
}

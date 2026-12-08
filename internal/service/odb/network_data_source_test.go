// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package odb_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/aws/arn"
	"github.com/aws/aws-sdk-go-v2/feature/ec2/imds"
	"github.com/aws/aws-sdk-go-v2/service/odb"
	odbtypes "github.com/aws/aws-sdk-go-v2/service/odb/types"
	"github.com/hashicorp/aws-sdk-go-base/v2/endpoints"
	"github.com/hashicorp/aws-sdk-go-base/v2/servicemocks"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/create"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	providerfw "github.com/hashicorp/terraform-provider-aws/internal/provider/framework"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfodb "github.com/hashicorp/terraform-provider-aws/internal/service/odb"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

type oracleDBNetworkDataSourceTest struct {
}

var oracleDBNetworkDataSourceTestEntity = oracleDBNetworkDataSourceTest{}

func TestNetworkDataSourceSharedTags(t *testing.T) {
	t.Parallel()

	configPath := filepath.Join(t.TempDir(), "config")
	if err := os.WriteFile(configPath, []byte("[profile odb-test]\nregion = "+endpoints.UsEast1RegionID+"\n"), 0600); err != nil {
		t.Fatal(err)
	}

	const networkID = "odbnet-testnetwork"
	const denied = "AccessDeniedException"
	const validation = "ValidationException"
	const invalidARN = "The provided resource ARN is invalid."
	for _, tc := range []struct {
		name           string
		owner          bool
		useARN         bool
		getDenied      bool
		unknownAccount bool
		emptyTags      bool
		tagError       string
		tagMessage     string
		wantWarning    bool
	}{
		{name: "owner tags", owner: true},
		{name: "owner empty tags", owner: true, emptyTags: true},
		{name: "owner denial", owner: true, useARN: true, tagError: denied, tagMessage: "access denied"},
		{name: "owner invalid ARN", owner: true, useARN: true, tagError: validation, tagMessage: invalidARN},
		{name: "shared tags"},
		{name: "shared empty tags", emptyTags: true},
		{name: "shared GetOdbNetwork denied", useARN: true, getDenied: true},
		{name: "shared denial", useARN: true, tagError: denied, tagMessage: "access denied", wantWarning: true},
		{name: "shared invalid ARN", useARN: true, tagError: validation, tagMessage: invalidARN, wantWarning: true},
		{name: "shared unrelated validation", useARN: true, tagError: validation, tagMessage: "The resource type is invalid."},
		{name: "shared similar validation", useARN: true, tagError: validation, tagMessage: invalidARN + " Check the partition."},
		{name: "shared unrelated failure", tagError: "ResourceNotFoundException", tagMessage: "network not found"},
		{name: "unknown account", unknownAccount: true, tagError: denied, tagMessage: "access denied"},
		{name: "unknown account invalid ARN", unknownAccount: true, useARN: true, tagError: validation, tagMessage: invalidARN},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			sts := servicemocks.MockAwsApiServer("STS", []*servicemocks.MockEndpoint{servicemocks.MockStsGetCallerIdentityValidEndpoint})
			t.Cleanup(sts.Close)
			ownerAccount := acctest.Ct12Digit
			if tc.owner {
				ownerAccount = servicemocks.MockStsGetCallerIdentityAccountID
			}
			networkARN := arn.ARN{
				Partition: endpoints.AwsPartitionID,
				Service:   names.ODB,
				Region:    endpoints.UsEast1RegionID,
				AccountID: ownerAccount,
				Resource:  "odb-network/" + networkID,
			}.String()
			lookupID := networkID
			if tc.useARN {
				lookupID = networkARN
			}
			var gets, lists atomic.Int32
			odbServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/x-amz-json-1.0")
				writeResponse := func(status int, body string) {
					w.WriteHeader(status)
					if _, err := fmt.Fprint(w, body); err != nil {
						t.Error(err)
					}
				}
				var input map[string]string
				if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
					t.Error(err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				switch op := r.Header.Get("X-Amz-Target"); op {
				case "Odb.GetOdbNetwork":
					gets.Add(1)
					if got := input["odbNetworkId"]; got != lookupID {
						t.Errorf("GetOdbNetwork ID = %q, want %q", got, lookupID)
					}
					if tc.getDenied {
						writeResponse(http.StatusForbidden, fmt.Sprintf(`{"__type":%q,"message":"network lookup denied"}`, denied))
						return
					}
					writeResponse(http.StatusOK, fmt.Sprintf(`{"odbNetwork":{"odbNetworkId":%q,"odbNetworkArn":%q}}`, networkID, networkARN))
				case "Odb.ListTagsForResource":
					lists.Add(1)
					if got := input["resourceArn"]; got != networkARN {
						t.Errorf("ListTagsForResource ARN = %q, want %q", got, networkARN)
					}
					if tc.tagError != "" {
						status := http.StatusBadRequest
						if tc.tagError == denied {
							status = http.StatusForbidden
						}
						writeResponse(status, fmt.Sprintf(`{"__type":%q,"message":%q}`, tc.tagError, tc.tagMessage))
						return
					}
					if tc.emptyTags {
						writeResponse(http.StatusOK, `{"tags":{}}`)
						return
					}
					writeResponse(http.StatusOK, `{"tags":{"Team":"network","aws:system":"hidden"}}`)
				default:
					t.Errorf("unexpected ODB operation %q", op)
					w.WriteHeader(http.StatusBadRequest)
				}
			}))
			t.Cleanup(odbServer.Close)
			cfg := conns.Config{
				AccessKey:                     servicemocks.MockStaticAccessKey,
				SecretKey:                     servicemocks.MockStaticSecretKey,
				Profile:                       "odb-test",
				SharedConfigFiles:             []string{configPath},
				SharedCredentialsFiles:        []string{os.DevNull},
				EC2MetadataServiceEnableState: imds.ClientDisabled,
				Region:                        endpoints.UsEast1RegionID,
				Endpoints:                     map[string]string{names.ODB: odbServer.URL, names.STS: sts.URL, names.IAM: sts.URL},
				SkipCredsValidation:           tc.unknownAccount,
				SkipRequestingAccountId:       tc.unknownAccount,
			}
			client, diags := cfg.ConfigureProvider(ctx, new(conns.AWSClient))
			if diags.HasError() {
				t.Fatal(diags)
			}
			caller := client.AccountID(ctx)
			if (caller == "") != tc.unknownAccount {
				t.Fatalf("unexpected caller account %q", caller)
			}
			client.SetServicePackages(ctx, map[string]conns.ServicePackage{names.ODB: tfodb.ServicePackage(ctx)})
			primary := new(schema.Provider)
			primary.SetMeta(client)
			p, err := providerfw.NewProvider(ctx, primary)
			if err != nil {
				t.Fatal(err)
			}
			srv := providerserver.NewProtocol5(p)()
			configured, err := srv.ConfigureProvider(ctx, &tfprotov5.ConfigureProviderRequest{Config: &tfprotov5.DynamicValue{JSON: []byte("{}")}})
			if err != nil {
				t.Fatal(err)
			}
			if len(configured.Diagnostics) > 0 {
				t.Fatal(configured.Diagnostics)
			}
			const ds = "aws_odb_network"
			result, err := srv.ReadDataSource(ctx, &tfprotov5.ReadDataSourceRequest{TypeName: ds, Config: &tfprotov5.DynamicValue{JSON: []byte(fmt.Sprintf(`{"id":%q}`, lookupID))}})
			if err != nil {
				t.Fatal(err)
			}
			wantLists := int32(1)
			if tc.getDenied {
				wantLists = 0
			}
			if gets.Load() != 1 || lists.Load() != wantLists {
				t.Errorf("GetOdbNetwork calls = %d, want 1; ListTagsForResource calls = %d, want %d", gets.Load(), lists.Load(), wantLists)
			}
			wantError := tc.tagError
			wantMessage := tc.tagMessage
			if tc.getDenied {
				wantError = denied
				wantMessage = "network lookup denied"
			}
			if wantError != "" {
				severity := tfprotov5.DiagnosticSeverityError
				if tc.wantWarning {
					severity = tfprotov5.DiagnosticSeverityWarning
				}
				if len(result.Diagnostics) != 1 || result.Diagnostics[0].Severity != severity {
					t.Fatalf("diagnostics = %v, want one %v diagnostic", result.Diagnostics, severity)
				}
				if !tc.wantWarning {
					wantDetail := wantError + ": " + wantMessage
					if detail := result.Diagnostics[0].Detail; !strings.Contains(detail, wantDetail) {
						t.Fatalf("diagnostic = %s, want %s", detail, wantDetail)
					}
					return
				}
				if d := result.Diagnostics[0]; d.Summary != "Shared ODB network tags unavailable" || !strings.Contains(d.Detail, networkARN) || !strings.Contains(d.Detail, "odb:ListTagsForResource") {
					t.Fatalf("unexpected tag warning: %s: %s", d.Summary, d.Detail)
				}
			} else if len(result.Diagnostics) > 0 {
				t.Fatal(result.Diagnostics)
			}
			schemas, err := srv.GetProviderSchema(ctx, &tfprotov5.GetProviderSchemaRequest{})
			if err != nil {
				t.Fatal(err)
			}
			state, err := result.State.Unmarshal(schemas.DataSourceSchemas[ds].ValueType())
			if err != nil {
				t.Fatal(err)
			}
			var attrs map[string]tftypes.Value
			if err := state.As(&attrs); err != nil {
				t.Fatal(err)
			}
			if !attrs[names.AttrARN].Equal(tftypes.NewValue(tftypes.String, networkARN)) {
				t.Errorf("network ARN = %v, want %s", attrs[names.AttrARN], networkARN)
			}
			gotTags := attrs[names.AttrTags]
			if tc.wantWarning {
				if !gotTags.IsNull() {
					t.Errorf("tags = %v, want null", gotTags)
				}
				return
			}
			wantTags := map[string]tftypes.Value{}
			if !tc.emptyTags {
				wantTags["Team"] = tftypes.NewValue(tftypes.String, "network")
			}
			if !gotTags.Equal(tftypes.NewValue(tftypes.Map{ElementType: tftypes.String}, wantTags)) {
				t.Errorf("tags = %v, want %v", gotTags, wantTags)
			}
		})
	}
}

func TestAccODBNetworkDataSource_basic(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}
	networkResource := "aws_odb_network.test_resource"
	networkDataSource := "data.aws_odb_network.test"
	rName := acctest.RandomWithPrefix(t, "tf-ora-net")

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			oracleDBNetworkDataSourceTestEntity.testAccNetworkDataSourcePreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ODBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             oracleDBNetworkDataSourceTestEntity.testAccCheckNetworkDataSourceDestroyed(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: oracleDBNetworkDataSourceTestEntity.basicNetworkDataSource(rName, endpoints.UsWest2RegionID),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair(networkResource, names.AttrID, networkDataSource, names.AttrID),
				),
			},
		},
	})
}

func TestAccODBNetworkDataSource_ec2PlacementGroupIDs(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}
	networkResource := "aws_odb_network.test_resource"
	networkDataSource := "data.aws_odb_network.test"
	rName := acctest.RandomWithPrefix(t, "tf-ora-net")

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			oracleDBNetworkDataSourceTestEntity.testAccNetworkDataSourcePreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ODBServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             oracleDBNetworkDataSourceTestEntity.testAccCheckNetworkDataSourceDestroyed(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: oracleDBNetworkDataSourceTestEntity.basicNetworkDataSourceForEC2PlacementGroup(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair(networkResource, names.AttrID, networkDataSource, names.AttrID),
					resource.TestCheckResourceAttrWith(networkDataSource, "ec2_placement_group_ids.#", func(value string) error {
						count, err := strconv.Atoi(value)
						if err != nil {
							return fmt.Errorf("parsing ec2_placement_group_ids count: %w", err)
						}
						if count <= 0 {
							return fmt.Errorf("expected ec2_placement_group_ids to be non-empty, got %d", count)
						}
						return nil
					}),
				),
			},
		},
	})
}

func (oracleDBNetworkDataSourceTest) testAccCheckNetworkDataSourceDestroyed(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).ODBClient(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_odb_network" {
				continue
			}
			_, err := oracleDBNetworkDataSourceTestEntity.findNetwork(ctx, conn, rs.Primary.ID)
			if retry.NotFound(err) {
				return nil
			}
			if err != nil {
				return create.Error(names.ODB, create.ErrActionCheckingDestroyed, tfodb.ResNameNetwork, rs.Primary.ID, err)
			}

			return create.Error(names.ODB, create.ErrActionCheckingDestroyed, tfodb.ResNameNetwork, rs.Primary.ID, errors.New("not destroyed"))
		}

		return nil
	}
}

func (oracleDBNetworkDataSourceTest) findNetwork(ctx context.Context, conn *odb.Client, id string) (*odbtypes.OdbNetwork, error) {
	input := odb.GetOdbNetworkInput{
		OdbNetworkId: aws.String(id),
	}

	out, err := conn.GetOdbNetwork(ctx, &input)
	if err != nil {
		if errs.IsA[*odbtypes.ResourceNotFoundException](err) {
			return nil, &retry.NotFoundError{
				LastError: err,
			}
		}

		return nil, err
	}

	if out == nil || out.OdbNetwork == nil {
		return nil, tfresource.NewEmptyResultError()
	}

	return out.OdbNetwork, nil
}

func (oracleDBNetworkDataSourceTest) basicNetworkDataSource(rName, rRegion string) string {
	networkRes := fmt.Sprintf(`




resource "aws_odb_network" "test_resource" {
  display_name                           = %[1]q
  availability_zone_id                   = "use1-az6"
  client_subnet_cidr                     = "10.2.0.0/24"
  backup_subnet_cidr                     = "10.2.1.0/24"
  s3_access                              = "DISABLED"
  zero_etl_access                        = "DISABLED"
  sts_access                             = "DISABLED"
  kms_access                             = "DISABLED"
  cross_region_s3_restore_sources_access = [%[2]q]
  tags = {
    "env" = "dev"
  }
}


data "aws_odb_network" "test" {
  id = aws_odb_network.test_resource.id
}


`, rName, rRegion)
	return networkRes
}

func (oracleDBNetworkDataSourceTest) testAccNetworkDataSourcePreCheck(ctx context.Context, t *testing.T) {
	conn := acctest.ProviderMeta(ctx, t).ODBClient(ctx)
	input := odb.ListOdbNetworksInput{}
	_, err := conn.ListOdbNetworks(ctx, &input)
	if acctest.PreCheckSkipError(err) {
		t.Skipf("skipping acceptance testing: %s", err)
	}
	if err != nil {
		t.Fatalf("unexpected PreCheck error: %s", err)
	}
}

func (oracleDBNetworkDataSourceTest) basicNetworkDataSourceForEC2PlacementGroup(rName string) string {
	networkRes := fmt.Sprintf(`

resource "aws_odb_network" "test_resource" {
  display_name         = %[1]q
  availability_zone_id = "aps2-az3"
  client_subnet_cidr   = "10.2.0.0/24"
  backup_subnet_cidr   = "10.2.1.0/24"
  s3_access            = "DISABLED"
  zero_etl_access      = "DISABLED"
  sts_access           = "DISABLED"
  kms_access           = "DISABLED"
  tags = {
    "env" = "dev"
  }
}


data "aws_odb_network" "test" {
  id = aws_odb_network.test_resource.id
}


`, rName)
	return networkRes
}

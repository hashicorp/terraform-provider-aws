// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ec2

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsretry "github.com/aws/aws-sdk-go-v2/aws/retry"
	ec2sdk "github.com/aws/aws-sdk-go-v2/service/ec2"
	awstypes "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/aws/smithy-go"
	smithyhttp "github.com/aws/smithy-go/transport/http"
	"github.com/hashicorp/aws-sdk-go-base/v2/tfawserr"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/action/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/action"
	actionschema "github.com/hashicorp/terraform-plugin-framework/action/schema"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestFailoverVolumesActionSchema(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	var response action.SchemaResponse
	(&failoverVolumesAction{}).Schema(ctx, action.SchemaRequest{}, &response)

	if response.Diagnostics.HasError() {
		t.Fatalf("unexpected schema diagnostics: %v", response.Diagnostics)
	}
	if diagnostics := response.Schema.ValidateImplementation(ctx); diagnostics.HasError() {
		t.Fatalf("invalid schema: %v", diagnostics)
	}

	expectedAttributes := []string{
		names.AttrInstanceID,
		"source_active_availability_zone",
		"source_active_availability_zone_id",
		"volume_id",
	}
	for _, name := range expectedAttributes {
		attribute, ok := response.Schema.Attributes[name]
		if !ok {
			t.Errorf("missing attribute %q", name)
			continue
		}

		stringAttribute, ok := attribute.(actionschema.StringAttribute)
		if !ok {
			t.Errorf("attribute %q has type %T, want schema.StringAttribute", name, attribute)
			continue
		}
		if !stringAttribute.Optional || stringAttribute.Required {
			t.Errorf("attribute %q must be optional", name)
		}
	}

	for _, name := range []string{
		"dry_run",
		"target_active_availability_zone",
		"target_active_availability_zone_id",
	} {
		if _, ok := response.Schema.Attributes[name]; ok {
			t.Errorf("unexpected attribute %q", name)
		}
	}

	if _, ok := response.Schema.Blocks[names.AttrTimeouts]; !ok {
		t.Errorf("missing %q block", names.AttrTimeouts)
	}
}

func TestFailoverVolumesActionDefaultTimeout(t *testing.T) {
	t.Parallel()

	raw, err := newFailoverVolumesAction(t.Context())
	if err != nil {
		t.Fatalf("creating action: %v", err)
	}

	a, ok := raw.(*failoverVolumesAction)
	if !ok {
		t.Fatalf("action has type %T, want *failoverVolumesAction", raw)
	}

	timeoutValue := timeouts.Value{
		Object: types.ObjectNull(map[string]attr.Type{
			"invoke": types.StringType,
		}),
	}
	if got := a.InvokeTimeout(t.Context(), timeoutValue); got != 10*time.Minute {
		t.Errorf("default timeout = %s, want 10m", got)
	}
}

func TestStartFailoverVolumesDisablesRetries(t *testing.T) {
	t.Parallel()

	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(server.Close)

	client := ec2sdk.New(ec2sdk.Options{
		BaseEndpoint: aws.String(server.URL),
		Credentials:  aws.AnonymousCredentials{},
		HTTPClient:   server.Client(),
		Region:       "test-region",
		Retryer: awsretry.NewStandard(func(options *awsretry.StandardOptions) {
			options.MaxAttempts = 3
		}),
	})
	_, err := startFailoverVolumes(t.Context(), client, &ec2sdk.FailoverVolumesInput{
		SourceActiveAvailabilityZone: aws.String("test-zone-a"),
		VolumeId:                     aws.String("vol-aaaaaaaa"),
	})
	if err == nil {
		t.Fatal("starting volume failover returned no error")
	}
	if got := requests.Load(); got != 1 {
		t.Errorf("request count = %d, want 1", got)
	}
}

func TestStartFailoverVolumesCancellation(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		cancelBeforeRequest bool
		wantRequests        int32
	}{
		"before request": {
			cancelBeforeRequest: true,
		},
		"during request": {
			wantRequests: 1,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ctx, timeoutCancel := context.WithTimeout(t.Context(), 5*time.Second)
			t.Cleanup(timeoutCancel)
			ctx, cancel := context.WithCancel(ctx)
			t.Cleanup(cancel)

			var requests atomic.Int32
			started := make(chan struct{}, 1)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				if err := r.ParseForm(); err != nil {
					t.Errorf("parsing request: %s", err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				select {
				case started <- struct{}{}:
				default:
				}
				select {
				case <-r.Context().Done():
				case <-time.After(5 * time.Second):
					t.Error("request context was not canceled")
					w.WriteHeader(http.StatusServiceUnavailable)
				}
			}))
			t.Cleanup(server.Close)

			if test.cancelBeforeRequest {
				cancel()
			} else {
				go func() {
					select {
					case <-started:
						cancel()
					case <-ctx.Done():
					}
				}()
			}

			client := ec2sdk.New(ec2sdk.Options{
				BaseEndpoint: aws.String(server.URL),
				Credentials:  aws.AnonymousCredentials{},
				HTTPClient:   server.Client(),
				Region:       "test-region",
				Retryer:      aws.NopRetryer{},
			})
			_, err := startFailoverVolumes(ctx, client, &ec2sdk.FailoverVolumesInput{
				SourceActiveAvailabilityZone: aws.String("test-zone-a"),
				VolumeId:                     aws.String("vol-aaaaaaaa"),
			})
			if !errors.Is(err, context.Canceled) {
				t.Errorf("starting volume failover error = %v, want context.Canceled", err)
			}
			if got := requests.Load(); got != test.wantRequests {
				t.Errorf("request count = %d, want %d", got, test.wantRequests)
			}
		})
	}
}

func TestFailoverVolumesRequestRejected(t *testing.T) {
	t.Parallel()

	httpError := func(statusCode int, code string) error {
		return fmt.Errorf("starting failover: %w", &smithyhttp.ResponseError{
			Response: &smithyhttp.Response{
				Response: &http.Response{StatusCode: statusCode},
			},
			Err: &smithy.GenericAPIError{Code: code},
		})
	}
	tests := map[string]struct {
		err  error
		want bool
	}{
		"incorrect state rejection": {
			err:  httpError(http.StatusBadRequest, errCodeIncorrectState),
			want: true,
		},
		"failover not ready": {
			err:  httpError(http.StatusBadRequest, "FailoverNotReady"),
			want: true,
		},
		"failover not allowed": {
			err:  httpError(http.StatusBadRequest, "FailoverNotAllowed"),
			want: true,
		},
		"incorrect state with server error": {
			err: httpError(http.StatusInternalServerError, errCodeIncorrectState),
		},
		"internal error": {
			err: httpError(http.StatusInternalServerError, "InternalError"),
		},
		"other bad request": {
			err: httpError(http.StatusBadRequest, errCodeInvalidParameterValue),
		},
		"request timeout": {
			err: httpError(http.StatusBadRequest, "RequestTimeout"),
		},
		"unauthorized": {
			err: httpError(http.StatusForbidden, errCodeUnauthorizedOperation),
		},
		"no HTTP response": {
			err: &smithy.GenericAPIError{Code: errCodeIncorrectState},
		},
		"transport error": {
			err: fmt.Errorf("sending request: %w", io.EOF),
		},
		"deadline exceeded": {
			err: context.DeadlineExceeded,
		},
		"canceled": {
			err: context.Canceled,
		},
		"nil error": {},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if got := failoverVolumesRequestRejected(test.err); got != test.want {
				t.Errorf("failoverVolumesRequestRejected() = %t, want %t", got, test.want)
			}
		})
	}
}

func TestInspectFailoverSelection(t *testing.T) {
	t.Parallel()

	const volumeActiveA = `<item>
  <volumeId>vol-aaaaaaaa</volumeId>
  <status>in-use</status>
  <availabilityZone>test-zone-a</availabilityZone>
  <availabilityZoneId>test-zone-id-a</availabilityZoneId>
  <multiAvailabilityZoneConfiguration>
    <configurationType>multi-az-1</configurationType>
    <standbyAvailabilityZoneSet><item>
      <availabilityZone>test-zone-b</availabilityZone>
      <availabilityZoneId>test-zone-id-b</availabilityZoneId>
    </item></standbyAvailabilityZoneSet>
  </multiAvailabilityZoneConfiguration>
</item>`
	const volumeActiveB = `<item>
  <volumeId>vol-aaaaaaaa</volumeId>
  <status>in-use</status>
  <availabilityZone>test-zone-b</availabilityZone>
  <availabilityZoneId>test-zone-id-b</availabilityZoneId>
  <multiAvailabilityZoneConfiguration>
    <configurationType>multi-az-1</configurationType>
    <standbyAvailabilityZoneSet><item>
      <availabilityZone>test-zone-a</availabilityZone>
      <availabilityZoneId>test-zone-id-a</availabilityZoneId>
    </item></standbyAvailabilityZoneSet>
  </multiAvailabilityZoneConfiguration>
</item>`
	const singleAZVolume = `<item>
  <volumeId>vol-bbbbbbbb</volumeId>
  <status>in-use</status>
  <availabilityZone>test-zone-a</availabilityZone>
  <availabilityZoneId>test-zone-id-a</availabilityZoneId>
</item>`
	const placementA = `<placement>
  <availabilityZone>test-zone-a</availabilityZone>
  <availabilityZoneId>test-zone-id-a</availabilityZoneId>
</placement>`

	tests := map[string]struct {
		sourceAZ             string
		sourceAZID           string
		volumesXML           string
		placementXML         string
		volumeSelector       bool
		instanceErrorCode    string
		wantCompleted        bool
		wantInstanceRequests int32
	}{
		"instance replay by name": {
			sourceAZ:             "test-zone-a",
			volumesXML:           volumeActiveB,
			placementXML:         placementA,
			wantCompleted:        true,
			wantInstanceRequests: 1,
		},
		"instance replay by ID": {
			sourceAZID:           "test-zone-id-a",
			volumesXML:           volumeActiveB,
			placementXML:         placementA,
			wantCompleted:        true,
			wantInstanceRequests: 1,
		},
		"instance source name mismatch": {
			sourceAZ:             "test-zone-b",
			volumesXML:           volumeActiveA,
			placementXML:         placementA,
			wantInstanceRequests: 1,
		},
		"instance source ID mismatch": {
			sourceAZID:           "test-zone-id-b",
			volumesXML:           volumeActiveA,
			placementXML:         placementA,
			wantInstanceRequests: 1,
		},
		"mixed MAZ and single-AZ replay": {
			sourceAZ:             "test-zone-a",
			volumesXML:           volumeActiveB + singleAZVolume,
			placementXML:         placementA,
			wantCompleted:        true,
			wantInstanceRequests: 1,
		},
		"mixed MAZ and single-AZ before failover": {
			sourceAZ:   "test-zone-a",
			volumesXML: volumeActiveA + singleAZVolume,
		},
		"missing placement": {
			sourceAZ:             "test-zone-a",
			volumesXML:           volumeActiveB,
			wantInstanceRequests: 1,
		},
		"empty placement": {
			sourceAZID:           "test-zone-id-a",
			volumesXML:           volumeActiveB,
			placementXML:         "<placement></placement>",
			wantInstanceRequests: 1,
		},
		"instance lookup failure": {
			sourceAZ:             "test-zone-a",
			volumesXML:           volumeActiveB,
			instanceErrorCode:    errCodeUnauthorizedOperation,
			wantInstanceRequests: 1,
		},
		"source still active": {
			sourceAZ:   "test-zone-a",
			volumesXML: volumeActiveA,
		},
		"only single-AZ volumes": {
			sourceAZ:   "test-zone-a",
			volumesXML: singleAZVolume,
		},
		"volume replay does not inspect instance": {
			sourceAZ:       "test-zone-a",
			volumesXML:     volumeActiveB,
			volumeSelector: true,
			wantCompleted:  true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var volumeRequests, instanceRequests, mutationRequests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parsing request: %s", err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				w.Header().Set("Content-Type", "text/xml")

				var response string
				switch operation := r.PostForm.Get("Action"); operation {
				case "DescribeVolumes":
					volumeRequests.Add(1)
					if test.volumeSelector {
						if got := r.PostForm.Get("VolumeId.1"); got != "vol-aaaaaaaa" {
							t.Errorf("volume selector = %q, want vol-aaaaaaaa", got)
						}
					} else {
						for key, want := range map[string]string{
							"Filter.1.Name":    "attachment.instance-id",
							"Filter.1.Value.1": "i-aaaaaaaa",
						} {
							if got := r.PostForm.Get(key); got != want {
								t.Errorf("instance volume selector %s = %q, want %q", key, got, want)
							}
						}
					}
					response = fmt.Sprintf(`<DescribeVolumesResponse xmlns="http://ec2.amazonaws.com/doc/2016-11-15/">
  <volumeSet>%s</volumeSet>
</DescribeVolumesResponse>`, test.volumesXML)
				case "DescribeInstances":
					instanceRequests.Add(1)
					if got := r.PostForm.Get("InstanceId.1"); got != "i-aaaaaaaa" {
						t.Errorf("instance selector = %q, want i-aaaaaaaa", got)
					}
					if test.instanceErrorCode != "" {
						w.WriteHeader(http.StatusForbidden)
						response = fmt.Sprintf(`<Response><Errors><Error>
  <Code>%s</Code><Message>instance lookup rejected</Message>
</Error></Errors><RequestID>test-request</RequestID></Response>`, test.instanceErrorCode)
					} else {
						response = fmt.Sprintf(`<DescribeInstancesResponse xmlns="http://ec2.amazonaws.com/doc/2016-11-15/">
  <reservationSet><item><instancesSet><item>
    <instanceId>i-aaaaaaaa</instanceId>
    <instanceState><code>16</code><name>running</name></instanceState>
    %s
  </item></instancesSet></item></reservationSet>
</DescribeInstancesResponse>`, test.placementXML)
					}
				default:
					if operation == "FailoverVolumes" {
						mutationRequests.Add(1)
					}
					t.Errorf("unexpected EC2 operation %q", operation)
					w.WriteHeader(http.StatusBadRequest)
					return
				}

				if _, err := io.WriteString(w, response); err != nil {
					t.Errorf("writing response: %s", err)
				}
			}))
			t.Cleanup(server.Close)

			client := ec2sdk.New(ec2sdk.Options{
				BaseEndpoint: aws.String(server.URL),
				Credentials:  aws.AnonymousCredentials{},
				HTTPClient:   server.Client(),
				Region:       "test-region",
				Retryer:      aws.NopRetryer{},
			})
			input := ec2sdk.FailoverVolumesInput{}
			if test.volumeSelector {
				input.VolumeId = aws.String("vol-aaaaaaaa")
			} else {
				input.InstanceId = aws.String("i-aaaaaaaa")
			}
			if test.sourceAZ != "" {
				input.SourceActiveAvailabilityZone = aws.String(test.sourceAZ)
			} else {
				input.SourceActiveAvailabilityZoneId = aws.String(test.sourceAZID)
			}
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			t.Cleanup(cancel)
			completed, err := inspectFailoverSelection(ctx, client, &input)
			if test.instanceErrorCode != "" {
				if !tfawserr.ErrCodeEquals(err, test.instanceErrorCode) {
					t.Errorf("inspection error = %v, want %s", err, test.instanceErrorCode)
				}
			} else if err != nil {
				t.Fatalf("inspecting failover selection: %s", err)
			}
			if completed != test.wantCompleted {
				t.Errorf("already completed = %t, want %t", completed, test.wantCompleted)
			}
			if got := volumeRequests.Load(); got != 1 {
				t.Errorf("DescribeVolumes request count = %d, want 1", got)
			}
			if got := instanceRequests.Load(); got != test.wantInstanceRequests {
				t.Errorf("DescribeInstances request count = %d, want %d", got, test.wantInstanceRequests)
			}
			if got := mutationRequests.Load(); got != 0 {
				t.Errorf("FailoverVolumes request count = %d, want 0", got)
			}
		})
	}
}

func TestFailoverVolumesActionConfigValidators(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		values     map[string]any
		errorCount int
	}{
		"volume and Availability Zone name": {
			values: map[string]any{
				"volume_id":                       "vol-12345678",
				"source_active_availability_zone": "test-zone-a",
			},
		},
		"instance and Availability Zone ID": {
			values: map[string]any{
				names.AttrInstanceID:                 "i-12345678",
				"source_active_availability_zone_id": "test-zone-id-a",
			},
		},
		"missing volume selector": {
			values: map[string]any{
				"source_active_availability_zone": "test-zone-a",
			},
			errorCount: 1,
		},
		"conflicting volume selectors": {
			values: map[string]any{
				names.AttrInstanceID:              "i-12345678",
				"volume_id":                       "vol-12345678",
				"source_active_availability_zone": "test-zone-a",
			},
			errorCount: 1,
		},
		"missing source active Availability Zone": {
			values: map[string]any{
				"volume_id": "vol-12345678",
			},
			errorCount: 1,
		},
		"conflicting source active Availability Zones": {
			values: map[string]any{
				"volume_id":                          "vol-12345678",
				"source_active_availability_zone":    "test-zone-a",
				"source_active_availability_zone_id": "test-zone-id-a",
			},
			errorCount: 1,
		},
		"missing both selections": {
			errorCount: 2,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			config := failoverVolumesTestConfig(t, test.values)
			var diagnostics int
			for _, validator := range (&failoverVolumesAction{}).ConfigValidators(t.Context()) {
				var response action.ValidateConfigResponse
				validator.ValidateAction(t.Context(), action.ValidateConfigRequest{Config: config}, &response)
				diagnostics += len(response.Diagnostics.Errors())
			}

			if diagnostics != test.errorCount {
				t.Errorf("error count = %d, want %d", diagnostics, test.errorCount)
			}
		})
	}
}

func TestFailoverVolumesActionInvokeInvalidConfig(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		values      map[string]any
		configValue any
		summary     string
		detail      string
	}{
		"null configuration": {
			summary: "Invalid Volume Failover Configuration",
			detail:  "must be non-null and known",
		},
		"unknown configuration": {
			configValue: tftypes.UnknownValue,
			summary:     "Invalid Volume Failover Configuration",
			detail:      "must be non-null and known",
		},
		"missing volume selector": {
			values:  map[string]any{"volume_id": nil},
			summary: "Missing Attribute Configuration",
			detail:  "volume_id",
		},
		"missing instance selector": {
			values: map[string]any{
				"volume_id":          nil,
				names.AttrInstanceID: nil,
			},
			summary: "Missing Attribute Configuration",
			detail:  names.AttrInstanceID,
		},
		"both volume selectors": {
			values:  map[string]any{names.AttrInstanceID: "i-12345678"},
			summary: "Invalid Attribute Combination",
			detail:  "volume_id",
		},
		"missing source selector": {
			values:  map[string]any{"source_active_availability_zone": nil},
			summary: "Missing Attribute Configuration",
			detail:  "source_active_availability_zone",
		},
		"both source selectors": {
			values:  map[string]any{"source_active_availability_zone_id": "test-zone-id-a"},
			summary: "Invalid Attribute Combination",
			detail:  "source_active_availability_zone",
		},
		"empty volume ID": {
			values:  map[string]any{"volume_id": ""},
			summary: "Invalid Attribute Value Match",
			detail:  "must be a valid EC2 volume ID",
		},
		"invalid volume ID": {
			values:  map[string]any{"volume_id": "not-a-volume"},
			summary: "Invalid Attribute Value Match",
			detail:  "must be a valid EC2 volume ID",
		},
		"empty instance ID": {
			values: map[string]any{
				"volume_id":          nil,
				names.AttrInstanceID: "",
			},
			summary: "Invalid Attribute Value Match",
			detail:  "must be a valid EC2 instance ID",
		},
		"invalid instance ID": {
			values: map[string]any{
				"volume_id":          nil,
				names.AttrInstanceID: "not-an-instance",
			},
			summary: "Invalid Attribute Value Match",
			detail:  "must be a valid EC2 instance ID",
		},
		"empty source name": {
			values:  map[string]any{"source_active_availability_zone": ""},
			summary: "Invalid Attribute Value Length",
			detail:  "string length must be at least 1",
		},
		"empty source ID": {
			values: map[string]any{
				"source_active_availability_zone":    nil,
				"source_active_availability_zone_id": "",
			},
			summary: "Invalid Attribute Value Length",
			detail:  "string length must be at least 1",
		},
		"unknown volume ID": {
			values:  map[string]any{"volume_id": tftypes.UnknownValue},
			summary: "Unknown Volume Failover Configuration",
		},
		"unknown instance ID": {
			values: map[string]any{
				"volume_id":          nil,
				names.AttrInstanceID: tftypes.UnknownValue,
			},
			summary: "Unknown Volume Failover Configuration",
		},
		"unknown unselected instance ID": {
			values:  map[string]any{names.AttrInstanceID: tftypes.UnknownValue},
			summary: "Unknown Volume Failover Configuration",
		},
		"unknown source name": {
			values:  map[string]any{"source_active_availability_zone": tftypes.UnknownValue},
			summary: "Unknown Volume Failover Configuration",
		},
		"unknown source ID": {
			values: map[string]any{
				"source_active_availability_zone":    nil,
				"source_active_availability_zone_id": tftypes.UnknownValue,
			},
			summary: "Unknown Volume Failover Configuration",
		},
		"unknown timeouts block": {
			values:  map[string]any{names.AttrTimeouts: tftypes.UnknownValue},
			summary: "Unknown Volume Failover Timeout",
			detail:  "must be known",
		},
		"unknown invoke timeout": {
			values: map[string]any{
				names.AttrTimeouts: map[string]tftypes.Value{
					"invoke": tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
				},
			},
			summary: "Unknown Volume Failover Timeout",
			detail:  "must be known",
		},
		"invalid invoke timeout": {
			values: map[string]any{
				names.AttrTimeouts: map[string]tftypes.Value{
					"invoke": tftypes.NewValue(tftypes.String, "invalid"),
				},
			},
			summary: "Timeout Cannot Be Parsed",
			detail:  `timeout for "invoke" cannot be parsed`,
		},
		"empty invoke timeout": {
			values: map[string]any{
				names.AttrTimeouts: map[string]tftypes.Value{
					"invoke": tftypes.NewValue(tftypes.String, ""),
				},
			},
			summary: "Timeout Cannot Be Parsed",
		},
		"overflowing invoke timeout": {
			values: map[string]any{
				names.AttrTimeouts: map[string]tftypes.Value{
					"invoke": tftypes.NewValue(tftypes.String, "999999999999999999999h"),
				},
			},
			summary: "Timeout Cannot Be Parsed",
		},
		"zero invoke timeout": {
			values: map[string]any{
				names.AttrTimeouts: map[string]tftypes.Value{
					"invoke": tftypes.NewValue(tftypes.String, "0s"),
				},
			},
			summary: "Invalid Volume Failover Timeout",
			detail:  "must be greater than zero",
		},
		"negative invoke timeout": {
			values: map[string]any{
				names.AttrTimeouts: map[string]tftypes.Value{
					"invoke": tftypes.NewValue(tftypes.String, "-1s"),
				},
			},
			summary: "Invalid Volume Failover Timeout",
			detail:  "must be greater than zero",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			values := map[string]any{
				"volume_id":                       "vol-12345678",
				"source_active_availability_zone": "test-zone-a",
			}
			maps.Copy(values, test.values)
			config := failoverVolumesTestConfig(t, values)
			if test.values == nil {
				config.Raw = tftypes.NewValue(config.Raw.Type(), test.configValue)
			}

			raw, err := newFailoverVolumesAction(t.Context())
			if err != nil {
				t.Fatalf("creating action: %s", err)
			}
			a, ok := raw.(*failoverVolumesAction)
			if !ok {
				t.Fatalf("action has type %T, want *failoverVolumesAction", raw)
			}

			// No provider client is configured, so client access fails this test.
			response := action.InvokeResponse{
				SendProgress: func(action.InvokeProgressEvent) {
					t.Error("invalid configuration emitted progress")
				},
			}
			a.Invoke(t.Context(), action.InvokeRequest{Config: config}, &response)

			diagnostics := response.Diagnostics.Errors()
			if len(diagnostics) != 1 {
				t.Fatalf("error count = %d, want 1: %v", len(diagnostics), response.Diagnostics)
			}
			if got := diagnostics[0].Summary(); !strings.Contains(got, test.summary) {
				t.Errorf("error summary = %q, want %q", got, test.summary)
			}
			if got := diagnostics[0].Detail(); !strings.Contains(got, test.detail) {
				t.Errorf("error detail = %q, want %q", got, test.detail)
			}
		})
	}
}

func TestFailoverVolumeTargets(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		output            *ec2sdk.FailoverVolumesOutput
		requestedVolumeID string
		sourceAZ          string
		sourceAZID        string
		want              map[string]failoverVolumeTarget
		wantErr           string
	}{
		"nil output": {
			sourceAZ: "test-zone-a",
			wantErr:  "empty FailoverVolumes output",
		},
		"empty output": {
			output:   &ec2sdk.FailoverVolumesOutput{},
			sourceAZ: "test-zone-a",
			wantErr:  errNoEligibleFailoverVolumes.Error(),
		},
		"missing volume ID": {
			output: &ec2sdk.FailoverVolumesOutput{
				VolumeFailovers: []awstypes.VolumeFailoverInfo{{
					SourceActiveAvailabilityZone: aws.String("test-zone-a"),
					TargetActiveAvailabilityZone: aws.String("test-zone-b"),
				}},
			},
			sourceAZ: "test-zone-a",
			wantErr:  "failover item 0 has no volume ID",
		},
		"missing target": {
			output: &ec2sdk.FailoverVolumesOutput{
				VolumeFailovers: []awstypes.VolumeFailoverInfo{{
					SourceActiveAvailabilityZone: aws.String("test-zone-a"),
					VolumeId:                     aws.String("vol-12345678"),
				}},
			},
			sourceAZ: "test-zone-a",
			wantErr:  `volume "vol-12345678" has no target active Availability Zone`,
		},
		"duplicate volume": {
			output: &ec2sdk.FailoverVolumesOutput{
				VolumeFailovers: []awstypes.VolumeFailoverInfo{
					{
						SourceActiveAvailabilityZone:   aws.String("test-zone-a"),
						SourceStandbyAvailabilityZones: []awstypes.FailoverAvailabilityZone{{AvailabilityZone: aws.String("test-zone-b")}},
						TargetActiveAvailabilityZone:   aws.String("test-zone-b"),
						TargetStandbyAvailabilityZones: []awstypes.FailoverAvailabilityZone{{AvailabilityZone: aws.String("test-zone-a")}},
						VolumeId:                       aws.String("vol-12345678"),
					},
					{
						SourceActiveAvailabilityZone:   aws.String("test-zone-a"),
						SourceStandbyAvailabilityZones: []awstypes.FailoverAvailabilityZone{{AvailabilityZoneId: aws.String("test-zone-id-b")}},
						TargetActiveAvailabilityZoneId: aws.String("test-zone-id-b"),
						TargetStandbyAvailabilityZones: []awstypes.FailoverAvailabilityZone{{AvailabilityZone: aws.String("test-zone-a")}},
						VolumeId:                       aws.String("vol-12345678"),
					},
				},
			},
			sourceAZ: "test-zone-a",
			wantErr:  `volume "vol-12345678" appears more than once`,
		},
		"multiple volumes for volume selector": {
			output: &ec2sdk.FailoverVolumesOutput{
				VolumeFailovers: []awstypes.VolumeFailoverInfo{
					{
						SourceActiveAvailabilityZone:   aws.String("test-zone-a"),
						SourceStandbyAvailabilityZones: []awstypes.FailoverAvailabilityZone{{AvailabilityZone: aws.String("test-zone-b")}},
						TargetActiveAvailabilityZone:   aws.String("test-zone-b"),
						TargetStandbyAvailabilityZones: []awstypes.FailoverAvailabilityZone{{AvailabilityZone: aws.String("test-zone-a")}},
						VolumeId:                       aws.String("vol-12345678"),
					},
					{
						SourceActiveAvailabilityZone:   aws.String("test-zone-a"),
						SourceStandbyAvailabilityZones: []awstypes.FailoverAvailabilityZone{{AvailabilityZone: aws.String("test-zone-b")}},
						TargetActiveAvailabilityZone:   aws.String("test-zone-b"),
						TargetStandbyAvailabilityZones: []awstypes.FailoverAvailabilityZone{{AvailabilityZone: aws.String("test-zone-a")}},
						VolumeId:                       aws.String("vol-87654321"),
					},
				},
			},
			requestedVolumeID: "vol-12345678",
			sourceAZ:          "test-zone-a",
			wantErr:           "volume-level response contains 2 volumes",
		},
		"unexpected requested volume": {
			output: &ec2sdk.FailoverVolumesOutput{
				VolumeFailovers: []awstypes.VolumeFailoverInfo{{
					SourceActiveAvailabilityZone:   aws.String("test-zone-a"),
					TargetActiveAvailabilityZone:   aws.String("test-zone-b"),
					TargetStandbyAvailabilityZones: []awstypes.FailoverAvailabilityZone{{AvailabilityZone: aws.String("test-zone-a")}},
					VolumeId:                       aws.String("vol-87654321"),
				}},
			},
			requestedVolumeID: "vol-12345678",
			sourceAZ:          "test-zone-a",
			wantErr:           `response contains volume "vol-87654321" instead of requested volume "vol-12345678"`,
		},
		"unexpected source": {
			output: &ec2sdk.FailoverVolumesOutput{
				VolumeFailovers: []awstypes.VolumeFailoverInfo{{
					SourceActiveAvailabilityZone:   aws.String("test-zone-c"),
					TargetActiveAvailabilityZone:   aws.String("test-zone-b"),
					TargetStandbyAvailabilityZones: []awstypes.FailoverAvailabilityZone{{AvailabilityZone: aws.String("test-zone-a")}},
					VolumeId:                       aws.String("vol-12345678"),
				}},
			},
			sourceAZ: "test-zone-a",
			wantErr:  `volume "vol-12345678" reports an unexpected source active Availability Zone`,
		},
		"source remains active": {
			output: &ec2sdk.FailoverVolumesOutput{
				VolumeFailovers: []awstypes.VolumeFailoverInfo{{
					SourceActiveAvailabilityZone:   aws.String("test-zone-a"),
					TargetActiveAvailabilityZone:   aws.String("test-zone-a"),
					TargetStandbyAvailabilityZones: []awstypes.FailoverAvailabilityZone{{AvailabilityZone: aws.String("test-zone-b")}},
					VolumeId:                       aws.String("vol-12345678"),
				}},
			},
			sourceAZ: "test-zone-a",
			wantErr:  `volume "vol-12345678" reports the source as the target active Availability Zone`,
		},
		"source not target standby": {
			output: &ec2sdk.FailoverVolumesOutput{
				VolumeFailovers: []awstypes.VolumeFailoverInfo{{
					SourceActiveAvailabilityZoneId: aws.String("test-zone-id-a"),
					SourceStandbyAvailabilityZones: []awstypes.FailoverAvailabilityZone{{AvailabilityZoneId: aws.String("test-zone-id-b")}},
					TargetActiveAvailabilityZoneId: aws.String("test-zone-id-b"),
					TargetStandbyAvailabilityZones: []awstypes.FailoverAvailabilityZone{{AvailabilityZoneId: aws.String("test-zone-id-c")}},
					VolumeId:                       aws.String("vol-12345678"),
				}},
			},
			sourceAZID: "test-zone-id-a",
			wantErr:    `volume "vol-12345678" does not report the source as a target standby Availability Zone`,
		},
		"target not source standby": {
			output: &ec2sdk.FailoverVolumesOutput{
				VolumeFailovers: []awstypes.VolumeFailoverInfo{{
					SourceActiveAvailabilityZone:   aws.String("test-zone-a"),
					SourceStandbyAvailabilityZones: []awstypes.FailoverAvailabilityZone{{AvailabilityZone: aws.String("test-zone-c")}},
					TargetActiveAvailabilityZone:   aws.String("test-zone-b"),
					TargetStandbyAvailabilityZones: []awstypes.FailoverAvailabilityZone{{AvailabilityZone: aws.String("test-zone-a")}},
					VolumeId:                       aws.String("vol-12345678"),
				}},
			},
			sourceAZ: "test-zone-a",
			wantErr:  `volume "vol-12345678" does not report the target active Availability Zone as a source standby`,
		},
		"missing target standby": {
			output: &ec2sdk.FailoverVolumesOutput{
				VolumeFailovers: []awstypes.VolumeFailoverInfo{{
					SourceActiveAvailabilityZone:   aws.String("test-zone-a"),
					SourceStandbyAvailabilityZones: []awstypes.FailoverAvailabilityZone{{AvailabilityZone: aws.String("test-zone-b")}},
					TargetActiveAvailabilityZone:   aws.String("test-zone-b"),
					VolumeId:                       aws.String("vol-12345678"),
				}},
			},
			sourceAZ: "test-zone-a",
			wantErr:  `volume "vol-12345678" has no target standby Availability Zone`,
		},
		"complete target without source fields": {
			output: &ec2sdk.FailoverVolumesOutput{
				VolumeFailovers: []awstypes.VolumeFailoverInfo{{
					TargetActiveAvailabilityZone:   aws.String("test-zone-b"),
					TargetStandbyAvailabilityZones: []awstypes.FailoverAvailabilityZone{{AvailabilityZone: aws.String("test-zone-a")}},
					VolumeId:                       aws.String("vol-12345678"),
				}},
			},
			sourceAZ: "test-zone-a",
			want: map[string]failoverVolumeTarget{
				"vol-12345678": {
					activeAvailabilityZone:   failoverAvailabilityZone{availabilityZone: "test-zone-b"},
					standbyAvailabilityZones: []failoverAvailabilityZone{{availabilityZone: "test-zone-a"}},
				},
			},
		},
		"valid": {
			output: &ec2sdk.FailoverVolumesOutput{
				VolumeFailovers: []awstypes.VolumeFailoverInfo{
					{
						SourceActiveAvailabilityZone:   aws.String("test-zone-a"),
						SourceStandbyAvailabilityZones: []awstypes.FailoverAvailabilityZone{{AvailabilityZone: aws.String("test-zone-b")}},
						VolumeId:                       aws.String("vol-12345678"),
						TargetActiveAvailabilityZone:   aws.String("test-zone-b"),
						TargetActiveAvailabilityZoneId: aws.String("test-zone-id-b"),
						TargetStandbyAvailabilityZones: []awstypes.FailoverAvailabilityZone{{
							AvailabilityZone: aws.String("test-zone-a"),
						}},
					},
					{
						SourceActiveAvailabilityZone:   aws.String("test-zone-a"),
						SourceStandbyAvailabilityZones: []awstypes.FailoverAvailabilityZone{{AvailabilityZoneId: aws.String("test-zone-id-c")}},
						VolumeId:                       aws.String("vol-87654321"),
						TargetActiveAvailabilityZoneId: aws.String("test-zone-id-c"),
						TargetStandbyAvailabilityZones: []awstypes.FailoverAvailabilityZone{{
							AvailabilityZone: aws.String("test-zone-a"),
						}},
					},
				},
			},
			sourceAZ: "test-zone-a",
			want: map[string]failoverVolumeTarget{
				"vol-12345678": {
					activeAvailabilityZone: failoverAvailabilityZone{
						availabilityZone:   "test-zone-b",
						availabilityZoneID: "test-zone-id-b",
					},
					standbyAvailabilityZones: []failoverAvailabilityZone{{
						availabilityZone: "test-zone-a",
					}},
				},
				"vol-87654321": {
					activeAvailabilityZone: failoverAvailabilityZone{
						availabilityZoneID: "test-zone-id-c",
					},
					standbyAvailabilityZones: []failoverAvailabilityZone{{
						availabilityZone: "test-zone-a",
					}},
				},
			},
		},
		"valid volume by Availability Zone ID": {
			output: &ec2sdk.FailoverVolumesOutput{
				VolumeFailovers: []awstypes.VolumeFailoverInfo{{
					SourceActiveAvailabilityZoneId: aws.String("test-zone-id-a"),
					SourceStandbyAvailabilityZones: []awstypes.FailoverAvailabilityZone{{
						AvailabilityZoneId: aws.String("test-zone-id-b"),
					}},
					TargetActiveAvailabilityZoneId: aws.String("test-zone-id-b"),
					TargetStandbyAvailabilityZones: []awstypes.FailoverAvailabilityZone{{
						AvailabilityZoneId: aws.String("test-zone-id-a"),
					}},
					VolumeId: aws.String("vol-12345678"),
				}},
			},
			requestedVolumeID: "vol-12345678",
			sourceAZID:        "test-zone-id-a",
			want: map[string]failoverVolumeTarget{
				"vol-12345678": {
					activeAvailabilityZone: failoverAvailabilityZone{
						availabilityZoneID: "test-zone-id-b",
					},
					standbyAvailabilityZones: []failoverAvailabilityZone{{
						availabilityZoneID: "test-zone-id-a",
					}},
				},
			},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := failoverVolumeTargets(test.output, test.requestedVolumeID, test.sourceAZ, test.sourceAZID)
			if test.wantErr != "" {
				if err == nil || err.Error() != test.wantErr {
					t.Fatalf("failoverVolumeTargets() error = %v, want %q", err, test.wantErr)
				}
			} else if err != nil {
				t.Fatalf("failoverVolumeTargets() error = %v, want nil", err)
			}
			if !reflect.DeepEqual(got, test.want) {
				t.Errorf("failoverVolumeTargets() = %#v, want %#v", got, test.want)
			}
		})
	}
}

func TestFailoverVolumesProgressFor(t *testing.T) {
	t.Parallel()

	targets := map[string]failoverVolumeTarget{
		"vol-aaaaaaaa": {
			activeAvailabilityZone: failoverAvailabilityZone{
				availabilityZone:   "test-zone-b",
				availabilityZoneID: "test-zone-id-b",
			},
			standbyAvailabilityZones: []failoverAvailabilityZone{{
				availabilityZone:   "test-zone-a",
				availabilityZoneID: "test-zone-id-a",
			}},
		},
		"vol-bbbbbbbb": {
			activeAvailabilityZone: failoverAvailabilityZone{
				availabilityZoneID: "test-zone-id-c",
			},
			standbyAvailabilityZones: []failoverAvailabilityZone{{
				availabilityZoneID: "test-zone-id-a",
			}},
		},
		"vol-cccccccc": {
			activeAvailabilityZone: failoverAvailabilityZone{
				availabilityZone: "test-zone-d",
			},
			standbyAvailabilityZones: []failoverAvailabilityZone{{
				availabilityZone: "test-zone-a",
			}},
		},
	}

	volumes := []awstypes.Volume{
		{
			AvailabilityZone:   aws.String("test-zone-b"),
			AvailabilityZoneId: aws.String("test-zone-id-b"),
			MultiAvailabilityZoneConfiguration: &awstypes.MultiAvailabilityZoneVolumeConfiguration{
				StandbyAvailabilityZones: []awstypes.StandbyVolumeAvailabilityZone{{
					AvailabilityZone:   aws.String("test-zone-a"),
					AvailabilityZoneId: aws.String("test-zone-id-a"),
				}},
			},
			State:    awstypes.VolumeStateError,
			VolumeId: aws.String("vol-aaaaaaaa"),
		},
		{
			AvailabilityZoneId: aws.String("test-zone-id-a"),
			State:              awstypes.VolumeStateAvailable,
			VolumeId:           aws.String("vol-bbbbbbbb"),
		},
	}

	got := failoverVolumesProgressFor(volumes, targets)
	if got.matchedVolumeCount != 0 {
		t.Errorf("matched volume count = %d, want 0", got.matchedVolumeCount)
	}
	wantPending := []string{"vol-aaaaaaaa", "vol-bbbbbbbb", "vol-cccccccc"}
	if !reflect.DeepEqual(got.pendingVolumeIDs, wantPending) {
		t.Errorf("pending volume IDs = %v, want %v", got.pendingVolumeIDs, wantPending)
	}

	volumes[0].State = awstypes.VolumeStateAvailable
	got = failoverVolumesProgressFor(volumes, targets)
	if got.matchedVolumeCount != 1 {
		t.Errorf("matched volume count after recovery = %d, want 1", got.matchedVolumeCount)
	}
	wantPending = []string{"vol-bbbbbbbb", "vol-cccccccc"}
	if !reflect.DeepEqual(got.pendingVolumeIDs, wantPending) {
		t.Errorf("pending volume IDs after recovery = %v, want %v", got.pendingVolumeIDs, wantPending)
	}

	volumes[1].AvailabilityZoneId = aws.String("test-zone-id-c")
	volumes[1].MultiAvailabilityZoneConfiguration = &awstypes.MultiAvailabilityZoneVolumeConfiguration{
		StandbyAvailabilityZones: []awstypes.StandbyVolumeAvailabilityZone{{
			AvailabilityZoneId: aws.String("test-zone-id-b"),
		}},
	}
	got = failoverVolumesProgressFor(volumes, targets)
	if got.matchedVolumeCount != 1 {
		t.Errorf("matched volume count with incomplete standby topology = %d, want 1", got.matchedVolumeCount)
	}
	if !reflect.DeepEqual(got.pendingVolumeIDs, wantPending) {
		t.Errorf("pending volume IDs with incomplete standby topology = %v, want %v", got.pendingVolumeIDs, wantPending)
	}

	volumes[1].MultiAvailabilityZoneConfiguration.StandbyAvailabilityZones[0].AvailabilityZoneId = aws.String("test-zone-id-a")
	got = failoverVolumesProgressFor(volumes, targets)
	if got.matchedVolumeCount != 2 {
		t.Errorf("matched volume count with a missing volume = %d, want 2", got.matchedVolumeCount)
	}
	wantPending = []string{"vol-cccccccc"}
	if !reflect.DeepEqual(got.pendingVolumeIDs, wantPending) {
		t.Errorf("pending volume IDs with a missing volume = %v, want %v", got.pendingVolumeIDs, wantPending)
	}

	volumes = append(volumes, awstypes.Volume{
		AvailabilityZone: aws.String("test-zone-d"),
		MultiAvailabilityZoneConfiguration: &awstypes.MultiAvailabilityZoneVolumeConfiguration{
			StandbyAvailabilityZones: []awstypes.StandbyVolumeAvailabilityZone{{
				AvailabilityZone: aws.String("test-zone-a"),
			}},
		},
		State:    awstypes.VolumeStateInUse,
		VolumeId: aws.String("vol-cccccccc"),
	})
	got = failoverVolumesProgressFor(volumes, targets)
	if got.matchedVolumeCount != len(targets) {
		t.Errorf("matched volume count after all volumes complete = %d, want %d", got.matchedVolumeCount, len(targets))
	}
	if len(got.pendingVolumeIDs) != 0 {
		t.Errorf("pending volume IDs after all volumes complete = %v, want none", got.pendingVolumeIDs)
	}
}

func TestFailoverVolumesProgressForComplete(t *testing.T) {
	t.Parallel()

	targets := map[string]failoverVolumeTarget{
		"vol-aaaaaaaa": {
			activeAvailabilityZone: failoverAvailabilityZone{
				availabilityZone: "test-zone-b",
			},
			standbyAvailabilityZones: []failoverAvailabilityZone{{
				availabilityZone: "test-zone-a",
			}},
		},
		"vol-bbbbbbbb": {
			activeAvailabilityZone: failoverAvailabilityZone{
				availabilityZoneID: "test-zone-id-c",
			},
			standbyAvailabilityZones: []failoverAvailabilityZone{{
				availabilityZoneID: "test-zone-id-a",
			}},
		},
	}
	volumes := []awstypes.Volume{
		{
			AvailabilityZone: aws.String("test-zone-b"),
			MultiAvailabilityZoneConfiguration: &awstypes.MultiAvailabilityZoneVolumeConfiguration{
				StandbyAvailabilityZones: []awstypes.StandbyVolumeAvailabilityZone{{
					AvailabilityZone: aws.String("test-zone-a"),
				}},
			},
			State:    awstypes.VolumeStateAvailable,
			VolumeId: aws.String("vol-aaaaaaaa"),
		},
		{
			AvailabilityZoneId: aws.String("test-zone-id-c"),
			MultiAvailabilityZoneConfiguration: &awstypes.MultiAvailabilityZoneVolumeConfiguration{
				StandbyAvailabilityZones: []awstypes.StandbyVolumeAvailabilityZone{{
					AvailabilityZoneId: aws.String("test-zone-id-a"),
				}},
			},
			State:    awstypes.VolumeStateInUse,
			VolumeId: aws.String("vol-bbbbbbbb"),
		},
	}

	got := failoverVolumesProgressFor(volumes, targets)
	if got.matchedVolumeCount != len(targets) {
		t.Errorf("matched volume count = %d, want %d", got.matchedVolumeCount, len(targets))
	}
	if len(got.pendingVolumeIDs) != 0 {
		t.Errorf("pending volume IDs = %v, want none", got.pendingVolumeIDs)
	}
}

func TestFailoverSelectionAlreadyCompletedForVolumes(t *testing.T) {
	t.Parallel()

	volume := awstypes.Volume{
		AvailabilityZone:   aws.String("test-zone-b"),
		AvailabilityZoneId: aws.String("test-zone-id-b"),
		MultiAvailabilityZoneConfiguration: &awstypes.MultiAvailabilityZoneVolumeConfiguration{
			StandbyAvailabilityZones: []awstypes.StandbyVolumeAvailabilityZone{{
				AvailabilityZone:   aws.String("test-zone-a"),
				AvailabilityZoneId: aws.String("test-zone-id-a"),
			}},
		},
		State: awstypes.VolumeStateAvailable,
	}

	if !failoverSelectionAlreadyCompletedForVolumes([]awstypes.Volume{volume}, "test-zone-a", "") {
		t.Error("source Availability Zone name in standby topology is not complete")
	}
	if !failoverSelectionAlreadyCompletedForVolumes([]awstypes.Volume{volume}, "", "test-zone-id-a") {
		t.Error("source Availability Zone ID in standby topology is not complete")
	}
	if failoverSelectionAlreadyCompletedForVolumes([]awstypes.Volume{volume}, "test-zone-b", "") {
		t.Error("source Availability Zone that is still active is complete")
	}

	volume.State = awstypes.VolumeStateError
	if failoverSelectionAlreadyCompletedForVolumes([]awstypes.Volume{volume}, "test-zone-a", "") {
		t.Error("volume in an unusable state is complete")
	}

	volume.MultiAvailabilityZoneConfiguration = nil
	if failoverSelectionAlreadyCompletedForVolumes([]awstypes.Volume{volume}, "test-zone-a", "") {
		t.Error("single-AZ volume is complete")
	}
}

func failoverVolumesTestConfig(t *testing.T, values map[string]any) tfsdk.Config {
	t.Helper()

	var response action.SchemaResponse
	(&failoverVolumesAction{}).Schema(t.Context(), action.SchemaRequest{}, &response)
	configSchema := response.Schema
	configSchema.Attributes[names.AttrRegion] = actionschema.StringAttribute{Optional: true}
	configType := configSchema.Type().TerraformType(t.Context())
	objectType, ok := configType.(tftypes.Object)
	if !ok {
		t.Fatalf("configuration type is %T, want tftypes.Object", configType)
	}
	configValues := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		configValues[name] = tftypes.NewValue(attributeType, nil)
	}
	for name, value := range values {
		attributeType, ok := objectType.AttributeTypes[name]
		if !ok {
			t.Fatalf("configuration schema has no attribute %q", name)
		}
		configValues[name] = tftypes.NewValue(attributeType, value)
	}

	return tfsdk.Config{
		Raw:    tftypes.NewValue(configType, configValues),
		Schema: configSchema,
	}
}

// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package lambda

import (
	"testing"

	awstypes "github.com/aws/aws-sdk-go-v2/service/lambda/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestEventSourceMappingLoggingConfig(t *testing.T) {
	s := resourceEventSourceMapping().SchemaFunc()
	block := s["logging_config"]
	if !block.Optional || !block.Computed || block.MaxItems != 1 {
		t.Fatal("expected an optional, computed singleton logging_config")
	}
	level := block.Elem.(*schema.Resource).Schema["system_log_level"]
	if !level.Required || !level.ValidateDiagFunc("ERROR", nil).HasError() {
		t.Fatal("expected a required system_log_level rejecting ERROR")
	}

	for _, value := range []string{"DEBUG", "INFO", "WARN"} {
		t.Run(value, func(t *testing.T) {
			if diags := level.ValidateDiagFunc(value, nil); diags.HasError() {
				t.Fatal(diags)
			}
			d := schema.TestResourceDataRaw(t, s, map[string]any{
				"event_source_arn": "arn:aws:kafka:us-east-1:123456789012:cluster/test/id",
			})
			config, err := expandEventSourceMappingLoggingConfig(d)
			if err != nil || config != nil {
				t.Fatalf("omitted logging_config returned %v, %v", config, err)
			}
			want := &awstypes.EventSourceMappingLoggingConfig{SystemLogLevel: awstypes.EventSourceMappingSystemLogLevel(value)}
			if err := d.Set("logging_config", flattenEventSourceMappingLoggingConfig(want)); err != nil {
				t.Fatal(err)
			}
			got, err := expandEventSourceMappingLoggingConfig(d)
			if err != nil || got == nil || got.SystemLogLevel != want.SystemLogLevel {
				t.Fatalf("round trip for %s returned %v, %v", value, got, err)
			}
		})
	}

	for _, config := range []*awstypes.EventSourceMappingLoggingConfig{nil, {}} {
		if got := flattenEventSourceMappingLoggingConfig(config); len(got) != 0 {
			t.Fatalf("expected absent logging_config, got %v", got)
		}
	}

	kafka := schema.TestResourceDataRaw(t, s, map[string]any{
		"self_managed_event_source": []any{map[string]any{
			"endpoints": map[string]any{"KAFKA_BOOTSTRAP_SERVERS": "broker.example.com:9092"},
		}},
		"logging_config": []any{map[string]any{"system_log_level": "WARN"}},
	})
	if got, err := expandEventSourceMappingLoggingConfig(kafka); err != nil || got == nil || got.SystemLogLevel != "WARN" {
		t.Fatalf("self-managed Kafka logging_config returned %v, %v", got, err)
	}
	if err := kafka.Set("logging_config", flattenEventSourceMappingLoggingConfig(nil)); err != nil {
		t.Fatal(err)
	}
	if got, err := expandEventSourceMappingLoggingConfig(kafka); err != nil || got != nil {
		t.Fatalf("cleared logging_config returned %v, %v", got, err)
	}

	d := schema.TestResourceDataRaw(t, s, map[string]any{
		"event_source_arn": "arn:aws:sqs:us-east-1:123456789012:test",
		"logging_config":   []any{map[string]any{"system_log_level": "INFO"}},
	})
	if got, err := expandEventSourceMappingLoggingConfig(d); err == nil || got != nil {
		t.Fatalf("expected SQS logging_config rejection, got %v, %v", got, err)
	}
}

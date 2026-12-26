// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package bedrockdataautomation

import (
	"slices"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	awstypes "github.com/aws/aws-sdk-go-v2/service/bedrockdataautomation/types"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
)

func TestProjectFlattenBlueprintOrder(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	first := awstypes.BlueprintItem{
		BlueprintArn:     aws.String("arn:aws:bedrock:us-east-1:123456789012:blueprint/bbbbbbbbbbbb"),
		BlueprintStage:   awstypes.BlueprintStageLive,
		BlueprintVersion: aws.String("1"),
	}
	second := awstypes.BlueprintItem{
		BlueprintArn:     aws.String("arn:aws:bedrock:us-east-1:123456789012:blueprint/aaaaaaaaaaaa"),
		BlueprintStage:   awstypes.BlueprintStageLive,
		BlueprintVersion: aws.String("1"),
	}

	newVersion := first
	newVersion.BlueprintVersion = aws.String("2")
	added := first
	added.BlueprintArn = aws.String("arn:aws:bedrock:us-east-1:123456789012:blueprint/cccccccccccc")
	removed := first
	removed.BlueprintArn = aws.String("arn:aws:bedrock:us-east-1:123456789012:blueprint/dddddddddddd")

	tests := map[string]struct {
		prior, response, want []awstypes.BlueprintItem
	}{
		"AWS returns ARN order": {
			prior:    []awstypes.BlueprintItem{first, second},
			response: []awstypes.BlueprintItem{second, first},
			want:     []awstypes.BlueprintItem{first, second},
		},
		"same ARN with different versions": {
			prior:    []awstypes.BlueprintItem{newVersion, second, first},
			response: []awstypes.BlueprintItem{second, first, newVersion},
			want:     []awstypes.BlueprintItem{newVersion, second, first},
		},
		"remote additions, removals and updates": {
			prior:    []awstypes.BlueprintItem{first, removed, second},
			response: []awstypes.BlueprintItem{second, newVersion, added},
			want:     []awstypes.BlueprintItem{newVersion, second, added},
		},
		"import without prior state": {
			response: []awstypes.BlueprintItem{second, first},
			want:     []awstypes.BlueprintItem{second, first},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var data projectResourceModel
			if tt.prior != nil {
				prior := awstypes.CustomOutputConfiguration{Blueprints: tt.prior}
				if diags := flex.Flatten(ctx, &prior, &data.CustomOutputConfiguration); diags.HasError() {
					t.Fatalf("flattening prior configuration: %v", diags)
				}
			}

			project := awstypes.DataAutomationProject{
				CustomOutputConfiguration: &awstypes.CustomOutputConfiguration{
					Blueprints: slices.Clone(tt.response),
				},
			}
			if diags := (&projectResource{}).flatten(ctx, &project, &data); diags.HasError() {
				t.Fatalf("flattening project: %v", diags)
			}

			var got awstypes.CustomOutputConfiguration
			if diags := flex.Expand(ctx, data.CustomOutputConfiguration, &got); diags.HasError() {
				t.Fatalf("expanding project configuration: %v", diags)
			}
			opt := cmpopts.IgnoreUnexported(awstypes.BlueprintItem{})
			if diff := cmp.Diff(tt.want, got.Blueprints, opt); diff != "" {
				t.Errorf("unexpected blueprints (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(tt.response, project.CustomOutputConfiguration.Blueprints, opt); diff != "" {
				t.Errorf("API response was modified (-want +got):\n%s", diff)
			}
		})
	}
}

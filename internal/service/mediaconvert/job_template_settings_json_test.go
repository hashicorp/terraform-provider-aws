// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mediaconvert

import (
	"go/token"
	"os"
	"path/filepath"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	awstypes "github.com/aws/aws-sdk-go-v2/service/mediaconvert/types"
	"github.com/google/go-cmp/cmp"
	tfjson "github.com/hashicorp/terraform-provider-aws/internal/json"
)

func TestExpandJobTemplateSettingsJSON(t *testing.T) {
	t.Parallel()

	settings := &awstypes.JobTemplateSettings{
		AdAvailOffset: aws.Int32(0),
		Inputs: []awstypes.InputTemplate{
			{
				AudioSelectors: map[string]awstypes.AudioSelector{
					"Audio Selector 1": {
						DefaultSelection: awstypes.AudioDefaultSelectionDefault,
						Tracks:           []int32{1, 2},
					},
				},
				TimecodeSource: awstypes.InputTimecodeSourceZerobased,
			},
		},
		OutputGroups: []awstypes.OutputGroup{
			{
				Name: aws.String("File Group"),
				OutputGroupSettings: &awstypes.OutputGroupSettings{
					Type: awstypes.OutputGroupTypeFileGroupSettings,
				},
				Outputs: []awstypes.Output{
					{
						VideoDescription: &awstypes.VideoDescription{
							CodecSettings: &awstypes.VideoCodecSettings{
								Codec: awstypes.VideoCodecH264,
								H264Settings: &awstypes.H264Settings{
									GopSize:         aws.Float64(2.5),
									RateControlMode: awstypes.H264RateControlModeQvbr,
								},
							},
						},
					},
				},
			},
		},
	}

	testCases := map[string]struct {
		input   string
		want    *awstypes.JobTemplateSettings
		wantErr bool
	}{
		"empty string": {
			input:   "",
			wantErr: true,
		},
		"invalid JSON": {
			input:   `{"Inputs":`,
			wantErr: true,
		},
		"unknown field": {
			input:   `{"OutputGroup":[]}`,
			wantErr: true,
		},
		"wrong type": {
			input:   `{"AdAvailOffset":"zero"}`,
			wantErr: true,
		},
		"empty object": {
			input: `{}`,
			want:  &awstypes.JobTemplateSettings{},
		},
		"PascalCase keys": {
			input: `{
  "AdAvailOffset": 0,
  "Inputs": [{
    "AudioSelectors": {"Audio Selector 1": {"DefaultSelection": "DEFAULT", "Tracks": [1, 2]}},
    "TimecodeSource": "ZEROBASED"
  }],
  "OutputGroups": [{
    "Name": "File Group",
    "OutputGroupSettings": {"Type": "FILE_GROUP_SETTINGS"},
    "Outputs": [{
      "VideoDescription": {"CodecSettings": {"Codec": "H_264", "H264Settings": {"GopSize": 2.5, "RateControlMode": "QVBR"}}}
    }]
  }]
}`,
			want: settings,
		},
		// API documentation uses camelCase wire names.
		"camelCase keys": {
			input: `{
  "adAvailOffset": 0,
  "inputs": [{
    "audioSelectors": {"Audio Selector 1": {"defaultSelection": "DEFAULT", "tracks": [1, 2]}},
    "timecodeSource": "ZEROBASED"
  }],
  "outputGroups": [{
    "name": "File Group",
    "outputGroupSettings": {"type": "FILE_GROUP_SETTINGS"},
    "outputs": [{
      "videoDescription": {"codecSettings": {"codec": "H_264", "h264Settings": {"gopSize": 2.5, "rateControlMode": "QVBR"}}}
    }]
  }]
}`,
			want: settings,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := expandJobTemplateSettingsJSON(tc.input)
			if (err != nil) != tc.wantErr {
				t.Fatalf("expandJobTemplateSettingsJSON() error = %v, wantErr %v", err, tc.wantErr)
			}
			if diff := cmp.Diff(tc.want, got, ignoreUnexportedFields); diff != "" {
				t.Errorf("unexpected diff (+got, -want): %s", diff)
			}
		})
	}
}

func TestFlattenJobTemplateSettingsJSON(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		input *awstypes.JobTemplateSettings
		want  string
	}{
		"empty": {
			input: &awstypes.JobTemplateSettings{},
			want:  `{}`,
		},
		"populated": {
			input: &awstypes.JobTemplateSettings{
				AdAvailOffset: aws.Int32(0),
				Inputs: []awstypes.InputTemplate{
					{
						AudioSelectors: map[string]awstypes.AudioSelector{
							"Audio Selector 1": {
								DefaultSelection: awstypes.AudioDefaultSelectionDefault,
							},
						},
						VideoSelector: &awstypes.VideoSelector{},
					},
				},
				OutputGroups: []awstypes.OutputGroup{
					{
						OutputGroupSettings: &awstypes.OutputGroupSettings{
							FileGroupSettings: &awstypes.FileGroupSettings{
								Destination: aws.String("s3://example-bucket/"),
							},
							Type: awstypes.OutputGroupTypeFileGroupSettings,
						},
						Outputs: []awstypes.Output{},
					},
				},
			},
			want: `{"AdAvailOffset":0,"Inputs":[{"AudioSelectors":{"Audio Selector 1":{"DefaultSelection":"DEFAULT"}},"VideoSelector":{}}],"OutputGroups":[{"OutputGroupSettings":{"FileGroupSettings":{"Destination":"s3://example-bucket/"},"Type":"FILE_GROUP_SETTINGS"},"Outputs":[]}]}`,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := flattenJobTemplateSettingsJSON(tc.input)
			if err != nil {
				t.Fatalf("flattenJobTemplateSettingsJSON() error = %v", err)
			}
			if got != tc.want {
				t.Errorf("flattenJobTemplateSettingsJSON() = %s, want %s", got, tc.want)
			}
		})
	}
}

func TestJobTemplateSettingsJSON_roundTrip(t *testing.T) {
	t.Parallel()

	files, err := filepath.Glob(filepath.Join("testdata", "JobTemplateSettings", "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no test data files found")
	}

	for _, file := range files {
		t.Run(filepath.Base(file), func(t *testing.T) {
			t.Parallel()

			b, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			input := string(b)

			apiObject, err := expandJobTemplateSettingsJSON(input)
			if err != nil {
				t.Fatalf("expandJobTemplateSettingsJSON() error = %v", err)
			}

			output, err := flattenJobTemplateSettingsJSON(apiObject)
			if err != nil {
				t.Fatalf("flattenJobTemplateSettingsJSON() error = %v", err)
			}

			if !tfjson.EqualStrings(input, output) {
				t.Errorf("round trip is not semantically equal\ninput:  %s\noutput: %s", input, output)
			}

			again, err := expandJobTemplateSettingsJSON(output)
			if err != nil {
				t.Fatalf("expandJobTemplateSettingsJSON() error = %v", err)
			}
			if diff := cmp.Diff(apiObject, again, ignoreUnexportedFields); diff != "" {
				t.Errorf("unexpected diff (+got, -want): %s", diff)
			}
		})
	}
}

func TestJobTemplateSettingsJSONEquivalent(t *testing.T) {
	t.Parallel()

	const canonical = `{"OutputGroups":[{"Name":"File Group","OutputGroupSettings":{"Type":"FILE_GROUP_SETTINGS"}}]}`
	const camelCase = `{"outputGroups":[{"name":"File Group","outputGroupSettings":{"type":"FILE_GROUP_SETTINGS"}}]}`

	testCases := map[string]struct {
		a, b string
		want bool
	}{
		"empty": {
			a:    "",
			b:    canonical,
			want: false,
		},
		"invalid": {
			a:    `{"OutputGroup":[]}`,
			b:    canonical,
			want: false,
		},
		"identical": {
			a:    canonical,
			b:    canonical,
			want: true,
		},
		"formatting and key order": {
			a: `{
  "OutputGroups": [{"OutputGroupSettings": {"Type": "FILE_GROUP_SETTINGS"}, "Name": "File Group"}]
}`,
			b:    canonical,
			want: true,
		},
		"camelCase keys": {
			a:    camelCase,
			b:    canonical,
			want: true,
		},
		"neither canonical": {
			a: `{
  "outputGroups": [{"outputGroupSettings": {"type": "FILE_GROUP_SETTINGS"}, "name": "File Group"}]
}`,
			b:    camelCase,
			want: true,
		},
		"different value": {
			a:    `{"OutputGroups":[{"Name":"Apple HLS","OutputGroupSettings":{"Type":"FILE_GROUP_SETTINGS"}}]}`,
			b:    canonical,
			want: false,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if got := jobTemplateSettingsJSONEquivalent(tc.a, tc.b); got != tc.want {
				t.Errorf("jobTemplateSettingsJSONEquivalent(a, b) = %t, want %t", got, tc.want)
			}
			if got := jobTemplateSettingsJSONEquivalent(tc.b, tc.a); got != tc.want {
				t.Errorf("jobTemplateSettingsJSONEquivalent(b, a) = %t, want %t", got, tc.want)
			}
		})
	}
}

var ignoreUnexportedFields = cmp.FilterPath(func(p cmp.Path) bool {
	sf, ok := p.Last().(cmp.StructField)
	return ok && !token.IsExported(sf.Name())
}, cmp.Ignore())

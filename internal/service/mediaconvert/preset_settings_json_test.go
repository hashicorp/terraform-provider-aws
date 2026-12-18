// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mediaconvert

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	awstypes "github.com/aws/aws-sdk-go-v2/service/mediaconvert/types"
	"github.com/google/go-cmp/cmp"
	tfjson "github.com/hashicorp/terraform-provider-aws/internal/json"
)

func TestExpandPresetSettingsJSON(t *testing.T) {
	t.Parallel()

	settings := &awstypes.PresetSettings{
		AudioDescriptions: []awstypes.AudioDescription{
			{
				CodecSettings: &awstypes.AudioCodecSettings{
					Codec: awstypes.AudioCodecAac,
					AacSettings: &awstypes.AacSettings{
						Bitrate:    aws.Int32(96000),
						CodingMode: awstypes.AacCodingModeCodingMode20,
					},
				},
			},
		},
		ContainerSettings: &awstypes.ContainerSettings{
			Container: awstypes.ContainerTypeMp4,
		},
		VideoDescription: &awstypes.VideoDescription{
			Width: aws.Int32(1280),
			CodecSettings: &awstypes.VideoCodecSettings{
				Codec: awstypes.VideoCodecH264,
				H264Settings: &awstypes.H264Settings{
					GopSize:         aws.Float64(2.5),
					RateControlMode: awstypes.H264RateControlModeQvbr,
				},
			},
		},
	}

	testCases := map[string]struct {
		input   string
		want    *awstypes.PresetSettings
		wantErr bool
	}{
		"empty string": {
			input:   "",
			wantErr: true,
		},
		"invalid JSON": {
			input:   `{"VideoDescription":`,
			wantErr: true,
		},
		"unknown field": {
			input:   `{"VideoDescriptions":{}}`,
			wantErr: true,
		},
		"wrong type": {
			input:   `{"VideoDescription":{"Width":"wide"}}`,
			wantErr: true,
		},
		"empty object": {
			input: `{}`,
			want:  &awstypes.PresetSettings{},
		},
		"PascalCase keys": {
			input: `{
  "AudioDescriptions": [{
    "CodecSettings": {"Codec": "AAC", "AacSettings": {"Bitrate": 96000, "CodingMode": "CODING_MODE_2_0"}}
  }],
  "ContainerSettings": {"Container": "MP4"},
  "VideoDescription": {
    "Width": 1280,
    "CodecSettings": {"Codec": "H_264", "H264Settings": {"GopSize": 2.5, "RateControlMode": "QVBR"}}
  }
}`,
			want: settings,
		},
		// API documentation uses camelCase wire names.
		"camelCase keys": {
			input: `{
  "audioDescriptions": [{
    "codecSettings": {"codec": "AAC", "aacSettings": {"bitrate": 96000, "codingMode": "CODING_MODE_2_0"}}
  }],
  "containerSettings": {"container": "MP4"},
  "videoDescription": {
    "width": 1280,
    "codecSettings": {"codec": "H_264", "h264Settings": {"gopSize": 2.5, "rateControlMode": "QVBR"}}
  }
}`,
			want: settings,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := expandPresetSettingsJSON(tc.input)
			if (err != nil) != tc.wantErr {
				t.Fatalf("expandPresetSettingsJSON() error = %v, wantErr %v", err, tc.wantErr)
			}
			if diff := cmp.Diff(tc.want, got, ignoreUnexportedFields); diff != "" {
				t.Errorf("unexpected diff (+got, -want): %s", diff)
			}
		})
	}
}

func TestFlattenPresetSettingsJSON(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		input *awstypes.PresetSettings
		want  string
	}{
		"empty": {
			input: &awstypes.PresetSettings{},
			want:  `{}`,
		},
		"populated": {
			input: &awstypes.PresetSettings{
				AudioDescriptions: []awstypes.AudioDescription{},
				ContainerSettings: &awstypes.ContainerSettings{
					Container:    awstypes.ContainerTypeM3u8,
					M3u8Settings: &awstypes.M3u8Settings{},
				},
				VideoDescription: &awstypes.VideoDescription{
					Height: aws.Int32(720),
					CodecSettings: &awstypes.VideoCodecSettings{
						Codec: awstypes.VideoCodecH264,
					},
				},
			},
			want: `{"AudioDescriptions":[],"ContainerSettings":{"Container":"M3U8","M3u8Settings":{}},"VideoDescription":{"CodecSettings":{"Codec":"H_264"},"Height":720}}`,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := flattenPresetSettingsJSON(tc.input)
			if err != nil {
				t.Fatalf("flattenPresetSettingsJSON() error = %v", err)
			}
			if got != tc.want {
				t.Errorf("flattenPresetSettingsJSON() = %s, want %s", got, tc.want)
			}
		})
	}
}

func TestPresetSettingsJSON_roundTrip(t *testing.T) {
	t.Parallel()

	files, err := filepath.Glob(filepath.Join("testdata", "PresetSettings", "*.json"))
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

			apiObject, err := expandPresetSettingsJSON(input)
			if err != nil {
				t.Fatalf("expandPresetSettingsJSON() error = %v", err)
			}

			output, err := flattenPresetSettingsJSON(apiObject)
			if err != nil {
				t.Fatalf("flattenPresetSettingsJSON() error = %v", err)
			}

			if !tfjson.EqualStrings(input, output) {
				t.Errorf("round trip is not semantically equal\ninput:  %s\noutput: %s", input, output)
			}

			again, err := expandPresetSettingsJSON(output)
			if err != nil {
				t.Fatalf("expandPresetSettingsJSON() error = %v", err)
			}
			if diff := cmp.Diff(apiObject, again, ignoreUnexportedFields); diff != "" {
				t.Errorf("unexpected diff (+got, -want): %s", diff)
			}
		})
	}
}

func TestPresetSettingsJSONEquivalent(t *testing.T) {
	t.Parallel()

	const canonical = `{"ContainerSettings":{"Container":"MP4"},"VideoDescription":{"CodecSettings":{"Codec":"H_264"}}}`
	const camelCase = `{"containerSettings":{"container":"MP4"},"videoDescription":{"codecSettings":{"codec":"H_264"}}}`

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
			a:    `{"VideoDescriptions":{}}`,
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
  "VideoDescription": {"CodecSettings": {"Codec": "H_264"}}, "ContainerSettings": {"Container": "MP4"}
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
  "videoDescription": {"codecSettings": {"codec": "H_264"}}, "containerSettings": {"container": "MP4"}
}`,
			b:    camelCase,
			want: true,
		},
		"different value": {
			a:    `{"ContainerSettings":{"Container":"M3U8"},"VideoDescription":{"CodecSettings":{"Codec":"H_264"}}}`,
			b:    canonical,
			want: false,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if got := presetSettingsJSONEquivalent(tc.a, tc.b); got != tc.want {
				t.Errorf("presetSettingsJSONEquivalent(a, b) = %t, want %t", got, tc.want)
			}
			if got := presetSettingsJSONEquivalent(tc.b, tc.a); got != tc.want {
				t.Errorf("presetSettingsJSONEquivalent(b, a) = %t, want %t", got, tc.want)
			}
		})
	}
}

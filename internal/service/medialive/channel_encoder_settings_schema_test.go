// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package medialive

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/medialive/types"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAudioDescriptionAribDynamicAudioTrack(t *testing.T) {
	t.Parallel()

	audio := channelEncoderSettingsSchema().Elem.(*schema.Resource).Schema["audio_descriptions"]
	track := audio.Elem.(*schema.Resource).Schema["arib_dynamic_audio_track"]
	if track.Type != schema.TypeInt || !track.Optional || !track.Computed || track.Default != nil || track.ForceNew {
		t.Fatal("expected an optional, computed, updatable integer without a default")
	}

	if got := expandChannelEncoderSettingsAudioDescriptions([]any{map[string]any{}})[0].AribDynamicAudioTrack; got != nil {
		t.Fatalf("omitted track expanded to %d", *got)
	}
	if _, ok := flattenAudioDescriptions([]types.AudioDescription{{}})[0].(map[string]any)["arib_dynamic_audio_track"]; ok {
		t.Fatal("nil track was written to state")
	}

	for _, v := range []int{-1, 0, 1, 2, 3, 4} {
		invalid := v < 0 || v > 3
		if track.ValidateDiagFunc(v, nil).HasError() != invalid {
			t.Errorf("unexpected validation result for %d", v)
		}
		if invalid {
			continue
		}
		state := flattenAudioDescriptions([]types.AudioDescription{{AribDynamicAudioTrack: aws.Int32(int32(v))}})
		got := expandChannelEncoderSettingsAudioDescriptions(state)[0].AribDynamicAudioTrack
		if got == nil || int(*got) != v {
			t.Errorf("track %d did not survive round trip", v)
		}
	}
}

func TestAudioDescriptionAribDynamicAudioTrackRawConfig(t *testing.T) {
	t.Parallel()

	config := cty.ObjectVal(map[string]cty.Value{
		"encoder_settings": cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{
			"audio_descriptions": cty.SetVal([]cty.Value{
				cty.ObjectVal(map[string]cty.Value{names.AttrName: cty.StringVal("omitted"), "arib_dynamic_audio_track": cty.NullVal(cty.Number)}),
				cty.ObjectVal(map[string]cty.Value{names.AttrName: cty.StringVal("disabled"), "arib_dynamic_audio_track": cty.NumberIntVal(0)}),
			}),
		})}),
	})
	audio := channelEncoderSettingsSchema().Elem.(*schema.Resource).Schema["audio_descriptions"]
	d := schema.TestResourceDataRaw(t, map[string]*schema.Schema{"audio_descriptions": audio}, map[string]any{
		"audio_descriptions": []any{
			map[string]any{names.AttrName: "disabled", "audio_selector_name": "selector", "arib_dynamic_audio_track": 0},
			map[string]any{names.AttrName: "omitted", "audio_selector_name": "selector"},
		},
	})
	raw := config.GetAttr("encoder_settings").Index(cty.NumberIntVal(0)).GetAttr("audio_descriptions")
	first := raw.AsValueSlice()[0].GetAttr(names.AttrName).AsString()
	reversed := schema.NewSet(func(v any) int {
		if v.(map[string]any)[names.AttrName] == first {
			return 2
		}
		return 1
	}, d.Get("audio_descriptions").(*schema.Set).List())
	settings := expandChannelEncoderSettings([]any{map[string]any{"audio_descriptions": reversed}}, config)
	if len(settings.AudioDescriptions) != 2 || aws.ToString(settings.AudioDescriptions[0].Name) == first {
		t.Fatal("expected two descriptions in reverse raw configuration order")
	}
	for _, description := range settings.AudioDescriptions {
		switch name := aws.ToString(description.Name); name {
		case "disabled":
			if got := description.AribDynamicAudioTrack; got == nil || *got != 0 {
				t.Error("explicit zero was lost")
			}
		case "omitted":
			if description.AribDynamicAudioTrack != nil {
				t.Error("omitted track was sent")
			}
		default:
			t.Fatalf("unexpected audio description %q", name)
		}
	}
}

func TestAudioDescriptionAribDynamicAudioTrackDefaultPlan(t *testing.T) {
	t.Parallel()

	audio := channelEncoderSettingsSchema().Elem.(*schema.Resource).Schema["audio_descriptions"]
	r := &schema.Resource{Schema: map[string]*schema.Schema{"audio_descriptions": audio}}
	config := map[string]any{"audio_descriptions": []any{map[string]any{
		names.AttrName: "audio", "audio_selector_name": "selector",
	}}}
	d := schema.TestResourceDataRaw(t, r.Schema, config)
	d.SetId("test")
	state := flattenAudioDescriptions([]types.AudioDescription{{
		Name: aws.String("audio"), AudioSelectorName: aws.String("selector"), AribDynamicAudioTrack: aws.Int32(0),
	}})
	if err := d.Set("audio_descriptions", state); err != nil {
		t.Fatal(err)
	}
	diff, err := r.Diff(t.Context(), d.State(), terraform.NewResourceConfigRaw(config), nil)
	if err != nil {
		t.Fatal(err)
	}
	if diff != nil && !diff.Empty() {
		t.Errorf("unexpected diff after MediaLive returned zero: %#v", diff)
	}
}

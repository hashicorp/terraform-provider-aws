// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mediaconvert_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/YakDriver/regexache"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/mediaconvert"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	tfknownvalue "github.com/hashicorp/terraform-provider-aws/internal/acctest/knownvalue"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfmediaconvert "github.com/hashicorp/terraform-provider-aws/internal/service/mediaconvert"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccMediaConvertPreset_basic(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_media_convert_preset.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckPartitionHasService(t, names.MediaConvertEndpointID)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.MediaConvertServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckPresetDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/Preset/basic/"),
				ConfigVariables: config.Variables{acctest.CtRName: config.StringVariable(rName)},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckPresetExists(ctx, t, resourceName),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrARN), tfknownvalue.RegionalARNExact("mediaconvert", "presets/"+rName)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("category"), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrName), knownvalue.StringExact(rName)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("settings_json"), tfknownvalue.JSONNoDiff(testAccPresetSettingsJSON_basic)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrTags), knownvalue.Null()),
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
			},
			{
				ConfigDirectory:                      config.StaticDirectory("testdata/Preset/basic/"),
				ConfigVariables:                      config.Variables{acctest.CtRName: config.StringVariable(rName)},
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, names.AttrName),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: names.AttrName,
				// Imported settings are the canonical API form, not the configured text.
				ImportStateVerifyIgnore: []string{"settings_json"},
			},
			// An import block plan must be a no-op, proving the configured and imported settings are equivalent.
			{
				ConfigDirectory:   config.StaticDirectory("testdata/Preset/basic/"),
				ConfigVariables:   config.Variables{acctest.CtRName: config.StringVariable(rName)},
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateKind:   resource.ImportBlockWithID,
				ImportStateIdFunc: acctest.AttrImportStateIdFunc(resourceName, names.AttrName),
			},
		},
	})
}

func TestAccMediaConvertPreset_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_media_convert_preset.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckPartitionHasService(t, names.MediaConvertEndpointID)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.MediaConvertServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckPresetDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/Preset/basic/"),
				ConfigVariables: config.Variables{acctest.CtRName: config.StringVariable(rName)},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckPresetExists(ctx, t, resourceName),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfmediaconvert.ResourcePreset, resourceName),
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

func TestAccMediaConvertPreset_settingsJSON_update(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_media_convert_preset.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckPartitionHasService(t, names.MediaConvertEndpointID)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.MediaConvertServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckPresetDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/Preset/basic/"),
				ConfigVariables: config.Variables{acctest.CtRName: config.StringVariable(rName)},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckPresetExists(ctx, t, resourceName),
				),
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/Preset/full/"),
				ConfigVariables: config.Variables{acctest.CtRName: config.StringVariable(rName)},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckPresetExists(ctx, t, resourceName),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("category"), knownvalue.StringExact("example")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.StringExact(rName)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("settings_json"), tfknownvalue.JSONNoDiff(testAccPresetSettingsJSON_hls)),
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
			},
			{
				ConfigDirectory:                      config.StaticDirectory("testdata/Preset/full/"),
				ConfigVariables:                      config.Variables{acctest.CtRName: config.StringVariable(rName)},
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, names.AttrName),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: names.AttrName,
				// Imported settings are the canonical API form, not the configured text.
				ImportStateVerifyIgnore: []string{"settings_json"},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/Preset/basic/"),
				ConfigVariables: config.Variables{acctest.CtRName: config.StringVariable(rName)},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckPresetExists(ctx, t, resourceName),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("category"), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("settings_json"), tfknownvalue.JSONNoDiff(testAccPresetSettingsJSON_basic)),
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
			},
		},
	})
}

// Configured settings using API (camelCase) key names and non-canonical formatting must not
// produce a diff when the API returns the equivalent document, or when the configuration is
// rewritten in an equivalent form.
func TestAccMediaConvertPreset_settingsJSON_equivalent(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_media_convert_preset.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckPartitionHasService(t, names.MediaConvertEndpointID)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.MediaConvertServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckPresetDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/Preset/settings_json_camel_case/"),
				ConfigVariables: config.Variables{acctest.CtRName: config.StringVariable(rName)},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckPresetExists(ctx, t, resourceName),
				),
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/Preset/basic/"),
				ConfigVariables: config.Variables{acctest.CtRName: config.StringVariable(rName)},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

func TestAccMediaConvertPreset_settingsJSON_outOfBandUpdate(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_media_convert_preset.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckPartitionHasService(t, names.MediaConvertEndpointID)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.MediaConvertServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckPresetDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/Preset/basic/"),
				ConfigVariables: config.Variables{acctest.CtRName: config.StringVariable(rName)},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckPresetExists(ctx, t, resourceName),
					testAccCheckPresetOutOfBandUpdate(ctx, t, resourceName, 3000000),
				),
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/Preset/basic/"),
				ConfigVariables: config.Variables{acctest.CtRName: config.StringVariable(rName)},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckPresetExists(ctx, t, resourceName),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("settings_json"), tfknownvalue.JSONNoDiff(testAccPresetSettingsJSON_basic)),
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
			},
		},
	})
}

func TestAccMediaConvertPreset_settingsJSON_invalid(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckPartitionHasService(t, names.MediaConvertEndpointID)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.MediaConvertServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckPresetDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/Preset/settings_json_raw/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"settings_json": config.StringVariable(`{"VideoDescriptions":{}}`),
				},
				ExpectError: regexache.MustCompile(`unknown\s+field\s+"VideoDescriptions"`),
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/Preset/settings_json_raw/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"settings_json": config.StringVariable(`{"VideoDescription":{"Width":"wide"}}`),
				},
				ExpectError: regexache.MustCompile(`cannot\s+unmarshal\s+string`),
			},
		},
	})
}

func testAccCheckPresetDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).MediaConvertClient(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_media_convert_preset" {
				continue
			}

			_, err := tfmediaconvert.FindPresetByName(ctx, conn, rs.Primary.Attributes[names.AttrName])
			if retry.NotFound(err) {
				continue
			}
			if err != nil {
				return err
			}

			return fmt.Errorf("MediaConvert Preset %s still exists", rs.Primary.Attributes[names.AttrName])
		}

		return nil
	}
}

func testAccCheckPresetExists(ctx context.Context, t *testing.T, n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).MediaConvertClient(ctx)

		_, err := tfmediaconvert.FindPresetByName(ctx, conn, rs.Primary.Attributes[names.AttrName])
		return err
	}
}

// testAccCheckPresetOutOfBandUpdate modifies the preset's settings outside of Terraform.
func testAccCheckPresetOutOfBandUpdate(ctx context.Context, t *testing.T, n string, maxBitrate int32) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).MediaConvertClient(ctx)

		preset, err := tfmediaconvert.FindPresetByName(ctx, conn, rs.Primary.Attributes[names.AttrName])
		if err != nil {
			return err
		}

		preset.Settings.VideoDescription.CodecSettings.H264Settings.MaxBitrate = aws.Int32(maxBitrate)

		input := mediaconvert.UpdatePresetInput{
			Name:     preset.Name,
			Settings: preset.Settings,
		}
		_, err = conn.UpdatePreset(ctx, &input)

		return err
	}
}

const testAccPresetSettingsJSON_basic = `{
  "ContainerSettings": {
    "Container": "MP4"
  },
  "VideoDescription": {
    "CodecSettings": {
      "Codec": "H_264",
      "H264Settings": {
        "MaxBitrate": 5000000,
        "RateControlMode": "QVBR"
      }
    }
  }
}`

const testAccPresetSettingsJSON_hls = `{
  "ContainerSettings": {
    "Container": "M3U8",
    "M3u8Settings": {}
  },
  "VideoDescription": {
    "Width": 1280,
    "Height": 720,
    "CodecSettings": {
      "Codec": "H_264",
      "H264Settings": {
        "MaxBitrate": 3000000,
        "RateControlMode": "QVBR",
        "QvbrSettings": {
          "QvbrQualityLevel": 7
        }
      }
    }
  },
  "AudioDescriptions": [{
    "CodecSettings": {
      "Codec": "AAC",
      "AacSettings": {
        "Bitrate": 96000,
        "CodingMode": "CODING_MODE_2_0",
        "SampleRate": 48000
      }
    }
  }]
}`

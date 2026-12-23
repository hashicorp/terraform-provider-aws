// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package chimesdkvoice_test

import (
	"context"
	"fmt"
	"testing"

	awstypes "github.com/aws/aws-sdk-go-v2/service/chimesdkvoice/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfchimesdkvoice "github.com/hashicorp/terraform-provider-aws/internal/service/chimesdkvoice"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func testAccVoiceConnectorGroup_basic(t *testing.T) {
	ctx := acctest.Context(t)
	var voiceConnectorGroup awstypes.VoiceConnectorGroup
	vcgName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_chime_voice_connector_group.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ChimeSDKVoiceServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVoiceConnectorGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVoiceConnectorGroupConfig_basic(vcgName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckVoiceConnectorGroupExists(ctx, t, resourceName, &voiceConnectorGroup),
					resource.TestCheckResourceAttr(resourceName, names.AttrName, fmt.Sprintf("vcg-%s", vcgName)),
					resource.TestCheckResourceAttr(resourceName, "connector.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "connector.0.priority", "1"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccVoiceConnectorGroup_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	var voiceConnectorGroup awstypes.VoiceConnectorGroup
	vcgName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_chime_voice_connector_group.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ChimeSDKVoiceServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVoiceConnectorGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVoiceConnectorGroupConfig_basic(vcgName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVoiceConnectorGroupExists(ctx, t, resourceName, &voiceConnectorGroup),
					acctest.CheckSDKResourceDisappears(ctx, t, tfchimesdkvoice.ResourceVoiceConnectorGroup(), resourceName),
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

func testAccVoiceConnectorGroup_update(t *testing.T) {
	ctx := acctest.Context(t)
	var voiceConnectorGroup awstypes.VoiceConnectorGroup
	vcgName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_chime_voice_connector_group.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ChimeSDKVoiceServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVoiceConnectorGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVoiceConnectorGroupConfig_basic(vcgName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckVoiceConnectorGroupExists(ctx, t, resourceName, &voiceConnectorGroup),
					resource.TestCheckResourceAttr(resourceName, names.AttrName, fmt.Sprintf("vcg-%s", vcgName)),
					resource.TestCheckResourceAttr(resourceName, "connector.#", "1"),
				),
			},
			{
				Config: testAccVoiceConnectorGroupConfig_updated(vcgName),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, names.AttrName, fmt.Sprintf("vcg-updated-%s", vcgName)),
					resource.TestCheckResourceAttr(resourceName, "connector.0.priority", "3"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccVoiceConnectorGroupConfig_basic(name string) string {
	return fmt.Sprintf(`
resource "aws_chime_voice_connector" "chime" {
  name               = "vc-%[1]s"
  require_encryption = true
}

resource "aws_chime_voice_connector_group" "test" {
  name = "vcg-%[1]s"

  connector {
    voice_connector_id = aws_chime_voice_connector.chime.id
    priority           = 1
  }
}
`, name)
}

func testAccVoiceConnectorGroupConfig_updated(name string) string {
	return fmt.Sprintf(`
resource "aws_chime_voice_connector" "chime" {
  name               = "vc-%[1]s"
  require_encryption = false
}

resource "aws_chime_voice_connector_group" "test" {
  name = "vcg-updated-%[1]s"

  connector {
    voice_connector_id = aws_chime_voice_connector.chime.id
    priority           = 3
  }
}
`, name)
}

func testAccCheckVoiceConnectorGroupExists(ctx context.Context, t *testing.T, n string, v *awstypes.VoiceConnectorGroup) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).ChimeSDKVoiceClient(ctx)

		resp, err := tfchimesdkvoice.FindVoiceConnectorGroupByID(ctx, conn, rs.Primary.ID)

		if err != nil {
			return err
		}

		*v = *resp

		return nil
	}
}

func testAccCheckVoiceConnectorGroupDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_chime_voice_connector" {
				continue
			}

			conn := acctest.ProviderMeta(ctx, t).ChimeSDKVoiceClient(ctx)

			_, err := tfchimesdkvoice.FindVoiceConnectorGroupByID(ctx, conn, rs.Primary.ID)

			if retry.NotFound(err) {
				continue
			}

			if err != nil {
				return err
			}

			return fmt.Errorf("ChimeSDKVoice Voice Connector Group still exists: %s", rs.Primary.ID)
		}

		return nil
	}
}

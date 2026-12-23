// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package chimesdkvoice_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfchimesdkvoice "github.com/hashicorp/terraform-provider-aws/internal/service/chimesdkvoice"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func testAccVoiceConnectorTermination_basic(t *testing.T) {
	ctx := acctest.Context(t)
	name := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_chime_voice_connector_termination.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ChimeSDKVoiceServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVoiceConnectorTerminationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVoiceConnectorTerminationConfig_basic(name),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckVoiceConnectorTerminationExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "cps_limit", "1"),
					resource.TestCheckResourceAttr(resourceName, "calling_regions.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "cidr_allow_list.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "disabled", acctest.CtFalse),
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

func testAccVoiceConnectorTermination_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	name := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_chime_voice_connector_termination.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ChimeSDKVoiceServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVoiceConnectorTerminationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVoiceConnectorTerminationConfig_basic(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVoiceConnectorTerminationExists(ctx, t, resourceName),
					acctest.CheckSDKResourceDisappears(ctx, t, tfchimesdkvoice.ResourceVoiceConnectorTermination(), resourceName),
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

func testAccVoiceConnectorTermination_update(t *testing.T) {
	ctx := acctest.Context(t)
	name := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_chime_voice_connector_termination.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ChimeSDKVoiceServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVoiceConnectorTerminationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVoiceConnectorTerminationConfig_basic(name),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckVoiceConnectorTerminationExists(ctx, t, resourceName),
				),
			},
			{
				Config: testAccVoiceConnectorTerminationConfig_updated(name),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckVoiceConnectorTerminationExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "cps_limit", "1"),
					resource.TestCheckResourceAttr(resourceName, "calling_regions.#", "3"),
					resource.TestCheckTypeSetElemAttr(resourceName, "cidr_allow_list.*", "100.35.78.97/32"),
					resource.TestCheckResourceAttr(resourceName, "disabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "default_phone_number", ""),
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

func testAccVoiceConnectorTerminationConfig_basic(name string) string {
	return fmt.Sprintf(`
resource "aws_chime_voice_connector" "chime" {
  name               = "vc-%[1]s"
  require_encryption = true
}

resource "aws_chime_voice_connector_termination" "test" {
  voice_connector_id = aws_chime_voice_connector.chime.id

  calling_regions = ["US", "MX"]
  cidr_allow_list = ["50.35.78.97/32"]
}
`, name)
}

func testAccVoiceConnectorTerminationConfig_updated(name string) string {
	return fmt.Sprintf(`
resource "aws_chime_voice_connector" "chime" {
  name               = "vc-%[1]s"
  require_encryption = true
}

resource "aws_chime_voice_connector_termination" "test" {
  voice_connector_id = aws_chime_voice_connector.chime.id
  disabled           = false
  calling_regions    = ["US", "MX", "CA"]
  cidr_allow_list    = ["100.35.78.97/32"]
}
`, name)
}

func testAccCheckVoiceConnectorTerminationExists(ctx context.Context, t *testing.T, n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).ChimeSDKVoiceClient(ctx)

		_, err := tfchimesdkvoice.FindVoiceConnectorTerminationByID(ctx, conn, rs.Primary.ID)

		return err
	}
}

func testAccCheckVoiceConnectorTerminationDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_chime_voice_connector_termination" {
				continue
			}

			conn := acctest.ProviderMeta(ctx, t).ChimeSDKVoiceClient(ctx)

			_, err := tfchimesdkvoice.FindVoiceConnectorTerminationByID(ctx, conn, rs.Primary.ID)

			if retry.NotFound(err) {
				continue
			}

			if err != nil {
				return err
			}

			return fmt.Errorf("ChimeSDKVoice Voice Connector Termination still exists: %s", rs.Primary.ID)
		}

		return nil
	}
}

// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package agentregistry

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/aws/arn"
	"github.com/aws/aws-sdk-go-v2/service/agentregistrycontrol"
	awstypes "github.com/aws/aws-sdk-go-v2/service/agentregistrycontrol/types"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/hashicorp/aws-sdk-go-base/v2/endpoints"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	"github.com/hashicorp/terraform-provider-aws/names"
)

var testRecordARN = testARN("111122223333", "registry/reg123/record/rec456")

func testARN(accountID, resource string) string {
	return arn.ARN{
		Partition: endpoints.AwsPartitionID,
		Service:   "agent-registry",
		Region:    endpoints.UsEast1RegionID,
		AccountID: accountID,
		Resource:  resource,
	}.String()
}

func TestParseRecordARN(t *testing.T) {
	t.Parallel()

	for name, testCase := range map[string]struct {
		input      string
		registryID string
		recordID   string
		wantError  bool
	}{
		"valid":            {input: testRecordARN, registryID: "reg123", recordID: "rec456"},
		"not an ARN":       {input: "rec456", wantError: true},
		"registry ARN":     {input: testARN("111122223333", "registry/reg123"), wantError: true},
		"empty record ID":  {input: testARN("111122223333", "registry/reg123/record/"), wantError: true},
		"wrong child type": {input: testARN("111122223333", "registry/reg123/other/rec456"), wantError: true},
		"extra segment":    {input: testRecordARN + "/extra", wantError: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, registryID, recordID, err := parseRecordARN(testCase.input)
			if testCase.wantError {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %s", err)
			}
			if registryID != testCase.registryID || recordID != testCase.recordID {
				t.Errorf("got (%s, %s), want (%s, %s)", registryID, recordID, testCase.registryID, testCase.recordID)
			}
		})
	}
}

func TestRegistryARNFromRecordARN(t *testing.T) {
	t.Parallel()

	got, err := registryARNFromRecordARN(testRecordARN)
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if want := testARN("111122223333", "registry/reg123"); got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestRegistryIdentifierFromRecordARN(t *testing.T) {
	t.Parallel()

	for name, testCase := range map[string]struct {
		accountID string
		want      string
	}{
		"same account":  {accountID: "111122223333", want: "reg123"},
		"other account": {accountID: "444455556666", want: testARN("111122223333", "registry/reg123")},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := registryIdentifierFromRecordARN(testRecordARN, testCase.accountID)
			if err != nil {
				t.Fatalf("unexpected error: %s", err)
			}
			if got != testCase.want {
				t.Errorf("got %s, want %s", got, testCase.want)
			}
		})
	}
}

func TestRegistryIDFromIdentifier(t *testing.T) {
	t.Parallel()

	for input, want := range map[string]string{
		"reg123": "reg123",
		testARN("111122223333", "registry/reg123"): "reg123",
	} {
		if got := registryIDFromIdentifier(input); got != want {
			t.Errorf("registryIDFromIdentifier(%s) = %s, want %s", input, got, want)
		}
	}
}

func TestUpdatedString(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	for name, testCase := range map[string]struct {
		plan, state types.String
		wantSend    bool
		wantValue   *string
	}{
		"unchanged": {plan: types.StringValue("a"), state: types.StringValue("a")},
		"unknown":   {plan: types.StringUnknown(), state: types.StringValue("a")},
		"changed":   {plan: types.StringValue("b"), state: types.StringValue("a"), wantSend: true, wantValue: aws.String("b")},
		"removed":   {plan: types.StringNull(), state: types.StringValue("a"), wantSend: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, send := updatedString(ctx, testCase.plan, testCase.state)
			if send != testCase.wantSend {
				t.Fatalf("send = %t, want %t", send, testCase.wantSend)
			}
			if aws.ToString(got) != aws.ToString(testCase.wantValue) || (got == nil) != (testCase.wantValue == nil) {
				t.Errorf("value = %v, want %v", aws.ToString(got), aws.ToString(testCase.wantValue))
			}
		})
	}
}

func testDescriptors(ctx context.Context, custom *customDescriptorModel, mcp *mcpServerDescriptorModel) fwtypes.ListNestedObjectValueOf[descriptorsModel] {
	d := descriptorsModel{
		A2AAgentCard:          fwtypes.NewListNestedObjectValueOfNull[a2aAgentCardDescriptorModel](ctx),
		AgentSkillsDefinition: fwtypes.NewListNestedObjectValueOfNull[agentSkillsDefinitionDescriptorModel](ctx),
		AGUI:                  fwtypes.NewListNestedObjectValueOfNull[sourceOnlyDescriptorModel](ctx),
		Custom:                fwtypes.NewListNestedObjectValueOfNull[customDescriptorModel](ctx),
		HTTP:                  fwtypes.NewListNestedObjectValueOfNull[sourceOnlyDescriptorModel](ctx),
		MCPServer:             fwtypes.NewListNestedObjectValueOfNull[mcpServerDescriptorModel](ctx),
		SignatureAgentCard:    fwtypes.NewListNestedObjectValueOfNull[signatureAgentCardDescriptorModel](ctx),
	}
	if custom != nil {
		d.Custom = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, custom)
	}
	if mcp != nil {
		d.MCPServer = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, mcp)
	}
	return fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &d)
}

func testSkillDescriptors(ctx context.Context, additionalData *agentSkillsAdditionalDataModel) fwtypes.ListNestedObjectValueOf[descriptorsModel] {
	skills := agentSkillsDefinitionDescriptorModel{
		AdditionalData:    fwtypes.NewListNestedObjectValueOfNull[agentSkillsAdditionalDataModel](ctx),
		Data:              types.StringNull(),
		DataSchemaVersion: types.StringNull(),
	}
	if additionalData != nil {
		skills.AdditionalData = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, additionalData)
	}
	v := testDescriptors(ctx, nil, nil)
	d, _ := v.ToPtr(ctx)
	d.AgentSkillsDefinition = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &skills)
	return fwtypes.NewListNestedObjectValueOfPtrMust(ctx, d)
}

func testSource(ctx context.Context, url string) fwtypes.ListNestedObjectValueOf[descriptorSourceModel] {
	return fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &descriptorSourceModel{
		FromURL: fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &fromURLSourceModel{
			CredentialProviderConfigurations: fwtypes.NewListNestedObjectValueOfNull[credentialProviderConfigurationModel](ctx),
			URL:                              types.StringValue(url),
		}),
	})
}

func testSkillAdditionalData(ctx context.Context, packageURL, skillMD string) *agentSkillsAdditionalDataModel {
	v := &agentSkillsAdditionalDataModel{
		SkillMD:             fwtypes.NewListNestedObjectValueOfNull[agentSkillsMDDescriptorModel](ctx),
		SkillPackage:        fwtypes.NewListNestedObjectValueOfNull[agentSkillsPackageDescriptorModel](ctx),
		SourceConfiguration: fwtypes.NewListNestedObjectValueOfNull[agentSkillsSourceConfigurationModel](ctx),
	}
	if packageURL != "" {
		v.SkillPackage = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &agentSkillsPackageDescriptorModel{Source: testSource(ctx, packageURL)})
	}
	if skillMD != "" {
		v.SkillMD = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &agentSkillsMDDescriptorModel{
			Data:              types.StringValue(skillMD),
			DataSchemaVersion: types.StringNull(),
			Source:            fwtypes.NewListNestedObjectValueOfNull[descriptorSourceModel](ctx),
		})
	}
	return v
}

func testMCPTools(ctx context.Context, source bool, tools string) *mcpServerDescriptorModel {
	v := &mcpServerDescriptorModel{
		AdditionalData:    fwtypes.NewListNestedObjectValueOfNull[mcpServerAdditionalDataModel](ctx),
		Data:              types.StringValue(`{}`),
		DataSchemaVersion: types.StringValue("2025-12-11"),
		Source:            fwtypes.NewListNestedObjectValueOfNull[descriptorSourceModel](ctx),
	}
	if source {
		v.Source = testSource(ctx, "https://example.com/mcp")
	}
	if tools != "" {
		v.AdditionalData = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &mcpServerAdditionalDataModel{
			Tools: fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &mcpToolsDescriptorModel{
				Data:              types.StringValue(tools),
				DataSchemaVersion: types.StringValue("2025-12-11"),
			}),
		})
	}
	return v
}

// TestUpdatedDescriptorsServiceOwned checks that an update never removes the blocks the registry fills from a source
// or an uploaded skill package, which the configuration doesn't set.
func TestUpdatedDescriptorsServiceOwned(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	// State holds additional_data only when the configuration had it, so removing it from the configuration removes it.
	for name, source := range map[string]bool{"mcp tools with source removed": true, "inline mcp tools removed": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			state := testDescriptors(ctx, nil, testMCPTools(ctx, source, `{"tools":[]}`))
			plan := testDescriptors(ctx, nil, testMCPTools(ctx, source, ""))
			got, diags := updatedDescriptors(ctx, plan, state, false)
			if diags.HasError() {
				t.Fatalf("unexpected diags: %v", diags)
			}
			if got == nil || got.OptionalValue.McpServer == nil || got.OptionalValue.McpServer.OptionalValue.AdditionalData == nil ||
				got.OptionalValue.McpServer.OptionalValue.AdditionalData.OptionalValue != nil {
				t.Errorf("expected additional_data removal, got %+v", got)
			}
		})
	}

	// After an import, state doesn't hold the additional_data a sync wrote.
	t.Run("mcp tools from source not in state kept", func(t *testing.T) {
		t.Parallel()

		v := testDescriptors(ctx, nil, testMCPTools(ctx, true, ""))
		got, diags := updatedDescriptors(ctx, v, v, false)
		if diags.HasError() {
			t.Fatalf("unexpected diags: %v", diags)
		}
		if got != nil {
			t.Errorf("expected no update, got %+v", got.OptionalValue.McpServer.OptionalValue)
		}
	})

	t.Run("skill_md from package source kept", func(t *testing.T) {
		t.Parallel()

		state := testSkillDescriptors(ctx, testSkillAdditionalData(ctx, "s3://bucket/skill.zip", "---\nname: x\n---"))
		plan := testSkillDescriptors(ctx, testSkillAdditionalData(ctx, "s3://bucket/skill.zip", ""))
		got, diags := updatedDescriptors(ctx, plan, state, false)
		if diags.HasError() {
			t.Fatalf("unexpected diags: %v", diags)
		}
		if got != nil {
			t.Errorf("expected no update, got %+v", got.OptionalValue.AgentSkillsDefinition.OptionalValue)
		}
	})

	t.Run("skill_md from artifact kept", func(t *testing.T) {
		t.Parallel()

		state := testSkillDescriptors(ctx, testSkillAdditionalData(ctx, "", "---\nname: x\n---"))
		plan := testSkillDescriptors(ctx, nil)
		got, diags := updatedDescriptors(ctx, plan, state, true)
		if diags.HasError() {
			t.Fatalf("unexpected diags: %v", diags)
		}
		if got != nil {
			t.Errorf("expected no update, got %+v", got.OptionalValue.AgentSkillsDefinition.OptionalValue)
		}
	})

	// Switching to an uploaded package drops the source, and keeps the skill_md the upload writes.
	t.Run("skill_package removed for artifact", func(t *testing.T) {
		t.Parallel()

		state := testSkillDescriptors(ctx, testSkillAdditionalData(ctx, "s3://bucket/skill.zip", ""))
		plan := testSkillDescriptors(ctx, nil)
		got, diags := updatedDescriptors(ctx, plan, state, true)
		if diags.HasError() {
			t.Fatalf("unexpected diags: %v", diags)
		}
		if got == nil || got.OptionalValue.AgentSkillsDefinition == nil || got.OptionalValue.AgentSkillsDefinition.OptionalValue.AdditionalData == nil {
			t.Fatalf("expected additional_data update, got %+v", got)
		}
		f := got.OptionalValue.AgentSkillsDefinition.OptionalValue.AdditionalData.OptionalValue
		if f == nil || f.SkillPackage == nil || f.SkillPackage.OptionalValue != nil {
			t.Errorf("expected skill_package removal, got %+v", f)
		}
		if f != nil && f.SkillMd != nil {
			t.Errorf("expected no skill_md update, got %+v", f.SkillMd)
		}
	})

	t.Run("inline skill_md removed", func(t *testing.T) {
		t.Parallel()

		state := testSkillDescriptors(ctx, testSkillAdditionalData(ctx, "", "---\nname: x\n---"))
		plan := testSkillDescriptors(ctx, nil)
		got, diags := updatedDescriptors(ctx, plan, state, false)
		if diags.HasError() {
			t.Fatalf("unexpected diags: %v", diags)
		}
		if got == nil || got.OptionalValue.AgentSkillsDefinition == nil || got.OptionalValue.AgentSkillsDefinition.OptionalValue.AdditionalData == nil ||
			got.OptionalValue.AgentSkillsDefinition.OptionalValue.AdditionalData.OptionalValue != nil {
			t.Errorf("expected additional_data removal, got %+v", got)
		}
	})
}

func TestServesUploadedPackage(t *testing.T) {
	t.Parallel()

	const digest = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
	skills := func(additionalData *awstypes.AgentSkillsAdditionalData) *awstypes.Descriptors {
		return &awstypes.Descriptors{AgentSkillsDefinition: &awstypes.AgentSkillsDefinitionDescriptor{AdditionalData: additionalData}}
	}
	source := &awstypes.DescriptorSource{}

	for name, testCase := range map[string]struct {
		output *agentregistrycontrol.GetRegistryRecordOutput
		want   bool
	}{
		"uploaded":        {output: &agentregistrycontrol.GetRegistryRecordOutput{Artifact: &awstypes.RegistryRecordArtifactDownload{Sha256: aws.String(strings.ToUpper(digest))}}, want: true},
		"no artifact":     {output: &agentregistrycontrol.GetRegistryRecordOutput{}},
		"other digest":    {output: &agentregistrycontrol.GetRegistryRecordOutput{Artifact: &awstypes.RegistryRecordArtifactDownload{Sha256: aws.String("00")}}},
		"synchronized":    {output: &agentregistrycontrol.GetRegistryRecordOutput{Artifact: &awstypes.RegistryRecordArtifactDownload{Sha256: aws.String(digest)}, SynchronizedSource: &awstypes.RegistryRecordSynchronizedSourceMemberS3{}}},
		"package source":  {output: &agentregistrycontrol.GetRegistryRecordOutput{Artifact: &awstypes.RegistryRecordArtifactDownload{Sha256: aws.String(digest)}, Descriptors: skills(&awstypes.AgentSkillsAdditionalData{SkillPackage: &awstypes.AgentSkillsPackageDescriptor{Source: source}})}},
		"skill_md source": {output: &agentregistrycontrol.GetRegistryRecordOutput{Artifact: &awstypes.RegistryRecordArtifactDownload{Sha256: aws.String(digest)}, Descriptors: skills(&awstypes.AgentSkillsAdditionalData{SkillMd: &awstypes.AgentSkillsMdDescriptor{Source: source}})}},
		"inline skill_md": {output: &agentregistrycontrol.GetRegistryRecordOutput{Artifact: &awstypes.RegistryRecordArtifactDownload{Sha256: aws.String(digest)}, Descriptors: skills(&awstypes.AgentSkillsAdditionalData{SkillMd: &awstypes.AgentSkillsMdDescriptor{Data: aws.String("md")}})}, want: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if got := servesUploadedPackage(testCase.output, digest); got != testCase.want {
				t.Errorf("servesUploadedPackage() = %t, want %t", got, testCase.want)
			}
		})
	}
}

func TestPruneServiceFilledDescriptors(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	for name, testCase := range map[string]struct {
		descriptors       fwtypes.ListNestedObjectValueOf[descriptorsModel]
		hasArtifact       bool
		wantMCPAdditional bool
		wantSkillMD       bool
		wantSkillAddData  bool
	}{
		"mcp with source":        {descriptors: testDescriptors(ctx, nil, testMCPTools(ctx, true, `{}`))},
		"mcp inline":             {descriptors: testDescriptors(ctx, nil, testMCPTools(ctx, false, `{}`)), wantMCPAdditional: true},
		"skill package source":   {descriptors: testSkillDescriptors(ctx, testSkillAdditionalData(ctx, "s3://b/k.zip", "md")), wantSkillAddData: true},
		"skill uploaded package": {descriptors: testSkillDescriptors(ctx, testSkillAdditionalData(ctx, "", "md")), hasArtifact: true},
		"skill inline":           {descriptors: testSkillDescriptors(ctx, testSkillAdditionalData(ctx, "", "md")), wantSkillMD: true, wantSkillAddData: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			data := registryRecordResourceModel{Descriptors: testCase.descriptors}
			if diags := pruneServiceFilledDescriptors(ctx, &data, testCase.hasArtifact); diags.HasError() {
				t.Fatalf("unexpected diags: %v", diags)
			}
			d, _ := data.Descriptors.ToPtr(ctx)
			if mcp, _ := d.MCPServer.ToPtr(ctx); mcp != nil {
				if got := hasElements(mcp.AdditionalData); got != testCase.wantMCPAdditional {
					t.Errorf("mcp_server.additional_data present = %t, want %t", got, testCase.wantMCPAdditional)
				}
			}
			if skills, _ := d.AgentSkillsDefinition.ToPtr(ctx); skills != nil {
				if got := hasElements(skills.AdditionalData); got != testCase.wantSkillAddData {
					t.Fatalf("agent_skills_definition.additional_data present = %t, want %t", got, testCase.wantSkillAddData)
				}
				if additionalData, _ := skills.AdditionalData.ToPtr(ctx); additionalData != nil {
					if got := hasElements(additionalData.SkillMD); got != testCase.wantSkillMD {
						t.Errorf("skill_md present = %t, want %t", got, testCase.wantSkillMD)
					}
				}
			}
		})
	}
}

func TestUpdatedDescriptors(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	mcp := func(data, version string) *mcpServerDescriptorModel {
		return &mcpServerDescriptorModel{
			AdditionalData:    fwtypes.NewListNestedObjectValueOfNull[mcpServerAdditionalDataModel](ctx),
			Data:              types.StringValue(data),
			DataSchemaVersion: types.StringValue(version),
			Source:            fwtypes.NewListNestedObjectValueOfNull[descriptorSourceModel](ctx),
		}
	}

	t.Run("unchanged", func(t *testing.T) {
		t.Parallel()

		v := testDescriptors(ctx, &customDescriptorModel{Data: types.StringValue(`{"a":1}`)}, nil)
		got, diags := updatedDescriptors(ctx, v, v, false)
		if diags.HasError() {
			t.Fatalf("unexpected diags: %v", diags)
		}
		if got != nil {
			t.Errorf("expected no update, got %+v", got)
		}
	})

	t.Run("custom data changed", func(t *testing.T) {
		t.Parallel()

		state := testDescriptors(ctx, &customDescriptorModel{Data: types.StringValue(`{"a":1}`)}, nil)
		plan := testDescriptors(ctx, &customDescriptorModel{Data: types.StringValue(`{"a":2}`)}, nil)
		got, diags := updatedDescriptors(ctx, plan, state, false)
		if diags.HasError() {
			t.Fatalf("unexpected diags: %v", diags)
		}
		if got == nil || got.OptionalValue == nil || got.OptionalValue.Custom == nil || got.OptionalValue.Custom.OptionalValue == nil {
			t.Fatalf("expected a custom descriptor update, got %+v", got)
		}
		if d := got.OptionalValue.Custom.OptionalValue.Data; d == nil || aws.ToString(d.OptionalValue) != `{"a":2}` {
			t.Errorf("unexpected custom data update: %+v", d)
		}
		if got.OptionalValue.McpServer != nil {
			t.Errorf("unexpected mcp_server update: %+v", got.OptionalValue.McpServer)
		}
	})

	t.Run("only schema version changed", func(t *testing.T) {
		t.Parallel()

		state := testDescriptors(ctx, nil, mcp(`{}`, "2025-12-11"))
		plan := testDescriptors(ctx, nil, mcp(`{}`, "2026-01-01"))
		got, diags := updatedDescriptors(ctx, plan, state, false)
		if diags.HasError() {
			t.Fatalf("unexpected diags: %v", diags)
		}
		if got == nil || got.OptionalValue == nil || got.OptionalValue.McpServer == nil || got.OptionalValue.McpServer.OptionalValue == nil {
			t.Fatalf("expected an mcp_server update, got %+v", got)
		}
		f := got.OptionalValue.McpServer.OptionalValue
		if f.Data != nil {
			t.Errorf("unchanged data must not be sent: %+v", f.Data)
		}
		if f.DataSchemaVersion == nil || aws.ToString(f.DataSchemaVersion.OptionalValue) != "2026-01-01" {
			t.Errorf("unexpected data_schema_version update: %+v", f.DataSchemaVersion)
		}
	})

	t.Run("unknown computed data not sent", func(t *testing.T) {
		t.Parallel()

		state := testDescriptors(ctx, nil, mcp(`{}`, "2025-12-11"))
		p := mcp(`{}`, "2025-12-11")
		p.Data = types.StringUnknown()
		plan := testDescriptors(ctx, nil, p)
		got, diags := updatedDescriptors(ctx, plan, state, false)
		if diags.HasError() {
			t.Fatalf("unexpected diags: %v", diags)
		}
		if got != nil {
			t.Errorf("expected no update, got %+v", got)
		}
	})
}

func TestSHA256Hex(t *testing.T) {
	t.Parallel()

	if got, want := sha256Hex([]byte("abc")), "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestRemoveSkillSources(t *testing.T) {
	t.Parallel()

	skills := func(additionalData *awstypes.AgentSkillsAdditionalData) *agentregistrycontrol.GetRegistryRecordOutput {
		return &agentregistrycontrol.GetRegistryRecordOutput{
			Descriptors: &awstypes.Descriptors{AgentSkillsDefinition: &awstypes.AgentSkillsDefinitionDescriptor{AdditionalData: additionalData}},
		}
	}
	patch := func(f *awstypes.UpdatedAgentSkillsAdditionalDataFields) *awstypes.UpdatedDescriptors {
		return &awstypes.UpdatedDescriptors{OptionalValue: &awstypes.UpdatedDescriptorsFields{
			AgentSkillsDefinition: &awstypes.UpdatedAgentSkillsDefinitionDescriptor{OptionalValue: &awstypes.UpdatedAgentSkillsDefinitionDescriptorFields{
				AdditionalData: &awstypes.UpdatedAgentSkillsAdditionalData{OptionalValue: f},
			}},
		}}
	}
	source := &awstypes.DescriptorSource{}
	removeSkillMDSource := &awstypes.UpdatedAgentSkillsMdDescriptor{OptionalValue: &awstypes.UpdatedAgentSkillsMdDescriptorFields{Source: &awstypes.UpdatedDescriptorSource{}}}

	for name, testCase := range map[string]struct {
		patch  *awstypes.UpdatedDescriptors
		output *agentregistrycontrol.GetRegistryRecordOutput
		want   *awstypes.UpdatedDescriptors
	}{
		"no descriptors": {
			output: &agentregistrycontrol.GetRegistryRecordOutput{},
		},
		"inline SKILL.md only": {
			output: skills(&awstypes.AgentSkillsAdditionalData{SkillMd: &awstypes.AgentSkillsMdDescriptor{Data: aws.String("md")}}),
		},
		"SKILL.md source": {
			output: skills(&awstypes.AgentSkillsAdditionalData{SkillMd: &awstypes.AgentSkillsMdDescriptor{Data: aws.String("md"), Source: source}}),
			want:   patch(&awstypes.UpdatedAgentSkillsAdditionalDataFields{SkillMd: removeSkillMDSource}),
		},
		"all sources": {
			output: skills(&awstypes.AgentSkillsAdditionalData{
				SkillMd:             &awstypes.AgentSkillsMdDescriptor{Data: aws.String("md"), Source: source},
				SkillPackage:        &awstypes.AgentSkillsPackageDescriptor{Source: source},
				SourceConfiguration: &awstypes.AgentSkillsSourceConfigurationMemberS3{},
			}),
			want: patch(&awstypes.UpdatedAgentSkillsAdditionalDataFields{
				SkillMd:             removeSkillMDSource,
				SkillPackage:        &awstypes.UpdatedAgentSkillsPackageDescriptor{},
				SourceConfiguration: &awstypes.UpdatedAgentSkillsSourceConfiguration{},
			}),
		},
		"merged into a patch": {
			patch: patch(&awstypes.UpdatedAgentSkillsAdditionalDataFields{
				SkillMd:      &awstypes.UpdatedAgentSkillsMdDescriptor{OptionalValue: &awstypes.UpdatedAgentSkillsMdDescriptorFields{DataSchemaVersion: &awstypes.UpdatedDataSchemaVersion{OptionalValue: aws.String("2")}}},
				SkillPackage: &awstypes.UpdatedAgentSkillsPackageDescriptor{},
			}),
			output: skills(&awstypes.AgentSkillsAdditionalData{
				SkillMd:      &awstypes.AgentSkillsMdDescriptor{Source: source},
				SkillPackage: &awstypes.AgentSkillsPackageDescriptor{Source: source},
			}),
			want: patch(&awstypes.UpdatedAgentSkillsAdditionalDataFields{
				SkillMd: &awstypes.UpdatedAgentSkillsMdDescriptor{OptionalValue: &awstypes.UpdatedAgentSkillsMdDescriptorFields{
					DataSchemaVersion: &awstypes.UpdatedDataSchemaVersion{OptionalValue: aws.String("2")},
					Source:            &awstypes.UpdatedDescriptorSource{},
				}},
				SkillPackage: &awstypes.UpdatedAgentSkillsPackageDescriptor{},
			}),
		},
		"descriptors removed": {
			patch:  &awstypes.UpdatedDescriptors{},
			output: skills(&awstypes.AgentSkillsAdditionalData{SkillPackage: &awstypes.AgentSkillsPackageDescriptor{Source: source}}),
			want:   &awstypes.UpdatedDescriptors{},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := removeSkillSources(testCase.patch, testCase.output)
			if diff := cmp.Diff(testCase.want, got, cmpopts.IgnoreUnexported(
				awstypes.UpdatedDescriptors{},
				awstypes.UpdatedDescriptorsFields{},
				awstypes.UpdatedAgentSkillsDefinitionDescriptor{},
				awstypes.UpdatedAgentSkillsDefinitionDescriptorFields{},
				awstypes.UpdatedAgentSkillsAdditionalData{},
				awstypes.UpdatedAgentSkillsAdditionalDataFields{},
				awstypes.UpdatedAgentSkillsMdDescriptor{},
				awstypes.UpdatedAgentSkillsMdDescriptorFields{},
				awstypes.UpdatedAgentSkillsPackageDescriptor{},
				awstypes.UpdatedAgentSkillsSourceConfiguration{},
				awstypes.UpdatedDataSchemaVersion{},
				awstypes.UpdatedDescriptorSource{},
			)); diff != "" {
				t.Errorf("unexpected patch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestReadArtifact(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	dir := t.TempDir()
	content := []byte("abc")
	small := filepath.Join(dir, "skill.zip")
	if err := os.WriteFile(small, content, 0o600); err != nil {
		t.Fatal(err)
	}
	largest := filepath.Join(dir, "largest.zip")
	tooLarge := filepath.Join(dir, "too-large.zip")
	for name, size := range map[string]int64{largest: maxArtifactSize, tooLarge: maxArtifactSize + 1} {
		f, err := os.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if err := f.Truncate(size); err != nil {
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
	}

	for name, testCase := range map[string]struct {
		filename   string
		sourceHash types.String
		wantError  string
		wantSize   int
		wantSHA256 *string
	}{
		"with source_hash":    {filename: small, sourceHash: types.StringValue("0123"), wantSize: len(content), wantSHA256: aws.String("0123")},
		"without source_hash": {filename: small, sourceHash: types.StringNull(), wantSize: len(content)},
		"largest":             {filename: largest, sourceHash: types.StringNull(), wantSize: maxArtifactSize},
		"too large":           {filename: tooLarge, sourceHash: types.StringNull(), wantError: "Skill Package Too Large"},
		"missing":             {filename: filepath.Join(dir, "missing.zip"), sourceHash: types.StringNull(), wantError: "Reading Skill Package"},
		"directory":           {filename: dir, sourceHash: types.StringNull(), wantError: "Reading Skill Package"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, diags := readArtifact(ctx, fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &artifactModel{
				Filename:   types.StringValue(testCase.filename),
				SourceHash: testCase.sourceHash,
			}))

			if testCase.wantError != "" {
				if !diags.HasError() || diags.Errors()[0].Summary() != testCase.wantError {
					t.Fatalf("readArtifact() diagnostics = %v, want error %q", diags, testCase.wantError)
				}
				if got != nil {
					t.Errorf("readArtifact() = %v, want nil", got)
				}
				return
			}
			if diags.HasError() {
				t.Fatalf("readArtifact() diagnostics = %v", diags)
			}
			if len(got.Content) != testCase.wantSize {
				t.Errorf("readArtifact() content is %d bytes, want %d", len(got.Content), testCase.wantSize)
			}
			if diff := cmp.Diff(testCase.wantSHA256, got.Sha256); diff != "" {
				t.Errorf("unexpected Sha256 (-want +got):\n%s", diff)
			}
		})
	}
}

func TestCheckArtifactDigest(t *testing.T) {
	t.Parallel()

	const digest = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"

	for name, testCase := range map[string]struct {
		sha256    *string
		wantError bool
	}{
		"not set":   {},
		"same":      {sha256: aws.String(digest)},
		"uppercase": {sha256: aws.String(strings.ToUpper(digest))},
		"other":     {sha256: aws.String("00"), wantError: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			diags := checkArtifactDigest(&awstypes.RegistryRecordArtifactUpload{Sha256: testCase.sha256}, digest)
			if got := diags.HasError(); got != testCase.wantError {
				t.Fatalf("checkArtifactDigest() has error = %t, want %t: %v", got, testCase.wantError, diags)
			}
			if testCase.wantError {
				if want := path.Root("artifact").AtListIndex(0).AtName("source_hash"); !diags.Errors()[0].(diag.DiagnosticWithPath).Path().Equal(want) {
					t.Errorf("checkArtifactDigest() error path = %s, want %s", diags.Errors()[0].(diag.DiagnosticWithPath).Path(), want)
				}
			}
		})
	}
}

func TestSourceOwnedFieldMismatches(t *testing.T) {
	t.Parallel()

	output := &agentregistrycontrol.GetRegistryRecordOutput{
		Description:   aws.String("From SKILL.md"),
		Name:          aws.String("skill"),
		RecordVersion: aws.String("1.0"),
	}

	for name, testCase := range map[string]struct {
		plan      registryRecordResourceModel
		wantPaths []path.Path
	}{
		"all match": {
			plan: registryRecordResourceModel{Name: types.StringValue("skill"), Description: types.StringValue("From SKILL.md"), RecordVersion: types.StringValue("1.0")},
		},
		"not configured": {
			plan: registryRecordResourceModel{Name: types.StringValue("skill"), Description: types.StringUnknown(), RecordVersion: types.StringNull()},
		},
		"description and version differ": {
			plan:      registryRecordResourceModel{Name: types.StringValue("skill"), Description: types.StringValue("Configured"), RecordVersion: types.StringValue("2.0")},
			wantPaths: []path.Path{path.Root(names.AttrDescription), path.Root("record_version")},
		},
		"name differs": {
			plan:      registryRecordResourceModel{Name: types.StringValue("other"), Description: types.StringNull(), RecordVersion: types.StringNull()},
			wantPaths: []path.Path{path.Root(names.AttrName)},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			diags := sourceOwnedFieldMismatches(testCase.plan, output)

			var got []path.Path
			for _, d := range diags.Errors() {
				if d.Summary() != "Value Set by the Record's Source" {
					t.Errorf("unexpected summary %q", d.Summary())
				}
				got = append(got, d.(diag.DiagnosticWithPath).Path())
			}
			if diff := cmp.Diff(testCase.wantPaths, got, cmp.Comparer(func(x, y path.Path) bool { return x.Equal(y) })); diff != "" {
				t.Errorf("unexpected error paths (-want +got):\n%s", diff)
			}
		})
	}
}

func TestCredentialProviderModelFlattenExpand(t *testing.T) {
	t.Parallel()

	ctx := t.Context()

	for name, testCase := range map[string]struct {
		apiObject awstypes.RegistryRecordCredentialProviderUnion
		wantIAM   bool
		wantOAuth bool
	}{
		"IAM": {
			apiObject: &awstypes.RegistryRecordCredentialProviderUnionMemberIamCredentialProvider{Value: awstypes.RegistryRecordIamCredentialProvider{
				Region:  aws.String(endpoints.UsWest2RegionID),
				RoleArn: aws.String(testServiceARN("iam", "", "role/example")),
				Service: aws.String("execute-api"),
			}},
			wantIAM: true,
		},
		"OAuth": {
			apiObject: &awstypes.RegistryRecordCredentialProviderUnionMemberOauthCredentialProvider{Value: awstypes.RegistryRecordOAuthCredentialProvider{
				GrantType:        awstypes.RegistryRecordOAuthGrantTypeClientCredentials,
				ProviderArn:      aws.String(testServiceARN("bedrock-agentcore", endpoints.UsWest2RegionID, "token-vault/default/oauth2credentialprovider/example")),
				CustomParameters: map[string]string{"audience": "example"},
				Scopes:           []string{"read", "write"},
			}},
			wantOAuth: true,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var model credentialProviderModel
			// The flattener receives the union member by value.
			var member any
			switch v := testCase.apiObject.(type) {
			case *awstypes.RegistryRecordCredentialProviderUnionMemberIamCredentialProvider:
				member = *v
			case *awstypes.RegistryRecordCredentialProviderUnionMemberOauthCredentialProvider:
				member = *v
			}
			if diags := model.Flatten(ctx, member); diags.HasError() {
				t.Fatalf("Flatten() diagnostics = %v", diags)
			}
			if got := hasElements(model.IAMCredentialProvider); got != testCase.wantIAM {
				t.Errorf("iam_credential_provider set = %t, want %t", got, testCase.wantIAM)
			}
			if got := hasElements(model.OAuthCredentialProvider); got != testCase.wantOAuth {
				t.Errorf("oauth_credential_provider set = %t, want %t", got, testCase.wantOAuth)
			}

			got, diags := model.Expand(ctx)
			if diags.HasError() {
				t.Fatalf("Expand() diagnostics = %v", diags)
			}
			if diff := cmp.Diff(testCase.apiObject, got, cmpopts.IgnoreUnexported(
				awstypes.RegistryRecordCredentialProviderUnionMemberIamCredentialProvider{},
				awstypes.RegistryRecordCredentialProviderUnionMemberOauthCredentialProvider{},
				awstypes.RegistryRecordIamCredentialProvider{},
				awstypes.RegistryRecordOAuthCredentialProvider{},
			)); diff != "" {
				t.Errorf("unexpected round trip (-want +got):\n%s", diff)
			}
		})
	}
}

func TestFlattenProvenance(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	output := &agentregistrycontrol.GetRegistryRecordOutput{
		Provenance: []awstypes.Provenance{{
			Relation:   awstypes.ProvenanceRelationDetectedFrom,
			SourceId:   aws.String(testServiceARN("bedrock-agentcore", endpoints.UsWest2RegionID, "runtime/example")),
			SourceType: awstypes.SourceTypeAwsBedrockAgentcoreRuntime,
			SourceDetails: &awstypes.SourceDetailsMemberAgentcoreRuntime{Value: awstypes.AgentCoreRuntimeSourceDetails{
				AuthorizerConfiguration: &awstypes.AuthorizerConfigurationMemberCustomJWTAuthorizer{Value: awstypes.CustomJWTAuthorizerConfiguration{
					AllowedClients: []string{"client"},
					DiscoveryUrl:   aws.String("https://example.com/.well-known/openid-configuration"),
				}},
				ProtocolConfiguration: &awstypes.AgentCoreRuntimeProtocolConfiguration{ServerProtocol: awstypes.AgentCoreRuntimeServerProtocolMcp},
			}},
		}},
		QuarantineStatus: awstypes.QuarantineStatusQuarantined,
	}

	var data registryRecordResourceModel
	if diags := fwflex.Flatten(ctx, output, &data); diags.HasError() {
		t.Fatalf("Flatten() diagnostics = %v", diags)
	}

	if got, want := data.QuarantineStatus.ValueEnum(), awstypes.QuarantineStatusQuarantined; got != want {
		t.Errorf("quarantine_status = %s, want %s", got, want)
	}
	provenance, diags := data.Provenance.ToSlice(ctx)
	if diags.HasError() || len(provenance) != 1 {
		t.Fatalf("provenance = %v, %v", provenance, diags)
	}
	if got, want := provenance[0].SourceType.ValueEnum(), awstypes.SourceTypeAwsBedrockAgentcoreRuntime; got != want {
		t.Errorf("source_type = %s, want %s", got, want)
	}
	details, diags := provenance[0].SourceDetails.ToPtr(ctx)
	if diags.HasError() || details == nil {
		t.Fatalf("source_details = %v, %v", details, diags)
	}
	if hasElements(details.AgentCoreGateway) || !hasElements(details.AgentCoreRuntime) {
		t.Fatalf("source_details members: gateway %t, runtime %t", hasElements(details.AgentCoreGateway), hasElements(details.AgentCoreRuntime))
	}
	runtime, diags := details.AgentCoreRuntime.ToPtr(ctx)
	if diags.HasError() {
		t.Fatal(diags)
	}
	protocol, diags := runtime.ProtocolConfiguration.ToPtr(ctx)
	if diags.HasError() || protocol == nil || protocol.ServerProtocol.ValueEnum() != awstypes.AgentCoreRuntimeServerProtocolMcp {
		t.Errorf("protocol_configuration = %v, %v", protocol, diags)
	}
	authorizer, diags := runtime.AuthorizerConfiguration.ToPtr(ctx)
	if diags.HasError() || authorizer == nil {
		t.Fatalf("authorizer_configuration = %v, %v", authorizer, diags)
	}
	jwt, diags := authorizer.CustomJWTAuthorizer.ToPtr(ctx)
	if diags.HasError() || jwt == nil || jwt.DiscoveryURL.ValueString() != "https://example.com/.well-known/openid-configuration" {
		t.Errorf("custom_jwt_authorizer = %v, %v", jwt, diags)
	}
}

func TestFlattenProvenanceUnknownUnionMembers(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	unknown := &awstypes.UnknownUnionMember{Tag: "futureMember"}
	gateway := func(authorizer awstypes.AuthorizerConfiguration) awstypes.Provenance {
		return awstypes.Provenance{
			Relation:   awstypes.ProvenanceRelationDetectedFrom,
			SourceId:   aws.String(testServiceARN("bedrock-agentcore", endpoints.UsWest2RegionID, "gateway/example")),
			SourceType: awstypes.SourceTypeAwsBedrockAgentcoreGateway,
			SourceDetails: &awstypes.SourceDetailsMemberAgentcoreGateway{Value: awstypes.AgentCoreGatewaySourceDetails{
				AuthorizerConfiguration: authorizer,
			}},
		}
	}
	jwt := awstypes.CustomJWTAuthorizerConfiguration{
		CustomClaims: []awstypes.CustomClaimValidationType{{
			AuthorizingClaimMatchValue: &awstypes.AuthorizingClaimMatchValueType{
				ClaimMatchOperator: awstypes.ClaimMatchOperatorTypeEquals,
				ClaimMatchValue:    unknown,
			},
			InboundTokenClaimName:      aws.String("claim"),
			InboundTokenClaimValueType: awstypes.InboundTokenClaimValueTypeString,
		}},
		DiscoveryUrl:    aws.String("https://example.com/.well-known/openid-configuration"),
		PrivateEndpoint: unknown,
		PrivateEndpointOverrides: []awstypes.PrivateEndpointOverride{{
			Domain:          aws.String("example.com"),
			PrivateEndpoint: &awstypes.PrivateEndpointMemberSelfManagedLatticeResource{Value: unknown},
		}},
	}
	output := &agentregistrycontrol.GetRegistryRecordOutput{
		Provenance: []awstypes.Provenance{
			gateway(unknown),
			gateway(&awstypes.AuthorizerConfigurationMemberCustomJWTAuthorizer{Value: jwt}),
			{
				Relation:      awstypes.ProvenanceRelationDetectedFrom,
				SourceId:      aws.String("example"),
				SourceDetails: unknown,
			},
		},
	}

	var data registryRecordResourceModel
	if diags := fwflex.Flatten(ctx, output, &data); diags.HasError() {
		t.Fatalf("Flatten() diagnostics = %v", diags)
	}

	provenance, diags := data.Provenance.ToSlice(ctx)
	if diags.HasError() || len(provenance) != 3 {
		t.Fatalf("provenance = %v, %v", provenance, diags)
	}
	authorizer := func(i int) *authorizerConfigurationModel {
		t.Helper()
		details, diags := provenance[i].SourceDetails.ToPtr(ctx)
		if diags.HasError() || details == nil {
			t.Fatalf("provenance[%d].source_details = %v, %v", i, details, diags)
		}
		gateway, diags := details.AgentCoreGateway.ToPtr(ctx)
		if diags.HasError() || gateway == nil {
			t.Fatalf("provenance[%d].agentcore_gateway = %v, %v", i, gateway, diags)
		}
		authorizer, diags := gateway.AuthorizerConfiguration.ToPtr(ctx)
		if diags.HasError() {
			t.Fatal(diags)
		}
		return authorizer
	}

	if got := authorizer(0); got != nil {
		t.Errorf("unknown authorizer_configuration = %v, want null", got)
	}

	configured := authorizer(1)
	if configured == nil {
		t.Fatal("authorizer_configuration is null")
	}
	gotJWT, diags := configured.CustomJWTAuthorizer.ToPtr(ctx)
	if diags.HasError() || gotJWT == nil || gotJWT.DiscoveryURL.ValueString() != aws.ToString(jwt.DiscoveryUrl) {
		t.Fatalf("custom_jwt_authorizer = %v, %v", gotJWT, diags)
	}
	if hasElements(gotJWT.PrivateEndpoint) {
		t.Error("unknown private_endpoint isn't null")
	}
	claims, diags := gotJWT.CustomClaims.ToSlice(ctx)
	if diags.HasError() || len(claims) != 1 {
		t.Fatalf("custom_claim = %v, %v", claims, diags)
	}
	matchValue, diags := claims[0].AuthorizingClaimMatchValue.ToPtr(ctx)
	if diags.HasError() || matchValue == nil || matchValue.ClaimMatchOperator.ValueEnum() != awstypes.ClaimMatchOperatorTypeEquals || hasElements(matchValue.ClaimMatchValue) {
		t.Errorf("authorizing_claim_match_value = %v, %v", matchValue, diags)
	}
	overrides, diags := gotJWT.PrivateEndpointOverrides.ToSlice(ctx)
	if diags.HasError() || len(overrides) != 1 || overrides[0].Domain.ValueString() != "example.com" || hasElements(overrides[0].PrivateEndpoint) {
		t.Errorf("private_endpoint_override = %v, %v", overrides, diags)
	}

	details, diags := provenance[2].SourceDetails.ToPtr(ctx)
	if diags.HasError() {
		t.Fatal(diags)
	}
	if details != nil && (hasElements(details.AgentCoreGateway) || hasElements(details.AgentCoreRuntime) || hasElements(details.DevOpsAgentAgentSpace) || hasElements(details.EKSDeployment) || hasElements(details.QuickAgent)) {
		t.Errorf("unknown source_details = %v, want no member set", details)
	}

	// The SDK output isn't changed.
	sdkJWT := output.Provenance[1].SourceDetails.(*awstypes.SourceDetailsMemberAgentcoreGateway).Value.AuthorizerConfiguration.(*awstypes.AuthorizerConfigurationMemberCustomJWTAuthorizer).Value
	if _, ok := sdkJWT.CustomClaims[0].AuthorizingClaimMatchValue.ClaimMatchValue.(*awstypes.UnknownUnionMember); !ok {
		t.Error("SDK claim_match_value was changed")
	}
	if _, ok := sdkJWT.PrivateEndpointOverrides[0].PrivateEndpoint.(*awstypes.PrivateEndpointMemberSelfManagedLatticeResource); !ok {
		t.Error("SDK private_endpoint_override was changed")
	}
}

func TestUpdatedSourceOAuthCustomParameters(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	source := func(customParameters map[string]string) fwtypes.ListNestedObjectValueOf[descriptorSourceModel] {
		return testOAuthSource(ctx, customParameters)
	}

	for name, testCase := range map[string]struct {
		plan, state fwtypes.ListNestedObjectValueOf[descriptorSourceModel]
		want        map[string]string
		wantNil     bool
	}{
		"unchanged": {plan: source(map[string]string{"audience": "a"}), state: source(map[string]string{"audience": "a"}), wantNil: true},
		"set":       {plan: source(map[string]string{"audience": "a"}), state: source(nil), want: map[string]string{"audience": "a"}},
		"changed":   {plan: source(map[string]string{"audience": "b"}), state: source(map[string]string{"audience": "a"}), want: map[string]string{"audience": "b"}},
		"removed":   {plan: source(nil), state: source(map[string]string{"audience": "a"})},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var diags diag.Diagnostics
			got := updatedSource(ctx, &diags, testCase.plan, testCase.state)
			if diags.HasError() {
				t.Fatal(diags)
			}
			if testCase.wantNil {
				if got != nil {
					t.Fatalf("updatedSource() = %v, want nil", got)
				}
				return
			}
			if got == nil || got.OptionalValue == nil {
				t.Fatalf("updatedSource() = %v, want a source", got)
			}
			oauth := got.OptionalValue.FromUrl.CredentialProviderConfigurations[0].CredentialProvider.(*awstypes.RegistryRecordCredentialProviderUnionMemberOauthCredentialProvider)
			if diff := cmp.Diff(testCase.want, oauth.Value.CustomParameters, cmpopts.EquateEmpty()); diff != "" {
				t.Errorf("unexpected custom parameters (-want +got):\n%s", diff)
			}
		})
	}
}

func TestHasOAuthCustomParameters(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	source := func(customParameters map[string]string) *awstypes.DescriptorSource {
		return &awstypes.DescriptorSource{FromUrl: &awstypes.DescriptorSourceFromUrl{
			CredentialProviderConfigurations: []awstypes.RegistryRecordCredentialProviderConfiguration{{
				CredentialProvider: &awstypes.RegistryRecordCredentialProviderUnionMemberOauthCredentialProvider{Value: awstypes.RegistryRecordOAuthCredentialProvider{
					CustomParameters: customParameters,
					GrantType:        awstypes.RegistryRecordOAuthGrantTypeClientCredentials,
					ProviderArn:      aws.String(testServiceARN("bedrock-agentcore", endpoints.UsWest2RegionID, "token-vault/default/oauth2credentialprovider/example")),
				}},
				CredentialProviderType: awstypes.RegistryRecordCredentialProviderTypeOauth,
			}},
			Url: aws.String("https://example.com/source"),
		}}
	}
	mcpServer := func(source *awstypes.DescriptorSource) *awstypes.Descriptors {
		return &awstypes.Descriptors{McpServer: &awstypes.McpServerDescriptor{Source: source}}
	}
	skillMD := func(source *awstypes.DescriptorSource) *awstypes.Descriptors {
		return &awstypes.Descriptors{AgentSkillsDefinition: &awstypes.AgentSkillsDefinitionDescriptor{
			AdditionalData: &awstypes.AgentSkillsAdditionalData{SkillMd: &awstypes.AgentSkillsMdDescriptor{Source: source}},
		}}
	}

	for name, testCase := range map[string]struct {
		descriptors *awstypes.Descriptors
		want        bool
	}{
		"no descriptors":            {},
		"no source":                 {descriptors: mcpServer(nil)},
		"no custom parameters":      {descriptors: mcpServer(source(nil))},
		"mcp_server source":         {descriptors: mcpServer(source(map[string]string{"audience": "a"})), want: true},
		"skill_md source":           {descriptors: skillMD(source(map[string]string{"audience": "a"})), want: true},
		"skill_md without settings": {descriptors: skillMD(source(nil))},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var data registryRecordResourceModel
			if diags := fwflex.Flatten(ctx, &agentregistrycontrol.GetRegistryRecordOutput{Descriptors: testCase.descriptors}, &data); diags.HasError() {
				t.Fatalf("Flatten() diagnostics = %v", diags)
			}
			if got := hasOAuthCustomParameters(ctx, data.Descriptors); got != testCase.want {
				t.Errorf("hasOAuthCustomParameters() = %t, want %t", got, testCase.want)
			}
		})
	}
}

func testFlattenedDescriptors(ctx context.Context, t *testing.T, v *awstypes.Descriptors) fwtypes.ListNestedObjectValueOf[descriptorsModel] {
	t.Helper()

	var data registryRecordResourceModel
	if diags := fwflex.Flatten(ctx, &agentregistrycontrol.GetRegistryRecordOutput{Descriptors: v}, &data); diags.HasError() {
		t.Fatalf("Flatten() diagnostics = %v", diags)
	}

	return data.Descriptors
}

func testURLSource(url string) *awstypes.DescriptorSource {
	return &awstypes.DescriptorSource{FromUrl: &awstypes.DescriptorSourceFromUrl{Url: aws.String(url)}}
}

func TestSourceNeedsSynchronization(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	a2a := func(data *string, source *awstypes.DescriptorSource) *awstypes.Descriptors {
		return &awstypes.Descriptors{A2aAgentCard: &awstypes.A2aAgentCardDescriptor{Data: data, Source: source}}
	}
	mcp := func(data *string, source *awstypes.DescriptorSource) *awstypes.Descriptors {
		return &awstypes.Descriptors{McpServer: &awstypes.McpServerDescriptor{Data: data, Source: source}}
	}
	mcpWithTools := func(source *awstypes.DescriptorSource) *awstypes.Descriptors {
		return &awstypes.Descriptors{McpServer: &awstypes.McpServerDescriptor{
			AdditionalData: &awstypes.McpServerAdditionalData{Tools: &awstypes.McpToolsDescriptor{Data: aws.String(`{"tools":[]}`)}},
			Source:         source,
		}}
	}
	withCredentials := func(v *awstypes.DescriptorSource) *awstypes.DescriptorSource {
		out := *v.FromUrl
		out.CredentialProviderConfigurations = []awstypes.RegistryRecordCredentialProviderConfiguration{{
			CredentialProvider: &awstypes.RegistryRecordCredentialProviderUnionMemberIamCredentialProvider{Value: awstypes.RegistryRecordIamCredentialProvider{
				RoleArn: aws.String(testServiceARN("iam", "", "role/example")),
			}},
			CredentialProviderType: awstypes.RegistryRecordCredentialProviderTypeIam,
		}}
		return &awstypes.DescriptorSource{FromUrl: &out}
	}
	card := aws.String(`{"name":"example"}`)
	first, second := testURLSource("https://example.com/first"), testURLSource("https://example.com/second")

	for name, testCase := range map[string]struct {
		config, plan, state *awstypes.Descriptors
		want                bool
	}{
		"a2a data to source":         {config: a2a(nil, first), plan: a2a(card, first), state: a2a(card, nil), want: true},
		"a2a source changed":         {config: a2a(nil, second), plan: a2a(card, second), state: a2a(card, first), want: true},
		"a2a source unchanged":       {config: a2a(nil, first), plan: a2a(card, first), state: a2a(card, first)},
		"a2a source added with data": {config: a2a(card, first), plan: a2a(card, first), state: a2a(card, nil)},
		"a2a source removed":         {config: a2a(card, nil), plan: a2a(card, nil), state: a2a(card, first)},
		"mcp data to source":         {config: mcp(nil, first), plan: mcp(card, first), state: mcp(card, nil), want: true},
		"a2a credentials changed":    {config: a2a(nil, withCredentials(first)), plan: a2a(card, withCredentials(first)), state: a2a(card, first)},
		"mcp source with tools":      {config: mcpWithTools(first), plan: mcpWithTools(first), state: mcp(card, nil)},
		"custom to mcp source":       {config: mcp(nil, first), plan: mcp(nil, first), state: &awstypes.Descriptors{Custom: &awstypes.CustomDescriptor{Data: card}}, want: true},
		"http source changed":        {config: &awstypes.Descriptors{Http: &awstypes.HttpDescriptor{Source: second}}, plan: &awstypes.Descriptors{Http: &awstypes.HttpDescriptor{Source: second}}, state: &awstypes.Descriptors{Http: &awstypes.HttpDescriptor{Source: first}}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, diags := sourceNeedsSynchronization(ctx, testFlattenedDescriptors(ctx, t, testCase.config), testFlattenedDescriptors(ctx, t, testCase.plan), testFlattenedDescriptors(ctx, t, testCase.state))
			if diags.HasError() {
				t.Fatal(diags)
			}
			if got != testCase.want {
				t.Errorf("sourceNeedsSynchronization() = %t, want %t", got, testCase.want)
			}
		})
	}
}

func TestUpdatedDescriptorsSkillSourceSwitch(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	skillMDSource := &awstypes.Descriptors{AgentSkillsDefinition: &awstypes.AgentSkillsDefinitionDescriptor{
		AdditionalData: &awstypes.AgentSkillsAdditionalData{SkillMd: &awstypes.AgentSkillsMdDescriptor{Source: testURLSource("s3://example/SKILL.md")}},
	}}
	skillPackageSource := &awstypes.Descriptors{AgentSkillsDefinition: &awstypes.AgentSkillsDefinitionDescriptor{
		AdditionalData: &awstypes.AgentSkillsAdditionalData{SkillPackage: &awstypes.AgentSkillsPackageDescriptor{Source: testURLSource("s3://example/skill.zip")}},
	}}
	additionalData := func(t *testing.T, v *awstypes.UpdatedDescriptors) *awstypes.UpdatedAgentSkillsAdditionalDataFields {
		t.Helper()
		if v == nil || v.OptionalValue == nil || v.OptionalValue.AgentSkillsDefinition == nil || v.OptionalValue.AgentSkillsDefinition.OptionalValue == nil ||
			v.OptionalValue.AgentSkillsDefinition.OptionalValue.AdditionalData == nil || v.OptionalValue.AgentSkillsDefinition.OptionalValue.AdditionalData.OptionalValue == nil {
			t.Fatalf("updatedDescriptors() = %v, want an additional_data patch", v)
		}
		return v.OptionalValue.AgentSkillsDefinition.OptionalValue.AdditionalData.OptionalValue
	}

	t.Run("skill_md.source to skill_package.source", func(t *testing.T) {
		t.Parallel()

		v, diags := updatedDescriptors(ctx, testFlattenedDescriptors(ctx, t, skillPackageSource), testFlattenedDescriptors(ctx, t, skillMDSource), false)
		if diags.HasError() {
			t.Fatal(diags)
		}
		// The record's SKILL.md source is removed even when Terraform didn't set it.
		got := additionalData(t, removeSkillMDSource(v, &agentregistrycontrol.GetRegistryRecordOutput{Descriptors: skillMDSource}))
		if got.SkillPackage == nil || got.SkillPackage.OptionalValue == nil || got.SkillPackage.OptionalValue.Source == nil {
			t.Errorf("skill_package = %v, want the new source", got.SkillPackage)
		}
		if got.SkillMd == nil || got.SkillMd.OptionalValue == nil || got.SkillMd.OptionalValue.Source == nil || got.SkillMd.OptionalValue.Source.OptionalValue != nil {
			t.Errorf("skill_md = %v, want the removal of its source", got.SkillMd)
		}
		if got.SkillMd != nil && got.SkillMd.OptionalValue != nil && (got.SkillMd.OptionalValue.Data != nil || got.SkillMd.OptionalValue.DataSchemaVersion != nil) {
			t.Errorf("skill_md = %v, want the content left to the package", got.SkillMd.OptionalValue)
		}
	})

	t.Run("skill_package.source without a SKILL.md source", func(t *testing.T) {
		t.Parallel()

		v, diags := updatedDescriptors(ctx, testFlattenedDescriptors(ctx, t, skillPackageSource), testFlattenedDescriptors(ctx, t, skillMDSource), false)
		if diags.HasError() {
			t.Fatal(diags)
		}
		if got := additionalData(t, removeSkillMDSource(v, &agentregistrycontrol.GetRegistryRecordOutput{Descriptors: skillPackageSource})); got.SkillMd != nil {
			t.Errorf("skill_md = %v, want no change", got.SkillMd)
		}
	})

	t.Run("skill_package.source to skill_md.source", func(t *testing.T) {
		t.Parallel()

		v, diags := updatedDescriptors(ctx, testFlattenedDescriptors(ctx, t, skillMDSource), testFlattenedDescriptors(ctx, t, skillPackageSource), false)
		if diags.HasError() {
			t.Fatal(diags)
		}
		got := additionalData(t, removeSkillMDSource(v, &agentregistrycontrol.GetRegistryRecordOutput{Descriptors: skillPackageSource}))
		if got.SkillPackage == nil || got.SkillPackage.OptionalValue != nil {
			t.Errorf("skill_package = %v, want its removal", got.SkillPackage)
		}
		if got.SkillMd == nil || got.SkillMd.OptionalValue == nil || got.SkillMd.OptionalValue.Source == nil || got.SkillMd.OptionalValue.Source.OptionalValue == nil {
			t.Errorf("skill_md = %v, want the new source", got.SkillMd)
		}
	})
}

func testOAuthSource(ctx context.Context, customParameters map[string]string) fwtypes.ListNestedObjectValueOf[descriptorSourceModel] {
	parameters := fwtypes.NewMapValueOfNull[types.String](ctx)
	if customParameters != nil {
		parameters = fwflex.FlattenFrameworkStringValueMapOfString(ctx, customParameters)
	}
	return fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &descriptorSourceModel{
		FromURL: fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &fromURLSourceModel{
			CredentialProviderConfigurations: fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &credentialProviderConfigurationModel{
				CredentialProvider: fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &credentialProviderModel{
					IAMCredentialProvider: fwtypes.NewListNestedObjectValueOfNull[iamCredentialProviderModel](ctx),
					OAuthCredentialProvider: fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &oauthCredentialProviderModel{
						CustomParameters: parameters,
						GrantType:        fwtypes.StringEnumValue(awstypes.RegistryRecordOAuthGrantTypeClientCredentials),
						ProviderARN:      fwtypes.ARNValue(testServiceARN("bedrock-agentcore", endpoints.UsWest2RegionID, "token-vault/default/oauth2credentialprovider/example")),
						Scopes:           fwtypes.NewListValueOfNull[types.String](ctx),
					}),
				}),
				CredentialProviderType: fwtypes.StringEnumValue(awstypes.RegistryRecordCredentialProviderTypeOauth),
			}),
			URL: types.StringValue("https://example.com/mcp"),
		}),
	})
}

func testServiceARN(service, region, resource string) string {
	return arn.ARN{
		Partition: endpoints.AwsPartitionID,
		Service:   service,
		Region:    region,
		AccountID: "111122223333",
		Resource:  resource,
	}.String()
}

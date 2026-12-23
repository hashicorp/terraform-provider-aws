// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package agentregistry

import (
	"context"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/aws/arn"
	"github.com/aws/aws-sdk-go-v2/service/agentregistrycontrol"
	awstypes "github.com/aws/aws-sdk-go-v2/service/agentregistrycontrol/types"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/hashicorp/aws-sdk-go-base/v2/endpoints"
	"github.com/hashicorp/terraform-plugin-framework/types"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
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

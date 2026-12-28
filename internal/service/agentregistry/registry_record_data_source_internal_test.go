// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package agentregistry

import (
	"errors"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	awstypes "github.com/aws/aws-sdk-go-v2/service/agentregistrycontrol/types"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestValidateRegistryRecordIdentifiers(t *testing.T) {
	t.Parallel()

	const (
		ownerAccountID = "111122223333"
		otherAccountID = "444455556666"
	)

	for name, testCase := range map[string]struct {
		registryID      string
		recordID        string
		callerAccountID string
		wantError       bool
		wantPath        path.Path
		wantSummary     string
	}{
		"IDs":                         {registryID: "reg123", recordID: "rec456", callerAccountID: ownerAccountID},
		"registry ARN and record ID":  {registryID: testARN(ownerAccountID, "registry/reg123"), recordID: "rec456", callerAccountID: otherAccountID},
		"registry ID and record ARN":  {registryID: "reg123", recordID: testRecordARN, callerAccountID: ownerAccountID},
		"registry ARN and record ARN": {registryID: testARN(ownerAccountID, "registry/reg123"), recordID: testRecordARN, callerAccountID: otherAccountID},
		"record ARN in another registry": {
			registryID: "reg999", recordID: testRecordARN, callerAccountID: ownerAccountID,
			wantError: true, wantPath: path.Root("record_id"), wantSummary: "Record Not in Registry",
		},
		"record ARN in another registry ARN": {
			registryID: testARN(ownerAccountID, "registry/reg999"), recordID: testRecordARN, callerAccountID: ownerAccountID,
			wantError: true, wantPath: path.Root("record_id"), wantSummary: "Record Not in Registry",
		},
		"record ARN in another account's registry": {
			registryID: testARN(otherAccountID, "registry/reg123"), recordID: testRecordARN, callerAccountID: otherAccountID,
			wantError: true, wantPath: path.Root("record_id"), wantSummary: "Record Not in Registry",
		},
		"shared record with registry ID": {
			registryID: "reg123", recordID: testRecordARN, callerAccountID: otherAccountID,
			wantError: true, wantPath: path.Root("registry_id"), wantSummary: "Registry ARN Required",
		},
		"malformed record ARN": {
			registryID: "reg123", recordID: testARN(ownerAccountID, "registry/reg123"), callerAccountID: ownerAccountID,
			wantError: true, wantPath: path.Root("record_id"), wantSummary: "Invalid Record ARN",
		},
		"unknown caller account": {registryID: "reg123", recordID: testRecordARN},
		"unknown caller account, another registry": {
			registryID: "reg999", recordID: testRecordARN,
			wantError: true, wantPath: path.Root("record_id"), wantSummary: "Record Not in Registry",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			diags := validateRegistryRecordIdentifiers(testCase.registryID, testCase.recordID, testCase.callerAccountID)
			if got := diags.HasError(); got != testCase.wantError {
				t.Fatalf("HasError() = %t, want %t: %v", got, testCase.wantError, diags)
			}
			if !testCase.wantError {
				return
			}

			errorDiags := diags.Errors()
			if got := len(errorDiags); got != 1 {
				t.Fatalf("got %d errors, want 1: %v", got, errorDiags)
			}
			if got := errorDiags[0].Summary(); got != testCase.wantSummary {
				t.Errorf("summary = %q, want %q", got, testCase.wantSummary)
			}
			if d, ok := errorDiags[0].(diag.DiagnosticWithPath); !ok || !d.Path().Equal(testCase.wantPath) {
				t.Errorf("error isn't on attribute %s: %v", testCase.wantPath, errorDiags[0])
			}
		})
	}
}

func TestClearOAuthCustomParameters(t *testing.T) {
	t.Parallel()

	newSource := func() *awstypes.DescriptorSource {
		return &awstypes.DescriptorSource{
			FromUrl: &awstypes.DescriptorSourceFromUrl{
				Url: aws.String("https://example.com/descriptor.json"),
				CredentialProviderConfigurations: []awstypes.RegistryRecordCredentialProviderConfiguration{
					{
						CredentialProviderType: awstypes.RegistryRecordCredentialProviderTypeIam,
						CredentialProvider: &awstypes.RegistryRecordCredentialProviderUnionMemberIamCredentialProvider{Value: awstypes.RegistryRecordIamCredentialProvider{
							RoleArn: aws.String("example-role"),
						}},
					},
					{
						CredentialProviderType: awstypes.RegistryRecordCredentialProviderTypeOauth,
						CredentialProvider: &awstypes.RegistryRecordCredentialProviderUnionMemberOauthCredentialProvider{Value: awstypes.RegistryRecordOAuthCredentialProvider{
							CustomParameters: map[string]string{"audience": "example"},
							ProviderArn:      aws.String("example-provider"),
						}},
					},
				},
			},
		}
	}

	for name, descriptors := range map[string]*awstypes.Descriptors{
		"a2a_agent_card": {A2aAgentCard: &awstypes.A2aAgentCardDescriptor{Source: newSource()}},
		"skill_md": {AgentSkillsDefinition: &awstypes.AgentSkillsDefinitionDescriptor{AdditionalData: &awstypes.AgentSkillsAdditionalData{
			SkillMd: &awstypes.AgentSkillsMdDescriptor{Source: newSource()},
		}}},
		"skill_package": {AgentSkillsDefinition: &awstypes.AgentSkillsDefinitionDescriptor{AdditionalData: &awstypes.AgentSkillsAdditionalData{
			SkillPackage: &awstypes.AgentSkillsPackageDescriptor{Source: newSource()},
		}}},
		"agui":                 {Agui: &awstypes.AgUiDescriptor{Source: newSource()}},
		"http":                 {Http: &awstypes.HttpDescriptor{Source: newSource()}},
		"mcp_server":           {McpServer: &awstypes.McpServerDescriptor{Source: newSource()}},
		"signature_agent_card": {SignatureAgentCard: &awstypes.SignatureAgentCardDescriptor{Source: newSource()}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			clearOAuthCustomParameters(descriptors)

			var sources []*awstypes.DescriptorSource
			switch {
			case descriptors.A2aAgentCard != nil:
				sources = append(sources, descriptors.A2aAgentCard.Source)
			case descriptors.AgentSkillsDefinition != nil:
				if v := descriptors.AgentSkillsDefinition.AdditionalData.SkillMd; v != nil {
					sources = append(sources, v.Source)
				}
				if v := descriptors.AgentSkillsDefinition.AdditionalData.SkillPackage; v != nil {
					sources = append(sources, v.Source)
				}
			case descriptors.Agui != nil:
				sources = append(sources, descriptors.Agui.Source)
			case descriptors.Http != nil:
				sources = append(sources, descriptors.Http.Source)
			case descriptors.McpServer != nil:
				sources = append(sources, descriptors.McpServer.Source)
			case descriptors.SignatureAgentCard != nil:
				sources = append(sources, descriptors.SignatureAgentCard.Source)
			}
			if len(sources) != 1 {
				t.Fatalf("got %d sources, want 1", len(sources))
			}

			configurations := sources[0].FromUrl.CredentialProviderConfigurations
			oauth := configurations[1].CredentialProvider.(*awstypes.RegistryRecordCredentialProviderUnionMemberOauthCredentialProvider).Value
			if oauth.CustomParameters != nil {
				t.Errorf("custom parameters not cleared: %v", oauth.CustomParameters)
			}
			if aws.ToString(oauth.ProviderArn) == "" {
				t.Error("provider ARN cleared")
			}
			if iam := configurations[0].CredentialProvider.(*awstypes.RegistryRecordCredentialProviderUnionMemberIamCredentialProvider).Value; aws.ToString(iam.RoleArn) == "" {
				t.Error("role ARN cleared")
			}
		})
	}

	// No descriptors.
	clearOAuthCustomParameters(nil)
	clearOAuthCustomParameters(&awstypes.Descriptors{Custom: &awstypes.CustomDescriptor{Data: aws.String("{}")}})
}

// TestClearOAuthCustomParametersAllSources fills every descriptor source that the SDK's Descriptors type can reach,
// so that a source added to the API but not to clearOAuthCustomParameters fails the test.
func TestClearOAuthCustomParametersAllSources(t *testing.T) {
	t.Parallel()

	var descriptors awstypes.Descriptors
	fillDescriptorSources(reflect.ValueOf(&descriptors).Elem(), nil)

	before := customParametersPaths(reflect.ValueOf(&descriptors), "descriptors")
	// a2a_agent_card, skill_md, skill_package, agui, http, mcp_server, signature_agent_card.
	if got, want := len(before), 7; got < want {
		t.Fatalf("filled %d custom parameters, want at least %d: %v", got, want, before)
	}

	clearOAuthCustomParameters(&descriptors)

	if after := customParametersPaths(reflect.ValueOf(&descriptors), "descriptors"); len(after) > 0 {
		t.Errorf("custom parameters not cleared: %v", after)
	}
}

var (
	descriptorSourceType  = reflect.TypeFor[*awstypes.DescriptorSource]()
	customParametersField = "CustomParameters"
)

// fillDescriptorSources sets every descriptor source reachable through the pointers, structs and slices of v
// to a source with OAuth custom parameters, and sets every CustomParameters map field.
func fillDescriptorSources(v reflect.Value, seen []reflect.Type) {
	if v.Kind() != reflect.Struct || slices.Contains(seen, v.Type()) {
		return
	}
	seen = append(seen, v.Type())

	for i := range v.NumField() {
		field, fieldType := v.Field(i), v.Type().Field(i)
		if !fieldType.IsExported() {
			continue
		}

		switch {
		case field.Type() == descriptorSourceType:
			field.Set(reflect.ValueOf(newOAuthDescriptorSource()))
		case fieldType.Name == customParametersField && field.Kind() == reflect.Map:
			m := reflect.MakeMap(field.Type())
			m.SetMapIndex(reflect.ValueOf("audience"), reflect.ValueOf("example"))
			field.Set(m)
		case field.Kind() == reflect.Pointer && field.Type().Elem().Kind() == reflect.Struct:
			field.Set(reflect.New(field.Type().Elem()))
			fillDescriptorSources(field.Elem(), seen)
		case field.Kind() == reflect.Struct:
			fillDescriptorSources(field, seen)
		case field.Kind() == reflect.Slice && field.Type().Elem().Kind() == reflect.Struct:
			field.Set(reflect.MakeSlice(field.Type(), 1, 1))
			fillDescriptorSources(field.Index(0), seen)
		}
	}
}

// customParametersPaths returns the paths of the non-empty CustomParameters maps in v.
func customParametersPaths(v reflect.Value, p string) []string {
	var paths []string

	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		if !v.IsNil() {
			paths = append(paths, customParametersPaths(v.Elem(), p)...)
		}
	case reflect.Slice:
		for i := range v.Len() {
			paths = append(paths, customParametersPaths(v.Index(i), p+"["+strconv.Itoa(i)+"]")...)
		}
	case reflect.Struct:
		for i := range v.NumField() {
			field, fieldType := v.Field(i), v.Type().Field(i)
			if !fieldType.IsExported() {
				continue
			}
			if fieldType.Name == customParametersField && field.Kind() == reflect.Map {
				if field.Len() > 0 {
					paths = append(paths, p+"."+fieldType.Name)
				}
				continue
			}
			paths = append(paths, customParametersPaths(field, p+"."+fieldType.Name)...)
		}
	}

	return paths
}

func newOAuthDescriptorSource() *awstypes.DescriptorSource {
	return &awstypes.DescriptorSource{
		FromUrl: &awstypes.DescriptorSourceFromUrl{
			Url: aws.String("https://example.com/descriptor.json"),
			CredentialProviderConfigurations: []awstypes.RegistryRecordCredentialProviderConfiguration{
				{
					CredentialProviderType: awstypes.RegistryRecordCredentialProviderTypeOauth,
					CredentialProvider: &awstypes.RegistryRecordCredentialProviderUnionMemberOauthCredentialProvider{Value: awstypes.RegistryRecordOAuthCredentialProvider{
						CustomParameters: map[string]string{"audience": "example"},
						ProviderArn:      aws.String("example-provider"),
					}},
				},
			},
		},
	}
}

func TestIsOtherAccountRecord(t *testing.T) {
	t.Parallel()

	for name, testCase := range map[string]struct {
		recordARN       string
		callerAccountID string
		want            bool
	}{
		"same account":           {recordARN: testRecordARN, callerAccountID: "111122223333"},
		"other account":          {recordARN: testRecordARN, callerAccountID: "444455556666", want: true},
		"unknown caller account": {recordARN: testRecordARN},
		"invalid ARN":            {recordARN: "rec456", callerAccountID: "444455556666"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if got := isOtherAccountRecord(testCase.recordARN, testCase.callerAccountID); got != testCase.want {
				t.Errorf("isOtherAccountRecord(%q, %q) = %t, want %t", testCase.recordARN, testCase.callerAccountID, got, testCase.want)
			}
		})
	}
}

func TestListsRecordTagsInDataSource(t *testing.T) {
	t.Parallel()

	const (
		ownerAccountID = "111122223333"
		otherAccountID = "444455556666"
	)

	for name, testCase := range map[string]struct {
		registryID      string
		callerAccountID string
		want            bool
	}{
		"same account, registry ID":            {registryID: "reg123", callerAccountID: ownerAccountID},
		"same account, registry ARN":           {registryID: testARN(ownerAccountID, "registry/reg123"), callerAccountID: ownerAccountID},
		"other account":                        {registryID: testARN(ownerAccountID, "registry/reg123"), callerAccountID: otherAccountID, want: true},
		"unknown caller account, registry ID":  {registryID: "reg123"},
		"unknown caller account, registry ARN": {registryID: testARN(ownerAccountID, "registry/reg123"), want: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if got := listsRecordTagsInDataSource(testCase.registryID, testRecordARN, testCase.callerAccountID); got != testCase.want {
				t.Errorf("listsRecordTagsInDataSource(%q, %q, %q) = %t, want %t", testCase.registryID, testRecordARN, testCase.callerAccountID, got, testCase.want)
			}
		})
	}
}

func TestSharedRecordTags(t *testing.T) {
	t.Parallel()

	t.Run("access denied", func(t *testing.T) {
		t.Parallel()

		tags, warning, err := sharedRecordTags(testRecordARN, nil, &awstypes.AccessDeniedException{Message: aws.String("not authorized")})
		if err != nil {
			t.Fatalf("unexpected error: %s", err)
		}
		if tags != nil {
			t.Errorf("tags = %v, want nil", tags)
		}
		if warning == nil {
			t.Fatal("no warning")
		}
		if got, want := warning.Severity(), diag.SeverityWarning; got != want {
			t.Errorf("severity = %v, want %v", got, want)
		}
		if got, want := warning.Summary(), "Tags Not Listed"; got != want {
			t.Errorf("summary = %q, want %q", got, want)
		}
	})

	t.Run("other error", func(t *testing.T) {
		t.Parallel()

		listErr := &awstypes.ThrottlingException{Message: aws.String("rate exceeded")}
		tags, warning, err := sharedRecordTags(testRecordARN, nil, listErr)
		if !errors.Is(err, listErr) {
			t.Errorf("error = %v, want %v", err, listErr)
		}
		if tags != nil {
			t.Errorf("tags = %v, want nil", tags)
		}
		if warning != nil {
			t.Errorf("unexpected warning: %v", warning)
		}
	})

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		want := map[string]string{"team": "agents"}
		tags, warning, err := sharedRecordTags(testRecordARN, tftags.New(t.Context(), want), nil)
		if err != nil {
			t.Fatalf("unexpected error: %s", err)
		}
		if warning != nil {
			t.Errorf("unexpected warning: %v", warning)
		}
		if !maps.Equal(tags, want) {
			t.Errorf("tags = %v, want %v", tags, want)
		}
	})
}

func TestSharedRecordTagsWarning(t *testing.T) {
	t.Parallel()

	d := sharedRecordTagsWarning(testRecordARN)

	if got, want := d.Severity(), diag.SeverityWarning; got != want {
		t.Errorf("severity = %v, want %v", got, want)
	}
	if !strings.Contains(d.Detail(), testRecordARN) {
		t.Errorf("detail %q doesn't name the record ARN", d.Detail())
	}
	if !strings.Contains(d.Detail(), "tags is reported empty") {
		t.Errorf("detail %q doesn't say the tags are reported empty", d.Detail())
	}
	if d, ok := d.(diag.DiagnosticWithPath); !ok || !d.Path().Equal(path.Root(names.AttrTags)) {
		t.Errorf("diagnostic isn't on the tags attribute")
	}
}

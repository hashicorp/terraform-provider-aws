// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mediaconvert

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/YakDriver/smarterr"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/mediaconvert"
	awstypes "github.com/aws/aws-sdk-go-v2/service/mediaconvert/types"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/helpers/validatordiag"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/fwdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	tfjson "github.com/hashicorp/terraform-provider-aws/internal/json"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkResource("aws_media_convert_preset", name="Preset")
// @IdentityAttribute("name")
// @Tags(identifierAttribute="arn")
// @Testing(importStateIdAttribute="name")
// @Testing(importIgnore="settings_json")
// @Testing(plannableImportAction="NoOp")
// @Testing(hasNoPreExistingResource=true)
func newPresetResource(context.Context) (resource.ResourceWithConfigure, error) {
	return &presetResource{}, nil
}

type presetResource struct {
	framework.ResourceWithModel[presetResourceModel]
	framework.WithImportByIdentity
}

func (r *presetResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			names.AttrARN: framework.ARNAttributeComputedOnly(),
			"category": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			names.AttrDescription: schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			names.AttrName: schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"settings_json": schema.StringAttribute{
				CustomType: jsontypes.NormalizedType{},
				Required:   true,
				PlanModifiers: []planmodifier.String{
					presetSettingsJSONPlanModifier{},
				},
				Validators: []validator.String{
					presetSettingsJSONValidator{},
				},
			},
			names.AttrTags:    tftags.TagsAttribute(),
			names.AttrTagsAll: tftags.TagsAttributeComputedOnly(),
		},
	}
}

func (r *presetResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	conn := r.Meta().MediaConvertClient(ctx)

	var plan presetResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	name := plan.Name.ValueString()
	var input mediaconvert.CreatePresetInput
	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Expand(ctx, plan, &input))
	if resp.Diagnostics.HasError() {
		return
	}

	settings, err := expandPresetSettingsJSON(plan.SettingsJSON.ValueString())
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, name)
		return
	}
	input.Settings = settings
	input.Tags = getTagsIn(ctx)

	out, err := conn.CreatePreset(ctx, &input)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, name)
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Flatten(ctx, out.Preset, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, plan))
}

func (r *presetResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	conn := r.Meta().MediaConvertClient(ctx)

	var state presetResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	name := state.Name.ValueString()
	out, err := findPresetByName(ctx, conn, name)
	if retry.NotFound(err) {
		smerr.AddOne(ctx, &resp.Diagnostics, fwdiag.NewResourceNotFoundWarningDiagnostic(err))
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, name)
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Flatten(ctx, out, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	settingsJSON, err := flattenPresetSettingsJSON(out.Settings)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, name)
		return
	}
	// Preserve existing settings format when values are equivalent
	if !presetSettingsJSONEquivalent(state.SettingsJSON.ValueString(), settingsJSON) {
		state.SettingsJSON = jsontypes.NewNormalizedValue(settingsJSON)
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &state))
}

func (r *presetResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	conn := r.Meta().MediaConvertClient(ctx)

	var plan, state presetResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	diff, d := fwflex.Diff(ctx, plan, state)
	smerr.AddEnrich(ctx, &resp.Diagnostics, d)
	if resp.Diagnostics.HasError() {
		return
	}

	if diff.HasChanges() {
		name := plan.Name.ValueString()
		var input mediaconvert.UpdatePresetInput
		smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Expand(ctx, plan, &input))
		if resp.Diagnostics.HasError() {
			return
		}

		settings, err := expandPresetSettingsJSON(plan.SettingsJSON.ValueString())
		if err != nil {
			smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, name)
			return
		}
		input.Settings = settings

		// Omitted values are left unchanged by the API; empty strings clear them.
		if plan.Category.IsNull() {
			input.Category = aws.String("")
		}
		if plan.Description.IsNull() {
			input.Description = aws.String("")
		}

		out, err := conn.UpdatePreset(ctx, &input)
		if err != nil {
			smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, name)
			return
		}

		smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Flatten(ctx, out.Preset, &plan))
		if resp.Diagnostics.HasError() {
			return
		}
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &plan))
}

func (r *presetResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	conn := r.Meta().MediaConvertClient(ctx)

	var state presetResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	name := state.Name.ValueString()
	input := mediaconvert.DeletePresetInput{
		Name: aws.String(name),
	}
	_, err := conn.DeletePreset(ctx, &input)
	if errs.IsA[*awstypes.NotFoundException](err) {
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, name)
		return
	}
}

func findPresetByName(ctx context.Context, conn *mediaconvert.Client, name string) (*awstypes.Preset, error) {
	input := mediaconvert.GetPresetInput{
		Name: aws.String(name),
	}

	out, err := conn.GetPreset(ctx, &input)
	if errs.IsA[*awstypes.NotFoundException](err) {
		return nil, smarterr.NewError(&retry.NotFoundError{
			LastError: err,
		})
	}
	if err != nil {
		return nil, smarterr.NewError(err)
	}

	if out == nil || out.Preset == nil {
		return nil, smarterr.NewError(tfresource.NewEmptyResultError())
	}

	return out.Preset, nil
}

// expandPresetSettingsJSON decodes a JSON document into preset settings.
//
// Keys are matched case-insensitively, so both the console/CLI (PascalCase) and
// API (camelCase) forms are accepted.
func expandPresetSettingsJSON(s string) (*awstypes.PresetSettings, error) {
	dec := json.NewDecoder(strings.NewReader(s))
	// Reject misspelled or unsupported keys rather than silently dropping them.
	dec.DisallowUnknownFields()

	var apiObject awstypes.PresetSettings
	if err := dec.Decode(&apiObject); err != nil {
		return nil, fmt.Errorf("decoding JSON: %w", err)
	}

	return &apiObject, nil
}

func flattenPresetSettingsJSON(apiObject *awstypes.PresetSettings) (string, error) {
	s, err := tfjson.EncodeToString(apiObject)
	if err != nil {
		return "", err
	}

	// SDK structs have no omitempty tags, so unset pointers encode as null and unset enums as "".
	return tfjson.RemoveJSONValues(s, tfjson.RemoveOptions{
		Null:              true,
		EmptyStringFields: true,
	})
}

// presetSettingsJSONEquivalent reports whether two settings documents are
// equivalent once both are decoded into the SDK type.
func presetSettingsJSONEquivalent(a, b string) bool {
	normalizedA, err := normalizePresetSettingsJSON(a)
	if err != nil {
		return false
	}

	normalizedB, err := normalizePresetSettingsJSON(b)
	if err != nil {
		return false
	}

	return tfjson.EqualStrings(normalizedA, normalizedB)
}

func normalizePresetSettingsJSON(s string) (string, error) {
	apiObject, err := expandPresetSettingsJSON(s)
	if err != nil {
		return "", err
	}

	return flattenPresetSettingsJSON(apiObject)
}

var _ planmodifier.String = presetSettingsJSONPlanModifier{}

// presetSettingsJSONPlanModifier suppresses updates caused by formatting, key order,
// or key casing, e.g. after import.
//
// This plans the prior state value when the configured settings are equivalent to it.
type presetSettingsJSONPlanModifier struct{}

func (m presetSettingsJSONPlanModifier) Description(context.Context) string {
	return "Uses the prior state value when the configured settings are equivalent."
}

func (m presetSettingsJSONPlanModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m presetSettingsJSONPlanModifier) PlanModifyString(ctx context.Context, request planmodifier.StringRequest, response *planmodifier.StringResponse) {
	if request.StateValue.IsNull() || request.PlanValue.IsNull() || request.PlanValue.IsUnknown() {
		return
	}

	if presetSettingsJSONEquivalent(request.PlanValue.ValueString(), request.StateValue.ValueString()) {
		response.PlanValue = request.StateValue
	}
}

var _ validator.String = presetSettingsJSONValidator{}

type presetSettingsJSONValidator struct{}

func (v presetSettingsJSONValidator) Description(context.Context) string {
	return "value must be a JSON document matching the MediaConvert PresetSettings structure"
}

func (v presetSettingsJSONValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v presetSettingsJSONValidator) ValidateString(ctx context.Context, request validator.StringRequest, response *validator.StringResponse) {
	if request.ConfigValue.IsNull() || request.ConfigValue.IsUnknown() {
		return
	}

	if _, err := expandPresetSettingsJSON(request.ConfigValue.ValueString()); err != nil {
		response.Diagnostics.Append(validatordiag.InvalidAttributeValueDiagnostic(
			request.Path,
			fmt.Sprintf("%s: %s", v.Description(ctx), err),
			request.ConfigValue.ValueString(),
		))
	}
}

type presetResourceModel struct {
	framework.WithRegionModel
	ARN          types.String         `tfsdk:"arn"`
	Category     types.String         `tfsdk:"category" autoflex:",omitempty"`
	Description  types.String         `tfsdk:"description" autoflex:",omitempty"`
	Name         types.String         `tfsdk:"name"`
	SettingsJSON jsontypes.Normalized `tfsdk:"settings_json" autoflex:"-"`
	Tags         tftags.Map           `tfsdk:"tags"`
	TagsAll      tftags.Map           `tfsdk:"tags_all"`
}

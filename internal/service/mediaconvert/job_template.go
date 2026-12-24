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
	"github.com/hashicorp/terraform-plugin-framework-validators/int32validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int32default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/fwdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	tfjson "github.com/hashicorp/terraform-provider-aws/internal/json"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkResource("aws_media_convert_job_template", name="Job Template")
// @IdentityAttribute("name")
// @Tags(identifierAttribute="arn")
// @Testing(importStateIdAttribute="name")
// @Testing(importIgnore="settings_json")
// @Testing(plannableImportAction="NoOp")
// @Testing(hasNoPreExistingResource=true)
func newJobTemplateResource(context.Context) (resource.ResourceWithConfigure, error) {
	return &jobTemplateResource{}, nil
}

type jobTemplateResource struct {
	framework.ResourceWithModel[jobTemplateResourceModel]
	framework.WithImportByIdentity
}

func (r *jobTemplateResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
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
			names.AttrPriority: schema.Int32Attribute{
				Optional: true,
				Computed: true,
				Default:  int32default.StaticInt32(0),
				Validators: []validator.Int32{
					int32validator.Between(-50, 50),
				},
			},
			"queue": schema.StringAttribute{
				CustomType: fwtypes.ARNType,
				Optional:   true,
			},
			"settings_json": schema.StringAttribute{
				CustomType: jsontypes.NormalizedType{},
				Required:   true,
				PlanModifiers: []planmodifier.String{
					jobTemplateSettingsJSONPlanModifier{},
				},
				Validators: []validator.String{
					jobTemplateSettingsJSONValidator{},
				},
			},
			"status_update_interval": schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.StatusUpdateInterval](),
				Optional:   true,
				Computed:   true,
				Default:    stringdefault.StaticString(string(awstypes.StatusUpdateIntervalSeconds60)),
			},
			names.AttrTags:    tftags.TagsAttribute(),
			names.AttrTagsAll: tftags.TagsAttributeComputedOnly(),
		},
	}
}

func (r *jobTemplateResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	conn := r.Meta().MediaConvertClient(ctx)

	var plan jobTemplateResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	name := fwflex.StringValueFromFramework(ctx, plan.Name)
	var input mediaconvert.CreateJobTemplateInput
	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Expand(ctx, plan, &input))
	if resp.Diagnostics.HasError() {
		return
	}

	settings, err := expandJobTemplateSettingsJSON(plan.SettingsJSON.ValueString())
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, name)
		return
	}
	input.Settings = settings
	input.Tags = getTagsIn(ctx)

	out, err := conn.CreateJobTemplate(ctx, &input)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, name)
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Flatten(ctx, out.JobTemplate, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, plan))
}

func (r *jobTemplateResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	conn := r.Meta().MediaConvertClient(ctx)

	var state jobTemplateResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	name := state.Name.ValueString()
	out, err := findJobTemplateByName(ctx, conn, name)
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

	settingsJSON, err := flattenJobTemplateSettingsJSON(out.Settings)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, name)
		return
	}
	// Preserve existing settings format when values are equivalent
	if !jobTemplateSettingsJSONEquivalent(state.SettingsJSON.ValueString(), settingsJSON) {
		state.SettingsJSON = jsontypes.NewNormalizedValue(settingsJSON)
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &state))
}

func (r *jobTemplateResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	conn := r.Meta().MediaConvertClient(ctx)

	var plan, state jobTemplateResourceModel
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
		var input mediaconvert.UpdateJobTemplateInput
		smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Expand(ctx, plan, &input))
		if resp.Diagnostics.HasError() {
			return
		}

		settings, err := expandJobTemplateSettingsJSON(plan.SettingsJSON.ValueString())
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
		if plan.Queue.IsNull() {
			input.Queue = aws.String("")
		}

		out, err := conn.UpdateJobTemplate(ctx, &input)
		if err != nil {
			smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, name)
			return
		}

		smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Flatten(ctx, out.JobTemplate, &plan))
		if resp.Diagnostics.HasError() {
			return
		}
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &plan))
}

func (r *jobTemplateResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	conn := r.Meta().MediaConvertClient(ctx)

	var state jobTemplateResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	name := state.Name.ValueString()
	input := mediaconvert.DeleteJobTemplateInput{
		Name: aws.String(name),
	}
	_, err := conn.DeleteJobTemplate(ctx, &input)
	if errs.IsA[*awstypes.NotFoundException](err) {
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, name)
		return
	}
}

func findJobTemplateByName(ctx context.Context, conn *mediaconvert.Client, name string) (*awstypes.JobTemplate, error) {
	input := mediaconvert.GetJobTemplateInput{
		Name: aws.String(name),
	}

	out, err := conn.GetJobTemplate(ctx, &input)
	if errs.IsA[*awstypes.NotFoundException](err) {
		return nil, smarterr.NewError(&retry.NotFoundError{
			LastError: err,
		})
	}
	if err != nil {
		return nil, smarterr.NewError(err)
	}

	if out == nil || out.JobTemplate == nil {
		return nil, smarterr.NewError(tfresource.NewEmptyResultError())
	}

	return out.JobTemplate, nil
}

// expandJobTemplateSettingsJSON decodes a JSON document into job template settings.
//
// Keys are matched case-insensitively, so both the console/CLI (PascalCase) and
// API (camelCase) forms are accepted.
func expandJobTemplateSettingsJSON(s string) (*awstypes.JobTemplateSettings, error) {
	dec := json.NewDecoder(strings.NewReader(s))
	// Reject misspelled or unsupported keys rather than silently dropping them.
	dec.DisallowUnknownFields()

	var apiObject awstypes.JobTemplateSettings
	if err := dec.Decode(&apiObject); err != nil {
		return nil, fmt.Errorf("decoding JSON: %w", err)
	}

	return &apiObject, nil
}

func flattenJobTemplateSettingsJSON(apiObject *awstypes.JobTemplateSettings) (string, error) {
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

// jobTemplateSettingsJSONEquivalent reports whether two settings documents are
// equivalent once both are decoded into the SDK type.
func jobTemplateSettingsJSONEquivalent(a, b string) bool {
	normalizedA, err := normalizeJobTemplateSettingsJSON(a)
	if err != nil {
		return false
	}

	normalizedB, err := normalizeJobTemplateSettingsJSON(b)
	if err != nil {
		return false
	}

	return tfjson.EqualStrings(normalizedA, normalizedB)
}

func normalizeJobTemplateSettingsJSON(s string) (string, error) {
	apiObject, err := expandJobTemplateSettingsJSON(s)
	if err != nil {
		return "", err
	}

	return flattenJobTemplateSettingsJSON(apiObject)
}

var _ planmodifier.String = jobTemplateSettingsJSONPlanModifier{}

// jobTemplateSettingsJSONPlanModifier suppresses updates caused by formatting, key order,
// or key casing, e.g. after import.
//
// This plans the prior state value when the configured settings are equivalent to it.
type jobTemplateSettingsJSONPlanModifier struct{}

func (m jobTemplateSettingsJSONPlanModifier) Description(context.Context) string {
	return "Uses the prior state value when the configured settings are equivalent."
}

func (m jobTemplateSettingsJSONPlanModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m jobTemplateSettingsJSONPlanModifier) PlanModifyString(ctx context.Context, request planmodifier.StringRequest, response *planmodifier.StringResponse) {
	if request.StateValue.IsNull() || request.PlanValue.IsNull() || request.PlanValue.IsUnknown() {
		return
	}

	if jobTemplateSettingsJSONEquivalent(request.PlanValue.ValueString(), request.StateValue.ValueString()) {
		response.PlanValue = request.StateValue
	}
}

var _ validator.String = jobTemplateSettingsJSONValidator{}

type jobTemplateSettingsJSONValidator struct{}

func (v jobTemplateSettingsJSONValidator) Description(context.Context) string {
	return "value must be a JSON document matching the MediaConvert JobTemplateSettings structure"
}

func (v jobTemplateSettingsJSONValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v jobTemplateSettingsJSONValidator) ValidateString(ctx context.Context, request validator.StringRequest, response *validator.StringResponse) {
	if request.ConfigValue.IsNull() || request.ConfigValue.IsUnknown() {
		return
	}

	if _, err := expandJobTemplateSettingsJSON(request.ConfigValue.ValueString()); err != nil {
		response.Diagnostics.Append(validatordiag.InvalidAttributeValueDiagnostic(
			request.Path,
			fmt.Sprintf("%s: %s", v.Description(ctx), err),
			request.ConfigValue.ValueString(),
		))
	}
}

type jobTemplateResourceModel struct {
	framework.WithRegionModel
	ARN                  types.String                                      `tfsdk:"arn"`
	Category             types.String                                      `tfsdk:"category" autoflex:",omitempty"`
	Description          types.String                                      `tfsdk:"description" autoflex:",omitempty"`
	Name                 types.String                                      `tfsdk:"name"`
	Priority             types.Int32                                       `tfsdk:"priority"`
	Queue                fwtypes.ARN                                       `tfsdk:"queue"`
	SettingsJSON         jsontypes.Normalized                              `tfsdk:"settings_json" autoflex:"-"`
	StatusUpdateInterval fwtypes.StringEnum[awstypes.StatusUpdateInterval] `tfsdk:"status_update_interval"`
	Tags                 tftags.Map                                        `tfsdk:"tags"`
	TagsAll              tftags.Map                                        `tfsdk:"tags_all"`
}

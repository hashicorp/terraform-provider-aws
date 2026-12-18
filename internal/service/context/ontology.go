// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package context

import (
	"context"

	"github.com/YakDriver/smarterr"
	"github.com/aws/aws-sdk-go-v2/aws"
	awscontext "github.com/aws/aws-sdk-go-v2/service/context"
	awstypes "github.com/aws/aws-sdk-go-v2/service/context/types"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/fwdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkResource("aws_context_ontology", name="Ontology")
// @IdentityAttribute("ontology_id")
// @Tags(identifierAttribute="arn")
// @Testing(existsType="github.com/aws/aws-sdk-go-v2/service/context;awscontext;awscontext.GetOntologyOutput")
// @Testing(hasNoPreExistingResource=true)
// @Testing(importStateIdAttribute="ontology_id")
// @Testing(preCheck="testAccPreCheck")
func newOntologyResource(context.Context) (resource.ResourceWithConfigure, error) {
	return &ontologyResource{}, nil
}

type ontologyResource struct {
	framework.ResourceWithModel[ontologyResourceModel]
	framework.WithImportByIdentity
}

func (r *ontologyResource) Schema(ctx context.Context, request resource.SchemaRequest, response *resource.SchemaResponse) {
	response.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			names.AttrARN: framework.ARNAttributeComputedOnly(),
			names.AttrDescription: schema.StringAttribute{
				Optional: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			names.AttrName: schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"ontology_id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			names.AttrSource: schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"source_format": schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.OntologySourceFormat](),
				Optional:   true,
				Computed:   true,
				Default:    stringdefault.StaticString(string(awstypes.OntologySourceFormatTurtle)),
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			names.AttrStatus: schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.OntologyStatus](),
				Computed:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			names.AttrTags:    tftags.TagsAttribute(),
			names.AttrTagsAll: tftags.TagsAttributeComputedOnly(),
			names.AttrVersion: schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *ontologyResource) Create(ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse) {
	var data ontologyResourceModel
	smerr.AddEnrich(ctx, &response.Diagnostics, request.Plan.Get(ctx, &data))
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().ContextClient(ctx)

	var input awscontext.CreateOntologyInput
	smerr.AddEnrich(ctx, &response.Diagnostics, fwflex.Expand(ctx, data, &input))
	if response.Diagnostics.HasError() {
		return
	}

	input.Tags = getTagsIn(ctx)

	output, err := conn.CreateOntology(ctx, &input)
	if err != nil {
		smerr.AddError(ctx, &response.Diagnostics, err, smerr.ID, data.Name.ValueString())
		return
	}

	id := aws.ToString(output.Id)
	ontology, err := findOntologyByID(ctx, conn, id)
	if err != nil {
		smerr.AddError(ctx, &response.Diagnostics, err, smerr.ID, id)
		return
	}

	smerr.AddEnrich(ctx, &response.Diagnostics, fwflex.Flatten(ctx, ontology, &data, fwflex.WithFieldNamePrefix("Ontology")))
	if response.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &response.Diagnostics, response.State.Set(ctx, &data))
}

func (r *ontologyResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	var data ontologyResourceModel
	smerr.AddEnrich(ctx, &response.Diagnostics, request.State.Get(ctx, &data))
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().ContextClient(ctx)

	id := fwflex.StringValueFromFramework(ctx, data.OntologyID)
	output, err := findOntologyByID(ctx, conn, id)
	if retry.NotFound(err) {
		response.Diagnostics.Append(fwdiag.NewResourceNotFoundWarningDiagnostic(err))
		response.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		smerr.AddError(ctx, &response.Diagnostics, err, smerr.ID, id)
		return
	}

	smerr.AddEnrich(ctx, &response.Diagnostics, fwflex.Flatten(ctx, output, &data, fwflex.WithFieldNamePrefix("Ontology")))
	if response.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &response.Diagnostics, response.State.Set(ctx, &data))
}

func (r *ontologyResource) Delete(ctx context.Context, request resource.DeleteRequest, response *resource.DeleteResponse) {
	var data ontologyResourceModel
	smerr.AddEnrich(ctx, &response.Diagnostics, request.State.Get(ctx, &data))
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().ContextClient(ctx)

	id := fwflex.StringValueFromFramework(ctx, data.OntologyID)
	input := awscontext.DeleteOntologyInput{
		OntologyId: aws.String(id),
	}
	_, err := conn.DeleteOntology(ctx, &input)
	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return
	}
	if err != nil {
		smerr.AddError(ctx, &response.Diagnostics, err, smerr.ID, id)
		return
	}
}

func findOntologyByID(ctx context.Context, conn *awscontext.Client, id string) (*awscontext.GetOntologyOutput, error) {
	input := awscontext.GetOntologyInput{
		OntologyId: aws.String(id),
		// Without SourceFormat, GetOntology returns the derived template instead of the source document.
		SourceFormat: awstypes.OntologySourceFormatTurtle,
	}

	output, err := conn.GetOntology(ctx, &input)
	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return nil, smarterr.NewError(&retry.NotFoundError{LastError: err})
	}
	if err != nil {
		return nil, smarterr.NewError(err)
	}
	if output == nil {
		return nil, smarterr.NewError(tfresource.NewEmptyResultError())
	}

	return output, nil
}

type ontologyResourceModel struct {
	framework.WithRegionModel
	ARN          types.String                                      `tfsdk:"arn"`
	Description  types.String                                      `tfsdk:"description"`
	Name         types.String                                      `tfsdk:"name"`
	OntologyID   types.String                                      `tfsdk:"ontology_id"`
	Source       types.String                                      `tfsdk:"source"`
	SourceFormat fwtypes.StringEnum[awstypes.OntologySourceFormat] `tfsdk:"source_format"`
	Status       fwtypes.StringEnum[awstypes.OntologyStatus]       `tfsdk:"status"`
	Tags         tftags.Map                                        `tfsdk:"tags"`
	TagsAll      tftags.Map                                        `tfsdk:"tags_all"`
	Version      types.String                                      `tfsdk:"version"`
}

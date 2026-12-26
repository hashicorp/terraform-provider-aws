// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package secretsmanager

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/create"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @EphemeralResource(aws_secretsmanager_secret_version, name="Secret Version")
func newSecretVersionEphemeralResource(_ context.Context) (ephemeral.EphemeralResourceWithConfigure, error) {
	return &secretVersionEphemeralResource{}, nil
}

type secretVersionEphemeralResource struct {
	framework.EphemeralResourceWithModel[secretVersionEphemeralResourceModel]
}

func (e *secretVersionEphemeralResource) Schema(ctx context.Context, _ ephemeral.SchemaRequest, response *ephemeral.SchemaResponse) {
	response.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			names.AttrARN: framework.ARNAttributeComputedOnly(),
			names.AttrCreatedDate: schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true,
			},
			"secret_id": schema.StringAttribute{
				Required: true,
			},
			"secret_binary": schema.StringAttribute{
				Computed:  true,
				Sensitive: true,
			},
			"secret_string": schema.StringAttribute{
				Computed:  true,
				Sensitive: true,
			},
			"version_id": schema.StringAttribute{
				Optional: true,
				Computed: true,
			},
			"version_stage": schema.StringAttribute{
				Optional: true,
				Computed: true,
			},
			"version_stages": schema.ListAttribute{
				CustomType: fwtypes.ListOfStringType,
				Computed:   true,
			},
		},
	}
}

func (e *secretVersionEphemeralResource) Open(ctx context.Context, request ephemeral.OpenRequest, response *ephemeral.OpenResponse) {
	var data secretVersionEphemeralResourceModel
	conn := e.Meta().SecretsManagerClient(ctx)

	response.Diagnostics.Append(request.Config.Get(ctx, &data)...)
	if response.Diagnostics.HasError() {
		return
	}

	input := secretsmanager.GetSecretValueInput{}
	response.Diagnostics.Append(fwflex.Expand(ctx, data, &input)...)
	if response.Diagnostics.HasError() {
		return
	}

	// Secrets Manager is eventually consistent, so a version written earlier in the
	// same apply may briefly return NotFound. Retry within the propagation timeout,
	// as the aws_secretsmanager_secret_version data source does.
	output, err := tfresource.RetryWhenNotFound(ctx, propagationTimeout, func(ctx context.Context) (*secretsmanager.GetSecretValueOutput, error) {
		return findSecretVersion(ctx, conn, &input)
	})
	if err != nil {
		response.Diagnostics.AddError(
			create.ProblemStandardMessage(names.SecretsManager, create.ErrActionReading, DSNameSecretVersions, data.ARN.String(), err),
			err.Error(),
		)
		return
	}

	response.Diagnostics.Append(fwflex.Flatten(ctx, output, &data, fwflex.WithIgnoredFieldNamesAppend("SecretBinary"))...)
	if response.Diagnostics.HasError() {
		return
	}

	data.SecretBinary = fwflex.StringValueToFramework(ctx, string(output.SecretBinary))

	response.Diagnostics.Append(response.Result.Set(ctx, &data)...)
}

type secretVersionEphemeralResourceModel struct {
	framework.WithRegionModel
	ARN           types.String         `tfsdk:"arn"`
	CreatedDate   timetypes.RFC3339    `tfsdk:"created_date"`
	SecretID      types.String         `tfsdk:"secret_id"`
	SecretBinary  types.String         `tfsdk:"secret_binary"`
	SecretString  types.String         `tfsdk:"secret_string"`
	VersionID     types.String         `tfsdk:"version_id"`
	VersionStage  types.String         `tfsdk:"version_stage"`
	VersionStages fwtypes.ListOfString `tfsdk:"version_stages"`
}

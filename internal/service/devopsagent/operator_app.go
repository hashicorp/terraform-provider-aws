// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package devopsagent

import (
	"context"
	"errors"
	"time"

	"github.com/YakDriver/smarterr"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/devopsagent"
	awstypes "github.com/aws/aws-sdk-go-v2/service/devopsagent/types"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
)

const operatorAppPropagationTimeout = 2 * time.Minute

type operatorAppModel struct {
	IAM            fwtypes.ListNestedObjectValueOf[operatorAppIAMModel] `tfsdk:"iam"`
	IDC            fwtypes.ListNestedObjectValueOf[operatorAppIDCModel] `tfsdk:"idc"`
	IDP            fwtypes.ListNestedObjectValueOf[operatorAppIDPModel] `tfsdk:"idp"`
	OperatorAppURL types.String                                         `tfsdk:"operator_app_url"`
}

type operatorAppIAMModel struct {
	OperatorAppRoleARN types.String `tfsdk:"operator_app_role_arn"`
}

type operatorAppIDCModel struct {
	IDCApplicationARN  types.String `tfsdk:"idc_application_arn"`
	IDCInstanceARN     types.String `tfsdk:"idc_instance_arn"`
	OperatorAppRoleARN types.String `tfsdk:"operator_app_role_arn"`
}

type operatorAppIDPModel struct {
	ClientID           types.String `tfsdk:"client_id"`
	ClientSecret       types.String `tfsdk:"client_secret"`
	IssuerURL          types.String `tfsdk:"issuer_url"`
	OperatorAppRoleARN types.String `tfsdk:"operator_app_role_arn"`
	Provider           types.String `tfsdk:"provider"`
}

// operatorApp is the expanded form of the operator_app block, with at most one entry per authentication flow.
type operatorApp struct {
	iam *operatorAppIAMModel
	idc *operatorAppIDCModel
	idp *operatorAppIDPModel
}

func expandOperatorApp(ctx context.Context, v fwtypes.ListNestedObjectValueOf[operatorAppModel]) (operatorApp, diag.Diagnostics) {
	var diags diag.Diagnostics
	var out operatorApp

	if v.IsNull() || v.IsUnknown() {
		return out, diags
	}

	model, d := v.ToPtr(ctx)
	diags.Append(d...)
	if diags.HasError() || model == nil {
		return out, diags
	}

	out.iam, d = model.IAM.ToPtr(ctx)
	diags.Append(d...)
	out.idc, d = model.IDC.ToPtr(ctx)
	diags.Append(d...)
	out.idp, d = model.IDP.ToPtr(ctx)
	diags.Append(d...)

	return out, diags
}

func (a operatorApp) enableInputs(agentSpaceID string) []*devopsagent.EnableOperatorAppInput {
	var inputs []*devopsagent.EnableOperatorAppInput

	if a.iam != nil {
		inputs = append(inputs, &devopsagent.EnableOperatorAppInput{
			AgentSpaceId:       aws.String(agentSpaceID),
			AuthFlow:           awstypes.AuthFlowIam,
			OperatorAppRoleArn: a.iam.OperatorAppRoleARN.ValueStringPointer(),
		})
	}
	if a.idc != nil {
		inputs = append(inputs, &devopsagent.EnableOperatorAppInput{
			AgentSpaceId:       aws.String(agentSpaceID),
			AuthFlow:           awstypes.AuthFlowIdc,
			IdcInstanceArn:     a.idc.IDCInstanceARN.ValueStringPointer(),
			OperatorAppRoleArn: a.idc.OperatorAppRoleARN.ValueStringPointer(),
		})
	}
	if a.idp != nil {
		inputs = append(inputs, &devopsagent.EnableOperatorAppInput{
			AgentSpaceId:       aws.String(agentSpaceID),
			AuthFlow:           awstypes.AuthFlowIdp,
			IdpClientId:        a.idp.ClientID.ValueStringPointer(),
			IdpClientSecret:    a.idp.ClientSecret.ValueStringPointer(),
			IssuerUrl:          a.idp.IssuerURL.ValueStringPointer(),
			OperatorAppRoleArn: a.idp.OperatorAppRoleARN.ValueStringPointer(),
			Provider:           a.idp.Provider.ValueStringPointer(),
		})
	}

	return inputs
}

// operatorAppChange describes the API calls needed to move one authentication flow from its prior to its planned state.
type operatorAppChange struct {
	flow awstypes.AuthFlow
	// disable removes the flow before it is enabled again, or for good when enable is nil.
	disable bool
	enable  *devopsagent.EnableOperatorAppInput
	// updateIdPSecret rotates the IdP client secret in place.
	updateIdPSecret *devopsagent.UpdateOperatorAppIdpConfigInput
}

// diffOperatorApp returns the API calls needed to move from old to new, in the order they must be made.
// The API can only update the IdP client secret in place, so any other change to an enabled flow disables and re-enables it.
func diffOperatorApp(agentSpaceID string, old, new operatorApp) []operatorAppChange {
	var changes []operatorAppChange

	newEnable := make(map[awstypes.AuthFlow]*devopsagent.EnableOperatorAppInput)
	for _, input := range new.enableInputs(agentSpaceID) {
		newEnable[input.AuthFlow] = input
	}
	oldEnable := make(map[awstypes.AuthFlow]*devopsagent.EnableOperatorAppInput)
	for _, input := range old.enableInputs(agentSpaceID) {
		oldEnable[input.AuthFlow] = input
	}

	for _, flow := range awstypes.AuthFlowIam.Values() {
		oldInput, inOld := oldEnable[flow]
		newInput, inNew := newEnable[flow]

		switch {
		case inOld && !inNew:
			changes = append(changes, operatorAppChange{flow: flow, disable: true})
		case !inOld && inNew:
			changes = append(changes, operatorAppChange{flow: flow, enable: newInput})
		case inOld && inNew:
			if flow == awstypes.AuthFlowIdp && onlyIdPSecretDiffers(oldInput, newInput) {
				changes = append(changes, operatorAppChange{
					flow: flow,
					updateIdPSecret: &devopsagent.UpdateOperatorAppIdpConfigInput{
						AgentSpaceId:    aws.String(agentSpaceID),
						IdpClientSecret: newInput.IdpClientSecret,
					},
				})
			} else if !sameEnableInput(oldInput, newInput) {
				changes = append(changes, operatorAppChange{flow: flow, disable: true, enable: newInput})
			}
		}
	}

	return changes
}

func sameEnableInput(a, b *devopsagent.EnableOperatorAppInput) bool {
	return aws.ToString(a.OperatorAppRoleArn) == aws.ToString(b.OperatorAppRoleArn) &&
		aws.ToString(a.IdcInstanceArn) == aws.ToString(b.IdcInstanceArn) &&
		aws.ToString(a.IdpClientId) == aws.ToString(b.IdpClientId) &&
		aws.ToString(a.IdpClientSecret) == aws.ToString(b.IdpClientSecret) &&
		aws.ToString(a.IssuerUrl) == aws.ToString(b.IssuerUrl) &&
		aws.ToString(a.Provider) == aws.ToString(b.Provider)
}

func onlyIdPSecretDiffers(a, b *devopsagent.EnableOperatorAppInput) bool {
	if aws.ToString(a.IdpClientSecret) == aws.ToString(b.IdpClientSecret) {
		return false
	}
	aCopy, bCopy := *a, *b
	aCopy.IdpClientSecret, bCopy.IdpClientSecret = nil, nil
	return sameEnableInput(&aCopy, &bCopy)
}

func applyOperatorAppChanges(ctx context.Context, conn *devopsagent.Client, agentSpaceID string, changes []operatorAppChange) error {
	for _, change := range changes {
		if change.disable {
			input := devopsagent.DisableOperatorAppInput{
				AgentSpaceId: aws.String(agentSpaceID),
				AuthFlow:     change.flow,
			}
			if _, err := conn.DisableOperatorApp(ctx, &input); err != nil && !errs.IsA[*awstypes.ResourceNotFoundException](err) {
				return smarterr.NewError(err)
			}
		}
		if change.enable != nil {
			// A newly created operator role is not immediately assumable by the service:
			//   ValidationException: Invalid STS role configuration for session
			//   operatorAppIamConfigurationVerificationSession. Verify the role's trust policy.
			_, err := tfresource.RetryWhenIsAErrorMessageContains[any, *awstypes.ValidationException](ctx, operatorAppPropagationTimeout, func(ctx context.Context) (any, error) {
				return conn.EnableOperatorApp(ctx, change.enable)
			}, "Invalid STS role configuration")
			if err != nil {
				return smarterr.NewError(err)
			}
		}
		if change.updateIdPSecret != nil {
			if _, err := conn.UpdateOperatorAppIdpConfig(ctx, change.updateIdPSecret); err != nil {
				return smarterr.NewError(err)
			}
		}
	}

	return nil
}

func findOperatorAppByAgentSpaceID(ctx context.Context, conn *devopsagent.Client, agentSpaceID string) (*devopsagent.GetOperatorAppOutput, error) {
	input := devopsagent.GetOperatorAppInput{
		AgentSpaceId: aws.String(agentSpaceID),
	}

	output, err := conn.GetOperatorApp(ctx, &input)
	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return nil, smarterr.NewError(&retry.NotFoundError{LastError: err})
	}
	if err != nil {
		return nil, smarterr.NewError(err)
	}

	if output == nil {
		return nil, smarterr.NewError(errors.New("empty output"))
	}

	if output.Iam == nil && output.Idc == nil && output.Idp == nil {
		return nil, smarterr.NewError(&retry.NotFoundError{Message: "no authentication flow enabled"})
	}

	return output, nil
}

// flattenOperatorApp builds the operator_app block from the API response.
// The API never returns the IdP client secret, so it is carried over from prior.
func flattenOperatorApp(ctx context.Context, output *devopsagent.GetOperatorAppOutput, prior operatorApp) (fwtypes.ListNestedObjectValueOf[operatorAppModel], diag.Diagnostics) {
	var diags diag.Diagnostics

	if output == nil || (output.Iam == nil && output.Idc == nil && output.Idp == nil) {
		return fwtypes.NewListNestedObjectValueOfNull[operatorAppModel](ctx), diags
	}

	model := operatorAppModel{
		IAM:            fwtypes.NewListNestedObjectValueOfNull[operatorAppIAMModel](ctx),
		IDC:            fwtypes.NewListNestedObjectValueOfNull[operatorAppIDCModel](ctx),
		IDP:            fwtypes.NewListNestedObjectValueOfNull[operatorAppIDPModel](ctx),
		OperatorAppURL: types.StringPointerValue(output.OperatorAppUrl),
	}

	if v := output.Iam; v != nil {
		var d diag.Diagnostics
		model.IAM, d = fwtypes.NewListNestedObjectValueOfPtr(ctx, &operatorAppIAMModel{
			OperatorAppRoleARN: types.StringPointerValue(v.OperatorAppRoleArn),
		})
		diags.Append(d...)
	}
	if v := output.Idc; v != nil {
		var d diag.Diagnostics
		model.IDC, d = fwtypes.NewListNestedObjectValueOfPtr(ctx, &operatorAppIDCModel{
			IDCApplicationARN:  types.StringPointerValue(v.IdcApplicationArn),
			IDCInstanceARN:     types.StringPointerValue(v.IdcInstanceArn),
			OperatorAppRoleARN: types.StringPointerValue(v.OperatorAppRoleArn),
		})
		diags.Append(d...)
	}
	if v := output.Idp; v != nil {
		clientSecret := types.StringNull()
		if prior.idp != nil {
			clientSecret = prior.idp.ClientSecret
		}
		var d diag.Diagnostics
		model.IDP, d = fwtypes.NewListNestedObjectValueOfPtr(ctx, &operatorAppIDPModel{
			ClientID:           types.StringPointerValue(v.ClientId),
			ClientSecret:       clientSecret,
			IssuerURL:          types.StringPointerValue(v.IssuerUrl),
			OperatorAppRoleARN: types.StringPointerValue(v.OperatorAppRoleArn),
			Provider:           types.StringPointerValue(v.Provider),
		})
		diags.Append(d...)
	}
	if diags.HasError() {
		return fwtypes.NewListNestedObjectValueOfNull[operatorAppModel](ctx), diags
	}

	return fwtypes.NewListNestedObjectValueOfPtr(ctx, &model)
}

// refreshOperatorApp reads the operator app of an Agent Space into data.OperatorApp.
// The block is null when no authentication flow is enabled.
func (r *agentSpaceResource) refreshOperatorApp(ctx context.Context, conn *devopsagent.Client, data *agentSpaceResourceModel) diag.Diagnostics {
	var diags diag.Diagnostics

	prior, d := expandOperatorApp(ctx, data.OperatorApp)
	diags.Append(d...)
	if diags.HasError() {
		return diags
	}

	output, err := findOperatorAppByAgentSpaceID(ctx, conn, data.AgentSpaceID.ValueString())
	if retry.NotFound(err) {
		data.OperatorApp = fwtypes.NewListNestedObjectValueOfNull[operatorAppModel](ctx)
		return diags
	}
	if err != nil {
		smerr.AddError(ctx, &diags, err, smerr.ID, data.AgentSpaceID.ValueString())
		return diags
	}

	data.OperatorApp, d = flattenOperatorApp(ctx, output, prior)
	diags.Append(d...)

	return diags
}

// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// DONOTCOPY: Copying old resources spreads bad habits. Use skaff instead.

package apigateway

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"strconv"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/apigateway"
	awstypes "github.com/aws/aws-sdk-go-v2/service/apigateway/types"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	tfcty "github.com/hashicorp/terraform-provider-aws/internal/cty"
	"github.com/hashicorp/terraform-provider-aws/internal/enum"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/sdkdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/flex"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/internal/verify"
	"github.com/hashicorp/terraform-provider-aws/names"
)

const defaultAuthorizerTTL = 300

// Claim names that a JWT authorizer validates itself and that cannot be used in an additional claim rule.
var jwtAuthorizerReservedClaimNames = []string{"aud", "exp", "iat", "iss", "nbf", "scope", "scp"}

// @SDKResource("aws_api_gateway_authorizer", name="Authorizer")
func resourceAuthorizer() *schema.Resource {
	return &schema.Resource{
		CreateWithoutTimeout: resourceAuthorizerCreate,
		ReadWithoutTimeout:   resourceAuthorizerRead,
		UpdateWithoutTimeout: resourceAuthorizerUpdate,
		DeleteWithoutTimeout: resourceAuthorizerDelete,

		CustomizeDiff: resourceAuthorizerCustomizeDiff,

		Importer: &schema.ResourceImporter{
			StateContext: func(ctx context.Context, d *schema.ResourceData, meta any) ([]*schema.ResourceData, error) {
				idParts := strings.Split(d.Id(), "/")
				if len(idParts) != 2 || idParts[0] == "" || idParts[1] == "" {
					return nil, fmt.Errorf("Unexpected format of ID (%q), expected REST-API-ID/AUTHORIZER-ID", d.Id())
				}
				restAPIId := idParts[0]
				authorizerId := idParts[1]
				d.Set(attrRestAPIID, restAPIId)
				d.SetId(authorizerId)
				return []*schema.ResourceData{d}, nil
			},
		},

		SchemaFunc: func() map[string]*schema.Schema {
			return map[string]*schema.Schema{
				names.AttrARN: {
					Type:     schema.TypeString,
					Computed: true,
				},
				"authorizer_credentials": {
					Type:         schema.TypeString,
					Optional:     true,
					ValidateFunc: verify.ValidARN,
				},
				"authorizer_result_ttl_in_seconds": {
					Type:         schema.TypeInt,
					Optional:     true,
					ValidateFunc: validation.IntBetween(0, 3600),
					Default:      defaultAuthorizerTTL,
				},
				"authorizer_uri": {
					Type:     schema.TypeString,
					Optional: true, // authorizer_uri is required for authorizer TOKEN/REQUEST
				},
				"identity_source": {
					Type:     schema.TypeString,
					Optional: true,
					Default:  "method.request.header.Authorization",
				},
				"identity_validation_expression": {
					Type:     schema.TypeString,
					Optional: true,
				},
				"jwt_configuration": {
					Type:     schema.TypeList,
					Optional: true,
					MaxItems: 1,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"default_algorithms": {
								Type:     schema.TypeSet,
								Required: true,
								MinItems: 1,
								Elem: &schema.Schema{
									Type:             schema.TypeString,
									ValidateDiagFunc: enum.Validate[awstypes.JwtSigningAlgorithm](),
								},
							},
							names.AttrIssuer: {
								Type:     schema.TypeList,
								Required: true,
								MinItems: 1,
								MaxItems: 10,
								Elem: &schema.Resource{
									Schema: map[string]*schema.Schema{
										"additional_claim": {
											Type:     schema.TypeList,
											Optional: true,
											MaxItems: 10,
											Elem: &schema.Resource{
												Schema: map[string]*schema.Schema{
													"claim_name": {
														Type:     schema.TypeString,
														Required: true,
														ValidateFunc: validation.All(
															validation.StringIsNotEmpty,
															validation.StringNotInSlice(jwtAuthorizerReservedClaimNames, false),
														),
													},
													"expected_values": {
														Type:     schema.TypeList,
														Optional: true,
														MaxItems: 1,
														Elem: &schema.Schema{
															Type:         schema.TypeString,
															ValidateFunc: validation.StringIsNotEmpty,
														},
													},
													names.AttrFormat: {
														Type:             schema.TypeString,
														Optional:         true,
														Default:          awstypes.JwtClaimFormatSingleString,
														ValidateDiagFunc: enum.Validate[awstypes.JwtClaimFormat](),
													},
													"required": {
														Type:     schema.TypeBool,
														Optional: true,
														Default:  false,
													},
												},
											},
										},
										"audiences": {
											Type:     schema.TypeSet,
											Required: true,
											MinItems: 1,
											MaxItems: 100,
											Elem: &schema.Schema{
												Type:         schema.TypeString,
												ValidateFunc: validation.StringIsNotEmpty,
											},
										},
										names.AttrIssuer: {
											Type:         schema.TypeString,
											Required:     true,
											ValidateFunc: validation.All(validation.IsURLWithHTTPS, validJWTIssuerURL),
										},
										"jwks_uri": {
											Type:     schema.TypeString,
											Computed: true,
										},
									},
								},
							},
						},
					},
				},
				names.AttrName: {
					Type:     schema.TypeString,
					Required: true,
				},
				"provider_arns": {
					Type:     schema.TypeSet,
					Optional: true, // provider_arns is required for authorizer COGNITO_USER_POOLS.
					Elem: &schema.Schema{
						Type:         schema.TypeString,
						ValidateFunc: verify.ValidARN,
					},
				},
				attrRestAPIID: {
					Type:     schema.TypeString,
					Required: true,
					ForceNew: true,
				},
				names.AttrType: {
					Type:             schema.TypeString,
					Optional:         true,
					Default:          awstypes.AuthorizerTypeToken,
					ValidateDiagFunc: enum.Validate[awstypes.AuthorizerType](),
				},
			}
		},
	}
}

func resourceAuthorizerCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).APIGatewayClient(ctx)

	var postCreateOps []awstypes.PatchOperation
	name := d.Get(names.AttrName).(string)
	input := apigateway.CreateAuthorizerInput{
		IdentitySource: aws.String(d.Get("identity_source").(string)),
		Name:           aws.String(name),
		RestApiId:      aws.String(d.Get(attrRestAPIID).(string)),
		Type:           awstypes.AuthorizerType(d.Get(names.AttrType).(string)),
	}

	// JWT authorizers do not support authorizer result caching.
	if input.Type != awstypes.AuthorizerTypeJwt {
		input.AuthorizerResultTtlInSeconds = aws.Int32(int32(d.Get("authorizer_result_ttl_in_seconds").(int)))
	}

	if v, ok := d.GetOk("authorizer_uri"); ok {
		input.AuthorizerUri = aws.String(v.(string))
	}

	if v, ok := d.GetOk("authorizer_credentials"); ok {
		// While the CreateAuthorizer method allows one to pass AuthorizerCredentials
		// regardless of authorizer Type, the API ignores this setting if the authorizer
		// is of Type "COGNITO_USER_POOLS"; thus, a PatchOperation is used as an alternative.
		// Reference: https://github.com/hashicorp/terraform-provider-aws/issues/16613
		if input.Type != awstypes.AuthorizerTypeCognitoUserPools {
			input.AuthorizerCredentials = aws.String(v.(string))
		} else {
			postCreateOps = append(postCreateOps, awstypes.PatchOperation{
				Op:    awstypes.OpReplace,
				Path:  aws.String("/authorizerCredentials"),
				Value: aws.String(v.(string)),
			})
		}
	}

	if v, ok := d.GetOk("identity_validation_expression"); ok {
		input.IdentityValidationExpression = aws.String(v.(string))
	}

	if v, ok := d.GetOk("jwt_configuration"); ok && len(v.([]any)) > 0 && v.([]any)[0] != nil {
		input.JwtConfiguration = expandJWTConfigurationInput(v.([]any)[0].(map[string]any))
	}

	if v, ok := d.GetOk("provider_arns"); ok {
		input.ProviderARNs = flex.ExpandStringValueSet(v.(*schema.Set))
	}

	output, err := conn.CreateAuthorizer(ctx, &input)

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "creating API Gateway Authorizer (%s): %s", name, err)
	}

	d.SetId(aws.ToString(output.Id))

	if postCreateOps != nil {
		input := apigateway.UpdateAuthorizerInput{
			AuthorizerId:    aws.String(d.Id()),
			PatchOperations: postCreateOps,
			RestApiId:       input.RestApiId,
		}

		_, err := conn.UpdateAuthorizer(ctx, &input)

		if err != nil {
			return sdkdiag.AppendErrorf(diags, "updating API Gateway Authorizer (%s): %s", d.Id(), err)
		}
	}

	return append(diags, resourceAuthorizerRead(ctx, d, meta)...)
}

func resourceAuthorizerRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	c := meta.(*conns.AWSClient)
	conn := c.APIGatewayClient(ctx)

	apiID := d.Get(attrRestAPIID).(string)
	authorizer, err := findAuthorizerByTwoPartKey(ctx, conn, d.Id(), apiID)

	if !d.IsNewResource() && retry.NotFound(err) {
		log.Printf("[WARN] API Gateway Authorizer (%s) not found, removing from state", d.Id())
		d.SetId("")
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading API Gateway Authorizer (%s): %s", d.Id(), err)
	}

	d.Set(names.AttrARN, authorizerARN(ctx, c, apiID, d.Id()))
	d.Set("authorizer_credentials", authorizer.AuthorizerCredentials)
	// JWT authorizers do not support authorizer result caching; keep the schema default to avoid a diff.
	if authorizer.AuthorizerResultTtlInSeconds != nil && authorizer.Type != awstypes.AuthorizerTypeJwt { // nosemgrep:ci.helper-schema-ResourceData-Set-extraneous-nil-check
		d.Set("authorizer_result_ttl_in_seconds", authorizer.AuthorizerResultTtlInSeconds)
	} else {
		d.Set("authorizer_result_ttl_in_seconds", defaultAuthorizerTTL)
	}
	d.Set("authorizer_uri", authorizer.AuthorizerUri)
	d.Set("identity_source", authorizer.IdentitySource)
	d.Set("identity_validation_expression", authorizer.IdentityValidationExpression)
	if err := d.Set("jwt_configuration", flattenJWTConfiguration(authorizer.JwtConfiguration)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting jwt_configuration: %s", err)
	}
	d.Set(names.AttrName, authorizer.Name)
	d.Set("provider_arns", authorizer.ProviderARNs)
	d.Set(names.AttrType, authorizer.Type)

	return diags
}

func resourceAuthorizerUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).APIGatewayClient(ctx)

	operations := make([]awstypes.PatchOperation, 0)

	if d.HasChange("authorizer_uri") {
		operations = append(operations, awstypes.PatchOperation{
			Op:    awstypes.OpReplace,
			Path:  aws.String("/authorizerUri"),
			Value: aws.String(d.Get("authorizer_uri").(string)),
		})
	}
	if d.HasChange("identity_source") {
		operations = append(operations, awstypes.PatchOperation{
			Op:    awstypes.OpReplace,
			Path:  aws.String("/identitySource"),
			Value: aws.String(d.Get("identity_source").(string)),
		})
	}
	if d.HasChange(names.AttrName) {
		operations = append(operations, awstypes.PatchOperation{
			Op:    awstypes.OpReplace,
			Path:  aws.String("/name"),
			Value: aws.String(d.Get(names.AttrName).(string)),
		})
	}
	if d.HasChange(names.AttrType) {
		operations = append(operations, awstypes.PatchOperation{
			Op:    awstypes.OpReplace,
			Path:  aws.String("/type"),
			Value: aws.String(d.Get(names.AttrType).(string)),
		})
	}
	if d.HasChange("authorizer_credentials") {
		operations = append(operations, awstypes.PatchOperation{
			Op:    awstypes.OpReplace,
			Path:  aws.String("/authorizerCredentials"),
			Value: aws.String(d.Get("authorizer_credentials").(string)),
		})
	}
	if d.HasChange("authorizer_result_ttl_in_seconds") && awstypes.AuthorizerType(d.Get(names.AttrType).(string)) != awstypes.AuthorizerTypeJwt {
		operations = append(operations, awstypes.PatchOperation{
			Op:    awstypes.OpReplace,
			Path:  aws.String("/authorizerResultTtlInSeconds"),
			Value: aws.String(strconv.Itoa(d.Get("authorizer_result_ttl_in_seconds").(int))),
		})
	}
	if d.HasChange("identity_validation_expression") {
		operations = append(operations, awstypes.PatchOperation{
			Op:    awstypes.OpReplace,
			Path:  aws.String("/identityValidationExpression"),
			Value: aws.String(d.Get("identity_validation_expression").(string)),
		})
	}
	if d.HasChange("jwt_configuration") {
		// The only JWT patch operation is a replace of the whole configuration, given as JSON.
		if v, ok := d.GetOk("jwt_configuration"); ok && len(v.([]any)) > 0 && v.([]any)[0] != nil {
			value, err := jwtConfigurationPatchValue(expandJWTConfigurationInput(v.([]any)[0].(map[string]any)))
			if err != nil {
				return sdkdiag.AppendErrorf(diags, "updating API Gateway Authorizer (%s): %s", d.Id(), err)
			}

			operations = append(operations, awstypes.PatchOperation{
				Op:    awstypes.OpReplace,
				Path:  aws.String("/jwtConfiguration"),
				Value: aws.String(value),
			})
		}
	}
	if d.HasChange("provider_arns") {
		old, new := d.GetChange("provider_arns")
		os := old.(*schema.Set)
		ns := new.(*schema.Set)
		// providerARNs can't be empty, so add first and then remove
		additionList := ns.Difference(os)
		for _, v := range additionList.List() {
			operations = append(operations, awstypes.PatchOperation{
				Op:    awstypes.OpAdd,
				Path:  aws.String("/providerARNs"),
				Value: aws.String(v.(string)),
			})
		}
		removalList := os.Difference(ns)
		for _, v := range removalList.List() {
			operations = append(operations, awstypes.PatchOperation{
				Op:    awstypes.OpRemove,
				Path:  aws.String("/providerARNs"),
				Value: aws.String(v.(string)),
			})
		}
	}

	input := apigateway.UpdateAuthorizerInput{
		AuthorizerId:    aws.String(d.Id()),
		PatchOperations: operations,
		RestApiId:       aws.String(d.Get(attrRestAPIID).(string)),
	}

	_, err := conn.UpdateAuthorizer(ctx, &input)

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "updating API Gateway Authorizer (%s): %s", d.Id(), err)
	}

	return append(diags, resourceAuthorizerRead(ctx, d, meta)...)
}

func resourceAuthorizerDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).APIGatewayClient(ctx)

	log.Printf("[INFO] Deleting API Gateway Authorizer: %s", d.Id())
	input := apigateway.DeleteAuthorizerInput{
		AuthorizerId: aws.String(d.Id()),
		RestApiId:    aws.String(d.Get(attrRestAPIID).(string)),
	}
	_, err := conn.DeleteAuthorizer(ctx, &input)

	// TODO: Figure out a way to delete the method that depends on the authorizer first
	// otherwise the authorizer will be dangling until the API is deleted.
	if errs.IsA[*awstypes.ConflictException](err) || errs.IsA[*awstypes.NotFoundException](err) {
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "deleting API Gateway Authorizer (%s): %s", d.Id(), err)
	}

	return diags
}

func resourceAuthorizerCustomizeDiff(ctx context.Context, diff *schema.ResourceDiff, v any) error {
	var plan authorizerResourceModel
	if err := tfcty.ToFramework(ctx, diff.GetRawPlan(), &plan); err != nil {
		return fmt.Errorf("RawPlan to framework model: %w", err)
	}
	if plan.Type.IsUnknown() {
		return nil
	}

	// RawPlan contains no schema defaults in CustomizeDiff.
	authType := cmp.Or(plan.Type.ValueEnum(), awstypes.AuthorizerTypeToken)

	// switch type between COGNITO_USER_POOLS and TOKEN/REQUEST will create new resource.
	if rawState := diff.GetRawState(); !rawState.IsNull() { // RawState is null on Create.
		var state authorizerResourceModel
		if err := tfcty.ToFramework(ctx, rawState, &state); err != nil {
			return fmt.Errorf("RawState to framework model: %w", err)
		}

		// Likewise, switching type to or from JWT will create new resource.
		if o, n := state.Type.ValueEnum(), authType; o != n && (o == awstypes.AuthorizerTypeCognitoUserPools || n == awstypes.AuthorizerTypeCognitoUserPools || o == awstypes.AuthorizerTypeJwt || n == awstypes.AuthorizerTypeJwt) {
			if err := diff.ForceNew(names.AttrType); err != nil {
				return err
			}
		}
	}

	rawConfig := diff.GetRawConfig()
	var config authorizerResourceModel
	if err := tfcty.ToFramework(ctx, rawConfig, &config); err != nil {
		return fmt.Errorf("RawConfig to framework model: %w", err)
	}

	// jwt_configuration is a block, so it is never null in RawConfig: it is an empty list when absent.
	jwtConfiguration := rawConfig.GetAttr("jwt_configuration")
	jwtConfigurationKnown := jwtConfiguration.IsKnown()
	jwtConfigurationSet := jwtConfigurationKnown && !jwtConfiguration.IsNull() && jwtConfiguration.LengthInt() > 0

	if authType != awstypes.AuthorizerTypeJwt && jwtConfigurationSet {
		return fmt.Errorf("jwt_configuration can only be set when authorizer type is %s", awstypes.AuthorizerTypeJwt)
	}

	switch authType {
	case awstypes.AuthorizerTypeRequest, awstypes.AuthorizerTypeToken:
		// authorizer_uri is required for authorizer TOKEN/REQUEST.
		if authorizerURI := config.AuthorizerURI; !authorizerURI.IsUnknown() && (authorizerURI.IsNull() || authorizerURI.ValueString() == "") {
			return fmt.Errorf("authorizer_uri must be set non-empty when authorizer type is %s", authType)
		}
	case awstypes.AuthorizerTypeCognitoUserPools:
		// provider_arns is required for authorizer COGNITO_USER_POOLS.
		if providerARNs := config.ProviderARNs; !providerARNs.IsUnknown() && providerARNs.Length(basetypes.CollectionLengthOptions{UnhandledNullAsZero: true}) == 0 {
			return fmt.Errorf("provider_arns must be set non-empty when authorizer type is %s", authType)
		}
	case awstypes.AuthorizerTypeJwt:
		// jwt_configuration is required for authorizer JWT.
		if jwtConfigurationKnown && !jwtConfigurationSet {
			return fmt.Errorf("jwt_configuration must be set when authorizer type is %s", authType)
		}

		// These arguments are not supported for authorizer JWT.
		for _, v := range []struct {
			attr string
			set  bool
		}{
			{"authorizer_credentials", !config.AuthorizerCredentials.IsNull()},
			{"authorizer_result_ttl_in_seconds", !config.AuthorizerResultTTLInSeconds.IsNull()},
			{"authorizer_uri", !config.AuthorizerURI.IsNull()},
			{"identity_validation_expression", !config.IdentityValidationExpression.IsNull()},
			{"provider_arns", !config.ProviderARNs.IsNull()},
		} {
			if v.set {
				return fmt.Errorf("%s cannot be set when authorizer type is %s", v.attr, authType)
			}
		}
	}

	return nil
}

// validJWTIssuerURL rejects the URL parts that a JWT authorizer issuer cannot have.
func validJWTIssuerURL(v any, k string) (ws []string, errors []error) {
	value, ok := v.(string)
	if !ok {
		errors = append(errors, fmt.Errorf("expected type of %q to be string", k))
		return
	}

	u, err := url.Parse(value)
	if err != nil {
		errors = append(errors, fmt.Errorf("%q must be a valid URL: %w", k, err))
		return
	}

	if u.User != nil {
		errors = append(errors, fmt.Errorf("%q must not contain user information, got: %s", k, value))
	}
	if u.RawQuery != "" || u.ForceQuery {
		errors = append(errors, fmt.Errorf("%q must not contain a query, got: %s", k, value))
	}
	if u.Fragment != "" || strings.Contains(value, "#") {
		errors = append(errors, fmt.Errorf("%q must not contain a fragment, got: %s", k, value))
	}

	return
}

func expandJWTConfigurationInput(tfMap map[string]any) *awstypes.JwtConfigurationInput {
	if tfMap == nil {
		return nil
	}

	apiObject := &awstypes.JwtConfigurationInput{}

	if v, ok := tfMap["default_algorithms"].(*schema.Set); ok && v.Len() > 0 {
		apiObject.DefaultAlgorithms = flex.ExpandStringyValueSet[awstypes.JwtSigningAlgorithm](v)
	}

	if v, ok := tfMap[names.AttrIssuer].([]any); ok && len(v) > 0 {
		apiObject.Issuers = expandJWTIssuerInputs(v)
	}

	return apiObject
}

func expandJWTIssuerInputs(tfList []any) []awstypes.JwtIssuerInput {
	apiObjects := make([]awstypes.JwtIssuerInput, 0, len(tfList))

	for _, tfMapRaw := range tfList {
		tfMap, ok := tfMapRaw.(map[string]any)
		if !ok {
			continue
		}

		apiObject := awstypes.JwtIssuerInput{}

		if v, ok := tfMap["additional_claim"].([]any); ok && len(v) > 0 {
			apiObject.AdditionalClaims = expandJWTAdditionalClaims(v)
		}

		if v, ok := tfMap["audiences"].(*schema.Set); ok && v.Len() > 0 {
			apiObject.Audiences = flex.ExpandStringValueSet(v)
		}

		if v, ok := tfMap[names.AttrIssuer].(string); ok && v != "" {
			apiObject.Issuer = aws.String(v)
		}

		apiObjects = append(apiObjects, apiObject)
	}

	return apiObjects
}

func expandJWTAdditionalClaims(tfList []any) []awstypes.JwtAdditionalClaim {
	apiObjects := make([]awstypes.JwtAdditionalClaim, 0, len(tfList))

	for _, tfMapRaw := range tfList {
		tfMap, ok := tfMapRaw.(map[string]any)
		if !ok {
			continue
		}

		apiObject := awstypes.JwtAdditionalClaim{}

		if v, ok := tfMap["claim_name"].(string); ok && v != "" {
			apiObject.ClaimName = aws.String(v)
		}

		if v, ok := tfMap["expected_values"].([]any); ok && len(v) > 0 {
			apiObject.ExpectedValues = flex.ExpandStringValueList(v)
		}

		if v, ok := tfMap[names.AttrFormat].(string); ok && v != "" {
			apiObject.Format = awstypes.JwtClaimFormat(v)
		}

		if v, ok := tfMap["required"].(bool); ok {
			apiObject.Required = v
		}

		apiObjects = append(apiObjects, apiObject)
	}

	return apiObjects
}

func flattenJWTConfiguration(apiObject *awstypes.JwtConfiguration) []any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{
		"default_algorithms": flex.FlattenStringyValueList(apiObject.DefaultAlgorithms),
		names.AttrIssuer:     flattenJWTIssuers(apiObject.Issuers),
	}

	return []any{tfMap}
}

func flattenJWTIssuers(apiObjects []awstypes.JwtIssuer) []any {
	tfList := make([]any, 0, len(apiObjects))

	for _, apiObject := range apiObjects {
		tfMap := map[string]any{
			"additional_claim": flattenJWTAdditionalClaims(apiObject.AdditionalClaims),
			"audiences":        flex.FlattenStringValueList(apiObject.Audiences),
			names.AttrIssuer:   aws.ToString(apiObject.Issuer),
			"jwks_uri":         aws.ToString(apiObject.JwksUri),
		}

		tfList = append(tfList, tfMap)
	}

	return tfList
}

func flattenJWTAdditionalClaims(apiObjects []awstypes.JwtAdditionalClaim) []any {
	tfList := make([]any, 0, len(apiObjects))

	for _, apiObject := range apiObjects {
		tfMap := map[string]any{
			"claim_name":      aws.ToString(apiObject.ClaimName),
			"expected_values": flex.FlattenStringValueList(apiObject.ExpectedValues),
			names.AttrFormat:  string(apiObject.Format),
			"required":        apiObject.Required,
		}

		tfList = append(tfList, tfMap)
	}

	return tfList
}

// jwtConfigurationPatchValue returns the JSON value of the replace operation on /jwtConfiguration.
// The value is the complete configuration in the JwtConfigurationInput shape, which has no jwksUri.
func jwtConfigurationPatchValue(apiObject *awstypes.JwtConfigurationInput) (string, error) {
	type additionalClaim struct {
		ClaimName      string                  `json:"claimName"`
		ExpectedValues []string                `json:"expectedValues,omitempty"`
		Format         awstypes.JwtClaimFormat `json:"format"`
		Required       bool                    `json:"required"`
	}
	type issuer struct {
		AdditionalClaims []additionalClaim `json:"additionalClaims,omitempty"`
		Audiences        []string          `json:"audiences"`
		Issuer           string            `json:"issuer"`
	}
	type configuration struct {
		DefaultAlgorithms []awstypes.JwtSigningAlgorithm `json:"defaultAlgorithms"`
		Issuers           []issuer                       `json:"issuers"`
	}

	if apiObject == nil {
		return "", fmt.Errorf("JWT configuration is required")
	}

	value := configuration{
		DefaultAlgorithms: apiObject.DefaultAlgorithms,
		Issuers:           make([]issuer, 0, len(apiObject.Issuers)),
	}

	for _, apiIssuer := range apiObject.Issuers {
		v := issuer{
			Audiences: apiIssuer.Audiences,
			Issuer:    aws.ToString(apiIssuer.Issuer),
		}

		for _, apiClaim := range apiIssuer.AdditionalClaims {
			v.AdditionalClaims = append(v.AdditionalClaims, additionalClaim{
				ClaimName:      aws.ToString(apiClaim.ClaimName),
				ExpectedValues: apiClaim.ExpectedValues,
				Format:         apiClaim.Format,
				Required:       apiClaim.Required,
			})
		}

		value.Issuers = append(value.Issuers, v)
	}

	b, err := json.Marshal(value)
	if err != nil {
		return "", fmt.Errorf("marshalling JWT configuration: %w", err)
	}

	return string(b), nil
}

func findAuthorizerByTwoPartKey(ctx context.Context, conn *apigateway.Client, authorizerID, apiID string) (*apigateway.GetAuthorizerOutput, error) {
	input := apigateway.GetAuthorizerInput{
		AuthorizerId: aws.String(authorizerID),
		RestApiId:    aws.String(apiID),
	}

	return findAuthorizer(ctx, conn, &input)
}

func findAuthorizer(ctx context.Context, conn *apigateway.Client, input *apigateway.GetAuthorizerInput) (*apigateway.GetAuthorizerOutput, error) {
	output, err := conn.GetAuthorizer(ctx, input)

	if errs.IsA[*awstypes.NotFoundException](err) {
		return nil, &retry.NotFoundError{
			LastError: err,
		}
	}

	if err != nil {
		return nil, err
	}

	if output == nil {
		return nil, tfresource.NewEmptyResultError()
	}

	return output, nil
}

func authorizerARN(ctx context.Context, c *conns.AWSClient, apiID, authorizerID string) string {
	return c.RegionalARNNoAccount(ctx, "apigateway", fmt.Sprintf("/restapis/%s/authorizers/%s", apiID, authorizerID))
}

type authorizerResourceModel struct {
	framework.WithRegionModel
	ARN                          types.String                                `tfsdk:"arn"`
	AuthorizerCredentials        fwtypes.ARN                                 `tfsdk:"authorizer_credentials"`
	AuthorizerResultTTLInSeconds types.Int64                                 `tfsdk:"authorizer_result_ttl_in_seconds"`
	AuthorizerURI                types.String                                `tfsdk:"authorizer_uri"`
	IdentitySource               types.String                                `tfsdk:"identity_source"`
	IdentityValidationExpression types.String                                `tfsdk:"identity_validation_expression"`
	Name                         types.String                                `tfsdk:"name"`
	ProviderARNs                 fwtypes.SetOfARN                            `tfsdk:"provider_arns"`
	RestApiID                    types.String                                `tfsdk:"rest_api_id"`
	Type                         fwtypes.StringEnum[awstypes.AuthorizerType] `tfsdk:"type"`
}

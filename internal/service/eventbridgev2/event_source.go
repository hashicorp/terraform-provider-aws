// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package eventbridgev2

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/YakDriver/smarterr"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/eventbridgev2"
	awstypes "github.com/aws/aws-sdk-go-v2/service/eventbridgev2/types"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/int32validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/create"
	"github.com/hashicorp/terraform-provider-aws/internal/enum"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/fwdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	lazystringvalidator "github.com/hashicorp/terraform-provider-aws/internal/framework/validators/stringvalidator/lazy"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// The service rejects concurrent changes to subscribers and event sources of the same event bus.
const concurrentModificationTimeout = 2 * time.Minute

// How long to wait for an event source to leave CREATING before re-sending the create request.
const eventSourceCreatingTimeout = 2 * time.Minute

// @FrameworkResource("aws_eventbridgev2_event_source", name="Event Source")
// @Tags(identifierAttribute="arn")
// @ArnIdentity
// @Testing(existsType="github.com/aws/aws-sdk-go-v2/service/eventbridgev2;eventbridgev2.DescribeEventSourceOutput")
// @Testing(preCheck="testAccEventBusPreCheck")
// @Testing(hasNoPreExistingResource=true)
func newEventSourceResource(_ context.Context) (resource.ResourceWithConfigure, error) {
	r := &eventSourceResource{}

	r.SetDefaultCreateTimeout(10 * time.Minute)
	r.SetDefaultUpdateTimeout(10 * time.Minute)
	r.SetDefaultDeleteTimeout(10 * time.Minute)

	return r, nil
}

type eventSourceResource struct {
	framework.ResourceWithModel[eventSourceResourceModel]
	framework.WithTimeouts
	framework.WithImportByIdentity
}

func (r *eventSourceResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	onFailureConfigurationBlock := schema.ListNestedBlock{
		CustomType: fwtypes.NewListNestedObjectTypeOf[onFailureConfigurationModel](ctx),
		Validators: []validator.List{
			listvalidator.SizeAtMost(1),
		},
		NestedObject: schema.NestedBlockObject{
			Attributes: map[string]schema.Attribute{
				names.AttrARN: schema.StringAttribute{
					CustomType: fwtypes.ARNType,
					Required:   true,
				},
			},
		},
	}

	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			names.AttrARN: framework.ARNAttributeComputedOnly(),
			names.AttrCreationTime: schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			names.AttrDescription: schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"event_bus_arn": schema.StringAttribute{
				CustomType: fwtypes.ARNType,
				Required:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"last_modified_time": schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true,
			},
			names.AttrName: schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 256),
					lazystringvalidator.RegexMatches(`^[0-9A-Za-z][0-9A-Za-z._-]*$`, "must start with an alphanumeric character and contain only alphanumeric characters, periods, hyphens, and underscores"),
				},
			},
			"revoked": schema.BoolAttribute{
				Computed: true,
			},
			names.AttrState: schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.EventSourceState](),
				Computed:   true,
			},
			names.AttrTags:    tftags.TagsAttribute(),
			names.AttrTagsAll: tftags.TagsAttributeComputedOnly(),
			"webhook_secret_arn": schema.StringAttribute{
				CustomType: fwtypes.ARNType,
				Computed:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"webhook_url": schema.StringAttribute{
				Computed:  true,
				Sensitive: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
		Blocks: map[string]schema.Block{
			names.AttrConfiguration: schema.ListNestedBlock{
				CustomType: fwtypes.NewListNestedObjectTypeOf[eventSourceConfigurationModel](ctx),
				Validators: []validator.List{
					listvalidator.IsRequired(),
					listvalidator.SizeAtLeast(1),
					listvalidator.SizeAtMost(1),
				},
				NestedObject: schema.NestedBlockObject{
					Blocks: map[string]schema.Block{
						"aws_service_events_configuration": schema.ListNestedBlock{
							CustomType: fwtypes.NewListNestedObjectTypeOf[awsServiceEventsSourceConfigurationModel](ctx),
							PlanModifiers: []planmodifier.List{
								requiresReplaceOnPresenceChange(),
							},
							Validators: []validator.List{
								listvalidator.SizeAtMost(1),
								listvalidator.ExactlyOneOf(
									path.MatchRelative().AtParent().AtName("aws_service_events_configuration"),
									path.MatchRelative().AtParent().AtName("partner_events_configuration"),
									path.MatchRelative().AtParent().AtName("webhook_events_configuration"),
								),
							},
							NestedObject: schema.NestedBlockObject{
								Attributes: map[string]schema.Attribute{
									"aws_service": schema.StringAttribute{
										Required: true,
									},
									"pattern": schema.StringAttribute{
										CustomType: jsontypes.NormalizedType{},
										Optional:   true,
									},
								},
								Blocks: map[string]schema.Block{
									"on_failure_configuration": onFailureConfigurationBlock,
								},
							},
						},
						"partner_events_configuration": schema.ListNestedBlock{
							CustomType: fwtypes.NewListNestedObjectTypeOf[partnerEventsSourceConfigurationModel](ctx),
							PlanModifiers: []planmodifier.List{
								requiresReplaceOnPresenceChange(),
							},
							Validators: []validator.List{
								listvalidator.SizeAtMost(1),
							},
							NestedObject: schema.NestedBlockObject{
								Attributes: map[string]schema.Attribute{
									"partner_bus_kms_key_identifier": schema.StringAttribute{
										Optional: true,
									},
									"partner_event_source_arn": schema.StringAttribute{
										Required: true,
										PlanModifiers: []planmodifier.String{
											stringplanmodifier.RequiresReplace(),
										},
									},
									"pattern": schema.StringAttribute{
										CustomType: jsontypes.NormalizedType{},
										Optional:   true,
									},
								},
								Blocks: map[string]schema.Block{
									"on_failure_configuration": onFailureConfigurationBlock,
								},
							},
						},
						"webhook_events_configuration": webhookEventsConfigurationBlock(ctx),
					},
				},
			},
			names.AttrTimeouts: timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Update: true,
				Delete: true,
			}),
		},
	}
}

func (r *eventSourceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	conn := r.Meta().EventBridgeV2Client(ctx)

	var plan, config eventSourceResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Config.Get(ctx, &config))
	if resp.Diagnostics.HasError() {
		return
	}

	name := fwflex.StringValueFromFramework(ctx, plan.Name)
	var input eventbridgev2.CreateEventSourceInput
	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Expand(ctx, plan, &input, fwflex.WithFieldNamePrefix("EventSource")))
	if resp.Diagnostics.HasError() {
		return
	}

	// Write-only credentials are only in configuration.
	configAuth, d := config.webhookAuthConfiguration(ctx)
	smerr.AddEnrich(ctx, &resp.Diagnostics, d)
	if resp.Diagnostics.HasError() {
		return
	}
	smerr.AddEnrich(ctx, &resp.Diagnostics, setWebhookCredentials(ctx, input.Configuration, configAuth))
	if resp.Diagnostics.HasError() {
		return
	}

	input.ClientToken = aws.String(create.UniqueId(ctx))
	input.Tags = getTagsIn(ctx)

	// Re-sending the request with the same client token resumes a creation that has stalled in CREATING.
	var arn string
	output, err := tfresource.RetryWhen(ctx, r.CreateTimeout(ctx, plan.Timeouts), func(ctx context.Context) (*eventbridgev2.DescribeEventSourceOutput, error) {
		out, err := tfresource.RetryWhenIsA[*eventbridgev2.CreateEventSourceOutput, *awstypes.ConcurrentModificationException](ctx, concurrentModificationTimeout, func(ctx context.Context) (*eventbridgev2.CreateEventSourceOutput, error) {
			return conn.CreateEventSource(ctx, &input)
		})
		if err != nil {
			return nil, err
		}

		arn = aws.ToString(out.EventSourceArn)

		return waitEventSourceCreated(ctx, conn, arn, eventSourceCreatingTimeout)
	}, func(err error) (bool, error) {
		var timeoutErr *retry.TimeoutError
		return errors.As(err, &timeoutErr), err
	})
	if err != nil {
		if arn != "" {
			// Taint the resource.
			resp.State.SetAttribute(ctx, path.Root(names.AttrARN), arn)
		}
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.Name, name)
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, r.flatten(ctx, output, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, plan))
}

func (r *eventSourceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	conn := r.Meta().EventBridgeV2Client(ctx)

	var state eventSourceResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	arn := fwflex.StringValueFromFramework(ctx, state.ARN)
	out, err := findEventSourceByARN(ctx, conn, arn)
	if retry.NotFound(err) {
		resp.Diagnostics.Append(fwdiag.NewResourceNotFoundWarningDiagnostic(err))
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, arn)
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, r.flatten(ctx, out, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &state))
}

func (r *eventSourceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	conn := r.Meta().EventBridgeV2Client(ctx)

	var plan, state, config eventSourceResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Config.Get(ctx, &config))
	if resp.Diagnostics.HasError() {
		return
	}

	credential, d := webhookCredentialToRotate(ctx, plan, state, config)
	smerr.AddEnrich(ctx, &resp.Diagnostics, d)
	if resp.Diagnostics.HasError() {
		return
	}

	diff, d := fwflex.Diff(ctx, plan, state)
	smerr.AddEnrich(ctx, &resp.Diagnostics, d)
	if resp.Diagnostics.HasError() {
		return
	}

	arn := fwflex.StringValueFromFramework(ctx, plan.ARN)
	if diff.HasChanges() {
		var input eventbridgev2.UpdateEventSourceInput
		smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Expand(ctx, plan, &input, fwflex.WithFieldNamePrefix("EventSource")))
		if resp.Diagnostics.HasError() {
			return
		}

		// Fields omitted from the request are left unchanged, so removed fields must be cleared explicitly.
		if plan.Description.IsNull() && !state.Description.IsNull() {
			input.Description = aws.String("")
		}
		smerr.AddEnrich(ctx, &resp.Diagnostics, clearRemovedEventSourceConfiguration(ctx, input.Configuration, state.Configuration))
		if resp.Diagnostics.HasError() {
			return
		}

		// The service rejects credentials on update; they are changed with RotateWebhookCredentials.
		if v, ok := input.Configuration.(*awstypes.EventSourceConfigurationMemberWebhookEventsConfiguration); ok {
			if _, ok := v.Value.AuthConfiguration.(*awstypes.WebhookAuthConfigurationMemberBasicHttpAuthConfiguration); ok {
				v.Value.AuthConfiguration = &awstypes.WebhookAuthConfigurationMemberBasicHttpAuthConfiguration{}
			}
		}

		_, err := tfresource.RetryWhenIsA[*eventbridgev2.UpdateEventSourceOutput, *awstypes.ConcurrentModificationException](ctx, concurrentModificationTimeout, func(ctx context.Context) (*eventbridgev2.UpdateEventSourceOutput, error) {
			return conn.UpdateEventSource(ctx, &input)
		})
		if err != nil {
			smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, arn)
			return
		}

		output, err := waitEventSourceUpdated(ctx, conn, arn, r.UpdateTimeout(ctx, plan.Timeouts))
		if err != nil {
			smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, arn)
			return
		}

		smerr.AddEnrich(ctx, &resp.Diagnostics, r.flatten(ctx, output, &plan))
		if resp.Diagnostics.HasError() {
			return
		}
	} else {
		plan.LastModifiedTime = state.LastModifiedTime
		plan.Revoked = state.Revoked
		plan.State = state.State
	}

	if credential != nil {
		input := eventbridgev2.RotateWebhookCredentialsInput{
			ClientToken:    aws.String(create.UniqueId(ctx)),
			Credential:     credential,
			EventSourceArn: aws.String(arn),
		}

		_, err := tfresource.RetryWhenIsA[*eventbridgev2.RotateWebhookCredentialsOutput, *awstypes.ConcurrentModificationException](ctx, concurrentModificationTimeout, func(ctx context.Context) (*eventbridgev2.RotateWebhookCredentialsOutput, error) {
			return conn.RotateWebhookCredentials(ctx, &input)
		})
		if err != nil {
			smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, arn)
			return
		}
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &plan))
}

func (r *eventSourceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	conn := r.Meta().EventBridgeV2Client(ctx)

	var state eventSourceResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	arn := fwflex.StringValueFromFramework(ctx, state.ARN)
	input := eventbridgev2.DeleteEventSourceInput{
		EventSourceArn: aws.String(arn),
	}

	_, err := tfresource.RetryWhenIsA[*eventbridgev2.DeleteEventSourceOutput, *awstypes.ConcurrentModificationException](ctx, concurrentModificationTimeout, func(ctx context.Context) (*eventbridgev2.DeleteEventSourceOutput, error) {
		return conn.DeleteEventSource(ctx, &input)
	})
	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, arn)
		return
	}

	if _, err := waitEventSourceDeleted(ctx, conn, arn, r.DeleteTimeout(ctx, state.Timeouts)); err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, arn)
		return
	}
}

func (r *eventSourceResource) flatten(ctx context.Context, out *eventbridgev2.DescribeEventSourceOutput, data *eventSourceResourceModel) diag.Diagnostics {
	var diags diag.Diagnostics

	prior, d := data.Configuration.ToPtr(ctx)
	smerr.AddEnrich(ctx, &diags, d)
	if diags.HasError() {
		return diags
	}

	smerr.AddEnrich(ctx, &diags, fwflex.Flatten(ctx, out, data, fwflex.WithFieldNamePrefix("EventSource")))
	if diags.HasError() {
		return diags
	}

	// The service returns an empty description when none is set.
	if aws.ToString(out.Description) == "" {
		data.Description = types.StringNull()
	}

	data.WebhookSecretARN = fwtypes.ARNNull()
	data.WebhookURL = types.StringNull()
	if v := out.EventSourceDetails; v != nil && v.WebhookDetails != nil {
		data.WebhookSecretARN = fwtypes.ARNValue(aws.ToString(v.WebhookDetails.SecretArn))
		data.WebhookURL = fwflex.StringToFramework(ctx, v.WebhookDetails.WebhookUrl)
	}

	if prior == nil {
		return diags
	}

	configuration, d := data.Configuration.ToPtr(ctx)
	smerr.AddEnrich(ctx, &diags, d)
	if diags.HasError() || configuration == nil {
		return diags
	}

	// The service returns the key ARN for a key ID, alias name, or alias ARN, so keep the configured identifier.
	old, d := prior.PartnerEventsConfiguration.ToPtr(ctx)
	smerr.AddEnrich(ctx, &diags, d)
	current, d := configuration.PartnerEventsConfiguration.ToPtr(ctx)
	smerr.AddEnrich(ctx, &diags, d)
	if diags.HasError() {
		return diags
	}

	if old != nil && current != nil && !old.PartnerBusKMSKeyIdentifier.IsNull() && kmsKeyIdentifierEquivalent(old.PartnerBusKMSKeyIdentifier.ValueString(), current.PartnerBusKMSKeyIdentifier.ValueString()) {
		current.PartnerBusKMSKeyIdentifier = old.PartnerBusKMSKeyIdentifier
		configuration.PartnerEventsConfiguration = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, current)
	}

	oldWebhook, d := prior.WebhookEventsConfiguration.ToPtr(ctx)
	smerr.AddEnrich(ctx, &diags, d)
	currentWebhook, d := configuration.WebhookEventsConfiguration.ToPtr(ctx)
	smerr.AddEnrich(ctx, &diags, d)
	if diags.HasError() {
		return diags
	}

	if oldWebhook != nil && currentWebhook != nil {
		smerr.AddEnrich(ctx, &diags, keepPriorWebhookValues(ctx, oldWebhook, currentWebhook))
		if diags.HasError() {
			return diags
		}
		configuration.WebhookEventsConfiguration = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, currentWebhook)
	}

	data.Configuration = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, configuration)

	return diags
}

// keepPriorWebhookValues copies into current the webhook values that the service doesn't return
// or returns in a different form.
func keepPriorWebhookValues(ctx context.Context, old, current *webhookEventsSourceConfigurationModel) diag.Diagnostics {
	var diags diag.Diagnostics

	if !old.KMSKeyIdentifier.IsNull() && kmsKeyIdentifierEquivalent(old.KMSKeyIdentifier.ValueString(), current.KMSKeyIdentifier.ValueString()) {
		current.KMSKeyIdentifier = old.KMSKeyIdentifier
	}

	// The service reports logging defaults when no log configuration is set.
	if current.LogConfiguration.IsNull() && !old.LogConfiguration.IsNull() {
		current.LogConfiguration = old.LogConfiguration
	}

	oldAuth, d := old.AuthConfiguration.ToPtr(ctx)
	smerr.AddEnrich(ctx, &diags, d)
	currentAuth, d := current.AuthConfiguration.ToPtr(ctx)
	smerr.AddEnrich(ctx, &diags, d)
	if diags.HasError() || oldAuth == nil || currentAuth == nil {
		return diags
	}

	oldBasic, d := oldAuth.BasicHTTPAuthConfiguration.ToPtr(ctx)
	smerr.AddEnrich(ctx, &diags, d)
	currentBasic, d := currentAuth.BasicHTTPAuthConfiguration.ToPtr(ctx)
	smerr.AddEnrich(ctx, &diags, d)
	oldHMAC, d := oldAuth.HMACAuthConfiguration.ToPtr(ctx)
	smerr.AddEnrich(ctx, &diags, d)
	currentHMAC, d := currentAuth.HMACAuthConfiguration.ToPtr(ctx)
	smerr.AddEnrich(ctx, &diags, d)
	oldStaticToken, d := oldAuth.StaticTokenAuthConfiguration.ToPtr(ctx)
	smerr.AddEnrich(ctx, &diags, d)
	currentStaticToken, d := currentAuth.StaticTokenAuthConfiguration.ToPtr(ctx)
	smerr.AddEnrich(ctx, &diags, d)
	if diags.HasError() {
		return diags
	}

	// Credential versions exist only in Terraform, and the username is stored with the credential.
	if oldBasic != nil && currentBasic != nil {
		currentBasic.PasswordWOVersion = oldBasic.PasswordWOVersion
		if currentBasic.Username.IsNull() {
			currentBasic.Username = oldBasic.Username
		}
		currentAuth.BasicHTTPAuthConfiguration = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, currentBasic)
	}
	if oldHMAC != nil && currentHMAC != nil {
		currentHMAC.SecretValueWOVersion = oldHMAC.SecretValueWOVersion
		currentAuth.HMACAuthConfiguration = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, currentHMAC)
	}
	if oldStaticToken != nil && currentStaticToken != nil {
		currentStaticToken.SecretValueWOVersion = oldStaticToken.SecretValueWOVersion
		currentAuth.StaticTokenAuthConfiguration = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, currentStaticToken)
	}

	current.AuthConfiguration = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, currentAuth)

	return diags
}

// clearRemovedEventSourceConfiguration sets the service's clear value on each optional configuration field
// that is in state but no longer configured.
func clearRemovedEventSourceConfiguration(ctx context.Context, configuration awstypes.EventSourceConfiguration, state fwtypes.ListNestedObjectValueOf[eventSourceConfigurationModel]) diag.Diagnostics {
	var diags diag.Diagnostics

	old, d := state.ToPtr(ctx)
	smerr.AddEnrich(ctx, &diags, d)
	if diags.HasError() || old == nil {
		return diags
	}

	switch v := configuration.(type) {
	case *awstypes.EventSourceConfigurationMemberAwsServiceEventsConfiguration:
		old, d := old.AWSServiceEventsConfiguration.ToPtr(ctx)
		smerr.AddEnrich(ctx, &diags, d)
		if diags.HasError() || old == nil {
			return diags
		}

		if v.Value.OnFailureConfiguration == nil && old.OnFailureConfiguration.Length(fwtypes.CollectionLengthUnhandledAsZero) > 0 {
			v.Value.OnFailureConfiguration = &awstypes.OnFailureConfiguration{}
		}
		if v.Value.Pattern == nil && !old.Pattern.IsNull() {
			v.Value.Pattern = aws.String("")
		}

	case *awstypes.EventSourceConfigurationMemberPartnerEventsConfiguration:
		old, d := old.PartnerEventsConfiguration.ToPtr(ctx)
		smerr.AddEnrich(ctx, &diags, d)
		if diags.HasError() || old == nil {
			return diags
		}

		if v.Value.OnFailureConfiguration == nil && old.OnFailureConfiguration.Length(fwtypes.CollectionLengthUnhandledAsZero) > 0 {
			v.Value.OnFailureConfiguration = &awstypes.OnFailureConfiguration{}
		}
		if v.Value.PartnerBusKmsKeyIdentifier == nil && !old.PartnerBusKMSKeyIdentifier.IsNull() {
			v.Value.PartnerBusKmsKeyIdentifier = aws.String("")
		}
		if v.Value.Pattern == nil && !old.Pattern.IsNull() {
			v.Value.Pattern = aws.String("")
		}

	case *awstypes.EventSourceConfigurationMemberWebhookEventsConfiguration:
		old, d := old.WebhookEventsConfiguration.ToPtr(ctx)
		smerr.AddEnrich(ctx, &diags, d)
		if diags.HasError() || old == nil {
			return diags
		}

		if v.Value.KmsKeyIdentifier == nil && !old.KMSKeyIdentifier.IsNull() {
			v.Value.KmsKeyIdentifier = aws.String("")
		}
		if v.Value.LogConfiguration == nil && old.LogConfiguration.Length(fwtypes.CollectionLengthUnhandledAsZero) > 0 {
			v.Value.LogConfiguration = &awstypes.LogConfiguration{
				Level: awstypes.LogLevelOff,
			}
		}
		if v.Value.MetadataHttpHeaders == nil && !old.MetadataHTTPHeaders.IsNull() {
			v.Value.MetadataHttpHeaders = []string{}
		}
	}

	return diags
}

// webhookCredentialToRotate returns the credential to rotate to when a webhook credential's version changes.
func webhookCredentialToRotate(ctx context.Context, plan, state, config eventSourceResourceModel) (awstypes.WebhookCredential, diag.Diagnostics) {
	var diags diag.Diagnostics

	planAuth, d := plan.webhookAuthConfiguration(ctx)
	smerr.AddEnrich(ctx, &diags, d)
	stateAuth, d := state.webhookAuthConfiguration(ctx)
	smerr.AddEnrich(ctx, &diags, d)
	configAuth, d := config.webhookAuthConfiguration(ctx)
	smerr.AddEnrich(ctx, &diags, d)
	if diags.HasError() || planAuth == nil || stateAuth == nil || configAuth == nil {
		return nil, diags
	}

	versionChanged := func(plan, state types.Int64) bool {
		return !plan.IsNull() && !plan.Equal(state)
	}

	planBasic, d := planAuth.BasicHTTPAuthConfiguration.ToPtr(ctx)
	smerr.AddEnrich(ctx, &diags, d)
	stateBasic, d := stateAuth.BasicHTTPAuthConfiguration.ToPtr(ctx)
	smerr.AddEnrich(ctx, &diags, d)
	configBasic, d := configAuth.BasicHTTPAuthConfiguration.ToPtr(ctx)
	smerr.AddEnrich(ctx, &diags, d)
	planHMAC, d := planAuth.HMACAuthConfiguration.ToPtr(ctx)
	smerr.AddEnrich(ctx, &diags, d)
	stateHMAC, d := stateAuth.HMACAuthConfiguration.ToPtr(ctx)
	smerr.AddEnrich(ctx, &diags, d)
	configHMAC, d := configAuth.HMACAuthConfiguration.ToPtr(ctx)
	smerr.AddEnrich(ctx, &diags, d)
	planStaticToken, d := planAuth.StaticTokenAuthConfiguration.ToPtr(ctx)
	smerr.AddEnrich(ctx, &diags, d)
	stateStaticToken, d := stateAuth.StaticTokenAuthConfiguration.ToPtr(ctx)
	smerr.AddEnrich(ctx, &diags, d)
	configStaticToken, d := configAuth.StaticTokenAuthConfiguration.ToPtr(ctx)
	smerr.AddEnrich(ctx, &diags, d)
	if diags.HasError() {
		return nil, diags
	}

	switch {
	case planBasic != nil && stateBasic != nil && configBasic != nil && versionChanged(planBasic.PasswordWOVersion, stateBasic.PasswordWOVersion):
		return &awstypes.WebhookCredentialMemberBasicHttpPassword{Value: configBasic.PasswordWO.ValueString()}, diags
	case planHMAC != nil && stateHMAC != nil && configHMAC != nil && versionChanged(planHMAC.SecretValueWOVersion, stateHMAC.SecretValueWOVersion):
		return &awstypes.WebhookCredentialMemberHmacSecretValue{Value: configHMAC.SecretValueWO.ValueString()}, diags
	case planStaticToken != nil && stateStaticToken != nil && configStaticToken != nil && versionChanged(planStaticToken.SecretValueWOVersion, stateStaticToken.SecretValueWOVersion):
		return &awstypes.WebhookCredentialMemberStaticTokenSecretValue{Value: configStaticToken.SecretValueWO.ValueString()}, diags
	}

	return nil, diags
}

// setWebhookCredentials sets the write-only credentials from configuration on a webhook event source configuration.
func setWebhookCredentials(ctx context.Context, configuration awstypes.EventSourceConfiguration, config *webhookAuthConfigurationModel) diag.Diagnostics {
	var diags diag.Diagnostics

	v, ok := configuration.(*awstypes.EventSourceConfigurationMemberWebhookEventsConfiguration)
	if !ok || config == nil {
		return diags
	}

	switch auth := v.Value.AuthConfiguration.(type) {
	case *awstypes.WebhookAuthConfigurationMemberBasicHttpAuthConfiguration:
		c, d := config.BasicHTTPAuthConfiguration.ToPtr(ctx)
		smerr.AddEnrich(ctx, &diags, d)
		if c != nil {
			auth.Value.Password = fwflex.StringFromFramework(ctx, c.PasswordWO)
		}
	case *awstypes.WebhookAuthConfigurationMemberHmacAuthConfiguration:
		c, d := config.HMACAuthConfiguration.ToPtr(ctx)
		smerr.AddEnrich(ctx, &diags, d)
		if c != nil {
			auth.Value.SecretValue = fwflex.StringFromFramework(ctx, c.SecretValueWO)
		}
	case *awstypes.WebhookAuthConfigurationMemberStaticTokenAuthConfiguration:
		c, d := config.StaticTokenAuthConfiguration.ToPtr(ctx)
		smerr.AddEnrich(ctx, &diags, d)
		if c != nil {
			auth.Value.SecretValue = fwflex.StringFromFramework(ctx, c.SecretValueWO)
		}
	}

	return diags
}

func waitEventSourceCreated(ctx context.Context, conn *eventbridgev2.Client, arn string, timeout time.Duration) (*eventbridgev2.DescribeEventSourceOutput, error) {
	stateConf := &retry.StateChangeConf{
		Pending: enum.Slice(awstypes.EventSourceStateCreating),
		Target:  enum.Slice(awstypes.EventSourceStateActive),
		Refresh: statusEventSource(conn, arn),
		Timeout: timeout,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)
	if out, ok := outputRaw.(*eventbridgev2.DescribeEventSourceOutput); ok {
		return out, smarterr.NewError(err)
	}

	return nil, smarterr.NewError(err)
}

func waitEventSourceUpdated(ctx context.Context, conn *eventbridgev2.Client, arn string, timeout time.Duration) (*eventbridgev2.DescribeEventSourceOutput, error) {
	stateConf := &retry.StateChangeConf{
		Pending: enum.Slice(awstypes.EventSourceStateUpdating),
		Target:  enum.Slice(awstypes.EventSourceStateActive),
		Refresh: statusEventSource(conn, arn),
		Timeout: timeout,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)
	if out, ok := outputRaw.(*eventbridgev2.DescribeEventSourceOutput); ok {
		return out, smarterr.NewError(err)
	}

	return nil, smarterr.NewError(err)
}

func waitEventSourceDeleted(ctx context.Context, conn *eventbridgev2.Client, arn string, timeout time.Duration) (*eventbridgev2.DescribeEventSourceOutput, error) {
	stateConf := &retry.StateChangeConf{
		Pending: enum.Slice(awstypes.EventSourceStateActive, awstypes.EventSourceStateDeleting),
		Target:  []string{},
		Refresh: statusEventSource(conn, arn),
		Timeout: timeout,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)
	if out, ok := outputRaw.(*eventbridgev2.DescribeEventSourceOutput); ok {
		return out, smarterr.NewError(err)
	}

	return nil, smarterr.NewError(err)
}

func statusEventSource(conn *eventbridgev2.Client, arn string) retry.StateRefreshFunc {
	return func(ctx context.Context) (any, string, error) {
		out, err := findEventSourceByARN(ctx, conn, arn)
		if retry.NotFound(err) {
			return nil, "", nil
		}

		if err != nil {
			return nil, "", smarterr.NewError(err)
		}

		return out, string(out.State), nil
	}
}

func findEventSourceByARN(ctx context.Context, conn *eventbridgev2.Client, arn string) (*eventbridgev2.DescribeEventSourceOutput, error) {
	input := eventbridgev2.DescribeEventSourceInput{
		EventSourceArn: aws.String(arn),
	}

	out, err := conn.DescribeEventSource(ctx, &input)
	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return nil, smarterr.NewError(&retry.NotFoundError{
			LastError: err,
		})
	}
	if err != nil {
		return nil, smarterr.NewError(err)
	}

	if out == nil {
		return nil, smarterr.NewError(tfresource.NewEmptyResultError())
	}

	return out, nil
}

// requiresReplaceOnPresenceChange forces replacement when a single-element block is added or removed.
// The event source type is part of the event source's ARN, so switching between configuration variants cannot be done in place.
func requiresReplaceOnPresenceChange() planmodifier.List {
	return listplanmodifier.RequiresReplaceIf(
		func(ctx context.Context, req planmodifier.ListRequest, resp *listplanmodifier.RequiresReplaceIfFuncResponse) {
			resp.RequiresReplace = (req.StateValue.Length(fwtypes.CollectionLengthUnhandledAsZero) == 0) != (req.PlanValue.Length(fwtypes.CollectionLengthUnhandledAsZero) == 0)
		},
		"Changing the event source configuration type requires replacement.",
		"Changing the event source configuration type requires replacement.",
	)
}

type eventSourceResourceModel struct {
	framework.WithRegionModel
	ARN              types.String                                                   `tfsdk:"arn"`
	Configuration    fwtypes.ListNestedObjectValueOf[eventSourceConfigurationModel] `tfsdk:"configuration"`
	CreationTime     timetypes.RFC3339                                              `tfsdk:"creation_time"`
	Description      types.String                                                   `tfsdk:"description"`
	EventBusARN      fwtypes.ARN                                                    `tfsdk:"event_bus_arn"`
	LastModifiedTime timetypes.RFC3339                                              `tfsdk:"last_modified_time"`
	Name             types.String                                                   `tfsdk:"name"`
	Revoked          types.Bool                                                     `tfsdk:"revoked"`
	State            fwtypes.StringEnum[awstypes.EventSourceState]                  `tfsdk:"state"`
	Tags             tftags.Map                                                     `tfsdk:"tags"`
	TagsAll          tftags.Map                                                     `tfsdk:"tags_all"`
	Timeouts         timeouts.Value                                                 `tfsdk:"timeouts"`
	WebhookSecretARN fwtypes.ARN                                                    `tfsdk:"webhook_secret_arn"`
	WebhookURL       types.String                                                   `tfsdk:"webhook_url"`
}

// webhookAuthConfiguration returns the webhook authentication configuration, or nil for other event source types.
func (m eventSourceResourceModel) webhookAuthConfiguration(ctx context.Context) (*webhookAuthConfigurationModel, diag.Diagnostics) {
	var diags diag.Diagnostics

	configuration, d := m.Configuration.ToPtr(ctx)
	smerr.AddEnrich(ctx, &diags, d)
	if diags.HasError() || configuration == nil {
		return nil, diags
	}

	webhook, d := configuration.WebhookEventsConfiguration.ToPtr(ctx)
	smerr.AddEnrich(ctx, &diags, d)
	if diags.HasError() || webhook == nil {
		return nil, diags
	}

	auth, d := webhook.AuthConfiguration.ToPtr(ctx)
	smerr.AddEnrich(ctx, &diags, d)

	return auth, diags
}

type eventSourceConfigurationModel struct {
	AWSServiceEventsConfiguration fwtypes.ListNestedObjectValueOf[awsServiceEventsSourceConfigurationModel] `tfsdk:"aws_service_events_configuration"`
	PartnerEventsConfiguration    fwtypes.ListNestedObjectValueOf[partnerEventsSourceConfigurationModel]    `tfsdk:"partner_events_configuration"`
	WebhookEventsConfiguration    fwtypes.ListNestedObjectValueOf[webhookEventsSourceConfigurationModel]    `tfsdk:"webhook_events_configuration"`
}

var (
	_ fwflex.Expander  = eventSourceConfigurationModel{}
	_ fwflex.Flattener = &eventSourceConfigurationModel{}
)

func (m eventSourceConfigurationModel) Expand(ctx context.Context) (any, diag.Diagnostics) {
	var diags diag.Diagnostics

	switch {
	case !m.AWSServiceEventsConfiguration.IsNull():
		data, d := m.AWSServiceEventsConfiguration.ToPtr(ctx)
		smerr.AddEnrich(ctx, &diags, d)
		if diags.HasError() {
			return nil, diags
		}

		var r awstypes.EventSourceConfigurationMemberAwsServiceEventsConfiguration
		smerr.AddEnrich(ctx, &diags, fwflex.Expand(ctx, data, &r.Value))
		if diags.HasError() {
			return nil, diags
		}

		return &r, diags

	case !m.PartnerEventsConfiguration.IsNull():
		data, d := m.PartnerEventsConfiguration.ToPtr(ctx)
		smerr.AddEnrich(ctx, &diags, d)
		if diags.HasError() {
			return nil, diags
		}

		var r awstypes.EventSourceConfigurationMemberPartnerEventsConfiguration
		smerr.AddEnrich(ctx, &diags, fwflex.Expand(ctx, data, &r.Value))
		if diags.HasError() {
			return nil, diags
		}

		return &r, diags

	case !m.WebhookEventsConfiguration.IsNull():
		data, d := m.WebhookEventsConfiguration.ToPtr(ctx)
		smerr.AddEnrich(ctx, &diags, d)
		if diags.HasError() {
			return nil, diags
		}

		var r awstypes.EventSourceConfigurationMemberWebhookEventsConfiguration
		smerr.AddEnrich(ctx, &diags, fwflex.Expand(ctx, data, &r.Value))
		if diags.HasError() {
			return nil, diags
		}

		return &r, diags
	}

	return nil, diags
}

func (m *eventSourceConfigurationModel) Flatten(ctx context.Context, v any) diag.Diagnostics {
	var diags diag.Diagnostics

	switch t := v.(type) {
	case awstypes.EventSourceConfigurationMemberAwsServiceEventsConfiguration:
		// The service returns empty values for cleared fields.
		if aws.ToString(t.Value.Pattern) == "" {
			t.Value.Pattern = nil
		}
		if c := t.Value.OnFailureConfiguration; c != nil && aws.ToString(c.Arn) == "" {
			t.Value.OnFailureConfiguration = nil
		}

		var data awsServiceEventsSourceConfigurationModel
		smerr.AddEnrich(ctx, &diags, fwflex.Flatten(ctx, t.Value, &data))
		if diags.HasError() {
			return diags
		}

		m.AWSServiceEventsConfiguration = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &data)
		m.PartnerEventsConfiguration = fwtypes.NewListNestedObjectValueOfNull[partnerEventsSourceConfigurationModel](ctx)
		m.WebhookEventsConfiguration = fwtypes.NewListNestedObjectValueOfNull[webhookEventsSourceConfigurationModel](ctx)

	case awstypes.EventSourceConfigurationMemberPartnerEventsConfiguration:
		// The service returns empty values for cleared fields.
		if aws.ToString(t.Value.Pattern) == "" {
			t.Value.Pattern = nil
		}
		if aws.ToString(t.Value.PartnerBusKmsKeyIdentifier) == "" {
			t.Value.PartnerBusKmsKeyIdentifier = nil
		}
		if c := t.Value.OnFailureConfiguration; c != nil && aws.ToString(c.Arn) == "" {
			t.Value.OnFailureConfiguration = nil
		}

		var data partnerEventsSourceConfigurationModel
		smerr.AddEnrich(ctx, &diags, fwflex.Flatten(ctx, t.Value, &data))
		if diags.HasError() {
			return diags
		}

		m.AWSServiceEventsConfiguration = fwtypes.NewListNestedObjectValueOfNull[awsServiceEventsSourceConfigurationModel](ctx)
		m.PartnerEventsConfiguration = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &data)
		m.WebhookEventsConfiguration = fwtypes.NewListNestedObjectValueOfNull[webhookEventsSourceConfigurationModel](ctx)

	case awstypes.EventSourceConfigurationMemberWebhookEventsConfiguration:
		// The service returns empty values for cleared fields.
		if aws.ToString(t.Value.KmsKeyIdentifier) == "" {
			t.Value.KmsKeyIdentifier = nil
		}
		if len(t.Value.MetadataHttpHeaders) == 0 {
			t.Value.MetadataHttpHeaders = nil
		}
		if c := t.Value.DeduplicationConfiguration; c != nil && c.DeduplicationType == "" {
			t.Value.DeduplicationConfiguration = nil
		}
		if c := t.Value.LogConfiguration; c != nil && (c.Level == "" || c.Level == awstypes.LogLevelOff) && (c.IncludePayload == "" || c.IncludePayload == awstypes.IncludePayloadOnErrorOnly) {
			t.Value.LogConfiguration = nil
		}

		var data webhookEventsSourceConfigurationModel
		smerr.AddEnrich(ctx, &diags, fwflex.Flatten(ctx, t.Value, &data))
		if diags.HasError() {
			return diags
		}

		m.AWSServiceEventsConfiguration = fwtypes.NewListNestedObjectValueOfNull[awsServiceEventsSourceConfigurationModel](ctx)
		m.PartnerEventsConfiguration = fwtypes.NewListNestedObjectValueOfNull[partnerEventsSourceConfigurationModel](ctx)
		m.WebhookEventsConfiguration = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &data)

	default:
		diags.AddError(
			"Unsupported Type",
			fmt.Sprintf("event source configuration flatten: %T", v),
		)
	}

	return diags
}

type awsServiceEventsSourceConfigurationModel struct {
	AWSService             types.String                                                 `tfsdk:"aws_service"`
	OnFailureConfiguration fwtypes.ListNestedObjectValueOf[onFailureConfigurationModel] `tfsdk:"on_failure_configuration"`
	Pattern                jsontypes.Normalized                                         `tfsdk:"pattern"`
}

type partnerEventsSourceConfigurationModel struct {
	OnFailureConfiguration     fwtypes.ListNestedObjectValueOf[onFailureConfigurationModel] `tfsdk:"on_failure_configuration"`
	PartnerBusKMSKeyIdentifier types.String                                                 `tfsdk:"partner_bus_kms_key_identifier"`
	PartnerEventSourceARN      types.String                                                 `tfsdk:"partner_event_source_arn"`
	Pattern                    jsontypes.Normalized                                         `tfsdk:"pattern"`
}

type onFailureConfigurationModel struct {
	ARN fwtypes.ARN `tfsdk:"arn"`
}

type webhookEventsSourceConfigurationModel struct {
	AuthConfiguration          fwtypes.ListNestedObjectValueOf[webhookAuthConfigurationModel]          `tfsdk:"auth_configuration"`
	DeduplicationConfiguration fwtypes.ListNestedObjectValueOf[webhookDeduplicationConfigurationModel] `tfsdk:"deduplication_configuration"`
	KMSKeyIdentifier           types.String                                                            `tfsdk:"kms_key_identifier"`
	LogConfiguration           fwtypes.ListNestedObjectValueOf[logConfigurationModel]                  `tfsdk:"log_configuration"`
	MetadataHTTPHeaders        fwtypes.SetOfString                                                     `tfsdk:"metadata_http_headers"`
	RoleARN                    fwtypes.ARN                                                             `tfsdk:"role_arn"`
}

type webhookAuthConfigurationModel struct {
	BasicHTTPAuthConfiguration   fwtypes.ListNestedObjectValueOf[webhookBasicHTTPAuthConfigurationModel]   `tfsdk:"basic_http_auth_configuration"`
	HMACAuthConfiguration        fwtypes.ListNestedObjectValueOf[webhookHMACAuthConfigurationModel]        `tfsdk:"hmac_auth_configuration"`
	StaticTokenAuthConfiguration fwtypes.ListNestedObjectValueOf[webhookStaticTokenAuthConfigurationModel] `tfsdk:"static_token_auth_configuration"`
}

var (
	_ fwflex.Expander  = webhookAuthConfigurationModel{}
	_ fwflex.Flattener = &webhookAuthConfigurationModel{}
)

func (m webhookAuthConfigurationModel) Expand(ctx context.Context) (any, diag.Diagnostics) {
	var diags diag.Diagnostics

	switch {
	case !m.BasicHTTPAuthConfiguration.IsNull():
		data, d := m.BasicHTTPAuthConfiguration.ToPtr(ctx)
		smerr.AddEnrich(ctx, &diags, d)
		if diags.HasError() {
			return nil, diags
		}

		var r awstypes.WebhookAuthConfigurationMemberBasicHttpAuthConfiguration
		smerr.AddEnrich(ctx, &diags, fwflex.Expand(ctx, data, &r.Value))
		if diags.HasError() {
			return nil, diags
		}

		return &r, diags

	case !m.HMACAuthConfiguration.IsNull():
		data, d := m.HMACAuthConfiguration.ToPtr(ctx)
		smerr.AddEnrich(ctx, &diags, d)
		if diags.HasError() {
			return nil, diags
		}

		var r awstypes.WebhookAuthConfigurationMemberHmacAuthConfiguration
		smerr.AddEnrich(ctx, &diags, fwflex.Expand(ctx, data, &r.Value))
		if diags.HasError() {
			return nil, diags
		}

		return &r, diags

	case !m.StaticTokenAuthConfiguration.IsNull():
		data, d := m.StaticTokenAuthConfiguration.ToPtr(ctx)
		smerr.AddEnrich(ctx, &diags, d)
		if diags.HasError() {
			return nil, diags
		}

		var r awstypes.WebhookAuthConfigurationMemberStaticTokenAuthConfiguration
		smerr.AddEnrich(ctx, &diags, fwflex.Expand(ctx, data, &r.Value))
		if diags.HasError() {
			return nil, diags
		}

		return &r, diags
	}

	return nil, diags
}

func (m *webhookAuthConfigurationModel) Flatten(ctx context.Context, v any) diag.Diagnostics {
	var diags diag.Diagnostics

	m.BasicHTTPAuthConfiguration = fwtypes.NewListNestedObjectValueOfNull[webhookBasicHTTPAuthConfigurationModel](ctx)
	m.HMACAuthConfiguration = fwtypes.NewListNestedObjectValueOfNull[webhookHMACAuthConfigurationModel](ctx)
	m.StaticTokenAuthConfiguration = fwtypes.NewListNestedObjectValueOfNull[webhookStaticTokenAuthConfigurationModel](ctx)

	switch t := v.(type) {
	case awstypes.WebhookAuthConfigurationMemberBasicHttpAuthConfiguration:
		if aws.ToString(t.Value.Username) == "" {
			t.Value.Username = nil
		}

		var data webhookBasicHTTPAuthConfigurationModel
		smerr.AddEnrich(ctx, &diags, fwflex.Flatten(ctx, t.Value, &data))
		if diags.HasError() {
			return diags
		}

		m.BasicHTTPAuthConfiguration = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &data)

	case awstypes.WebhookAuthConfigurationMemberHmacAuthConfiguration:
		// The service returns empty values for cleared fields.
		for _, p := range []**string{&t.Value.Delimiter, &t.Value.MessageIdHttpHeader, &t.Value.SignaturePrefix, &t.Value.TimestampHttpHeader, &t.Value.TimestampPrefix} {
			if aws.ToString(*p) == "" {
				*p = nil
			}
		}

		var data webhookHMACAuthConfigurationModel
		smerr.AddEnrich(ctx, &diags, fwflex.Flatten(ctx, t.Value, &data))
		if diags.HasError() {
			return diags
		}

		m.HMACAuthConfiguration = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &data)

	case awstypes.WebhookAuthConfigurationMemberStaticTokenAuthConfiguration:
		var data webhookStaticTokenAuthConfigurationModel
		smerr.AddEnrich(ctx, &diags, fwflex.Flatten(ctx, t.Value, &data))
		if diags.HasError() {
			return diags
		}

		m.StaticTokenAuthConfiguration = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &data)

	default:
		diags.AddError(
			"Unsupported Type",
			fmt.Sprintf("webhook auth configuration flatten: %T", v),
		)
	}

	return diags
}

type webhookBasicHTTPAuthConfigurationModel struct {
	PasswordWO        types.String `tfsdk:"password_wo"`
	PasswordWOVersion types.Int64  `tfsdk:"password_wo_version"`
	Username          types.String `tfsdk:"username"`
}

type webhookHMACAuthConfigurationModel struct {
	Algorithm                   fwtypes.StringEnum[awstypes.WebhookHmacAlgorithm]            `tfsdk:"algorithm"`
	Delimiter                   types.String                                                 `tfsdk:"delimiter"`
	Encoding                    fwtypes.StringEnum[awstypes.WebhookHmacEncoding]             `tfsdk:"encoding"`
	MessageIDHTTPHeader         types.String                                                 `tfsdk:"message_id_http_header"`
	SecretEncoding              fwtypes.StringEnum[awstypes.WebhookSecretEncoding]           `tfsdk:"secret_encoding"`
	SecretValueWO               types.String                                                 `tfsdk:"secret_value_wo"`
	SecretValueWOVersion        types.Int64                                                  `tfsdk:"secret_value_wo_version"`
	SignatureHTTPHeader         types.String                                                 `tfsdk:"signature_http_header"`
	SignaturePrefix             types.String                                                 `tfsdk:"signature_prefix"`
	SignedMessageComposition    fwtypes.StringEnum[awstypes.WebhookSignedMessageComposition] `tfsdk:"signed_message_composition"`
	TimestampHTTPHeader         types.String                                                 `tfsdk:"timestamp_http_header"`
	TimestampPrefix             types.String                                                 `tfsdk:"timestamp_prefix"`
	TimestampToleranceInSeconds types.Int32                                                  `tfsdk:"timestamp_tolerance_in_seconds"`
}

type webhookStaticTokenAuthConfigurationModel struct {
	SecretValueWO        types.String `tfsdk:"secret_value_wo"`
	SecretValueWOVersion types.Int64  `tfsdk:"secret_value_wo_version"`
	TokenHTTPHeader      types.String `tfsdk:"token_http_header"`
}

type webhookDeduplicationConfigurationModel struct {
	DeduplicationType fwtypes.StringEnum[awstypes.WebhookDeduplicationType] `tfsdk:"deduplication_type"`
}

type logConfigurationModel struct {
	IncludePayload fwtypes.StringEnum[awstypes.IncludePayload] `tfsdk:"include_payload"`
	Level          fwtypes.StringEnum[awstypes.LogLevel]       `tfsdk:"level"`
}

func webhookEventsConfigurationBlock(ctx context.Context) schema.ListNestedBlock {
	// secretValueWOAttributes returns a write-only credential attribute and the version attribute that triggers its rotation.
	secretValueWOAttributes := func(name string, validators ...validator.String) (schema.StringAttribute, schema.Int64Attribute) {
		value := schema.StringAttribute{
			Optional:   true,
			WriteOnly:  true,
			Sensitive:  true,
			Validators: append(validators, stringvalidator.AlsoRequires(path.MatchRelative().AtParent().AtName(name+"_version"))),
		}
		version := schema.Int64Attribute{
			Optional: true,
			Validators: []validator.Int64{
				int64validator.AlsoRequires(path.MatchRelative().AtParent().AtName(name)),
			},
		}

		return value, version
	}
	httpHeaderValidators := []validator.String{
		stringvalidator.LengthBetween(1, 256),
	}
	prefixValidators := []validator.String{
		stringvalidator.LengthBetween(1, 64),
	}

	basicPasswordWO, basicPasswordWOVersion := secretValueWOAttributes("password_wo", stringvalidator.LengthBetween(6, 512), stringvalidator.AlsoRequires(path.MatchRelative().AtParent().AtName(names.AttrUsername)))
	hmacSecretValueWO, hmacSecretValueWOVersion := secretValueWOAttributes("secret_value_wo")
	staticTokenSecretValueWO, staticTokenSecretValueWOVersion := secretValueWOAttributes("secret_value_wo", stringvalidator.LengthBetween(6, 512))

	return schema.ListNestedBlock{
		CustomType: fwtypes.NewListNestedObjectTypeOf[webhookEventsSourceConfigurationModel](ctx),
		PlanModifiers: []planmodifier.List{
			requiresReplaceOnPresenceChange(),
		},
		Validators: []validator.List{
			listvalidator.SizeAtMost(1),
		},
		NestedObject: schema.NestedBlockObject{
			Attributes: map[string]schema.Attribute{
				"kms_key_identifier": schema.StringAttribute{
					Optional: true,
				},
				"metadata_http_headers": schema.SetAttribute{
					CustomType:  fwtypes.SetOfStringType,
					ElementType: types.StringType,
					Optional:    true,
					Validators: []validator.Set{
						setvalidator.SizeBetween(1, 20),
					},
				},
				names.AttrRoleARN: schema.StringAttribute{
					CustomType: fwtypes.ARNType,
					Required:   true,
				},
			},
			Blocks: map[string]schema.Block{
				"auth_configuration": schema.ListNestedBlock{
					CustomType: fwtypes.NewListNestedObjectTypeOf[webhookAuthConfigurationModel](ctx),
					Validators: []validator.List{
						listvalidator.IsRequired(),
						listvalidator.SizeAtLeast(1),
						listvalidator.SizeAtMost(1),
					},
					NestedObject: schema.NestedBlockObject{
						Blocks: map[string]schema.Block{
							// The authentication type can't be changed after creation.
							"basic_http_auth_configuration": schema.ListNestedBlock{
								CustomType: fwtypes.NewListNestedObjectTypeOf[webhookBasicHTTPAuthConfigurationModel](ctx),
								PlanModifiers: []planmodifier.List{
									requiresReplaceOnPresenceChange(),
								},
								Validators: []validator.List{
									listvalidator.SizeAtMost(1),
									listvalidator.ExactlyOneOf(
										path.MatchRelative().AtParent().AtName("basic_http_auth_configuration"),
										path.MatchRelative().AtParent().AtName("hmac_auth_configuration"),
										path.MatchRelative().AtParent().AtName("static_token_auth_configuration"),
									),
								},
								NestedObject: schema.NestedBlockObject{
									Attributes: map[string]schema.Attribute{
										"password_wo":         basicPasswordWO,
										"password_wo_version": basicPasswordWOVersion,
										names.AttrUsername: schema.StringAttribute{
											Optional: true,
											PlanModifiers: []planmodifier.String{
												stringplanmodifier.RequiresReplace(),
											},
											Validators: []validator.String{
												stringvalidator.LengthBetween(1, 512),
												stringvalidator.AlsoRequires(path.MatchRelative().AtParent().AtName("password_wo")),
											},
										},
									},
								},
							},
							"hmac_auth_configuration": schema.ListNestedBlock{
								CustomType: fwtypes.NewListNestedObjectTypeOf[webhookHMACAuthConfigurationModel](ctx),
								PlanModifiers: []planmodifier.List{
									requiresReplaceOnPresenceChange(),
								},
								Validators: []validator.List{
									listvalidator.SizeAtMost(1),
								},
								NestedObject: schema.NestedBlockObject{
									Attributes: map[string]schema.Attribute{
										"algorithm": schema.StringAttribute{
											CustomType: fwtypes.StringEnumType[awstypes.WebhookHmacAlgorithm](),
											Required:   true,
										},
										"delimiter": schema.StringAttribute{
											Optional:   true,
											Validators: prefixValidators,
										},
										"encoding": schema.StringAttribute{
											CustomType: fwtypes.StringEnumType[awstypes.WebhookHmacEncoding](),
											Required:   true,
										},
										"message_id_http_header": schema.StringAttribute{
											Optional:   true,
											Validators: httpHeaderValidators,
										},
										"secret_encoding": schema.StringAttribute{
											CustomType: fwtypes.StringEnumType[awstypes.WebhookSecretEncoding](),
											Optional:   true,
											Computed:   true,
											PlanModifiers: []planmodifier.String{
												stringplanmodifier.UseStateForUnknown(),
												stringplanmodifier.RequiresReplace(),
											},
										},
										"secret_value_wo":         hmacSecretValueWO,
										"secret_value_wo_version": hmacSecretValueWOVersion,
										"signature_http_header": schema.StringAttribute{
											Required:   true,
											Validators: httpHeaderValidators,
										},
										"signature_prefix": schema.StringAttribute{
											Optional:   true,
											Validators: prefixValidators,
										},
										"signed_message_composition": schema.StringAttribute{
											CustomType: fwtypes.StringEnumType[awstypes.WebhookSignedMessageComposition](),
											Required:   true,
										},
										"timestamp_http_header": schema.StringAttribute{
											Optional:   true,
											Validators: httpHeaderValidators,
										},
										"timestamp_prefix": schema.StringAttribute{
											Optional:   true,
											Validators: prefixValidators,
										},
										"timestamp_tolerance_in_seconds": schema.Int32Attribute{
											Optional: true,
											Computed: true,
											Validators: []validator.Int32{
												int32validator.Between(1, 900),
											},
										},
									},
								},
							},
							"static_token_auth_configuration": schema.ListNestedBlock{
								CustomType: fwtypes.NewListNestedObjectTypeOf[webhookStaticTokenAuthConfigurationModel](ctx),
								PlanModifiers: []planmodifier.List{
									requiresReplaceOnPresenceChange(),
								},
								Validators: []validator.List{
									listvalidator.SizeAtMost(1),
								},
								NestedObject: schema.NestedBlockObject{
									Attributes: map[string]schema.Attribute{
										"secret_value_wo":         staticTokenSecretValueWO,
										"secret_value_wo_version": staticTokenSecretValueWOVersion,
										"token_http_header": schema.StringAttribute{
											Required:   true,
											Validators: httpHeaderValidators,
										},
									},
								},
							},
						},
					},
				},
				"deduplication_configuration": schema.ListNestedBlock{
					CustomType: fwtypes.NewListNestedObjectTypeOf[webhookDeduplicationConfigurationModel](ctx),
					Validators: []validator.List{
						listvalidator.SizeAtMost(1),
					},
					NestedObject: schema.NestedBlockObject{
						Attributes: map[string]schema.Attribute{
							"deduplication_type": schema.StringAttribute{
								CustomType: fwtypes.StringEnumType[awstypes.WebhookDeduplicationType](),
								Required:   true,
							},
						},
					},
				},
				"log_configuration": schema.ListNestedBlock{
					CustomType: fwtypes.NewListNestedObjectTypeOf[logConfigurationModel](ctx),
					Validators: []validator.List{
						listvalidator.SizeAtMost(1),
					},
					NestedObject: schema.NestedBlockObject{
						Attributes: map[string]schema.Attribute{
							"include_payload": schema.StringAttribute{
								CustomType: fwtypes.StringEnumType[awstypes.IncludePayload](),
								Optional:   true,
								Computed:   true,
							},
							"level": schema.StringAttribute{
								CustomType: fwtypes.StringEnumType[awstypes.LogLevel](),
								Required:   true,
							},
						},
					},
				},
			},
		},
	}
}

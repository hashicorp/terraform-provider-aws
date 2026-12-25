// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// DONOTCOPY: Copying old resources spreads bad habits. Use skaff instead.

package grafana

import (
	"context"
	"log"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/grafana"
	awstypes "github.com/aws/aws-sdk-go-v2/service/grafana/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/create"
	"github.com/hashicorp/terraform-provider-aws/internal/enum"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/sdkdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/flex"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/sdkv2"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/internal/verify"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @SDKResource("aws_grafana_workspace", name="Workspace")
// @Tags(identifierAttribute="arn")
func resourceWorkspace() *schema.Resource {
	return &schema.Resource{
		CreateWithoutTimeout: resourceWorkspaceCreate,
		ReadWithoutTimeout:   resourceWorkspaceRead,
		UpdateWithoutTimeout: resourceWorkspaceUpdate,
		DeleteWithoutTimeout: resourceWorkspaceDelete,

		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(30 * time.Minute),
			Update: schema.DefaultTimeout(30 * time.Minute),
		},

		SchemaFunc: func() map[string]*schema.Schema {
			return map[string]*schema.Schema{
				"account_access_type": {
					Type:             schema.TypeString,
					Required:         true,
					ValidateDiagFunc: enum.Validate[awstypes.AccountAccessType](),
				},
				names.AttrARN: {
					Type:     schema.TypeString,
					Computed: true,
				},
				"authentication_providers": {
					Type:     schema.TypeList,
					Required: true,
					ForceNew: true,
					Elem: &schema.Schema{
						Type:             schema.TypeString,
						ValidateDiagFunc: enum.Validate[awstypes.AuthenticationProviderTypes](),
					},
				},
				names.AttrConfiguration: sdkv2.JSONDocumentSchemaOptionalComputed(),
				"data_sources": {
					Type:     schema.TypeList,
					Optional: true,
					Elem: &schema.Schema{
						Type:             schema.TypeString,
						ValidateDiagFunc: enum.Validate[awstypes.DataSourceType](),
					},
				},
				names.AttrDescription: {
					Type:     schema.TypeString,
					Optional: true,
				},
				names.AttrEndpoint: {
					Type:     schema.TypeString,
					Computed: true,
				},
				"grafana_version": {
					Type:     schema.TypeString,
					Optional: true,
					Computed: true,
				},
				names.AttrIPAddressType: {
					Type:             schema.TypeString,
					Optional:         true,
					Computed:         true,
					ValidateDiagFunc: enum.Validate[awstypes.IPAddressType](),
				},
				names.AttrKMSKeyID: {
					Type:         schema.TypeString,
					Optional:     true,
					Computed:     true,
					ForceNew:     true,
					ValidateFunc: verify.ValidARN,
				},
				names.AttrName: {
					Type:     schema.TypeString,
					Optional: true,
					Computed: true,
				},
				"network_access_control": {
					Type:     schema.TypeList,
					MaxItems: 1,
					Optional: true,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"prefix_list_ids": {
								Type:     schema.TypeSet,
								Required: true,
								MaxItems: 100,
								Elem:     &schema.Schema{Type: schema.TypeString},
							},
							"vpce_ids": {
								Type:     schema.TypeSet,
								Required: true,
								MaxItems: 100,
								Elem:     &schema.Schema{Type: schema.TypeString},
							},
						},
					},
				},
				"notification_destinations": {
					Type:     schema.TypeList,
					Optional: true,
					Elem: &schema.Schema{
						Type:             schema.TypeString,
						ValidateDiagFunc: enum.Validate[awstypes.NotificationDestinationType](),
					},
				},
				"organization_role_name": {
					Type:     schema.TypeString,
					Optional: true,
				},
				"organizational_units": {
					Type:     schema.TypeList,
					Optional: true,
					Elem:     &schema.Schema{Type: schema.TypeString},
				},
				"permission_type": {
					Type:             schema.TypeString,
					Required:         true,
					ValidateDiagFunc: enum.Validate[awstypes.PermissionType](),
				},
				names.AttrRoleARN: {
					Type:         schema.TypeString,
					Optional:     true,
					ValidateFunc: verify.ValidARN,
				},
				"saml_configuration_status": {
					Type:     schema.TypeString,
					Computed: true,
				},
				"stack_set_name": {
					Type:     schema.TypeString,
					Optional: true,
				},
				names.AttrTags:    tftags.TagsSchema(),
				names.AttrTagsAll: tftags.TagsSchemaOptionalComputedWarnShouldBeComputedOnly(),
				names.AttrVPCConfiguration: {
					Type:     schema.TypeList,
					MaxItems: 1,
					Optional: true,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							names.AttrSecurityGroupIDs: {
								Type:     schema.TypeSet,
								Required: true,
								MaxItems: 100,
								Elem:     &schema.Schema{Type: schema.TypeString},
							},
							names.AttrSubnetIDs: {
								Type:     schema.TypeSet,
								Required: true,
								MinItems: 2,
								MaxItems: 100,
								Elem:     &schema.Schema{Type: schema.TypeString},
							},
						},
					},
				},
			}
		},
	}
}

func resourceWorkspaceCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).GrafanaClient(ctx)

	input := grafana.CreateWorkspaceInput{
		AccountAccessType:       awstypes.AccountAccessType(d.Get("account_access_type").(string)),
		AuthenticationProviders: flex.ExpandStringyValueList[awstypes.AuthenticationProviderTypes](d.Get("authentication_providers").([]any)),
		ClientToken:             aws.String(create.UniqueId(ctx)),
		PermissionType:          awstypes.PermissionType(d.Get("permission_type").(string)),
		Tags:                    getTagsIn(ctx),
	}

	if v, ok := d.GetOk(names.AttrConfiguration); ok {
		input.Configuration = aws.String(v.(string))
	}

	if v, ok := d.GetOk("data_sources"); ok {
		input.WorkspaceDataSources = flex.ExpandStringyValueList[awstypes.DataSourceType](v.([]any))
	}

	if v, ok := d.GetOk(names.AttrDescription); ok {
		input.WorkspaceDescription = aws.String(v.(string))
	}

	if v, ok := d.GetOk("grafana_version"); ok {
		input.GrafanaVersion = aws.String(v.(string))
	}

	if v, ok := d.GetOk(names.AttrIPAddressType); ok {
		input.IpAddressType = awstypes.IPAddressType(v.(string))
	}

	if v, ok := d.GetOk(names.AttrKMSKeyID); ok {
		input.KmsKeyId = aws.String(v.(string))
	}

	if v, ok := d.GetOk(names.AttrName); ok {
		input.WorkspaceName = aws.String(v.(string))
	}

	if v, ok := d.GetOk("network_access_control"); ok {
		input.NetworkAccessControl = expandNetworkAccessControl(v.([]any))
	}

	if v, ok := d.GetOk("notification_destinations"); ok {
		input.WorkspaceNotificationDestinations = flex.ExpandStringyValueList[awstypes.NotificationDestinationType](v.([]any))
	}

	if v, ok := d.GetOk("organization_role_name"); ok {
		input.OrganizationRoleName = aws.String(v.(string))
	}

	if v, ok := d.GetOk("organizational_units"); ok {
		input.WorkspaceOrganizationalUnits = flex.ExpandStringValueList(v.([]any))
	}

	if v, ok := d.GetOk(names.AttrRoleARN); ok {
		input.WorkspaceRoleArn = aws.String(v.(string))
	}

	if v, ok := d.GetOk("stack_set_name"); ok {
		input.StackSetName = aws.String(v.(string))
	}

	if v, ok := d.GetOk(names.AttrVPCConfiguration); ok {
		input.VpcConfiguration = expandVPCConfiguration(v.([]any))
	}

	output, err := conn.CreateWorkspace(ctx, &input)

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "creating Grafana Workspace: %s", err)
	}

	d.SetId(aws.ToString(output.Workspace.Id))

	if _, err := waitWorkspaceCreated(ctx, conn, d.Id(), d.Timeout(schema.TimeoutCreate)); err != nil {
		return sdkdiag.AppendErrorf(diags, "waiting for Grafana Workspace (%s) create: %s", d.Id(), err)
	}

	return append(diags, resourceWorkspaceRead(ctx, d, meta)...)
}

func resourceWorkspaceRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	c := meta.(*conns.AWSClient)
	conn := c.GrafanaClient(ctx)

	workspace, err := findWorkspaceByID(ctx, conn, d.Id())

	if retry.NotFound(err) && !d.IsNewResource() {
		log.Printf("[WARN] Grafana Workspace (%s) not found, removing from state", d.Id())
		d.SetId("")
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading Grafana Workspace (%s): %s", d.Id(), err)
	}

	d.Set("account_access_type", workspace.AccountAccessType)
	d.Set(names.AttrARN, workspaceARN(ctx, c, d.Id()))
	d.Set("authentication_providers", workspace.Authentication.Providers)
	d.Set("data_sources", workspace.DataSources)
	d.Set(names.AttrDescription, workspace.Description)
	d.Set(names.AttrEndpoint, workspace.Endpoint)
	d.Set("grafana_version", workspace.GrafanaVersion)
	d.Set(names.AttrIPAddressType, workspace.IpAddressType)
	d.Set(names.AttrKMSKeyID, workspace.KmsKeyId)
	d.Set(names.AttrName, workspace.Name)
	if err := d.Set("network_access_control", flattenNetworkAccessControl(workspace.NetworkAccessControl)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting network_access_control: %s", err)
	}
	d.Set("notification_destinations", workspace.NotificationDestinations)
	d.Set("organization_role_name", workspace.OrganizationRoleName)
	d.Set("organizational_units", workspace.OrganizationalUnits)
	d.Set("permission_type", workspace.PermissionType)
	d.Set(names.AttrRoleARN, workspace.WorkspaceRoleArn)
	d.Set("saml_configuration_status", workspace.Authentication.SamlConfigurationStatus)
	d.Set("stack_set_name", workspace.StackSetName)
	if err := d.Set(names.AttrVPCConfiguration, flattenVPCConfiguration(workspace.VpcConfiguration)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting vpc_configuration: %s", err)
	}

	setTagsOut(ctx, workspace.Tags)

	input := grafana.DescribeWorkspaceConfigurationInput{
		WorkspaceId: aws.String(d.Id()),
	}

	output, err := conn.DescribeWorkspaceConfiguration(ctx, &input)

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading Grafana Workspace (%s) configuration: %s", d.Id(), err)
	}

	d.Set(names.AttrConfiguration, output.Configuration)

	return diags
}

func resourceWorkspaceUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).GrafanaClient(ctx)

	if d.HasChangesExcept(names.AttrConfiguration, "grafana_version", names.AttrTags, names.AttrTagsAll) {
		input := grafana.UpdateWorkspaceInput{
			WorkspaceId: aws.String(d.Id()),
		}

		if d.HasChange("account_access_type") {
			input.AccountAccessType = awstypes.AccountAccessType(d.Get("account_access_type").(string))
		}

		if d.HasChange("data_sources") {
			input.WorkspaceDataSources = flex.ExpandStringyValueList[awstypes.DataSourceType](d.Get("data_sources").([]any))
		}

		if d.HasChange(names.AttrDescription) {
			input.WorkspaceDescription = aws.String(d.Get(names.AttrDescription).(string))
		}

		if d.HasChange(names.AttrIPAddressType) {
			input.IpAddressType = awstypes.IPAddressType(d.Get(names.AttrIPAddressType).(string))
		}

		if d.HasChange(names.AttrName) {
			input.WorkspaceName = aws.String(d.Get(names.AttrName).(string))
		}

		if d.HasChange("network_access_control") {
			if v, ok := d.Get("network_access_control").([]any); ok {
				if len(v) > 0 {
					config := expandNetworkAccessControl(v)
					if config == nil {
						input.RemoveNetworkAccessConfiguration = aws.Bool(true)
					} else {
						input.NetworkAccessControl = config
					}
				} else {
					input.RemoveNetworkAccessConfiguration = aws.Bool(true)
				}
			}
		}

		if d.HasChange("notification_destinations") {
			input.WorkspaceNotificationDestinations = flex.ExpandStringyValueList[awstypes.NotificationDestinationType](d.Get("notification_destinations").([]any))
		}

		if d.HasChange("organization_role_name") {
			input.OrganizationRoleName = aws.String(d.Get("organization_role_name").(string))
		}

		if d.HasChange("organizational_units") {
			input.WorkspaceOrganizationalUnits = flex.ExpandStringValueList(d.Get("organizational_units").([]any))
		}

		if d.HasChange("permission_type") {
			input.PermissionType = awstypes.PermissionType(d.Get("permission_type").(string))
		}

		if d.HasChange(names.AttrRoleARN) {
			input.WorkspaceRoleArn = aws.String(d.Get(names.AttrRoleARN).(string))
		}

		if d.HasChange("stack_set_name") {
			input.StackSetName = aws.String(d.Get("stack_set_name").(string))
		}

		if d.HasChange(names.AttrVPCConfiguration) {
			if v, ok := d.Get(names.AttrVPCConfiguration).([]any); ok {
				if len(v) > 0 {
					input.VpcConfiguration = expandVPCConfiguration(v)
				} else {
					input.RemoveVpcConfiguration = aws.Bool(true)
				}
			}
		}

		_, err := conn.UpdateWorkspace(ctx, &input)

		if err != nil {
			return sdkdiag.AppendErrorf(diags, "updating Grafana Workspace (%s): %s", d.Id(), err)
		}

		if _, err := waitWorkspaceUpdated(ctx, conn, d.Id(), d.Timeout(schema.TimeoutUpdate)); err != nil {
			return sdkdiag.AppendErrorf(diags, "waiting for Grafana Workspace (%s) update: %s", d.Id(), err)
		}
	}

	if d.HasChanges(names.AttrConfiguration, "grafana_version") {
		input := grafana.UpdateWorkspaceConfigurationInput{
			Configuration: aws.String(d.Get(names.AttrConfiguration).(string)),
			WorkspaceId:   aws.String(d.Id()),
		}

		if d.HasChange("grafana_version") {
			input.GrafanaVersion = aws.String(d.Get("grafana_version").(string))
		}

		_, err := conn.UpdateWorkspaceConfiguration(ctx, &input)

		if err != nil {
			return sdkdiag.AppendErrorf(diags, "updating Grafana Workspace (%s) configuration: %s", d.Id(), err)
		}

		if _, err := waitWorkspaceUpdated(ctx, conn, d.Id(), d.Timeout(schema.TimeoutUpdate)); err != nil {
			return sdkdiag.AppendErrorf(diags, "waiting for Grafana Workspace (%s) configuration update: %s", d.Id(), err)
		}
	}

	return append(diags, resourceWorkspaceRead(ctx, d, meta)...)
}

func resourceWorkspaceDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).GrafanaClient(ctx)

	log.Printf("[DEBUG] Deleting Grafana Workspace: %s", d.Id())
	input := grafana.DeleteWorkspaceInput{
		WorkspaceId: aws.String(d.Id()),
	}
	_, err := conn.DeleteWorkspace(ctx, &input)

	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "deleting Grafana Workspace (%s): %s", d.Id(), err)
	}

	if _, err := waitWorkspaceDeleted(ctx, conn, d.Id(), d.Timeout(schema.TimeoutDelete)); err != nil {
		return sdkdiag.AppendErrorf(diags, "waiting for Grafana Workspace (%s) delete: %s", d.Id(), err)
	}

	return diags
}

func findWorkspace(ctx context.Context, conn *grafana.Client, input *grafana.DescribeWorkspaceInput) (*awstypes.WorkspaceDescription, error) {
	output, err := conn.DescribeWorkspace(ctx, input)

	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return nil, &retry.NotFoundError{
			LastError: err,
		}
	}

	if err != nil {
		return nil, err
	}

	if output == nil || output.Workspace == nil {
		return nil, tfresource.NewEmptyResultError()
	}

	return output.Workspace, nil
}

func findWorkspaceByID(ctx context.Context, conn *grafana.Client, id string) (*awstypes.WorkspaceDescription, error) {
	input := grafana.DescribeWorkspaceInput{
		WorkspaceId: aws.String(id),
	}

	return findWorkspace(ctx, conn, &input)
}

func statusWorkspace(conn *grafana.Client, id string) retry.StateRefreshFunc {
	return func(ctx context.Context) (any, string, error) {
		output, err := findWorkspaceByID(ctx, conn, id)

		if retry.NotFound(err) {
			return nil, "", nil
		}

		if err != nil {
			return nil, "", err
		}

		return output, string(output.Status), nil
	}
}

func waitWorkspaceCreated(ctx context.Context, conn *grafana.Client, id string, timeout time.Duration) (*awstypes.WorkspaceDescription, error) {
	stateConf := &retry.StateChangeConf{
		Pending: enum.Slice(awstypes.WorkspaceStatusCreating),
		Target:  enum.Slice(awstypes.WorkspaceStatusActive),
		Refresh: statusWorkspace(conn, id),
		Timeout: timeout,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)

	if output, ok := outputRaw.(*awstypes.WorkspaceDescription); ok {
		return output, err
	}

	return nil, err
}

func waitWorkspaceUpdated(ctx context.Context, conn *grafana.Client, id string, timeout time.Duration) (*awstypes.WorkspaceDescription, error) { //nolint:unparam
	stateConf := &retry.StateChangeConf{
		Pending: enum.Slice(awstypes.WorkspaceStatusUpdating, awstypes.WorkspaceStatusVersionUpdating),
		Target:  enum.Slice(awstypes.WorkspaceStatusActive),
		Refresh: statusWorkspace(conn, id),
		Timeout: timeout,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)

	if output, ok := outputRaw.(*awstypes.WorkspaceDescription); ok {
		return output, err
	}

	return nil, err
}

func waitWorkspaceDeleted(ctx context.Context, conn *grafana.Client, id string, timeout time.Duration) (*awstypes.WorkspaceDescription, error) {
	stateConf := &retry.StateChangeConf{
		Pending: enum.Slice(awstypes.WorkspaceStatusDeleting),
		Target:  []string{},
		Refresh: statusWorkspace(conn, id),
		Timeout: timeout,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)

	if output, ok := outputRaw.(*awstypes.WorkspaceDescription); ok {
		return output, err
	}

	return nil, err
}

func expandVPCConfiguration(tfList []any) *awstypes.VpcConfiguration {
	if len(tfList) == 0 || tfList[0] == nil {
		return nil
	}

	tfMap := tfList[0].(map[string]any)
	apiObject := awstypes.VpcConfiguration{}

	if v, ok := tfMap[names.AttrSecurityGroupIDs].(*schema.Set); ok && v.Len() > 0 {
		apiObject.SecurityGroupIds = flex.ExpandStringValueSet(v)
	}

	if v, ok := tfMap[names.AttrSubnetIDs].(*schema.Set); ok && v.Len() > 0 {
		apiObject.SubnetIds = flex.ExpandStringValueSet(v)
	}

	return &apiObject
}

func flattenVPCConfiguration(apiObject *awstypes.VpcConfiguration) []any {
	if apiObject == nil {
		return []any{}
	}

	tfMap := make(map[string]any)
	tfMap[names.AttrSecurityGroupIDs] = apiObject.SecurityGroupIds
	tfMap[names.AttrSubnetIDs] = apiObject.SubnetIds

	return []any{tfMap}
}

func expandNetworkAccessControl(tfList []any) *awstypes.NetworkAccessConfiguration {
	if len(tfList) == 0 || tfList[0] == nil {
		return nil
	}

	tfMap := tfList[0].(map[string]any)

	// See: https://github.com/aws/aws-sdk-go-v2/issues/2123
	prefixListIDs := flex.ExpandStringValueSet(tfMap["prefix_list_ids"].(*schema.Set))
	vpceIDs := flex.ExpandStringValueSet(tfMap["vpce_ids"].(*schema.Set))

	if len(prefixListIDs) == 0 && len(vpceIDs) == 0 {
		return nil
	}

	return &awstypes.NetworkAccessConfiguration{
		PrefixListIds: prefixListIDs,
		VpceIds:       vpceIDs,
	}
}

func flattenNetworkAccessControl(apiObject *awstypes.NetworkAccessConfiguration) []any {
	if apiObject == nil {
		return []any{}
	}

	if len(apiObject.PrefixListIds) == 0 && len(apiObject.VpceIds) == 0 {
		return []any{}
	}

	tfMap := make(map[string]any)
	tfMap["prefix_list_ids"] = apiObject.PrefixListIds
	tfMap["vpce_ids"] = apiObject.VpceIds

	return []any{tfMap}
}

// https://docs.aws.amazon.com/service-authorization/latest/reference/list_amazonmanagedgrafana.html#amazonmanagedgrafana-resources-for-iam-policies.
func workspaceARN(ctx context.Context, c *conns.AWSClient, id string) string {
	return c.RegionalARN(ctx, "grafana", "/workspaces/"+id)
}

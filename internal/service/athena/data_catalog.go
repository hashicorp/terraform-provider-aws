// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// DONOTCOPY: Copying old resources spreads bad habits. Use skaff instead.

package athena

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/athena"
	"github.com/aws/aws-sdk-go-v2/service/athena/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/enum"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/sdkdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/flex"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	lazyvalidation "github.com/hashicorp/terraform-provider-aws/internal/sdkv2/validation/lazy"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @SDKResource("aws_athena_data_catalog", name="Data Catalog")
// @Tags(identifierAttribute="arn")
func resourceDataCatalog() *schema.Resource {
	return &schema.Resource{
		CreateWithoutTimeout: resourceDataCatalogCreate,
		ReadWithoutTimeout:   resourceDataCatalogRead,
		UpdateWithoutTimeout: resourceDataCatalogUpdate,
		DeleteWithoutTimeout: resourceDataCatalogDelete,

		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		SchemaFunc: func() map[string]*schema.Schema {
			return map[string]*schema.Schema{
				names.AttrARN: {
					Type:     schema.TypeString,
					Computed: true,
				},
				names.AttrDescription: {
					Type:     schema.TypeString,
					Required: true,
				},
				names.AttrName: {
					Type:     schema.TypeString,
					Required: true,
					ForceNew: true,
					ValidateFunc: validation.All(
						validation.StringLenBetween(1, 129),
						lazyvalidation.StringMatch(`[\w@-]*`, ""),
					),
				},
				names.AttrParameters: {
					Type:     schema.TypeMap,
					Required: true,
					Elem:     &schema.Schema{Type: schema.TypeString},
					ValidateDiagFunc: validation.AllDiag(
						validation.MapKeyLenBetween(1, 255),
						validation.MapValueLenBetween(0, 51200),
					),
				},
				names.AttrTags:    tftags.TagsSchema(),
				names.AttrTagsAll: tftags.TagsSchemaOptionalComputedWarnShouldBeComputedOnly(),
				names.AttrType: {
					Type:             schema.TypeString,
					Required:         true,
					ValidateDiagFunc: enum.Validate[types.DataCatalogType](),
				},
			}
		},
	}
}

func resourceDataCatalogCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics

	conn := meta.(*conns.AWSClient).AthenaClient(ctx)

	name := d.Get(names.AttrName).(string)
	input := &athena.CreateDataCatalogInput{
		Name:        aws.String(name),
		Description: aws.String(d.Get(names.AttrDescription).(string)),
		Tags:        getTagsIn(ctx),
		Type:        types.DataCatalogType(d.Get(names.AttrType).(string)),
	}

	if v, ok := d.GetOk(names.AttrParameters); ok && len(v.(map[string]any)) > 0 {
		input.Parameters = flex.ExpandStringValueMap(v.(map[string]any))
	}

	_, err := conn.CreateDataCatalog(ctx, input)

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "creating Athena Data Catalog (%s): %s", name, err)
	}

	d.SetId(name)

	if _, err := waitDataCatalogCreated(ctx, conn, d.Id(), dataCatalogCreateTimeout); err != nil {
		return sdkdiag.AppendErrorf(diags, "waiting for Athena Data Catalog (%s) create: %s", d.Id(), err)
	}

	return append(diags, resourceDataCatalogRead(ctx, d, meta)...)
}

func resourceDataCatalogRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	c := meta.(*conns.AWSClient)
	conn := c.AthenaClient(ctx)

	dataCatalog, err := findDataCatalogByName(ctx, conn, d.Id())

	if !d.IsNewResource() && retry.NotFound(err) {
		log.Printf("[WARN] Athena Data Catalog (%s) not found, removing from state", d.Id())
		d.SetId("")
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading Athena Data Catalog (%s): %s", d.Id(), err)
	}

	d.Set(names.AttrARN, dataCatalogARN(ctx, c, d.Id()))
	d.Set(names.AttrDescription, dataCatalog.Description)
	d.Set(names.AttrName, dataCatalog.Name)
	d.Set(names.AttrType, dataCatalog.Type)

	// NOTE: This is a workaround for the fact that the API sets default values for parameters that are not set.
	// Because the API sets default values, what's returned by the API is different than what's set by the user.
	if v, ok := d.GetOk(names.AttrParameters); ok && len(v.(map[string]any)) > 0 {
		parameters := make(map[string]string, 0)

		for key, val := range v.(map[string]any) {
			if v, ok := dataCatalog.Parameters[key]; ok {
				parameters[key] = v
			} else {
				parameters[key] = val.(string)
			}
		}

		d.Set(names.AttrParameters, parameters)
	} else {
		d.Set(names.AttrParameters, nil)
	}

	return diags
}

func resourceDataCatalogUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics

	conn := meta.(*conns.AWSClient).AthenaClient(ctx)

	if d.HasChangesExcept(names.AttrTags, names.AttrTagsAll) {
		input := &athena.UpdateDataCatalogInput{
			Name:        aws.String(d.Id()),
			Type:        types.DataCatalogType(d.Get(names.AttrType).(string)),
			Description: aws.String(d.Get(names.AttrDescription).(string)),
		}

		if d.HasChange(names.AttrParameters) {
			if v, ok := d.GetOk(names.AttrParameters); ok && len(v.(map[string]any)) > 0 {
				input.Parameters = flex.ExpandStringValueMap(v.(map[string]any))
			}
		}

		_, err := conn.UpdateDataCatalog(ctx, input)

		if err != nil {
			return sdkdiag.AppendErrorf(diags, "updating Athena Data Catalog (%s): %s", d.Id(), err)
		}
	}

	return append(diags, resourceDataCatalogRead(ctx, d, meta)...)
}

func resourceDataCatalogDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics

	conn := meta.(*conns.AWSClient).AthenaClient(ctx)

	log.Printf("[DEBUG] Deleting Athena Data Catalog (%s)", d.Id())
	input := athena.DeleteDataCatalogInput{
		Name: aws.String(d.Id()),
	}
	_, err := conn.DeleteDataCatalog(ctx, &input)

	if errs.IsA[*types.ResourceNotFoundException](err) {
		return diags
	}
	if errs.IsAErrorMessageContains[*types.InvalidRequestException](err, "was not found") {
		return diags
	}

	// A FEDERATED data catalog is deleted asynchronously, so a previous delete may still be in progress
	if err != nil && !errs.IsAErrorMessageContains[*types.InvalidRequestException](err, "is not in a deletable state: DELETE_IN_PROGRESS") {
		return sdkdiag.AppendErrorf(diags, "deleting Athena Data Catalog (%s): %s", d.Id(), err)
	}

	if _, err := waitDataCatalogDeleted(ctx, conn, d.Id(), dataCatalogDeleteTimeout); err != nil {
		return sdkdiag.AppendErrorf(diags, "waiting for Athena Data Catalog (%s) delete: %s", d.Id(), err)
	}

	return diags
}

const (
	dataCatalogCreateTimeout = 20 * time.Minute
	dataCatalogDeleteTimeout = 20 * time.Minute
)

func waitDataCatalogCreated(ctx context.Context, conn *athena.Client, name string, timeout time.Duration) (*types.DataCatalog, error) {
	stateConf := &retry.StateChangeConf{
		Pending: enum.Slice(types.DataCatalogStatusCreateInProgress),
		// Only FEDERATED data catalogs are created asynchronously. LAMBDA data catalogs have no status
		Target:  enum.Slice(types.DataCatalogStatus(""), types.DataCatalogStatusCreateComplete),
		Refresh: statusDataCatalog(conn, name),
		Timeout: timeout,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)
	if out, ok := outputRaw.(*types.DataCatalog); ok {
		retry.SetLastError(err, errors.New(aws.ToString(out.Error)))
		return out, err
	}

	return nil, err
}

func waitDataCatalogDeleted(ctx context.Context, conn *athena.Client, name string, timeout time.Duration) (*types.DataCatalog, error) {
	stateConf := &retry.StateChangeConf{
		Pending: enum.Slice(types.DataCatalogStatusDeleteInProgress),
		Target:  []string{},
		Refresh: statusDataCatalog(conn, name),
		Timeout: timeout,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)
	if out, ok := outputRaw.(*types.DataCatalog); ok {
		retry.SetLastError(err, errors.New(aws.ToString(out.Error)))
		return out, err
	}

	return nil, err
}

func statusDataCatalog(conn *athena.Client, name string) retry.StateRefreshFunc {
	return func(ctx context.Context) (any, string, error) {
		out, err := findDataCatalogByName(ctx, conn, name)
		if retry.NotFound(err) {
			return nil, "", nil
		}

		if err != nil {
			return nil, "", err
		}

		return out, string(out.Status), nil
	}
}

func findDataCatalogByName(ctx context.Context, conn *athena.Client, name string) (*types.DataCatalog, error) {
	input := &athena.GetDataCatalogInput{
		Name: aws.String(name),
	}

	output, err := conn.GetDataCatalog(ctx, input)

	if errs.IsAErrorMessageContains[*types.InvalidRequestException](err, "was not found") {
		return nil, &retry.NotFoundError{
			LastError: err,
		}
	}

	if err != nil {
		return nil, err
	}

	if output == nil || output.DataCatalog == nil {
		return nil, tfresource.NewEmptyResultError()
	}

	// A deleted FEDERATED data catalog is still returned, with status DELETE_COMPLETE, for some time after deletion
	if output.DataCatalog.Status == types.DataCatalogStatusDeleteComplete {
		return nil, &retry.NotFoundError{
			Message: string(output.DataCatalog.Status),
		}
	}

	return output.DataCatalog, nil
}

func dataCatalogARN(ctx context.Context, c *conns.AWSClient, catalogName string) string {
	return c.RegionalARN(ctx, "athena", fmt.Sprintf("datacatalog/%s", catalogName))
}

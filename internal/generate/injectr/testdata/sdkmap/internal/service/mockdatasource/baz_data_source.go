// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mockdatasource

import (
	"context"
	"fmt"
	"iter"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/mockdatasource"
	awstypes "github.com/aws/aws-sdk-go-v2/service/mockdatasource/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/sdkdiag"
)

// @SDKDataSource("aws_mockdatasource_baz", name="Baz")
func dataSourceBaz() *schema.Resource {
	return &schema.Resource{
		ReadWithoutTimeout: dataSourceBazRead,

		Schema: map[string]*schema.Schema{
			"names": {
				Type:     schema.TypeList,
				Computed: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
		},
	}
}

func dataSourceBazRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).MockDataSourceClient(ctx)

	var names []string
	bazs := listBazs(ctx, conn, &mockdatasource.ListBazsInput{})
	for baz, err := range bazs {
		if err != nil {
			return sdkdiag.AppendFromErr(diags, err)
		}

		names = append(names, aws.ToString(baz.Name))
	}

	d.SetId(meta.(*conns.AWSClient).Partition(ctx))
	d.Set("names", names)

	return diags
}

func listBazs(ctx context.Context, conn *mockdatasource.Client, input *mockdatasource.ListBazsInput) iter.Seq2[awstypes.Baz, error] {
	return func(yield func(awstypes.Baz, error) bool) {
		pages := mockdatasource.NewListBazsPaginator(conn, input)
		for pages.HasMorePages() {
			page, err := pages.NextPage(ctx)
			if err != nil {
				yield(awstypes.Baz{}, fmt.Errorf("listing Bazs: %w", err))
				return
			}

			for _, baz := range page.Bazs {
				if !yield(baz, nil) {
					return
				}
			}
		}
	}
}

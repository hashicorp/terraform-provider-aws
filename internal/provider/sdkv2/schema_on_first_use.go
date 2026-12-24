// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package sdkv2

import (
	"sync"
	"sync/atomic"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// readingEverySchemaCount counts requests in progress that read every schema once, see readingEverySchema.
var readingEverySchemaCount atomic.Int32

// readingEverySchema tells schemas not to keep themselves until the returned func is called, so a request that reads every schema once can
// free each one as it goes. Call it around Terraform's request for the full provider schema.
func readingEverySchema() (done func()) {
	readingEverySchemaCount.Add(1)

	return func() { readingEverySchemaCount.Add(-1) }
}

// schemaOnFirstUse returns a schemaFunc that builds the schema the first time it is asked for and returns that same schema after, so a provider
// process only builds the schemas of the resources it is used for. While every schema is being read it builds without keeping, see ReadingEverySchema.
func schemaOnFirstUse(build schemaFunc) schemaFunc {
	kept := sync.OnceValue(build)
	var built atomic.Bool

	return func() map[string]*schema.Schema {
		if !built.Load() && readingEverySchemaCount.Load() > 0 {
			return build()
		}

		s := kept()
		built.Store(true)

		return s
	}
}

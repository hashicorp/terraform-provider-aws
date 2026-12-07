// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"flag"
	"io"
	"log/slog"
	"os"
	"strings"

	"github.com/hashicorp/terraform-provider-aws/tools/injectr/docs"
	"github.com/hashicorp/terraform-provider-aws/tools/injectr/permissions"
	"github.com/hashicorp/terraform-provider-aws/tools/injectr/sdkmap"
	"github.com/hashicorp/terraform-provider-aws/tools/injectr/serviceref"
)

func main() {
	root := flag.String("root", ".", "path to the root of the terraform-provider-aws repository")
	serviceRefDir := flag.String("serviceref-dir", "tools/injectr/service-data", "directory to write service reference files to")
	serviceRefIndexFile := flag.String("serviceref-index-file", "tools/injectr/service-urls-cache.json", "file to write the service name to URL index to")
	permissionsFile := flag.String("permissions-file", "permissions_map.json", "file to write the permissions map to")
	skipSync := flag.Bool("skip-sync", false, "use the existing service reference files without checking for updates")
	verbose := flag.Bool("verbose", false, "show warnings, progress, statistics, and individual documentation changes")

	var insert docs.InsertOptions
	flag.Var((*stringList)(&insert.Files), "file", "comma-separated documentation files, relative to -root, to add IAM permissions to")
	flag.Var((*stringList)(&insert.Services), "service", "comma-separated service packages to add IAM permissions to, e.g. s3,sqs")
	flag.BoolVar(&insert.All, "all", false, "add IAM permissions to the documentation of every resource and data source")
	flag.BoolVar(&insert.DryRun, "dry-run", false, "report documentation changes without writing them")
	flag.Parse()
	insert.Root = *root
	logger := newLogger(os.Stderr, *verbose)
	slog.SetDefault(logger)

	m, err := sdkmap.Generate(*root, logger)
	if err != nil {
		logAndExit(err)
	}

	if !*skipSync {
		if err := serviceref.SyncServiceRefs(*serviceRefDir, *serviceRefIndexFile, logger); err != nil {
			logAndExit(err)
		}
	}

	if err := permissions.GeneratePermissionsMap(*serviceRefDir, m, *permissionsFile, logger); err != nil {
		logAndExit(err)
	}

	if insert.Enabled() || insert.DryRun {
		if err := docs.InsertIAMPermissions(m, insert, logger, os.Stdout); err != nil {
			logAndExit(err)
		}
	}
}

func logAndExit(err error) {
	slog.Error(err.Error())
	os.Exit(1)
}

func newLogger(out io.Writer, verbose bool) *slog.Logger {
	level := slog.LevelError
	if verbose {
		level = slog.LevelDebug
	}
	handler := slog.NewTextHandler(out, &slog.HandlerOptions{
		Level: level,
		ReplaceAttr: func(_ []string, attr slog.Attr) slog.Attr {
			if attr.Key == slog.TimeKey {
				return slog.Attr{}
			}
			return attr
		},
	})
	return slog.New(handler)
}

// stringList is a flag holding a comma-separated list, e.g. "s3,sqs".
type stringList []string

func (l *stringList) String() string { return strings.Join(*l, ",") }

func (l *stringList) Set(v string) error {
	for item := range strings.SplitSeq(v, ",") {
		if item = strings.TrimSpace(item); item != "" {
			*l = append(*l, item)
		}
	}
	return nil
}

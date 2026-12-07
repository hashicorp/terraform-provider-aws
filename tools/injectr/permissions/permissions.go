// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// Package permissions maps the AWS SDK calls found by package sdkmap to the
// IAM permissions they require, using the AWS Service Reference.
package permissions

import (
	"cmp"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/hashicorp/terraform-provider-aws/tools/injectr/model"
	"github.com/hashicorp/terraform-provider-aws/tools/injectr/serviceref"
)

// PermissionStats summarizes an AddPermissions run.
type PermissionStats struct {
	FuncRefs int // function references processed
	SDKCalls int // SDK calls processed, counting each occurrence
	Resolved int // SDK calls mapped to IAM permissions

	// UnresolvedByPackage counts unresolved SDK calls by AWS SDK for Go v2
	// package, e.g. "qldb", and reason.
	UnresolvedByPackage map[string]map[model.UnresolvedReason]int
}

// GeneratePermissionsMap adds to m the IAM permissions its SDK calls require,
// using the service references in serviceDataDir, and writes m to outPath.
func GeneratePermissionsMap(serviceDataDir string, m *model.Map, outPath string, logger *slog.Logger) error {
	start := time.Now()
	refs, err := serviceref.LoadServiceRefs(serviceDataDir)
	if err != nil {
		return err
	}
	index := NewOperationIndex(refs)
	logger.Debug("Indexed service references", "count", len(refs), "path", serviceDataDir, "duration", since(start))

	start = time.Now()
	stats := AddPermissions(m, index)
	logger.Debug("Added IAM permissions", "duration", since(start))

	start = time.Now()
	if err := m.Write(outPath); err != nil {
		return err
	}
	logger.Debug("Wrote permissions map", "path", outPath, "duration", since(start))

	logPermissionStats(logger, stats)

	return nil
}

// AddPermissions sets the IAM permissions, and any unresolved SDK calls, on
// every function reference in m.
func AddPermissions(m *model.Map, index *OperationIndex) PermissionStats {
	stats := PermissionStats{
		UnresolvedByPackage: make(map[string]map[model.UnresolvedReason]int),
	}

	for f := range m.FuncRefs() {
		stats.FuncRefs++
		addPermissions(f, index, &stats)
	}

	return stats
}

func addPermissions(f *model.FuncRef, index *OperationIndex, stats *PermissionStats) {
	perms := []string{} // non-nil, so that none is written as []
	f.UnresolvedSDKCalls = nil

	for _, call := range f.SDKCalls {
		stats.SDKCalls++

		callPerms, reason := index.Resolve(call)
		if reason != "" {
			f.UnresolvedSDKCalls = append(f.UnresolvedSDKCalls, model.UnresolvedSDKCall{SDKCall: call, Reason: reason})
			goSDKPackage, _, _ := strings.Cut(call, ".")
			if stats.UnresolvedByPackage[goSDKPackage] == nil {
				stats.UnresolvedByPackage[goSDKPackage] = map[model.UnresolvedReason]int{
					reasonNoIAMActions:           0,
					reasonOperationNotFound:      0,
					reasonServiceHasNoOperations: 0,
				}
			}
			stats.UnresolvedByPackage[goSDKPackage][reason]++
			continue
		}

		stats.Resolved++
		perms = append(perms, callPerms...)
	}

	slices.Sort(perms)
	f.IAMPermissions = slices.Compact(perms)
}

func logPermissionStats(logger *slog.Logger, stats PermissionStats) {
	unresolved := stats.SDKCalls - stats.Resolved
	logger.Debug("Permission statistics", "function_references", stats.FuncRefs, "sdk_calls", stats.SDKCalls,
		"resolved", stats.Resolved, "resolved_percent", percent(stats.Resolved, stats.SDKCalls), "unresolved", unresolved)

	total := func(pkg string) int {
		var count int
		for _, n := range stats.UnresolvedByPackage[pkg] {
			count += n
		}
		return count
	}
	packages := slices.SortedFunc(maps.Keys(stats.UnresolvedByPackage), func(a, b string) int {
		return cmp.Or(cmp.Compare(total(b), total(a)), cmp.Compare(a, b))
	})
	for _, pkg := range packages {
		counts := stats.UnresolvedByPackage[pkg]
		attrs := make([]any, 0, len(counts)*2)
		for _, reason := range slices.Sorted(maps.Keys(counts)) {
			attrs = append(attrs, string(reason), counts[reason])
		}
		logger.Debug("Unresolved SDK calls in "+pkg, attrs...)
	}
}

func percent(n, total int) string {
	if total == 0 {
		return "n/a"
	}
	return fmt.Sprintf("%.1f%%", 100*float64(n)/float64(total))
}

func since(start time.Time) string {
	return time.Since(start).Round(time.Millisecond).String()
}

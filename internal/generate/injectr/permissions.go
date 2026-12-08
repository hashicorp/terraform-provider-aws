// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package injectr

import (
	"cmp"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strings"
	"time"
)

// PermissionStats summarizes an AddPermissions run.
type PermissionStats struct {
	FuncRefs int // function references processed
	SDKCalls int // SDK calls processed, counting each occurrence
	Resolved int // SDK calls mapped to IAM permissions

	// UnresolvedByPackage counts unresolved SDK calls by AWS SDK for Go v2
	// package, e.g. "qldb", and reason.
	UnresolvedByPackage map[string]map[UnresolvedReason]int
}

// GeneratePermissionsMap adds to m the IAM permissions its SDK calls require,
// using the service references in serviceDataDir, and writes m to outPath.
func GeneratePermissionsMap(serviceDataDir string, m *PermissionsMap, outPath string, logger *slog.Logger) error {
	start := time.Now()
	refs, err := LoadServiceRefs(serviceDataDir)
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
func AddPermissions(m *PermissionsMap, index *OperationIndex) PermissionStats {
	stats := PermissionStats{
		UnresolvedByPackage: make(map[string]map[UnresolvedReason]int),
	}

	for f := range m.FuncRefs() {
		stats.FuncRefs++
		addPermissions(f, index, &stats)
	}

	return stats
}

func addPermissions(f *FuncRef, index *OperationIndex, stats *PermissionStats) {
	perms := []string{} // non-nil, so that none is written as []
	f.UnresolvedSDKCalls = nil

	for _, call := range f.SDKCalls {
		stats.SDKCalls++

		callPerms, reason := index.Resolve(call)
		if reason != "" {
			f.UnresolvedSDKCalls = append(f.UnresolvedSDKCalls, UnresolvedSDKCall{SDKCall: call, Reason: reason})
			goSDKPackage, _, _ := strings.Cut(call, ".")
			if stats.UnresolvedByPackage[goSDKPackage] == nil {
				stats.UnresolvedByPackage[goSDKPackage] = map[UnresolvedReason]int{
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

const (
	// No service reference lists any operation for the call's SDK client:
	// either the service is missing, or its data has no Operations.
	reasonServiceHasNoOperations UnresolvedReason = "service-has-no-operations"
	// The service lists operations, but not this one.
	reasonOperationNotFound UnresolvedReason = "operation-not-found"
	// The operation is listed, but requires no IAM actions.
	reasonNoIAMActions UnresolvedReason = "no-iam-actions"
)

// operationKey identifies an operation by its normalized Boto3 client name and
// operation name, e.g. {"elbv2", "CreateLoadBalancer"}.
type operationKey struct {
	client    string
	operation string
}

// OperationIndex looks up the IAM permissions required by an SDK call in
// constant time.
type OperationIndex struct {
	// permissions holds each operation's IAM actions, sorted and deduplicated,
	// in policy form, e.g. "s3:GetObject". An operation that requires none
	// maps to an empty slice.
	permissions map[operationKey][]string
	// clients holds every client with at least one operation.
	clients map[string]struct{}
}

// NewOperationIndex indexes the operations of every service in refs by the
// Boto3 client names that implement them.
func NewOperationIndex(refs ServiceRefs) *OperationIndex {
	idx := &OperationIndex{
		permissions: make(map[operationKey][]string),
		clients:     make(map[string]struct{}),
	}

	for _, ref := range refs {
		for _, op := range ref.Operations {
			for _, sdk := range op.SDK {
				// Service reference data only lists Boto3 clients today. Skip
				// any other SDK, whose client names may not follow Boto3's.
				if sdk.Package != "Boto3" {
					continue
				}
				key := operationKey{client: normalizeClient(sdk.Name), operation: op.Name}
				idx.clients[key.client] = struct{}{}
				idx.permissions[key] = append(idx.permissions[key], iamActions(op)...)
			}
		}
	}

	// Services are visited in map order, so sort to make the result stable if
	// more than one lists the same operation.
	for key, perms := range idx.permissions {
		slices.Sort(perms)
		idx.permissions[key] = slices.Compact(perms)
	}

	return idx
}

// Resolve returns the IAM permissions required by sdkCall, an SDK call such
// as "elasticloadbalancingv2.CreateLoadBalancer". If none can be found, it
// returns the reason instead. The returned slice must not be modified.
func (idx *OperationIndex) Resolve(sdkCall string) ([]string, UnresolvedReason) {
	goSDKPackage, operation, _ := strings.Cut(sdkCall, ".")
	key := operationKey{client: boto3Client(goSDKPackage), operation: operation}

	perms, ok := idx.permissions[key]
	switch {
	case ok && len(perms) > 0:
		return perms, ""
	case ok:
		return nil, reasonNoIAMActions
	}

	if _, ok := idx.clients[key.client]; ok {
		return nil, reasonOperationNotFound
	}
	return nil, reasonServiceHasNoOperations
}

func iamActions(op Operation) []string {
	actions := make([]string, 0, len(op.AuthorizedActions))
	for _, aa := range op.AuthorizedActions {
		actions = append(actions, aa.IAMAction())
	}
	return actions
}

// boto3ClientAliases maps AWS SDK for Go v2 package names, as used in
// FuncRef.SDKCalls, to the Boto3 client names used in service reference data.
// Most packages need no entry: they match their Boto3 client name once dashes
// are removed, e.g. "ssoadmin" and "sso-admin". The rest are listed here.
var boto3ClientAliases = map[string]string{
	"cloudwatchlogs":                  "logs",
	"cognitoidentityprovider":         "cognito-idp",
	"configservice":                   "config",
	"costandusagereportservice":       "cur",
	"costexplorer":                    "ce",
	"databasemigrationservice":        "dms",
	"directoryservice":                "ds",
	"directoryservicedata":            "ds-data",
	"elasticloadbalancing":            "elb",
	"elasticloadbalancingv2":          "elbv2",
	"elasticsearchservice":            "es",
	"eventbridge":                     "events",
	"lexmodelbuildingservice":         "lex-models",
	"lexmodelsv2":                     "lexv2-models",
	"serverlessapplicationrepository": "serverlessrepo",
	"sfn":                             "stepfunctions",
}

// boto3Client returns the normalized Boto3 client name for an AWS SDK for Go v2
// package name.
func boto3Client(goSDKPackage string) string {
	if alias, ok := boto3ClientAliases[goSDKPackage]; ok {
		return normalizeClient(alias)
	}
	return normalizeClient(goSDKPackage)
}

// normalizeClient removes the dashes from a Boto3 client name, e.g.
// "sso-admin" becomes "ssoadmin", so it compares equal to the Go package name.
func normalizeClient(name string) string {
	return strings.ReplaceAll(name, "-", "")
}

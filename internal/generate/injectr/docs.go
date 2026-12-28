// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package injectr

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"iter"
	"log/slog"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// InsertOptions selects the documentation to add IAM permissions to.
type InsertOptions struct {
	Root     string   // repository root
	Files    []string // documentation files, relative to Root
	Services []string // service packages, e.g. "s3"
	All      bool
	DryRun   bool // report changes without writing them
}

func (o InsertOptions) Enabled() bool {
	return o.All || len(o.Files) > 0 || len(o.Services) > 0
}

// doc is a documentation file and the IAM Permissions section it should
// contain.
type doc struct {
	path    string // relative to the repository root, e.g. "website/docs/r/s3_bucket.html.markdown"
	service string
	section string // empty if there are no permissions to list
}

type docResult string

const (
	docInserted      docResult = "inserted"
	docUpdated       docResult = "updated"
	docRemoved       docResult = "removed"
	docUnchanged     docResult = "unchanged"
	docNoPermissions docResult = "no permissions"
	docMissing       docResult = "no doc file"
)

// InsertIAMPermissions adds an IAM Permissions section, built from the
// permissions map m, to the documentation selected by opts. In a dry run, it
// writes a summary to out instead of changing documentation files.
func InsertIAMPermissions(m *PermissionsMap, opts InsertOptions, logger *slog.Logger, out io.Writer) error {
	docs, err := selectDocs(allDocs(m), opts)
	if err != nil {
		return err
	}

	counts := make(map[docResult]int)
	for _, d := range docs {
		result, err := updateDoc(filepath.Join(opts.Root, d.path), d.section, opts.DryRun)
		if err != nil {
			return err
		}
		counts[result]++
		if result == docInserted || result == docUpdated || result == docRemoved {
			logger.Debug("Documentation change", "result", result, "path", d.path)
		}
	}

	var summary []string
	for _, result := range slices.Sorted(maps.Keys(counts)) {
		summary = append(summary, fmt.Sprintf("%s: %d", result, counts[result]))
	}
	if len(summary) == 0 {
		summary = append(summary, "no documentation selected")
	}
	if opts.DryRun {
		if _, err := fmt.Fprintf(out, "Docs (dry run): %s\n", strings.Join(summary, ", ")); err != nil {
			return fmt.Errorf("writing dry-run summary: %w", err)
		}
	} else {
		logger.Debug("Docs: " + strings.Join(summary, ", "))
	}

	return nil
}

// allDocs returns the documentation of every type in map.
func allDocs(m *PermissionsMap) []doc {
	docs := make([]doc, 0, len(m.Resources)+len(m.DataSources))
	for i := range m.Resources {
		r := &m.Resources[i]
		docs = append(docs, resourceKind.newDoc(r.ResourceType, r.Service, resourcePermissions(r)))
	}
	for i := range m.DataSources {
		d := &m.DataSources[i]
		docs = append(docs, dataSourceKind.newDoc(d.DataSourceType, d.Service, dataSourcePermissions(d)))
	}
	return docs
}

// selectDocs returns the docs selected by opts, each at most once.
func selectDocs(docs []doc, opts InsertOptions) ([]doc, error) {
	if opts.All {
		return docs, nil
	}

	var selected []doc
	seen := make(map[string]bool)
	add := func(d doc) {
		if !seen[d.path] {
			seen[d.path] = true
			selected = append(selected, d)
		}
	}

	for _, file := range opts.Files {
		i := slices.IndexFunc(docs, func(d doc) bool { return d.path == filepath.ToSlash(filepath.Clean(file)) })
		if i < 0 {
			return nil, fmt.Errorf("%s: not the documentation of any resource or data source", file)
		}
		add(docs[i])
	}

	for _, service := range opts.Services {
		found := false
		for _, d := range docs {
			if d.service == service {
				add(d)
				found = true
			}
		}
		if !found {
			return nil, fmt.Errorf("%s: no resources or data sources in this service", service)
		}
	}

	return selected, nil
}

// updateDoc sets the IAM Permissions section of the file at path to section,
// writing the file only if it changes.
func updateDoc(path, section string, dryRun bool) (docResult, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return docMissing, nil
	}
	if err != nil {
		return "", err
	}

	old := string(b)
	hadSection := hasSection(old)
	if section == "" && !hadSection {
		return docNoPermissions, nil
	}

	updated := upsertSection(old, section)
	if updated == old {
		return docUnchanged, nil
	}

	if !dryRun {
		if err := os.WriteFile(path, []byte(updated), 0o644); err != nil { //nolint:mnd // file permissions
			return "", err
		}
	}

	switch {
	case section == "":
		return docRemoved, nil
	case hadSection:
		return docUpdated, nil
	default:
		return docInserted, nil
	}
}

// docKind is a kind of Terraform type whose documentation lists IAM
// permissions. To support another kind, e.g. list resources
// ("list-resources"), ephemeral resources ("ephemeral-resources"), or actions
// ("actions"):
//
//  1. Add it to PermissionsMap once MapSDKCalls reports it.
//  2. Define its docKind below.
//  3. Add a function returning its docPermissions, like resourcePermissions.
//  4. Add its docs in allDocs.
type docKind struct {
	dir   string // directory under website/docs
	intro string // first sentence of the IAM Permissions section
}

var (
	resourceKind = docKind{
		dir:   "r",
		intro: "The following permissions are required to manage this resource.",
	}
	dataSourceKind = docKind{
		dir:   "d",
		intro: "The following permissions are required to read this data source.",
	}
)

// newDoc returns the documentation of typeName, a type of kind k, with p as
// its IAM permissions.
func (k docKind) newDoc(typeName, service string, p docPermissions) doc {
	return doc{
		path:    k.docPath(typeName),
		service: service,
		section: renderSection(k.intro, p),
	}
}

// docPath returns the documentation path of typeName, e.g. for a resource,
// "aws_s3_bucket" is "website/docs/r/s3_bucket.html.markdown".
func (k docKind) docPath(typeName string) string {
	return path.Join("website/docs", k.dir, strings.TrimPrefix(typeName, "aws_")+".html.markdown")
}

// docPermissions are the IAM permissions listed in a type's documentation.
type docPermissions struct {
	Read  []string // needed to plan
	Write []string // needed to apply; includes Read. Nil for kinds that are only read, e.g. data sources.
}

func resourcePermissions(r *Resource) docPermissions {
	var tagsList, tagsUpdate *FuncRef
	if r.Tags != nil {
		tagsList, tagsUpdate = r.Tags.List, r.Tags.Update
	}

	read := []*FuncRef{r.Read, r.CustomizeDiff, r.ModifyPlan, r.Import, tagsList}
	write := append(slices.Clone(read), r.Create, r.Update, r.Delete, tagsUpdate)

	return docPermissions{Read: permissionsOf(read), Write: permissionsOf(write)}
}

func dataSourcePermissions(d *DataSource) docPermissions {
	refs := []*FuncRef{d.Read}
	if d.Tags != nil {
		refs = append(refs, d.Tags.List)
	}

	return docPermissions{Read: permissionsOf(refs)}
}

// permissionsOf returns the sorted, deduplicated IAM permissions of refs.
// Nil refs are skipped. A CustomizeDiff combinator's permissions already
// include those of the functions it combines.
func permissionsOf(refs []*FuncRef) []string {
	var perms []string
	for _, f := range refs {
		if f != nil {
			perms = append(perms, f.IAMPermissions...)
		}
	}

	slices.Sort(perms)
	return slices.Compact(perms)
}

const iamHeading = "## IAM Permissions"

// renderSection returns the IAM Permissions section for p, starting with
// intro, or "" if p has no permissions.
func renderSection(intro string, p docPermissions) string {
	if len(p.Read) == 0 && len(p.Write) == 0 {
		return ""
	}

	var b strings.Builder
	fmt.Fprintf(&b, "%s\n\n%s\n", iamHeading, intro)
	writeList(&b, "### Read (`plan`)", p.Read)
	writeList(&b, "### Write (`apply`)", p.Write)

	return b.String()
}

func writeList(b *strings.Builder, heading string, perms []string) {
	if len(perms) == 0 {
		return
	}

	fmt.Fprintf(b, "\n%s\n\n", heading)
	for _, perm := range perms {
		fmt.Fprintf(b, "- `%s`\n", perm)
	}
}

// upsertSection returns doc with its IAM Permissions section replaced by
// section, or with section appended if doc has none. An empty section removes
// the existing one. Any duplicate sections are removed.
func upsertSection(doc, section string) string {
	var out strings.Builder
	inSection, replaced := false, false

	for line, isHeading := range h2Lines(doc) {
		if isHeading {
			inSection = strings.TrimSpace(line) == iamHeading
			if inSection && !replaced && section != "" {
				out.WriteString(section + "\n")
				replaced = true
			}
		}
		if !inSection {
			out.WriteString(line)
		}
	}

	result := strings.TrimRight(out.String(), "\n")
	if section != "" && !replaced {
		result += "\n\n" + strings.TrimRight(section, "\n")
	}

	return result + "\n"
}

// hasSection reports whether doc has an IAM Permissions section.
func hasSection(doc string) bool {
	for line, isHeading := range h2Lines(doc) {
		if isHeading && strings.TrimSpace(line) == iamHeading {
			return true
		}
	}
	return false
}

// h2Lines yields each line of doc, with its newline, and whether it is a
// level-2 heading. Lines inside code blocks are never headings.
func h2Lines(doc string) iter.Seq2[string, bool] {
	return func(yield func(string, bool) bool) {
		inCodeBlock := false
		for line := range strings.Lines(doc) {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
				inCodeBlock = !inCodeBlock
			}
			if !yield(line, !inCodeBlock && strings.HasPrefix(line, "## ")) {
				return
			}
		}
	}
}

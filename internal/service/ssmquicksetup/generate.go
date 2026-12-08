// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

//go:generate go run ../../generate/servicepackage/main.go
//go:generate go run ../../generate/identitytests/main.go
//go:generate go run ../../generate/tags/main.go -ServiceTagsMap -UpdateTags -KVTValues
//go:generate go run ../../generate/tags/main.go -ServiceTagsSlice -ListTags -TagType TagEntry -KeyValueTagsFunc keyValueTagsSlice -TagsFunc tagsSlice -GetTagsInFunc getTagsInSlice -SetTagsOutFunc setTagsOutSlice -- tags_slice_gen.go
// ONLY generate directives and package declaration! Do not add anything else to this file.

package ssmquicksetup

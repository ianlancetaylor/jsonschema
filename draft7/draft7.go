// Copyright 2025 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:generate go run ../internal/cmd/keywordgen -p draft7 -o keywords.go corekeywords.json applicatorkeywords.json

// Package draft7 defines the keywords used by
// JSON schema version draft7.
package draft7

import (
	"github.com/ianlancetaylor/jsonschema/types"
)

const SchemaID = "http://json-schema.org/draft-07/schema"

var Vocabulary = &types.Vocabulary{
	Name:     "draft7",
	Schema:   SchemaID,
	Keywords: keywordMap,
	Cmp:      keywordCmp,
	Resolve:  resolveSchema,
}

func init() {
	types.RegisterVocabulary(Vocabulary, false)
}

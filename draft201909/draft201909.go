// Copyright 2025 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:generate go run ../internal/cmd/keywordgen -p draft201909 -o keywords.go corekeywords.json applicatorkeywords.json

// Package draft201909 defines the keywords used by
// JSON schema version 2020-109.
package draft201909

import (
	"github.com/ianlancetaylor/jsonschema/types"
)

const SchemaID = "https://json-schema.org/draft/2019-09/schema"

var Vocabulary = &types.Vocabulary{
	Name:     "draft2019-09",
	Schema:   SchemaID,
	Keywords: keywordMap,
	Cmp:      keywordCmp,
	Resolve:  resolveSchema,
}

func init() {
	types.RegisterVocabulary(Vocabulary, false)
}

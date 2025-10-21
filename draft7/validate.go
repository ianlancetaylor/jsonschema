// Copyright 2025 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package draft7

import (
	"fmt"

	"github.com/ianlancetaylor/jsonschema/internal/validator"
	"github.com/ianlancetaylor/jsonschema/types"
)

// resolvedRefKeyword is a special Keyword used to record what a
// $ref keyword refers to in a schema.
var resolvedRefKeyword = types.Keyword{
	Name:      "$$resolvedRef7",
	ArgType:   types.ArgTypeSchema,
	Validate:  validator.ValidateTrue,
	Generated: true,
}

// validateRef validates a $ref keyword.
func validateRef(arg types.PartString, instance any, state *types.ValidationState) error {
	for _, part := range state.Schema.Parts {
		if part.Keyword == &resolvedRefKeyword {
			return part.Value.(types.PartSchema).S.ValidateInPlaceSchema(instance, state)
		}
	}
	// This should never happen.
	return fmt.Errorf(`reference %q unresolved`, arg)
}

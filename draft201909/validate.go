// Copyright 2025 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package draft201909

import (
	"fmt"

	"github.com/ianlancetaylor/jsonschema/internal/validator"
	"github.com/ianlancetaylor/jsonschema/types"
)

// resolvedRefKeyword is a special Keyword used to record what a
// $ref keyword refers to in a schema.
var resolvedRefKeyword = types.Keyword{
	Name:      "$$resolvedRef2019",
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

// validationData is data specific to the draft used for validation.
// We record the current recursiveAnchor.
type validationData struct {
	recursiveAnchor *types.Schema
}

// validateRecursiveAnchor is called to validate a $recursiveAnchor keyword.
// We record the outermost anchor.
func validateRecursiveAnchor(arg types.PartBool, instance any, state *types.ValidationState) error {
	if !arg {
		// A $recursiveAnchor with an argument of false is ignored.
		return nil
	}
	if *state.VersionData == nil {
		*state.VersionData = &validationData{}
	}
	vd := (*state.VersionData).(*validationData)
	if vd.recursiveAnchor == nil {
		vd.recursiveAnchor = state.Schema
	}
	return nil
}

// validateRecursiveRef validates a $recursiveRef keyword.
func validateRecursiveRef(arg types.PartString, instance any, state *types.ValidationState) error {
	if arg != "#" {
		return fmt.Errorf(`"$recursiveRef" argument is %q; want "#"`, arg)
	}

	var s *types.Schema
	for _, part := range state.Schema.Parts {
		if part.Keyword == &resolvedRefKeyword {
			s = part.Value.(types.PartSchema).S
			break
		}
	}
	if s == nil {
		// This should never happen.
		return fmt.Errorf("recursive reference %q unresolved", arg)
	}

	// A $recursiveRef is only followed if the schema has a
	// $recursiveAnchor that is true.
	anchor := false
	for _, part := range s.Parts {
		if part.Keyword.Name == "$recursiveAnchor" {
			anchor = part.Value.(types.PartBool) == true
			break
		}
	}
	if !anchor {
		return validateRef(arg, instance, state)
	}

	if *state.VersionData == nil {
		return validateRef(arg, instance, state)
	}
	vd := (*state.VersionData).(*validationData)
	if vd.recursiveAnchor == nil {
		return validateRef(arg, instance, state)
	}

	return vd.recursiveAnchor.ValidateInPlaceSchema(instance, state)
}

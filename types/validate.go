// Copyright 2025 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package types

import (
	"errors"
	"net/url"

	"github.com/ianlancetaylor/jsonschema/internal/validerr"
	"github.com/ianlancetaylor/jsonschema/notes"
)

// Validate reports whether instance satisfies schema.
// If it does, this will return nil.
// If it does not, this will return an error with type either
// [*ValidationError] or [*ValidationErrors].
// A non-nil error with a different type indicates some error
// during validation processing.
//
// An instance may be an object read from JSON,
// with a Go type like map[string]any or []any.
// An instance may also be a Go struct or a pointer to a Go struct;
// in this case json tags on fields are used when matching field names.
func (s *Schema) Validate(instance any) error {
	return s.ValidateWithOpts(instance, nil)
}

// ValidateOpts describes validation options.
// These are uncommon so we use a separate method for them.
type ValidateOpts struct {
	// Whether to modify the instance being validated by setting defaults.
	// If this is true, then defaults are applied when:
	//   - a "properties" keyword is applied to a map or a struct
	//   - a "prefixItems" keyword is applied to a slice or array
	//   - a "items" keyword with an array argument (pre draft2020-12)
	//     is applied to a slice or array.
	// In these cases, if the subschema has a "default" keyword,
	// and the value in question is the zero value of its type
	// (or, in the case of a map, is missing), then the instance
	// is modified to be set to the default.
	// Defaults are ignored for required properties,
	// as the user must supply them.
	//
	// This operation may panic if the instance can't be modified.
	//
	// The modification is made before validation;
	// if the default value is not permitted by the rest of
	// the schema, validation may fail.
	ApplyDefaults bool

	// If this is true, then when a "properties" keyword is applied to a
	// map or struct, or an "items" keyword with a list of schemas is
	// applied to a slice or array, and if the schema uses a
	// "default" keyword, and if the corresponding

	// Whether to validate the format keyword.
	// In order for this to be effective, the package
	// jsonschema/format must be blank imported;
	// by default the format keyword always matches.
	ValidateFormat bool
}

// ValidateWithOpts is like Validate but supports options.
func (s *Schema) ValidateWithOpts(instance any, opts *ValidateOpts) error {
	var versionData any
	state := &ValidationState{
		Root:        s,
		VersionData: &versionData,
		Opts:        opts,
	}
	state.RootState = state
	return s.ValidateSubSchema(instance, state)
}

// ValidateInPlaceSchema reports whether instance satisfies schema,
// where schema is a subschema that is evaluated in the same context
// as the parent schema.
func (s *Schema) ValidateInPlaceSchema(instance any, state *ValidationState) error {
	subState, err := state.Child()
	if err != nil {
		return err
	}
	subState.Schema = s

	var topErr error
	for i, p := range s.Parts {
		if p.Keyword.Validate == nil {
			continue
		}
		subState.Index = i
		if err := p.Keyword.Validate(p.Value, instance, subState); err != nil {
			validerr.AddError(&topErr, err, "")
		}
	}

	state.Notes.AddNotes(subState.Notes)

	return topErr
}

// ValidateSubSchema reports whether instance satisfies schema,
// where schema is a sub-schema of some larger validation request.
// This is like Validate but also accepts the current validation state.
func (s *Schema) ValidateSubSchema(instance any, state *ValidationState) error {
	subState, err := state.Child()
	if err != nil {
		return err
	}
	subState.Schema = s

	var topErr error
	for i, p := range s.Parts {
		if p.Keyword.Validate == nil {
			continue
		}
		subState.Index = i
		if err := p.Keyword.Validate(p.Value, instance, subState); err != nil {
			validerr.AddError(&topErr, err, "")
		}
	}
	return topErr
}

// ValidationState is state we maintain while validating a schema.
// This does not apply to subschemas or parent schemas.
// This is exported for use by additional schema implementations.
// It is not expected to be used by code that just wants to validate a schema.
type ValidationState struct {
	// The root of the Schema being validatedd.
	Root *Schema
	// The ValidationState attached to the root Schema,
	// for global information.
	RootState *ValidationState
	// The Schema being validated.
	Schema *Schema
	// The index in schema.Parts of the keyword currently being validated.
	Index int
	// Current URI, from $id keyword.
	URI *url.URL
	// Notes created during validation.
	Notes notes.Notes
	// Depth of tree when validating. Used to avoid infinite recursion.
	Depth int
	// Validation options. Nil for the defaults.
	Opts *ValidateOpts
	// For use by version-specific code.
	VersionData *any
}

// Child returns a new ValidationState that is a child of vs.
// This can be used to validate a subschema without changing
// the notes stored in vs.
func (vs *ValidationState) Child() (*ValidationState, error) {
	if vs.Depth > 1000 {
		return nil, errors.New("recursion while validating schema too deep")
	}

	ret := &ValidationState{
		Root:        vs.Root,
		RootState:   vs.RootState,
		Schema:      vs.Schema,
		Index:       vs.Index,
		URI:         vs.URI,
		Depth:       vs.Depth + 1,
		Opts:        vs.Opts,
		VersionData: vs.VersionData,
	}
	return ret, nil
}

// ValidationError is returned by a validation function
// when an instance fails validation.
type ValidationError = validerr.ValidationError

// ValidationErrors is a collection of ValidationError values.
type ValidationErrors = validerr.ValidationErrors

// IsValidationError reports whether err is a validation error.
func IsValidationError(err error) bool {
	return validerr.IsValidationError(err)
}

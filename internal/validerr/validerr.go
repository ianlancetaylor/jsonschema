// Copyright 2025 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package validerr defines the errors return by a failure to validate.
package validerr

import (
	"errors"
	"fmt"
	"strings"
)

// Location holds the location of an error.
// This is built up as we return up the call stack.
type Location []string

// ValidationError is returned by a validation function
// when an instance fails validation.
type ValidationError struct {
	Msg string
	Loc *Location
}

// Error returns the error message that a user should see.
// This implements the error interface.
func (ve *ValidationError) Error() string {
	if ve.Loc == nil {
		return ve.Msg
	}
	return fmt.Sprintf("%s: %s", strings.Join(*ve.Loc, "/"), ve.Msg)
}

// ValidationErrors is a collection of ValidationError values.
type ValidationErrors struct {
	Errs []*ValidationError
}

// Error returns the error message that a user should see.
// This implements the error interface.
func (ves *ValidationErrors) Error() string {
	if len(ves.Errs) == 1 {
		return ves.Errs[0].Error()
	}
	errs := make([]error, len(ves.Errs))
	for i, ve := range ves.Errs {
		errs[i] = ve
	}
	return errors.Join(errs...).Error()
}

// IsValidationError reports whether err is a validation error.
func IsValidationError(err error) bool {
	// There is another version of this function in
	// internal/validator/errors.go.
	switch err.(type) {
	case *ValidationError, *ValidationErrors:
		return true
	}
	return false
}

// AddError adds an error, which may be a validation error,
// to another error.
func AddError(perr *error, err error, loc string) {
	if err == nil {
		return
	}

	if ve, ok := err.(*ValidationError); ok {
		var lc Location
		if ve.Loc != nil {
			lc = *ve.Loc
		}
		if loc != "" {
			lc = Location(append([]string{loc}, lc...))
		}
		AddValidationError(perr, ve.Msg, &lc)
		return
	}
	if ves, ok := err.(*ValidationErrors); ok {
		for _, ve := range ves.Errs {
			lc := *ve.Loc
			if loc != "" {
				lc = Location(append([]string{loc}, lc...))
			}
			AddValidationError(perr, ve.Msg, &lc)
		}
		return
	}

	// The new error is not a validation error.

	if _, ok := (*perr).(*ValidationError); ok {
		// Replace a validation error with a non-validation error.
		*perr = err
	} else if _, ok := (*perr).(*ValidationErrors); ok {
		*perr = err
	} else if unwrap, ok := (*perr).(interface{ Unwrap() []error }); ok && len(unwrap.Unwrap()) > 0 {
		*perr = errors.Join(append(unwrap.Unwrap(), err)...)
	} else {
		*perr = errors.Join(*perr, err)
	}
}

// AddValidationError adds a [ValidationError] to an existing error.
func AddValidationError(perr *error, msg string, loc *Location) {
	if *perr == nil {
		*perr = &ValidationError{Msg: msg, Loc: loc}
	} else if ve, ok := (*perr).(*ValidationError); ok {
		*perr = &ValidationErrors{
			Errs: []*ValidationError{
				ve,
				&ValidationError{Msg: msg, Loc: loc},
			},
		}
	} else if ves, ok := (*perr).(*ValidationErrors); ok {
		ves.Errs = append(ves.Errs, &ValidationError{Msg: msg, Loc: loc})
	} else {
		// Don't disturb an existing error that is not a
		// validation error.
	}
}

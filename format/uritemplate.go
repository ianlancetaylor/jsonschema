// Copyright 2025 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package format

import (
	"fmt"

	"github.com/ianlancetaylor/jsonschema/types"
	"github.com/jtacoma/uritemplates"
)

// uriTemplateFormat requires a valid URI template.
func uriTemplateFormat(instance any, state *types.ValidationState) error {
	s, ok := instance.(string)
	if !ok {
		return nil
	}

	if _, err := uritemplates.Parse(s); err != nil {
		return fmt.Errorf("%q is not a valid URI template: %v", s, err)
	}

	return nil
}

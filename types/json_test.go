// Copyright 2025 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package types_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/ianlancetaylor/jsonschema"
	"github.com/ianlancetaylor/jsonschema/draft202012"
)

var marshalTests = []*jsonschema.Schema{
	draft202012.NewBuilder().
		AddType("string").
		Build(),

	draft202012.NewBuilder().
		AddProperties(map[string]*jsonschema.Schema{
			"Field": draft202012.NewBuilder().
				AddType("string").
				AddMinLength(2).
				Build(),
		}).
		AddAdditionalProperties(draft202012.NewBuilder().BoolSchema(false)).
		Build(),
}

func TestSchemaMarshal(t *testing.T) {
	s := draft202012.NewBuilder().
		AddType("string").
		Build()
	d, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var s2 jsonschema.Schema
	if err := json.Unmarshal(d, &s2); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(s.Parts, s2.Parts) {
		t.Logf("marshaled schema: %q", d)
		t.Errorf("got %v want %v", s2.Parts, s.Parts)
	}
}

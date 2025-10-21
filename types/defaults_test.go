// Copyright 2025 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package types_test

import (
	"reflect"
	"testing"

	"github.com/ianlancetaylor/jsonschema"
	"github.com/ianlancetaylor/jsonschema/draft201909"
	"github.com/ianlancetaylor/jsonschema/draft202012"
	"github.com/ianlancetaylor/jsonschema/draft7"
	"github.com/ianlancetaylor/jsonschema/types"
)

func TestApplyDefaults(t *testing.T) {
	t.Run("draft7", func(t *testing.T) {
		s := draft7.NewBuilder().
			AddProperties(map[string]*jsonschema.Schema{
				"A": draft7.NewBuilder().AddDefault(1).Build(),
				"B": draft7.NewBuilder().AddDefault(2).Build(),
				"C": draft7.NewBuilder().AddDefault(3).Build(),
			}).
			AddRequired([]string{"C"}).
			Build()

		testApplyDefaultsProperties(t, s)

		s = draft7.NewBuilder().
			AddItems(types.PartSchemaOrSchemas{
				Schemas: []*jsonschema.Schema{
					draft7.NewBuilder().AddDefault(1).Build(),
					draft7.NewBuilder().AddDefault(2).Build(),
					draft7.NewBuilder().AddDefault(3).Build(),
				},
			}).
			Build()

		testApplyDefaultsItems(t, s)
	})

	t.Run("draft201909", func(t *testing.T) {
		s := draft201909.NewBuilder().
			AddProperties(map[string]*jsonschema.Schema{
				"A": draft7.NewBuilder().AddDefault(1).Build(),
				"B": draft7.NewBuilder().AddDefault(2).Build(),
				"C": draft7.NewBuilder().AddDefault(3).Build(),
			}).
			AddRequired([]string{"C"}).
			Build()

		testApplyDefaultsProperties(t, s)

		s = draft201909.NewBuilder().
			AddItems(types.PartSchemaOrSchemas{
				Schemas: []*jsonschema.Schema{
					draft7.NewBuilder().AddDefault(1).Build(),
					draft7.NewBuilder().AddDefault(2).Build(),
					draft7.NewBuilder().AddDefault(3).Build(),
				},
			}).
			Build()

		testApplyDefaultsItems(t, s)
	})

	t.Run("draft202012", func(t *testing.T) {
		s := draft202012.NewBuilder().
			AddProperties(map[string]*jsonschema.Schema{
				"A": draft7.NewBuilder().AddDefault(1).Build(),
				"B": draft7.NewBuilder().AddDefault(2).Build(),
				"C": draft7.NewBuilder().AddDefault(3).Build(),
			}).
			AddRequired([]string{"C"}).
			Build()

		testApplyDefaultsProperties(t, s)

		s = draft202012.NewBuilder().
			AddPrefixItems([]*jsonschema.Schema{
				draft7.NewBuilder().AddDefault(1).Build(),
				draft7.NewBuilder().AddDefault(2).Build(),
				draft7.NewBuilder().AddDefault(3).Build(),
			}).
			Build()

		testApplyDefaultsItems(t, s)
	})
}

// testApplyDefaultsProperties tests that defaults are applied from a schema
// that sets defaults for properties.
func testApplyDefaultsProperties(t *testing.T, s *jsonschema.Schema) {
	type S struct{ A, B, C int }
	type F struct{ A, B, C float64 }

	for i, tt := range []struct {
		instancep any // pointer to instance value
		want      any // desired result (not a pointer)
	}{
		{
			&map[string]any{"B": 0, "C": 0},
			map[string]any{
				"A": 1,
				"B": 0, // should not change; not missing
				"C": 0, // should not change; C is required
			},
		},
		{
			&S{B: 1},
			S{
				A: 1,
				B: 1,
				C: 0, // should not change; C is required
			},
		},
		{
			&F{B: 1},
			F{
				A: 1,
				B: 1,
				C: 0, // should not change; C is required
			},
		},
	} {
		opts := &jsonschema.ValidateOpts{
			ApplyDefaults: true,
		}
		if err := s.ValidateWithOpts(tt.instancep, opts); err != nil {
			t.Errorf("%d: %v", i, err)
			continue
		}
		got := reflect.ValueOf(tt.instancep).Elem().Interface()
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%d: got %#v want %#v", i, got, tt.want)
		}
	}
}

// testApplyDefaultsItems tests that defaults are applied from a schema
// that sets defaults for prefixItems or items with a slice.
func testApplyDefaultsItems(t *testing.T, s *jsonschema.Schema) {
	for i, tt := range []struct {
		instance any
		want     any
	}{
		{
			[]int{0, 1},
			[]int{1, 1},
		},
		{
			[]int{2, 3, 4},
			[]int{2, 3, 4},
		},
		{
			[]int{1, 1, 0},
			[]int{1, 1, 3},
		},
	} {
		opts := &jsonschema.ValidateOpts{
			ApplyDefaults: true,
		}
		if err := s.ValidateWithOpts(tt.instance, opts); err != nil {
			t.Errorf("%d: %v", i, err)
			continue
		}
		if !reflect.DeepEqual(tt.instance, tt.want) {
			t.Errorf("%d: got %v, want %v", i, tt.instance, tt.want)
		}
	}
}

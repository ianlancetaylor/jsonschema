// Copyright 2025 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package builder_test

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"math/big"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/ianlancetaylor/jsonschema"
	"github.com/ianlancetaylor/jsonschema/builder"
	"github.com/ianlancetaylor/jsonschema/draft201909"
	"github.com/ianlancetaylor/jsonschema/draft202012"
	"github.com/ianlancetaylor/jsonschema/draft7"
)

// custom is a type that we add to InferOpts.Types for testing purposes.
type custom int

// S1 is used in inferTests.
type S1 struct {
	B int `jsonschema:"bdesc"`
}

// E1 is used in inferTests.
type E1 struct {
	G float64 // promoted into S2
	B int     // hidden by S2.B
}

// S2 is used in inferTests.
type S2 struct {
	I int
	F func()
	C custom
	E1
	B bool
}

// inferTests is a list of test cases, mostly borrowed from
// github.com/google/jsonschema-go/jsonschema/infer_test.go.
var inferTests = []struct {
	typ  any
	want string
}{
	{
		"str",
		`{"type":"string"}`,
	},
	{
		int8(1),
		fmt.Sprintf(`{"maximum":%d,"minimum":%d,"type":"integer"}`, math.MaxInt8, math.MinInt8),
	},
	{
		uint8(1),
		fmt.Sprintf(`{"maximum":%d,"minimum":0,"type":"integer"}`, math.MaxUint8),
	},
	{
		int16(1),
		fmt.Sprintf(`{"maximum":%d,"minimum":%d,"type":"integer"}`, math.MaxInt16, math.MinInt16),
	},
	{
		uint16(1),
		fmt.Sprintf(`{"maximum":%d,"minimum":0,"type":"integer"}`, math.MaxUint16),
	},
	{
		int32(1),
		fmt.Sprintf(`{"maximum":%d,"minimum":%d,"type":"integer"}`, math.MaxInt32, math.MinInt32),
	},
	{
		uint32(1),
		fmt.Sprintf(`{"maximum":%d,"minimum":0,"type":"integer"}`, math.MaxUint32),
	},
	{
		int64(1),
		`{"type":"integer"}`,
	},
	{
		uint64(1),
		`{"minimum":0,"type":"integer"}`,
	},
	{
		int(1),
		`{"type":"integer"}`,
	},
	{
		uint(1),
		`{"minimum":0,"type":"integer"}`,
	},
	{
		uintptr(1),
		`{"minimum":0,"type":"integer"}`,
	},
	{
		float64(1.1),
		`{"type":"number"}`,
	},
	{
		true,
		`{"type":"boolean"}`,
	},
	{
		time.Time{},
		`{"type":"string"}`,
	},
	{
		slog.Level(0),
		`{"type":"string"}`,
	},
	{
		big.NewInt(0),
		`{"type":["null","string"]}`,
	},
	{
		custom(0),
		`{"type":"custom"}`,
	},
	{
		map[string]int{},
		`{"additionalProperties":{"type":"integer"},"type":"object"}`,
	},
	{
		map[string]int8{},
		fmt.Sprintf(`{"additionalProperties":{"maximum":%d,"minimum":%d,"type":"integer"},"type":"object"}`, math.MaxInt8, math.MinInt8),
	},
	{
		map[string]any{},
		`{"additionalProperties":{},"type":"object"}`,
	},
	{
		struct {
			F           int `json:"f" jsonschema:"fdesc"`
			G           []float64
			P           *bool  `jsonschema:"pdesc"`
			Skip        string `json:"-"`
			NoSkip      string `json:",omitempty"`
			unexported  float64
			unexported2 int `json:"No"`
		}{},
		`{"properties":{"G":{"items":{"type":"number"},"type":"array"},"NoSkip":{"type":"string"},"P":{"description":"pdesc","type":["null","boolean"]},"f":{"description":"fdesc","type":"integer"}},"additionalProperties":false,"required":["f","G","P"],"type":"object"}`,
	},
	{
		struct{ X, Y int }{},
		`{"properties":{"X":{"type":"integer"},"Y":{"type":"integer"}},"additionalProperties":false,"required":["X","Y"],"type":"object"}`,
	},
	{
		struct {
			A S1
			S1
		}{},
		`{"properties":{"A":{"properties":{"B":{"description":"bdesc","type":"integer"}},"additionalProperties":false,"required":["B"],"type":"object"},"B":{"description":"bdesc","type":"integer"}},"additionalProperties":false,"required":["A","B"],"type":"object"}`,
	},
	{
		S2{},
		`{"properties":{"B":{"type":"boolean"},"C":{"type":"custom"},"G":{"type":"integer"},"I":{"type":"integer"}},"additionalProperties":false,"required":["I","C","B"],"type":"object"}`,
	},
}

func TestInfer(t *testing.T) {
	t.Run("draft7", func(t *testing.T) {
		testInferDraft7(t)
	})
	t.Run("draft201909", func(t *testing.T) {
		testInferDraft201909(t)
	})
	t.Run("draft202012", func(t *testing.T) {
		testInferDraft202012(t)
	})
}

// testInferBuilder is an interface satisified by the draft-specific builders.
type testInferBuilder[Builder any] interface {
	AddType(args ...string) Builder
	AddProperties(map[string]*jsonschema.Schema) Builder
	NewSubBuilder() Builder
	Build() *jsonschema.Schema
}

// testInferOpts returns options for testing purposes.
func testInferOpts[Builder testInferBuilder[Builder]](newBuilder func() Builder) *builder.InferOpts {
	b := newBuilder()
	e1Schema := b.
		AddType("object").
		AddProperties(map[string]*jsonschema.Schema{
			"G": b.NewSubBuilder().AddType("integer").Build(),
			"B": b.NewSubBuilder().AddType("integer").Build(),
		}).
		Build()

	return &builder.InferOpts{
		IgnoreInvalidTypes: true,
		Types: map[reflect.Type]*jsonschema.Schema{
			reflect.TypeFor[custom](): newBuilder().AddType("custom").Build(),
			reflect.TypeFor[E1]():     e1Schema,
		},
	}
}

func testInferDraft7(t *testing.T) {
	opts := testInferOpts(draft7.NewBuilder)
	for _, test := range inferTests {
		b := draft7.NewBuilder()
		ttyp := reflect.TypeOf(test.typ)
		b, err := draft7.InferType(b, ttyp, opts)
		if err != nil {
			t.Errorf("%s: InterType failed: %v", ttyp, err)
			continue
		}

		s := b.Build()
		got := showSchema(t, s, draft7.SchemaID)
		if got != test.want {
			t.Errorf("%s: got %q want %q", ttyp, got, test.want)
		}
	}
}

func testInferDraft201909(t *testing.T) {
	opts := testInferOpts(draft201909.NewBuilder)
	for _, test := range inferTests {
		b := draft201909.NewBuilder()
		ttyp := reflect.TypeOf(test.typ)
		b, err := draft201909.InferType(b, ttyp, opts)
		if err != nil {
			t.Errorf("%s: InterType failed: %v", ttyp, err)
			continue
		}

		s := b.Build()
		got := showSchema(t, s, draft201909.SchemaID)
		if got != test.want {
			t.Errorf("%s: got %q want %q", ttyp, got, test.want)
		}
	}
}

func testInferDraft202012(t *testing.T) {
	opts := testInferOpts(draft202012.NewBuilder)
	for _, test := range inferTests {
		b := draft202012.NewBuilder()
		ttyp := reflect.TypeOf(test.typ)
		b, err := draft202012.InferType(b, ttyp, opts)
		if err != nil {
			t.Errorf("%s: InterType failed: %v", ttyp, err)
			continue
		}

		s := b.Build()
		got := showSchema(t, s, draft202012.SchemaID)
		if got != test.want {
			t.Errorf("%s: got %q want %q", ttyp, got, test.want)
		}
	}
}

// showSchema returns the JSON marshaling of a JSON schema.
func showSchema(t *testing.T, s *jsonschema.Schema, schemaID string) string {
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatalf("JSON marshaling of %s failed: %v", s, err)
	}

	str := string(b)

	// Remove the $schema keyword from the marshaling,
	// for convenience in matching.
	schemaKeyword := `"$schema":"` + schemaID + `",`
	str = strings.ReplaceAll(str, schemaKeyword, "")

	return str
}

func TestInferEmbeddedError(t *testing.T) {
	type E struct {
		G int
	}
	type S struct {
		E
	}

	for _, tt := range []struct {
		name     string
		override *jsonschema.Schema
	}{
		{
			"missing type",
			draft202012.NewBuilder().Build(),
		},
		{
			"wrong type",
			draft202012.NewBuilder().AddType("number").Build(),
		},
		{
			"extra field",
			draft202012.NewBuilder().AddType("object").AddTitle("t").Build(),
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			opts := &builder.InferOpts{
				Types: map[reflect.Type]*jsonschema.Schema{
					reflect.TypeFor[E](): tt.override,
				},
			}
			b := draft202012.NewBuilder()
			_, err := draft202012.Infer[S](b, opts)
			if err == nil {
				t.Error("got no error, expected error")
			}
		})
	}
}

func TestInferErrors(t *testing.T) {
	type s1 struct {
		Empty int `jsonschema:""`
	}
	type s2 struct {
		Bad int `jsonschema:"$foo=1,bar"`
	}
	for _, tt := range []struct {
		typ  any
		want string
	}{
		{map[int]int{}, "unsupported map key type"},
		{s1{}, "empty jsonschema tag"},
		{s2{}, "unrecognized"},
		{func() {}, "unsupported"},
	} {
		b := draft202012.NewBuilder()
		_, err := draft202012.InferType(b, reflect.TypeOf(tt.typ), nil)
		if err == nil {
			t.Errorf("%T: got nil, want error containing %q", tt.typ, tt.want)
		} else if !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%T: got %v, does not contain %q", tt.typ, err, tt.want)
		}
	}
}

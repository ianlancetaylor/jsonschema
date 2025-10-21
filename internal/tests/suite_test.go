// Copyright 2025 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:generate go run ../cmd/testgen

// Package tests runs tests from the JSON schema testsuite in
// https://github.com/json-schema-org/JSON-Schema-Test-Suite.
package tests

import (
	"encoding/json"
	"errors"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ianlancetaylor/jsonschema"
	_ "github.com/ianlancetaylor/jsonschema/draft201909"
	_ "github.com/ianlancetaylor/jsonschema/draft202012"
	_ "github.com/ianlancetaylor/jsonschema/draft7"
	_ "github.com/ianlancetaylor/jsonschema/format"
)

// TestSuite tests the non-output tests in the testsuite.
func TestSuite(t *testing.T) {
	oldLoader := jsonschema.SetLoader(testSuiteLoader)
	defer jsonschema.SetLoader(oldLoader)

	// Test the supported JSON schema drafts.
	for _, draft := range []string{
		"draft7",
		"draft2019-09",
		"draft2020-12",
	} {
		t.Run(draft, func(t *testing.T) {
			testSuiteDraft(t, draft)
		})
	}
}

// testSuiteDraft tests the non-output tests for a JSON schema draft.
func testSuiteDraft(t *testing.T, draft string) {
	if err := jsonschema.SetDefaultSchema(draft); err != nil {
		t.Fatal(err)
	}

	draftDir := filepath.Join("tests", draft)
	dirFS := os.DirFS(draftDir)
	err := fs.WalkDir(dirFS, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		base, found := strings.CutSuffix(path, ".json")
		if !found {
			return nil
		}
		t.Run(base, func(t *testing.T) {
			testSuiteOne(t, filepath.Join(draftDir, path))
		})
		return nil
	})
	if err != nil {
		t.Error(err)
	}
}

// testSuiteTest is the format of a test in the test-suite.
// The test suite tests are, naturally, JSON encoded.
// Each test file has an array of these types.
type testSuiteTest struct {
	Description string `json:"description"`
	Comment     string `json:"comment,omitempty"`
	// The JSON schema to test.
	Schema jsonschema.Schema `json:"schema"`
	// The list of tests to run with this schema.
	SchemaTests []schemaSuiteTest `json:"tests"`
	// Tests can also have a specification entry, which we ignore.
}

// schemaSuiteTest is a single test for a schema.
type schemaSuiteTest struct {
	Description string `json:"description"`
	Comment     string `json:"comment,omitempty"`
	// The data to validate.
	Data any `json:"data"`
	// Whether the data should validate.
	Valid bool `json:"valid"`
}

// scemaSuiteTestOutput describes the expected output of a test.
type schemaSuiteTestOutput struct {
}

// skipTests is a set of tests to skip.
var skipTests = map[string]bool{
	// We don't yet support contentEncoding and contentMediaType.
	"tests/draft7/optional/content.json": true,
	// Go doesn't support full ECMA 262 regexps.
	"tests/draft7/optional/ecmascript-regex.json":              true,
	"tests/draft2019-09/optional/ecmascript-regex.json":        true,
	"tests/draft2020-12/optional/ecmascript-regex.json":        true,
	"tests/draft2020-12/optional/format/ecmascript-regex.json": true,
	// We don't yet handle floating-point overflow.
	"tests/draft7/optional/float-overflow.json":       true,
	"tests/draft2019-09/optional/float-overflow.json": true,
	"tests/draft2020-12/optional/float-overflow.json": true,
	// We don't support non-standard schemas.
	"tests/draft2019-09/vocabulary.json":                true,
	"tests/draft2020-12/optional/format-assertion.json": true,
	"tests/draft2020-12/vocabulary.json":                true,
}

// testSuiteOne tests a single test from the testsuite.
func testSuiteOne(t *testing.T, path string) {
	if skipTests[path] {
		t.Skip("skipping")
	}

	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}

	var suiteTests []testSuiteTest
	err = json.NewDecoder(f).Decode(&suiteTests)
	if err != nil {
		t.Fatal(err)
	}

	var vopts *jsonschema.ValidateOpts
	if strings.Contains(path, "optional/format/") {
		vopts = &jsonschema.ValidateOpts{
			ValidateFormat: true,
		}
	}

	for _, suiteTest := range suiteTests {
		for _, schemaTest := range suiteTest.SchemaTests {
			err := suiteTest.Schema.ValidateWithOpts(schemaTest.Data, vopts)
			if err == nil {
				if !schemaTest.Valid {
					t.Errorf("%s: %s: test passed unexpectedly", suiteTest.Description, schemaTest.Description)
				}
			} else if jsonschema.IsValidationError(err) {
				if schemaTest.Valid {
					t.Errorf("%s: %s: test failed unexpectedly: %v", suiteTest.Description, schemaTest.Description, err)
				}
			} else {
				t.Errorf("%s: %s: validation failed unexpectedly: %v", suiteTest.Description, schemaTest.Description, err)
			}
		}
	}
}

// testSuiteLoader resolves remote references for the test suite.
// The test suite supplies several files that are served from
// https://localhost:1234.
func testSuiteLoader(schemaID string, uri *url.URL) (*jsonschema.Schema, error) {
	if uri.Host == "localhost:1234" {
		path := filepath.Join("remotes", filepath.FromSlash(uri.Path))
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}

		var v any
		if err := json.Unmarshal(data, &v); err != nil {
			return nil, err
		}

		s, err := jsonschema.SchemaFromJSON(schemaID, uri, v)
		if err != nil {
			return nil, err
		}
		return s, nil
	}

	return nil, errors.New("invalid reference to remote URL")
}

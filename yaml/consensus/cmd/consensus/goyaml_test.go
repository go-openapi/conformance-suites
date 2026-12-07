// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"reflect"
	"testing"
	"time"

	"github.com/go-openapi/conformance-suites/yaml/consensus/internal/consensus"
	"github.com/go-openapi/conformance-suites/yaml/consensus/internal/parsers/goopenapi"
)

// TestGoYAMLDriverAnswersAsOneRunPerDocument runs go-yaml through its own driver, goyaml-json -drive, and checks each
// answer against goyaml-json run once on the document.
func TestGoYAMLDriverAnswersAsOneRunPerDocument(t *testing.T) {
	if !goopenapi.Available() {
		t.Skip("goyaml-json is not installed: set GOYAML_JSON or put goyaml-json on PATH")
	}
	var s source
	for _, each := range allSources() {
		if each.id == "go-yaml" {
			s = each
		}
	}

	docs := []string{"a: 1\n", "", "a: [1", "{a: 1}\n--- 2\n", "? [a]\n: b\n", "a: *x\n", "a: 1\na: 2\n", "x: 1.5e400\n"}
	records := make([]record, len(docs))
	for i, d := range docs {
		records[i] = record{SHA: fmt.Sprintf("sha-%d", i), Src: []byte(d), Answers: make([]consensus.Answer, 1)}
	}
	c, err := openCache("", s.id, "test")
	if err != nil {
		t.Fatal(err)
	}
	if _, reason := runSource(s, 0, records, c, runOptions{
		timeout: 10 * time.Second,
		driver:  func(s source) ([]string, []string) { return s.program(), nil },
	}); reason != "" {
		t.Fatalf("dropped: %s", reason)
	}

	for i, src := range docs {
		cmd := exec.CommandContext(t.Context(), goopenapi.Command()) //nolint:gosec // the program GOYAML_JSON or PATH names
		cmd.Stdin = bytes.NewReader([]byte(src))
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("%q: %v", src, err)
		}
		var want consensus.Answer
		if err := json.Unmarshal(out, &want); err != nil {
			t.Fatalf("%q: %v", src, err)
		}
		want.Source, want.JSON = s.id, canonical(want.JSON)

		got := records[i].Answers[0]
		got.ElapsedMS = 0
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%q: got %+v, want %+v", src, got, want)
		}
	}
}

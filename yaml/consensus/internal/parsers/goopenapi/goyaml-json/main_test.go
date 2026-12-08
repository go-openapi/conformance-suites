// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// TestDriveAnswersEachRequestAsRead checks that drive answers each request in turn, with its sha and the answer read
// gives for its src.
func TestDriveAnswersEachRequestAsRead(t *testing.T) {
	docs := []string{"a: 1\n", "", "a: [1", "{a: 1}\n--- 2\n", "? [a]\n: b\n", "a: *x\n", "a: 1\na: 2\n", "x: 1.5e400\n"}

	var in bytes.Buffer
	for i, src := range docs {
		line, err := json.Marshal(request{SHA: fmt.Sprintf("sha-%d", i), Src: []byte(src)})
		if err != nil {
			t.Fatal(err)
		}
		in.Write(append(line, '\n'))
	}

	var out bytes.Buffer
	if err := drive(&in, &out); err != nil {
		t.Fatal(err)
	}

	sc := bufio.NewScanner(strings.NewReader(out.String()))
	i := 0
	for ; sc.Scan(); i++ {
		if i >= len(docs) {
			t.Fatalf("more responses than requests: %s", sc.Text())
		}
		var r response
		if err := json.Unmarshal(sc.Bytes(), &r); err != nil {
			t.Fatalf("response %d: %v", i, err)
		}
		if want := fmt.Sprintf("sha-%d", i); r.SHA != want {
			t.Errorf("response %d: sha %q, want %q", i, r.SHA, want)
		}
		got := r.Answer
		got.ElapsedMS = 0
		if want := read([]byte(docs[i])); !reflect.DeepEqual(got, want) {
			t.Errorf("%q: got %+v, want %+v", docs[i], got, want)
		}
	}
	if i != len(docs) {
		t.Errorf("%d responses for %d requests", i, len(docs))
	}
}

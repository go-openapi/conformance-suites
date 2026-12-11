// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package yamlv4 reads a document with go.yaml.in/yaml/v4, through its own API: [yaml.NewLoader] and [yaml.Dump]
// with the v4 defaults.
//
// v4 keeps the libyaml port of yaml.v3. Its loading options differ from the v3 preset only in the error format, so a
// difference with yaml.v3 in the corpus comes from a change to the scanner, the parser or the constructor.
package yamlv4

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	yaml "go.yaml.in/yaml/v4"

	"github.com/go-openapi/conformance-suites/yaml/consensus/internal/consensus"
)

// Version names the release compiled into the runner.
const Version = "go.yaml.in/yaml/v4 v4.0.0"

// Load reads src and returns what yaml.v4 makes of each document in it, as Go values: like yaml.v3, it keeps a
// mapping key's type.
func Load(src []byte) ([]any, error) {
	l, err := yaml.NewLoader(bytes.NewReader(src))
	if err != nil {
		return nil, fmt.Errorf("yaml.v4: %w", err)
	}

	var out []any

	for {
		var v any

		err := l.Load(&v)
		if errors.Is(err, io.EOF) {
			return out, nil
		}

		if err != nil {
			return nil, fmt.Errorf("yaml.v4: %w", err)
		}

		out = append(out, v)
	}
}

// LoadJSON is [Load] rendered as JSON, one string per document.
//
// It returns [ErrNotJSON] when yaml.v4 reads the document and JSON cannot write the value: a non-string mapping
// key, a cycle, a NaN.
func LoadJSON(src []byte) ([]string, error) {
	docs, err := Load(src)
	if err != nil {
		return nil, err
	}

	out := make([]string, 0, len(docs))

	for _, v := range docs {
		encoded, err := json.Marshal(v)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrNotJSON, err)
		}

		out = append(out, string(encoded))
	}

	return out, nil
}

// ErrNotJSON is the error [LoadJSON] returns when JSON cannot write a value yaml.v4 read.
var ErrNotJSON = errors.New("yaml.v4: read it, and JSON cannot write it")

// Stage returns the step of yaml.v4 that returned err, from the stage v4 records in a [yaml.LoadError]: the reader,
// the scanner and the parser map to [consensus.Parser], the composer to [consensus.Composer], and the resolver and
// the constructor to [consensus.Loader]. A [yaml.LoadErrors], which gathers type errors, maps to [consensus.Loader].
func Stage(err error) consensus.Stage {
	if _, ok := errors.AsType[*yaml.LoadErrors](err); ok {
		return consensus.Loader
	}

	var one *yaml.LoadError
	if !errors.As(err, &one) {
		return consensus.Parser
	}

	switch one.Stage {
	case yaml.ComposerStage:
		return consensus.Composer
	case yaml.ResolverStage, yaml.ConstructorStage:
		return consensus.Loader
	default:
		return consensus.Parser
	}
}

// RoundTrip writes each document [Load] read back as YAML with [yaml.Dump], reads that with [yaml.Load], and
// compares the two values with [consensus.SameValue]. It returns nil when src does not load.
func RoundTrip(src []byte) *consensus.RoundTrip {
	docs, err := Load(src)
	if err != nil {
		return nil
	}

	for i, v := range docs {
		if consensus.HasCycle(v) {
			return &consensus.RoundTrip{Result: consensus.Cyclic, Doc: i}
		}
		out, err := dump(v)
		if err != nil {
			return &consensus.RoundTrip{Result: consensus.Unwritable, Doc: i, Message: consensus.FirstLine(err.Error())}
		}
		var again any
		if err := yaml.Load(out, &again); err != nil {
			return &consensus.RoundTrip{
				Result: consensus.Unreadable, Doc: i, YAML: cut(out), Message: consensus.FirstLine(err.Error()),
			}
		}
		if !consensus.SameValue(v, again) {
			return &consensus.RoundTrip{Result: consensus.Different, Doc: i, YAML: cut(out), Again: render(again)}
		}
	}

	return &consensus.RoundTrip{Result: consensus.Same}
}

// dump is yaml.Dump with its panics turned into errors.
func dump(v any) (out []byte, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("yaml.v4: Dump panicked: %v", r)
		}
	}()

	return yaml.Dump(v)
}

func cut(out []byte) string {
	if len(out) > consensus.MaxRoundTripYAML {
		return string(out[:consensus.MaxRoundTripYAML]) + "\n..."
	}

	return string(out)
}

// render writes a value as JSON where it has a JSON form, and as Go syntax where it does not.
func render(v any) string {
	if encoded, err := json.Marshal(v); err == nil {
		return string(encoded)
	}

	return fmt.Sprintf("%#v", v)
}

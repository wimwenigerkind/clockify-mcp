package tools

import (
	"encoding/json"
	"testing"

	"github.com/google/jsonschema-go/jsonschema"
)

func TestFormat(t *testing.T) {
	tests := []struct {
		name string
		in   any
		want string
	}{
		{"nil", nil, "{\n  \"success\": true\n}"},
		{"empty raw", json.RawMessage(nil), "{\n  \"success\": true\n}"},
		{"raw", json.RawMessage(`[{"a":1}]`), "[\n  {\n    \"a\": 1\n  }\n]"},
		{"value", map[string]int{"a": 1}, "{\n  \"a\": 1\n}"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := format(tt.in)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("format = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestConstrain(t *testing.T) {
	type nested struct {
		Kind string `json:"kind" enum:"A,B"`
	}
	type input struct {
		Workspace
		Paging
		Roles []string `json:"roles,omitempty" enum:"X,Y"`
		Name  string   `json:"name" minLength:"2" maxLength:"30"`
		Items []nested `json:"items" minItems:"1"`
		Opt   *nested  `json:"opt,omitempty"`
	}
	s, err := jsonschema.For[input](nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := constrain(typeOf(input{}), s); err != nil {
		t.Fatal(err)
	}

	resolved, err := s.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	valid := map[string]any{"name": "ab", "roles": []any{"X"}, "page-size": 10, "items": []any{map[string]any{"kind": "A"}}}
	item := []any{map[string]any{"kind": "A"}}
	if err := resolved.Validate(valid); err != nil {
		t.Errorf("valid input rejected: %v", err)
	}

	invalid := map[string]map[string]any{
		"role":       {"name": "ab", "roles": []any{"Z"}, "items": item},
		"page size":  {"name": "ab", "page-size": 1001, "items": item},
		"page":       {"name": "ab", "page": 0, "items": item},
		"name":       {"name": "a", "items": item},
		"item kind":  {"name": "ab", "items": []any{map[string]any{"kind": "C"}}},
		"opt kind":   {"name": "ab", "items": item, "opt": map[string]any{"kind": "C"}},
		"no items":   {"name": "ab", "items": []any{}},
		"null items": {"name": "ab", "items": nil},
	}
	for name, in := range invalid {
		if err := resolved.Validate(in); err == nil {
			t.Errorf("%s: invalid input accepted", name)
		}
	}
}

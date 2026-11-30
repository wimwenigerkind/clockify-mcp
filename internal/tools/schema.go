package tools

import (
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/google/jsonschema-go/jsonschema"
)

func typeOf(v any) reflect.Type { return reflect.TypeOf(v) }

// constrain adds what jsonschema.For cannot infer from Go types, read from
// struct tags next to `json`:
//
//	enum:"A,B,C"            allowed values; on a slice they apply to the items
//	minimum:"1" maximum:"9" bounds of a number
//	minLength:"2" maxLength:"30"
//	minItems:"1"            length of an array
//
// A required field also loses the "null" that For allows for slices and
// pointers, so a required array cannot be sent as null.
// The input is validated against the schema before a handler runs.
func constrain(t reflect.Type, s *jsonschema.Schema) error {
	if s == nil {
		return nil
	}
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	switch t.Kind() {
	case reflect.Slice, reflect.Array:
		return constrain(t.Elem(), s.Items)
	case reflect.Struct:
	default:
		return nil
	}

	for _, f := range reflect.VisibleFields(t) {
		if f.Anonymous || !f.IsExported() {
			continue
		}
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "" {
			name = f.Name
		}
		if name == "-" {
			continue
		}
		prop := s.Properties[name]
		if prop == nil {
			continue
		}
		if slices.Contains(s.Required, name) {
			prop.Types = slices.DeleteFunc(prop.Types, func(t string) bool { return t == "null" })
			if len(prop.Types) == 1 {
				prop.Type, prop.Types = prop.Types[0], nil
			}
		}
		if err := apply(f.Tag, prop); err != nil {
			return fmt.Errorf("%s.%s: %w", t.Name(), f.Name, err)
		}
		if err := constrain(f.Type, prop); err != nil {
			return err
		}
	}
	return nil
}

func apply(tag reflect.StructTag, s *jsonschema.Schema) error {
	if v, ok := tag.Lookup("enum"); ok {
		target := s
		if s.Items != nil {
			target = s.Items
		}
		for _, e := range strings.Split(v, ",") {
			target.Enum = append(target.Enum, e)
		}
	}
	for key, dst := range map[string]**float64{"minimum": &s.Minimum, "maximum": &s.Maximum} {
		if v, ok := tag.Lookup(key); ok {
			n, err := strconv.ParseFloat(v, 64)
			if err != nil {
				return fmt.Errorf("%s: %w", key, err)
			}
			*dst = &n
		}
	}
	for key, dst := range map[string]**int{"minLength": &s.MinLength, "maxLength": &s.MaxLength, "minItems": &s.MinItems} {
		if v, ok := tag.Lookup(key); ok {
			n, err := strconv.Atoi(v)
			if err != nil {
				return fmt.Errorf("%s: %w", key, err)
			}
			*dst = &n
		}
	}
	return nil
}

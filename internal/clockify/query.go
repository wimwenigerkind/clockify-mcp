package clockify

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"
)

// Query turns the JSON form of v into query parameters: absent and null
// values are left out, arrays repeat the key. Keys in omit are path or body
// fields of the same input and are skipped.
func Query(v any, omit ...string) (url.Values, error) {
	fields, err := Fields(v, omit...)
	if err != nil {
		return nil, err
	}

	q := url.Values{}
	for k, val := range fields {
		items, ok := val.([]any)
		if !ok {
			items = []any{val}
		}
		for _, item := range items {
			if item == nil {
				continue
			}
			q.Add(k, fmt.Sprint(item))
		}
	}
	return q, nil
}

// Fields returns the top-level keys of the JSON form of v without those in
// omit.
func Fields(v any, omit ...string) (map[string]any, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	// Numbers stay as written instead of turning into float64 and 1e+06.
	dec.UseNumber()
	var fields map[string]any
	if err := dec.Decode(&fields); err != nil {
		return nil, fmt.Errorf("fields of %T: %w", v, err)
	}
	for _, k := range omit {
		delete(fields, k)
	}
	return fields, nil
}

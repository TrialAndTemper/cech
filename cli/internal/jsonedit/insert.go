package jsonedit

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"maps"
	"slices"
)

// InsertMembers adds names and values to object, a member of the root
// object. It creates object when absent and refuses to replace keys.
// Every byte of src stays in the resulting JSON, in its original order.
func InsertMembers(src []byte, object string, values map[string]any) ([]byte, error) {
	members, err := parse(src)
	if err != nil {
		return nil, err
	}
	if len(values) == 0 {
		return src, nil
	}
	eol := "\n"
	if bytes.Contains(src, []byte("\r\n")) {
		eol = "\r\n"
	}
	if outer, ok := find(members, object); ok {
		body := src[outer.valueStart:outer.valueEnd]
		nested, insertErr := insert(body, values, eol, "    ")
		if insertErr != nil {
			return nil, fmt.Errorf("%s: %w", object, insertErr)
		}
		return splice(src, outer.valueStart, outer.valueEnd, nested), nil
	}
	nested, err := insert([]byte("{"+eol+"  }"), values, eol, "    ")
	if err != nil {
		return nil, err
	}
	return insert(src, map[string]any{object: jsontext.Value(nested)}, eol, "  ")
}

func insert(src []byte, values map[string]any, eol, indent string) ([]byte, error) {
	members, err := parse(src)
	if err != nil {
		return nil, err
	}
	offset := bytes.IndexByte(src, '{') + 1
	lead, colon := []byte(eol+indent), []byte(": ")
	var addition []byte
	if len(members) > 0 {
		last := members[len(members)-1]
		offset, lead, colon = last.valueEnd, last.lead, last.colon
		addition = append(addition, ',')
	}
	for i, key := range slices.Sorted(maps.Keys(values)) {
		if _, exists := find(members, key); exists {
			return nil, fmt.Errorf("key %q already exists", key)
		}
		if i > 0 {
			addition = append(addition, ',')
		}
		name, err := encodeString(key)
		if err != nil {
			return nil, err
		}
		value, raw := values[key].(jsontext.Value)
		if !raw {
			value, err = json.Marshal(values[key])
			if err != nil {
				return nil, err
			}
		}
		addition = append(addition, lead...)
		addition = append(addition, name...)
		addition = append(addition, colon...)
		addition = append(addition, value...)
	}
	return splice(src, offset, offset, addition), nil
}

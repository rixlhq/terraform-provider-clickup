package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// recordPropOrders records original JSON key order for every "properties"
// object in the input spec, keyed by its normalized JSON path.
func recordPropOrders(raw []byte) map[string][]string {
	orders := make(map[string][]string)
	dec := json.NewDecoder(bytes.NewReader(raw))
	walkRecordOrder(dec, "", false, orders)
	return orders
}

func walkRecordOrder(dec *json.Decoder, path string, isProps bool, orders map[string][]string) {
	tok, err := dec.Token()
	if err != nil {
		return
	}
	delim, isDelim := tok.(json.Delim)
	if !isDelim {
		return
	}
	switch delim {
	case '{':
		var keys []string
		for dec.More() {
			kTok, err := dec.Token()
			if err != nil {
				return
			}
			key, ok := kTok.(string)
			if !ok {
				return
			}
			keys = append(keys, key)
			childPath := path + "/" + strings.ToLower(key)
			walkRecordOrder(dec, childPath, key == keyProperties, orders)
		}
		_, _ = dec.Token() // consume '}'
		if isProps && len(keys) > 0 {
			orders[path] = keys
		}
	case '[':
		for i := 0; dec.More(); i++ {
			walkRecordOrder(dec, fmt.Sprintf("%s/%d", path, i), false, orders)
		}
		_, _ = dec.Token() // consume ']'
	case '}', ']':
	}
}

func marshalSpecOrdered(spec map[string]any, propOrders map[string][]string) ([]byte, error) {
	var buf bytes.Buffer
	if err := writeOrderedValue(&buf, spec, "", 0, propOrders); err != nil {
		return nil, err
	}
	buf.WriteByte('\n')
	return buf.Bytes(), nil
}

func writeOrderedValue(buf *bytes.Buffer, v any, path string, depth int, propOrders map[string][]string) error {
	switch val := v.(type) {
	case map[string]any:
		return writeOrderedObject(buf, val, path, depth, propOrders)
	case []any:
		return writeOrderedArray(buf, val, path, depth, propOrders)
	default:
		data, err := json.Marshal(val)
		if err != nil {
			return fmt.Errorf("marshal value at %s: %w", path, err)
		}
		buf.Write(data)
		return nil
	}
}

func writeOrderedObject(buf *bytes.Buffer, m map[string]any, path string, depth int, propOrders map[string][]string) error {
	if len(m) == 0 {
		buf.WriteString("{}")
		return nil
	}
	keys := orderedKeys(m, propOrders[path])
	buf.WriteString("{\n")
	for i, k := range keys {
		buf.WriteString(strings.Repeat("  ", depth+1))
		kb, err := json.Marshal(k)
		if err != nil {
			return fmt.Errorf("marshal key %q: %w", k, err)
		}
		buf.Write(kb)
		buf.WriteString(": ")
		childPath := path + "/" + strings.ToLower(k)
		if err := writeOrderedValue(buf, m[k], childPath, depth+1, propOrders); err != nil {
			return err
		}
		if i < len(keys)-1 {
			buf.WriteByte(',')
		}
		buf.WriteByte('\n')
	}
	buf.WriteString(strings.Repeat("  ", depth))
	buf.WriteByte('}')
	return nil
}

func writeOrderedArray(buf *bytes.Buffer, s []any, path string, depth int, propOrders map[string][]string) error {
	if len(s) == 0 {
		buf.WriteString("[]")
		return nil
	}
	buf.WriteString("[\n")
	for i, elem := range s {
		buf.WriteString(strings.Repeat("  ", depth+1))
		if err := writeOrderedValue(buf, elem, fmt.Sprintf("%s/%d", path, i), depth+1, propOrders); err != nil {
			return err
		}
		if i < len(s)-1 {
			buf.WriteByte(',')
		}
		buf.WriteByte('\n')
	}
	buf.WriteString(strings.Repeat("  ", depth))
	buf.WriteByte(']')
	return nil
}

func orderedKeys(m map[string]any, preferred []string) []string {
	keys := make([]string, 0, len(m))
	seen := make(map[string]struct{}, len(m))
	for _, k := range preferred {
		if _, ok := m[k]; ok {
			keys = append(keys, k)
			seen[k] = struct{}{}
		}
	}
	for _, k := range slices.Sorted(maps.Keys(m)) {
		if _, ok := seen[k]; !ok {
			keys = append(keys, k)
		}
	}
	return keys
}

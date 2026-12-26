package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
)

type orderedSchema struct {
	keys       []string
	properties map[string]any
}

type specDoc struct {
	paths map[string]map[string]opDoc
}

type opDoc struct {
	requestBody  orderedSchema
	readResponse map[string]any
}

func decodeSpecOrdered(raw []byte) (specDoc, error) {
	var top struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(raw, &top); err != nil {
		return specDoc{}, fmt.Errorf("unmarshal spec paths: %w", err)
	}
	doc := specDoc{paths: make(map[string]map[string]opDoc, len(top.Paths))}
	for path, item := range top.Paths {
		ops := make(map[string]opDoc, len(item))
		for method, rawOp := range item {
			if len(rawOp) == 0 || rawOp[0] != '{' {
				continue
			}
			ops[method] = decodeOpDoc(rawOp)
		}
		doc.paths[path] = ops
	}
	return doc, nil
}

func decodeOpDoc(rawOp json.RawMessage) opDoc {
	var parsed struct {
		RequestBody struct {
			Content struct {
				AppJSON struct {
					Schema json.RawMessage `json:"schema"`
				} `json:"application/json"`
			} `json:"content"`
		} `json:"requestBody"`
		Responses json.RawMessage `json:"responses"`
	}
	_ = json.Unmarshal(rawOp, &parsed)
	return opDoc{
		requestBody:  decodeOrderedSchema(parsed.RequestBody.Content.AppJSON.Schema),
		readResponse: decodeReadResponseProps(parsed.Responses),
	}
}

func decodeOrderedSchema(raw json.RawMessage) orderedSchema {
	if len(raw) == 0 {
		return orderedSchema{}
	}
	var wrap struct {
		Properties json.RawMessage `json:"properties"`
	}
	if err := json.Unmarshal(raw, &wrap); err != nil || len(wrap.Properties) == 0 {
		return orderedSchema{}
	}
	keys := orderedObjectKeys(wrap.Properties)
	var props map[string]any
	_ = json.Unmarshal(wrap.Properties, &props)
	return orderedSchema{keys: keys, properties: props}
}

func orderedObjectKeys(raw json.RawMessage) []string {
	dec := json.NewDecoder(bytes.NewReader(raw))
	tok, err := dec.Token()
	if err != nil || tok != json.Delim('{') {
		return nil
	}
	var keys []string
	for dec.More() {
		kTok, err := dec.Token()
		if err != nil {
			break
		}
		if key, ok := kTok.(string); ok {
			keys = append(keys, key)
		}
		var skip json.RawMessage
		if err := dec.Decode(&skip); err != nil {
			break
		}
	}
	return keys
}

func decodeReadResponseProps(raw json.RawMessage) map[string]any {
	if len(raw) == 0 {
		return nil
	}
	var resps map[string]any
	if err := json.Unmarshal(raw, &resps); err != nil {
		return nil
	}
	content := nestedMap(resps, "200", "content", "application/json")
	if len(content) == 0 {
		for _, code := range slices.Sorted(maps.Keys(resps)) {
			if c := nestedMap(resps, code, "content", "application/json"); len(c) > 0 {
				content = c
				break
			}
		}
	}
	schema, _ := content["schema"].(map[string]any)
	for schema != nil && schema["type"] == typeArray {
		schema, _ = schema["items"].(map[string]any)
	}
	props, _ := schema["properties"].(map[string]any)
	return props
}

func nestedMap(root map[string]any, keys ...string) map[string]any {
	curr := root
	for _, k := range keys {
		next, ok := curr[k].(map[string]any)
		if !ok {
			return nil
		}
		curr = next
	}
	return curr
}

func (s specDoc) findOp(path, method string) opDoc {
	return s.paths[path][method]
}

package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

func isAddRemObject(schema map[string]any) bool {
	if schema["type"] != typeObject {
		return false
	}
	props, _ := schema["properties"].(map[string]any)
	_, hasAdd := props["add"]
	_, hasRem := props["rem"]
	return hasAdd && hasRem
}

func isCustomFieldsValueObject(schema map[string]any) bool {
	if schema["type"] != typeArray {
		return false
	}
	item, ok := schema["items"].(map[string]any)
	if !ok {
		return false
	}
	props, _ := item["properties"].(map[string]any)
	_, hasValue := props["value"]
	return hasValue
}

func isArrayOfType(schema map[string]any, itemType string) bool {
	if schema["type"] != typeArray {
		return false
	}
	items, ok := schema["items"].(map[string]any)
	return ok && items["type"] == itemType
}

func buildCreateTransforms(createOp, updateOp opDoc) map[string]string {
	fields := make(map[string]string)
	for key, rawCreate := range createOp.requestBody.properties {
		createProp, _ := rawCreate.(map[string]any)
		if key == fieldCustom && isCustomFieldsValueObject(createProp) {
			fields[key] = "parseCustomFieldValues"
		}
		updProp, ok := updateOp.requestBody.properties[key].(map[string]any)
		if !ok {
			continue
		}
		createType, _ := createProp["type"].(string)
		updateType, _ := updProp["type"].(string)
		if createType == typeArray && isAddRemObject(updProp) {
			fields[key] = "extractAddList"
		} else if (createType == "integer" || createType == "number") && updateType == typeString {
			fields[key] = "stringToInt"
		}
	}
	return fields
}

func buildUpdateTransforms(updateOp opDoc) map[string]string {
	fields := make(map[string]string)
	for key, rawUpd := range updateOp.requestBody.properties {
		updProp, _ := rawUpd.(map[string]any)
		if key == fieldCustom && isCustomFieldsValueObject(updProp) {
			fields[key] = "parseCustomFieldValues"
		}
	}
	return fields
}

func buildReadTransforms(createOp, updateOp, readOp opDoc) map[string]string {
	createProps := createOp.requestBody.properties
	updateProps := updateOp.requestBody.properties
	readProps := readOp.readResponse
	fields := make(map[string]string)

	for key, rawUpd := range updateProps {
		updProp, _ := rawUpd.(map[string]any)
		if !isAddRemObject(updProp) {
			continue
		}
		if readProp, ok := readProps[key].(map[string]any); ok && readProp["type"] == typeArray {
			fields[key] = "listToAddRemObject"
		}
	}
	if cf, ok := readProps[fieldCustom].(map[string]any); ok && isCustomFieldsValueObject(cf) {
		fields[fieldCustom] = "stringifyCustomFieldValues"
	}

	addScalarObjectTransforms(fields, createProps, updateProps, readProps)
	for key, rawCreate := range createProps {
		if _, exists := fields[key]; exists {
			continue
		}
		createProp, _ := rawCreate.(map[string]any)
		readProp, _ := readProps[key].(map[string]any)
		if isArrayOfType(createProp, typeString) && isArrayOfType(readProp, typeObject) {
			fields[key] = "tagObjectsToStrings"
		}
	}
	return fields
}

func addScalarObjectTransforms(fields map[string]string, createProps, updateProps, readProps map[string]any) {
	keys := make(map[string]struct{}, len(createProps)+len(updateProps))
	for k := range maps.Keys(createProps) {
		keys[k] = struct{}{}
	}
	for k := range maps.Keys(updateProps) {
		keys[k] = struct{}{}
	}
	for key := range keys {
		if _, exists := fields[key]; exists {
			continue
		}
		readProp, ok := readProps[key].(map[string]any)
		if !ok || readProp["type"] != typeObject {
			continue
		}
		updType := propType(updateProps, key)
		createType := propType(createProps, key)
		switch {
		case updType == typeString || createType == typeString:
			fields[key] = "objectFieldToString"
		case updType == "integer" || updType == "number" || createType == "integer" || createType == "number":
			fields[key] = "objectFieldToInt"
		}
	}
}

func propType(props map[string]any, key string) string {
	m, _ := props[key].(map[string]any)
	t, _ := m["type"].(string)
	return t
}

func writeResource(lines *[]string, rs resourceSpec) {
	pascal := snakeToPascal(rs.name)
	*lines = append(*lines,
		fmt.Sprintf("// new%sResource returns a resource instance for %s.", pascal, rs.name),
		fmt.Sprintf("func new%sResource() resource.Resource {", pascal),
		"\treturn &genericResource{",
		fmt.Sprintf("\t\tname:             %q,", rs.name),
		fmt.Sprintf("\t\tcreatePath:       %q,", rs.createPath),
		fmt.Sprintf("\t\treadPath:         %q,", rs.readPath),
		fmt.Sprintf("\t\tupdatePath:       %q,", rs.updatePath),
		fmt.Sprintf("\t\tdeletePath:       %q,", rs.deletePath),
		fmt.Sprintf("\t\tupdateMethod:     %q,", rs.updateMethod),
		fmt.Sprintf("\t\tcreateBodyFields: %s,", goStringSlice(rs.createBody)),
		fmt.Sprintf("\t\tupdateBodyFields: %s,", goStringSlice(rs.updateBody)),
	)
	if len(rs.createBodyTransforms) > 0 {
		*lines = append(*lines, "\t\tcreateBodyTransforms: "+goMapStringFunc(rs.createBodyTransforms)+",")
	}
	if len(rs.updateBodyTransforms) > 0 {
		*lines = append(*lines, "\t\tupdateBodyTransforms: "+goMapStringFunc(rs.updateBodyTransforms)+",")
	}
	if len(rs.readTransforms) > 0 {
		*lines = append(*lines, "\t\treadTransforms: "+goMapStringFunc(rs.readTransforms)+",")
	}
	if len(rs.preReadTransforms) > 0 {
		*lines = append(*lines, "\t\tpreReadTransforms: "+goMapStringFunc(rs.preReadTransforms)+",")
	}
	if len(rs.parentFromResponse) > 0 {
		*lines = append(*lines, "\t\tparentFromResponse: "+goMapString(rs.parentFromResponse)+",")
	}
	if rs.createResponseRoot != "" {
		*lines = append(*lines, fmt.Sprintf("\t\tcreateResponseRoot: %q,", rs.createResponseRoot))
	}
	if rs.readResponseRoot != "" {
		*lines = append(*lines, fmt.Sprintf("\t\treadResponseRoot: %q,", rs.readResponseRoot))
	}
	if len(rs.clearRules) > 0 {
		*lines = append(*lines, "\t\tclearRules: "+goClearRules(rs.clearRules)+",")
	}
	*lines = append(*lines,
		fmt.Sprintf("\t\tschemaFunc:       %s,", rs.schemaFunc),
		"\t}",
		"}",
		"",
	)
}

func goStringSlice(vals []string) string {
	quoted := make([]string, len(vals))
	for i, v := range vals {
		quoted[i] = `"` + v + `"`
	}
	return "[]string{" + strings.Join(quoted, ", ") + "}"
}

func goMapStringFunc(m map[string]string) string {
	var b strings.Builder
	b.WriteString("map[string]func(any) any{\n")
	for _, k := range slices.Sorted(maps.Keys(m)) {
		fmt.Fprintf(&b, "\t\t\t%q: %s,\n", k, m[k])
	}
	b.WriteString("\t\t}")
	return b.String()
}

func goMapString(m map[string]string) string {
	entries := make([]string, 0, len(m))
	for _, k := range slices.Sorted(maps.Keys(m)) {
		entries = append(entries, fmt.Sprintf("%q: %q", k, m[k]))
	}
	return "map[string]string{" + strings.Join(entries, ", ") + "}"
}

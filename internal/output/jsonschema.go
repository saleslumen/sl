package output

import (
	"encoding/json"
	"sort"
	"strings"
)

// JSONSchemaObjectPropertyNames returns sorted top-level property names from a JSON Schema object.
func JSONSchemaObjectPropertyNames(schema json.RawMessage) string {
	if len(schema) == 0 {
		return ""
	}
	var doc struct {
		Properties map[string]json.RawMessage `json:"properties"`
	}
	if err := json.Unmarshal(schema, &doc); err != nil || len(doc.Properties) == 0 {
		return ""
	}
	names := make([]string, 0, len(doc.Properties))
	for name := range doc.Properties {
		names = append(names, name)
	}
	sort.Strings(names)
	return strings.Join(names, ",")
}

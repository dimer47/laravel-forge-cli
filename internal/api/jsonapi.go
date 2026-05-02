package api

import (
	"encoding/json"
	"fmt"
	"strings"
)

// fullResponse represents a JSON:API response with data, included, and meta.
type fullResponse struct {
	Data     json.RawMessage   `json:"data"`
	Included []json.RawMessage `json:"included,omitempty"`
}

// ExtractData takes a raw JSON:API response and returns flattened data.
// Relationships are resolved using the top-level "included" array.
// For a collection: []map[string]interface{} (id + attributes flattened + resolved relationships)
// For a singleton: map[string]interface{} (id + attributes flattened + resolved relationships)
func ExtractData(raw []byte) (interface{}, error) {
	var resp fullResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		var fallback interface{}
		if err2 := json.Unmarshal(raw, &fallback); err2 != nil {
			return nil, fmt.Errorf("parsing response: %w", err)
		}
		return fallback, nil
	}

	if resp.Data == nil {
		var fallback interface{}
		if err := json.Unmarshal(raw, &fallback); err != nil {
			return nil, fmt.Errorf("parsing response: %w", err)
		}
		return fallback, nil
	}

	// Build included index: "type:id" -> flattened resource
	includedIndex := buildIncludedIndex(resp.Included)

	// Try array first
	var arr []map[string]interface{}
	if err := json.Unmarshal(resp.Data, &arr); err == nil {
		result := make([]map[string]interface{}, 0, len(arr))
		for _, item := range arr {
			flat := FlattenResource(item)
			resolveRelationships(item, flat, includedIndex)
			result = append(result, flat)
		}
		return result, nil
	}

	// Try single object
	var obj map[string]interface{}
	if err := json.Unmarshal(resp.Data, &obj); err == nil {
		flat := FlattenResource(obj)
		resolveRelationships(obj, flat, includedIndex)
		return flat, nil
	}

	// Fallback
	var fallback interface{}
	if err := json.Unmarshal(raw, &fallback); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}
	return fallback, nil
}

// ExtractDataArray extracts specifically an array of resources.
func ExtractDataArray(raw []byte) ([]map[string]interface{}, error) {
	data, err := ExtractData(raw)
	if err != nil {
		return nil, err
	}

	switch v := data.(type) {
	case []map[string]interface{}:
		return v, nil
	case map[string]interface{}:
		return []map[string]interface{}{v}, nil
	default:
		return nil, fmt.Errorf("expected array of resources, got %T", data)
	}
}

// ExtractDataSingle extracts specifically a single resource.
func ExtractDataSingle(raw []byte) (map[string]interface{}, error) {
	data, err := ExtractData(raw)
	if err != nil {
		return nil, err
	}

	switch v := data.(type) {
	case map[string]interface{}:
		return v, nil
	case []map[string]interface{}:
		if len(v) > 0 {
			return v[0], nil
		}
		return nil, fmt.Errorf("empty array")
	default:
		return nil, fmt.Errorf("expected single resource, got %T", data)
	}
}

// FlattenResource takes {id, type, attributes: {k:v,...}} and returns {id, k, v, ...}.
// JSON:API metadata fields (type, links, relationships) are stripped from the output.
func FlattenResource(resource map[string]interface{}) map[string]interface{} {
	flat := make(map[string]interface{})

	for k, v := range resource {
		switch k {
		case "attributes":
			if attrs, ok := v.(map[string]interface{}); ok {
				for ak, av := range attrs {
					flat[ak] = av
				}
			}
		case "type", "links", "relationships":
			// Skip JSON:API metadata (relationships are resolved separately)
		default:
			flat[k] = v
		}
	}

	return flat
}

// buildIncludedIndex creates a lookup map from the "included" array.
// Key: "type:id", Value: flattened resource attributes.
func buildIncludedIndex(included []json.RawMessage) map[string]map[string]interface{} {
	index := make(map[string]map[string]interface{})

	for _, raw := range included {
		var item map[string]interface{}
		if err := json.Unmarshal(raw, &item); err != nil {
			continue
		}
		typ, _ := item["type"].(string)
		id, _ := item["id"].(string)
		if typ != "" && id != "" {
			index[typ+":"+id] = FlattenResource(item)
		}
	}

	return index
}

// resolveRelationships looks at the "relationships" field of a resource and
// resolves them using the included index. For each relationship, it adds a
// field with the resolved names (e.g., "tags" -> "TAG1, TAG2").
func resolveRelationships(original map[string]interface{}, flat map[string]interface{}, index map[string]map[string]interface{}) {
	rels, ok := original["relationships"].(map[string]interface{})
	if !ok {
		return
	}

	for relName, relData := range rels {
		relObj, ok := relData.(map[string]interface{})
		if !ok {
			continue
		}

		dataField := relObj["data"]
		switch d := dataField.(type) {
		case []interface{}:
			// Has-many relationship: resolve to comma-separated names
			var names []string
			for _, ref := range d {
				refMap, ok := ref.(map[string]interface{})
				if !ok {
					continue
				}
				typ, _ := refMap["type"].(string)
				id, _ := refMap["id"].(string)
				key := typ + ":" + id
				if resolved, ok := index[key]; ok {
					if name, ok := resolved["name"].(string); ok {
						names = append(names, name)
					}
				}
			}
			flat[relName] = strings.Join(names, ", ")

		case map[string]interface{}:
			// Has-one relationship: resolve to name
			typ, _ := d["type"].(string)
			id, _ := d["id"].(string)
			key := typ + ":" + id
			if resolved, ok := index[key]; ok {
				if name, ok := resolved["name"].(string); ok {
					flat[relName] = name
				}
			}
		}
	}
}

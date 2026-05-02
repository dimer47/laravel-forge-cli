package api

import (
	"testing"
)

func TestExtractData_Collection(t *testing.T) {
	raw := []byte(`{
		"data": [
			{"id": "1", "type": "servers", "attributes": {"name": "web-1", "ip_address": "1.2.3.4"}},
			{"id": "2", "type": "servers", "attributes": {"name": "web-2", "ip_address": "5.6.7.8"}}
		]
	}`)

	data, err := ExtractData(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	arr, ok := data.([]map[string]interface{})
	if !ok {
		t.Fatalf("expected []map[string]interface{}, got %T", data)
	}

	if len(arr) != 2 {
		t.Fatalf("expected 2 items, got %d", len(arr))
	}

	if arr[0]["name"] != "web-1" {
		t.Errorf("expected name=web-1, got %v", arr[0]["name"])
	}
	if arr[0]["id"] != "1" {
		t.Errorf("expected id=1, got %v", arr[0]["id"])
	}
	if arr[0]["ip_address"] != "1.2.3.4" {
		t.Errorf("expected ip_address=1.2.3.4, got %v", arr[0]["ip_address"])
	}
	// attributes should be flattened (not present as nested)
	if _, hasAttrs := arr[0]["attributes"]; hasAttrs {
		t.Error("attributes key should not be present after flattening")
	}
}

func TestExtractData_Single(t *testing.T) {
	raw := []byte(`{
		"data": {"id": "42", "type": "sites", "attributes": {"domain": "example.com", "directory": "/home/forge/example.com"}}
	}`)

	data, err := ExtractData(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	m, ok := data.(map[string]interface{})
	if !ok {
		t.Fatalf("expected map[string]interface{}, got %T", data)
	}

	if m["id"] != "42" {
		t.Errorf("expected id=42, got %v", m["id"])
	}
	if m["domain"] != "example.com" {
		t.Errorf("expected domain=example.com, got %v", m["domain"])
	}
}

func TestExtractData_NonJsonAPI(t *testing.T) {
	raw := []byte(`{"message": "hello"}`)

	data, err := ExtractData(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	m, ok := data.(map[string]interface{})
	if !ok {
		t.Fatalf("expected map[string]interface{}, got %T", data)
	}

	if m["message"] != "hello" {
		t.Errorf("expected message=hello, got %v", m["message"])
	}
}

func TestExtractDataArray(t *testing.T) {
	raw := []byte(`{"data": [{"id": "1", "type": "x", "attributes": {"k": "v"}}]}`)

	arr, err := ExtractDataArray(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(arr) != 1 {
		t.Fatalf("expected 1 item, got %d", len(arr))
	}

	if arr[0]["k"] != "v" {
		t.Errorf("expected k=v, got %v", arr[0]["k"])
	}
}

func TestExtractDataSingle(t *testing.T) {
	raw := []byte(`{"data": {"id": "1", "type": "x", "attributes": {"k": "v"}}}`)

	m, err := ExtractDataSingle(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if m["k"] != "v" {
		t.Errorf("expected k=v, got %v", m["k"])
	}
}

func TestFlattenResource(t *testing.T) {
	resource := map[string]interface{}{
		"id":   "1",
		"type": "servers",
		"attributes": map[string]interface{}{
			"name":       "web-1",
			"ip_address": "1.2.3.4",
		},
	}

	flat := FlattenResource(resource)

	if flat["id"] != "1" {
		t.Errorf("expected id=1, got %v", flat["id"])
	}
	if _, hasType := flat["type"]; hasType {
		t.Error("type should be stripped from flattened resource")
	}
	if flat["name"] != "web-1" {
		t.Errorf("expected name=web-1, got %v", flat["name"])
	}
	if flat["ip_address"] != "1.2.3.4" {
		t.Errorf("expected ip_address=1.2.3.4, got %v", flat["ip_address"])
	}
	if _, hasAttrs := flat["attributes"]; hasAttrs {
		t.Error("attributes key should not be present after flattening")
	}
}

func TestExtractData_EmptyArray(t *testing.T) {
	raw := []byte(`{"data": []}`)

	data, err := ExtractData(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	arr, ok := data.([]map[string]interface{})
	if !ok {
		t.Fatalf("expected []map[string]interface{}, got %T", data)
	}

	if len(arr) != 0 {
		t.Errorf("expected 0 items, got %d", len(arr))
	}
}

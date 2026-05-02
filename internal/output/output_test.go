package output

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestPrintJSON(t *testing.T) {
	data := map[string]interface{}{"id": 1, "name": "test"}

	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err := PrintJSON(data)
	w.Close()
	os.Stdout = old

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var buf bytes.Buffer
	buf.ReadFrom(r)
	output := buf.String()

	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(output), &parsed); err != nil {
		t.Fatalf("output is not valid JSON: %v", err)
	}
	if parsed["name"] != "test" {
		t.Errorf("expected name=test, got %v", parsed["name"])
	}
}

func TestPrint_JSON(t *testing.T) {
	data := []map[string]interface{}{
		{"id": "1", "name": "web-1"},
	}

	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err := Print("json", data, nil)
	w.Close()
	os.Stdout = old

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var buf bytes.Buffer
	buf.ReadFrom(r)
	if !strings.Contains(buf.String(), "web-1") {
		t.Errorf("expected output to contain web-1, got: %s", buf.String())
	}
}

func TestPrint_YAML(t *testing.T) {
	data := map[string]interface{}{"id": "1", "name": "web-1"}

	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err := Print("yaml", data, nil)
	w.Close()
	os.Stdout = old

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var buf bytes.Buffer
	buf.ReadFrom(r)
	output := buf.String()
	if !strings.Contains(output, "name: web-1") {
		t.Errorf("expected YAML to contain 'name: web-1', got: %s", output)
	}
}

func TestPrint_CSV(t *testing.T) {
	data := []map[string]interface{}{
		{"id": "1", "name": "web-1"},
		{"id": "2", "name": "web-2"},
	}

	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err := Print("csv", data, []string{"id", "name"})
	w.Close()
	os.Stdout = old

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var buf bytes.Buffer
	buf.ReadFrom(r)
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")

	if len(lines) != 3 {
		t.Fatalf("expected 3 lines (header + 2 rows), got %d", len(lines))
	}
	if lines[0] != "id,name" {
		t.Errorf("expected header 'id,name', got %q", lines[0])
	}
	if lines[1] != "1,web-1" {
		t.Errorf("expected row '1,web-1', got %q", lines[1])
	}
}

func TestPrint_Table(t *testing.T) {
	data := []map[string]interface{}{
		{"id": "1", "name": "web-1"},
	}

	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err := Print("table", data, []string{"id", "name"})
	w.Close()
	os.Stdout = old

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var buf bytes.Buffer
	buf.ReadFrom(r)
	output := buf.String()

	if !strings.Contains(output, "ID") {
		t.Error("expected table header to contain 'ID'")
	}
	if !strings.Contains(output, "NAME") {
		t.Error("expected table header to contain 'NAME'")
	}
	if !strings.Contains(output, "web-1") {
		t.Error("expected table to contain 'web-1'")
	}
}

func TestPrint_UnsupportedFormat(t *testing.T) {
	err := Print("xml", nil, nil)
	if err == nil {
		t.Error("expected error for unsupported format")
	}
}

func TestFormatValue_Float(t *testing.T) {
	tests := []struct {
		input    interface{}
		expected string
	}{
		{float64(12345), "12345"},
		{float64(1187445), "1187445"},
		{float64(3.14), "3.14"},
		{nil, ""},
		{"hello", "hello"},
		{42, "42"},
	}

	for _, tt := range tests {
		result := formatValue(tt.input)
		if result != tt.expected {
			t.Errorf("formatValue(%v) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

func TestToRows_SliceOfMaps(t *testing.T) {
	data := []map[string]interface{}{{"a": 1}, {"a": 2}}
	rows, err := toRows(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rows) != 2 {
		t.Errorf("expected 2 rows, got %d", len(rows))
	}
}

func TestToRows_SingleMap(t *testing.T) {
	data := map[string]interface{}{"a": 1}
	rows, err := toRows(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rows) != 1 {
		t.Errorf("expected 1 row, got %d", len(rows))
	}
}

func TestToRows_SliceOfInterface(t *testing.T) {
	data := []interface{}{
		map[string]interface{}{"a": 1},
		map[string]interface{}{"a": 2},
	}
	rows, err := toRows(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rows) != 2 {
		t.Errorf("expected 2 rows, got %d", len(rows))
	}
}

func TestToRows_UnsupportedType(t *testing.T) {
	_, err := toRows("not a valid type")
	if err == nil {
		t.Error("expected error for unsupported type")
	}
}

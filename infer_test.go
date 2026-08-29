package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestInferObjectRequiredIntersection(t *testing.T) {
	records := []any{
		map[string]any{"id": json.Number("1"), "name": "a"},
		map[string]any{"id": json.Number("2"), "active": true},
	}
	got := inferRecords(records)
	props, ok := got["properties"].(map[string]any)
	if !ok || len(props) != 3 {
		t.Fatalf("properties = %#v", got["properties"])
	}
	req, ok := got["required"].([]string)
	if !ok || len(req) != 1 || req[0] != "id" {
		t.Fatalf("required = %#v", got["required"])
	}
}

func TestInferArrayItemsMerge(t *testing.T) {
	got := inferRecords([]any{[]any{json.Number("1"), json.Number("2")}})
	items, ok := got["items"].(schema)
	if !ok {
		t.Fatalf("items = %#v", got["items"])
	}
	if items["type"] != "integer" {
		t.Fatalf("items type = %#v", items["type"])
	}
}

func TestRunWritesSchemaFile(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "samples.jsonl")
	output := filepath.Join(dir, "schema.json")
	body := "{\"id\":1,\"tags\":[\"go\"]}\n{\"id\":2,\"tags\":[\"cli\"]}\n"
	if err := os.WriteFile(input, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout bytes.Buffer
	if err := run([]string{input, "--out", output}, &stdout); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got["type"] != "object" {
		t.Fatalf("type = %#v", got["type"])
	}
	props, ok := got["properties"].(map[string]any)
	if !ok {
		t.Fatalf("properties = %#v", got["properties"])
	}
	if _, ok := props["tags"]; !ok {
		t.Fatalf("missing tags: %#v", props)
	}
}

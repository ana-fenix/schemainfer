package main

import (
	"encoding/json"
	"testing"
)

func TestInferNullUnion(t *testing.T) {
	got := inferRecords([]any{"value", nil})
	parts, ok := got["anyOf"].([]schema)
	if !ok || len(parts) != 2 {
		t.Fatalf("anyOf = %#v", got["anyOf"])
	}
}

func TestInferMixedArrayItems(t *testing.T) {
	got := inferRecords([]any{[]any{json.Number("1"), "text"}})
	items, ok := got["items"].(schema)
	if !ok {
		t.Fatalf("items = %#v", got["items"])
	}
	if _, ok := items["anyOf"].([]schema); !ok {
		t.Fatalf("items anyOf = %#v", items["anyOf"])
	}
}

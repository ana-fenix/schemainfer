package main

import "testing"

func TestParseArgsNeedsInput(t *testing.T) {
	if _, _, err := parseArgs([]string{"--out", "schema.json"}); err == nil {
		t.Fatal("expected missing input error")
	}
}

func TestParseArgsRejectsUnknownFlag(t *testing.T) {
	if _, _, err := parseArgs([]string{"--wat"}); err == nil {
		t.Fatal("expected unknown flag error")
	}
}

func TestParseArgsReadsOutEquals(t *testing.T) {
	input, out, err := parseArgs([]string{"samples.jsonl", "--out=schema.json"})
	if err != nil {
		t.Fatal(err)
	}
	if input != "samples.jsonl" || out != "schema.json" {
		t.Fatalf("input=%q out=%q", input, out)
	}
}

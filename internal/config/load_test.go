package config

import "testing"

func TestParseJSONAndYAML(t *testing.T) {
	if _, err := Parse([]byte(`{"a":1}`), "json"); err != nil {
		t.Fatalf("json: %v", err)
	}
	if _, err := Parse([]byte("a: 1\n"), "yaml"); err != nil {
		t.Fatalf("yaml: %v", err)
	}
}

func TestDetectFormat(t *testing.T) {
	if got := DetectFormat([]byte(`{"a":1}`)); got != "json" {
		t.Fatalf("ожидался json, получено %q", got)
	}
	if got := DetectFormat([]byte("a: 1\n")); got != "yaml" {
		t.Fatalf("ожидался yaml, получено %q", got)
	}
}

package kir

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestDecodeRejectsOutdatedOrUnrecognizedCheckerRequirements(t *testing.T) {
	m := voidModule()
	m.KoichiroChecks = []string{"bounds"}
	encoded, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	if decoded, err := Decode(encoded); err != nil || len(decoded.KoichiroChecks) != 1 || decoded.KoichiroChecks[0] != "bounds" {
		t.Fatalf("checker requirement did not survive transport: %v", err)
	}
	m.Version = Version - 1
	legacy, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		data []byte
		want string
	}{
		{"previous version", legacy, "KIR requires version 2"},
		{"unrecognized checker metadata", bytes.Replace(encoded, []byte(`"koichiroChecks"`), []byte(`"checkerChecks"`), 1), "unknown field"},
		{"second document", append(bytes.Clone(encoded), []byte("\n{}")...), "expected a single JSON document"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := Decode(test.data); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("unexpected transport result: %v", err)
			}
		})
	}
}

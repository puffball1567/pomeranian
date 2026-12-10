package cppfrontendtest

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func checkDiscoveryHeadersKoichiro(t *testing.T) {
	t.Helper()
	d := t.TempDir()
	var units []string
	for i, name := range []string{"discovery_api.hpp", "discovery_c.h"} {
		b, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(d, fmt.Sprintf("header%d.cpp", i))
		if err = os.WriteFile(path, []byte(strings.ReplaceAll(string(b), "#pragma once\n", "")), 0600); err != nil {
			t.Fatal(err)
		}
		units = append(units, path)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	args := append([]string{"--format=json"}, units...)
	args = append(args, "--", "-std=c++20", "-Itestdata")
	b, err := exec.CommandContext(ctx, os.Getenv("KIR_KOICHIRO"), args...).Output()
	var report struct {
		Findings []json.RawMessage   `json:"findings"`
		Scope    []koichiroFileScope `json:"scope"`
		Coverage struct {
			UnsafeVouches []json.RawMessage `json:"unsafeVouches"`
		} `json:"coverage"`
	}
	if err != nil || json.Unmarshal(b, &report) != nil || report.Findings == nil || len(report.Findings) != 0 || len(report.Coverage.UnsafeVouches) != 0 {
		t.Fatalf("native declaration Koichiro gate: %v %s", err, b)
	}
	if _, err = verifyKoichiroFrontendScope(units, report.Scope); err != nil {
		t.Fatal(err)
	}
}

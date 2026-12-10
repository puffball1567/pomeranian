package kir

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func runExecutableSource(t *testing.T, backend Backend, code []byte) string {
	t.Helper()
	dir := t.TempDir()
	source := filepath.Join(dir, "program."+string(backend))
	binary := filepath.Join(dir, "program")
	if err := os.WriteFile(source, code, 0600); err != nil {
		t.Fatal(err)
	}
	compiler, args := "go", []string{"build", "-o", binary, source}
	if backend == BackendCPP {
		compiler, args = "c++", []string{"-std=c++20", "-Wall", "-Wextra", "-Werror", "-O2", source, "-o", binary}
		checkGeneratedCPPTestKoichiro(t, source)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if out, err := exec.CommandContext(ctx, compiler, args...).CombinedOutput(); err != nil {
		t.Fatalf("build: %v %s", err, out)
	}
	out, err := exec.CommandContext(ctx, binary).CombinedOutput()
	if err != nil {
		t.Fatalf("run: %v %s", err, out)
	}
	return string(out)
}

func TestExecutableEntryTypesAndIdentity(t *testing.T) {
	for _, tc := range []struct {
		typ   Type
		value string
	}{
		{TypeBool, "true"}, {TypeBool, "false"}, {TypeI8, "-128"}, {TypeI16, "-32768"},
		{TypeI32, "-2147483648"}, {TypeI64, "-9223372036854775808"},
		{TypeU8, "255"}, {TypeU16, "65535"}, {TypeU32, "4294967295"}, {TypeU64, "18446744073709551615"},
	} {
		t.Run(string(tc.typ)+"/"+tc.value, func(t *testing.T) {
			m := Module{Version: Version, Name: "executable", Entry: "main", Functions: []Function{
				{Name: "main", Symbol: "main", Result: tc.typ, ExportC: true, Body: []Statement{ownedReturn(ownedCall("helper", tc.typ))}},
				{Name: "init", Symbol: "helper", Result: tc.typ, Body: []Statement{ownedReturn(Expression{Op: "constant", Type: tc.typ, Value: tc.value})}},
			}}
			before, _, err := Encode(m)
			if err != nil {
				t.Fatal(err)
			}
			for _, backend := range []Backend{BackendGo, BackendCPP} {
				code, err := EmitExecutable(m, backend)
				if err != nil {
					t.Fatal(err)
				}
				if got := runExecutableSource(t, backend, code); got != tc.value+"\n" {
					t.Fatalf("%s got %q want %s", backend, got, tc.value)
				}
				after, _, err := Encode(m)
				if err != nil || !bytes.Equal(before, after) {
					t.Fatal("executable emission mutated input KIR")
				}
			}
		})
	}
}

func TestExecutableNestedPathsAndRejections(t *testing.T) {
	m := nestedArrayWriteModule()
	m.Functions = append(m.Functions, Function{Name: "index", Symbol: "index", Result: TypeU32, Body: []Statement{ownedReturn(effectConstant(1))}})
	m.Functions[0].Body[1].Indices[0] = ownedCall("index", TypeU32)
	before, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, backend := range []Backend{BackendGo, BackendCPP} {
		code, err := EmitExecutable(m, backend)
		if err != nil {
			t.Fatal(err)
		}
		if got := runExecutableSource(t, backend, code); got != "42\n" {
			t.Fatal(got)
		}
		after, _, err := Encode(m)
		if err != nil || !bytes.Equal(before, after) {
			t.Fatal("nested paths mutated")
		}
	}
	if code, err := EmitExecutable(m, "kir"); err == nil || len(code) != 0 {
		t.Fatal("unsupported executable target accepted")
	}
	if code, err := EmitExecutable(Module{}, BackendCPP); err == nil || len(code) != 0 {
		t.Fatal("invalid module accepted")
	}
	if _, err := EmitExecutable(foreignModule(), BackendGo); err == nil || !strings.Contains(err.Error(), "C ABI") {
		t.Fatal("foreign boundary bypassed")
	}
}

func TestExecutableNativeSafety(t *testing.T) {
	code, err := EmitExecutable(nestedArrayWriteModule(), BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	runForeignNativeMatrix(t, code, "", []byte("42\n"))
}

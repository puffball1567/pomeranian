package kir

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func scalarLibrary() Module {
	return Module{Version: Version, Name: "sample", Library: true,
		Exports: []Export{{Name: "answer", Symbol: "result"}},
		Functions: []Function{{Name: "main", Symbol: "result", Result: TypeI64,
			Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeI64, Value: "42"})}}}}
}

func TestLibraryValidation(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*Module)
		want string
	}{
		{"entry", func(m *Module) { m.Entry = "result" }, "must not declare"},
		{"empty", func(m *Module) { m.Exports = nil }, "at least one"},
		{"missing symbol", func(m *Module) { m.Exports[0].Symbol = "absent" }, "concrete local"},
		{"template", func(m *Module) { m.Functions[0].TypeParameters = []TypeParameter{{Name: "T", Constraint: "any"}} }, "concrete local"},
		{"C ABI", func(m *Module) { m.Functions[0].ExportC = true }, "C ABI exports"},
		{"nonlibrary", func(m *Module) { m.Library = false }, "require a library"},
		{"duplicate symbol", func(m *Module) { m.Exports = append(m.Exports, Export{Name: "other", Symbol: "result"}) }, "duplicate"},
		{"case collision", func(m *Module) {
			m.Functions = append(m.Functions, Function{Name: "other", Symbol: "other", Result: TypeVoid})
			m.Exports = append(m.Exports, Export{Name: "Answer", Symbol: "other"})
		}, "duplicate"},
		{"aggregate result", func(m *Module) {
			m.Functions[0].Result = ArrayType(1, FunctionType(nil, RecordType([]RecordField{{Name: "x", Type: TypeI64}})))
		}, "public scalar, string, array, callback, record or void"},
		{"private callback parameter", func(m *Module) {
			m.Functions[0].Parameters = []Value{{Name: "f", Type: FunctionType([]Type{RecordType([]RecordField{{Name: "x", Type: TypeI64}})}, TypeVoid)}}
		}, "public scalar, string, array, callback or record parameters"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := scalarLibrary()
			tc.edit(&m)
			if err := Validate(m); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("want %s, got %v", tc.want, err)
			}
			for _, backend := range []Backend{BackendGo, BackendCPP} {
				a, err := EmitLibrary(m, backend, "sample")
				if err == nil || len(a.Source)+len(a.Header) != 0 {
					t.Fatal("invalid library emitted partial output")
				}
			}
		})
	}
	for _, name := range []string{"", "_", "_private", "has__reserved", "with-dash", "hello;", "namespace", "co_await", "func", "écho"} {
		m := scalarLibrary()
		m.Exports[0].Name = name
		if err := Validate(m); err == nil {
			t.Fatalf("invalid public name %q accepted", name)
		}
	}
	for _, name := range []string{"", "main", "std", "kir_records", "_name", "class", "with space"} {
		if _, err := EmitLibrary(scalarLibrary(), BackendCPP, name); err == nil {
			t.Fatalf("invalid namespace %q accepted", name)
		}
	}
	if _, err := EmitExecutable(scalarLibrary(), BackendGo); err == nil {
		t.Fatal("library executable accepted")
	}
	if _, err := EmitLibrary(scalarLibrary(), "nim", "sample"); err == nil {
		t.Fatal("unknown library backend")
	}
	if _, err := ValidateEmptyEntry(); err == nil {
		t.Fatal("legacy missing entry accepted")
	}
}

func ValidateEmptyEntry() (Module, error) {
	m := scalarLibrary()
	m.Library = false
	m.Exports = nil
	return m, Validate(m)
}

func TestLibraryEmissionIdentity(t *testing.T) {
	m := scalarLibrary()
	before, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(before)
	if err != nil {
		t.Fatal(err)
	}
	after, _, err := Encode(decoded)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("library roundtrip changed")
	}
	for _, backend := range []Backend{BackendGo, BackendCPP} {
		a, err := EmitLibrary(m, backend, "sample")
		if err != nil {
			t.Fatal(err)
		}
		var ordinary []byte
		if backend == BackendGo {
			ordinary, err = EmitGo(m, "sample")
		} else {
			ordinary, err = EmitCPP(m)
		}
		if err != nil || !bytes.Equal(a.Source, ordinary) {
			t.Fatal("ordinary emitter lost public API")
		}
		after, _, err := Encode(m)
		if err != nil || !bytes.Equal(before, after) {
			t.Fatal("library emission mutated module")
		}
		if backend == BackendGo {
			if !bytes.Contains(a.Source, []byte("func Answer() int64")) || bytes.Contains(a.Source, []byte("func main(")) || len(a.Header) != 0 {
				t.Fatal("Go public boundary")
			}
		} else {
			librarySource := bytes.ReplaceAll(a.Source, []byte(`extern "C" void __builtin_trap();`), nil)
			if !bytes.Contains(a.Header, []byte("std::int64_t answer() noexcept;")) || bytes.Contains(a.Header, []byte("kir_library_callable_")) || bytes.Contains(librarySource, []byte(`extern "C"`)) {
				t.Fatal("C++ public boundary")
			}
		}
	}
	// Public-name metadata participates in the canonical digest.
	m.Exports[0].Name = "renamed"
	changed, _, err := Encode(m)
	if err != nil || bytes.Equal(before, changed) {
		t.Fatal("public identity absent from encoding")
	}
	var raw map[string]any
	if err := json.Unmarshal(before, &raw); err != nil {
		t.Fatal(err)
	}
	if raw["library"] != true {
		t.Fatal("library kind lost")
	}
}

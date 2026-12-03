package kir

import (
	"bytes"
	"strings"
	"testing"
)

func statusRecord(status, value Type) Type {
	return RecordType([]RecordField{{"value", value}, {"status", status}})
}

func TestForeignOutStatusContract(t *testing.T) {
	integers := []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64}
	for _, linkage := range []string{"c", "cpp"} {
		for _, status := range integers {
			for _, value := range integers {
				for _, mode := range []string{"out-value-status", "out-buffer-status"} {
					output := value
					if mode == "out-buffer-status" {
						output = ArrayType(3, value)
					}
					m := outResultModule(linkage, mode, statusRecord(status, output))
					data, summary, err := Encode(m)
					if err != nil {
						t.Fatal(err)
					}
					decoded, err := Decode(data)
					if err != nil {
						t.Fatal(err)
					}
					again, other, err := Encode(decoded)
					if err != nil || !bytes.Equal(data, again) || summary != other {
						t.Fatal("status contract lost")
					}
					cpp, err := EmitCPP(decoded)
					if err != nil {
						t.Fatal(err)
					}
					for _, part := range []string{"using kir_target_type = " + cppType(status) + " (*)(", cppType(output) + " kir_output{};", "const auto kir_status = kir_target(", cppType(m.Functions[1].Result) + "{kir_status, kir_output}"} {
						if !strings.Contains(string(cpp), part) {
							t.Fatalf("missing %s", part)
						}
					}
				}
			}
		}
	}
	for _, n := range []uint64{0, 4095} {
		m := outResultModule("c", "out-buffer-status", statusRecord(TypeI32, ArrayType(n, TypeU8)))
		cpp, err := EmitCPP(m)
		if err != nil {
			t.Fatal(err)
		}
		if n == 0 && !strings.Contains(string(cpp), "nullptr, kir_output.size()") {
			t.Fatal("empty status buffer not null")
		}
	}
	t.Log("256 integer status/output/linkage/mode combinations roundtrip and emit")
}

func TestForeignOutStatusRejections(t *testing.T) {
	for _, linkage := range []string{"c", "cpp"} {
		for name, edit := range map[string]func(*Function){
			"nonrecord":      func(f *Function) { f.Result = TypeI32 },
			"missing value":  func(f *Function) { f.Result = RecordType([]RecordField{{"status", TypeI32}}) },
			"renamed status": func(f *Function) { f.Result = RecordType([]RecordField{{"code", TypeI32}, {"value", TypeU8}}) },
			"extra field": func(f *Function) {
				f.Result = RecordType([]RecordField{{"status", TypeI32}, {"value", TypeU8}, {"extra", TypeU8}})
			},
			"boolean status":        func(f *Function) { f.Result = statusRecord(TypeBool, TypeU8) },
			"array status":          func(f *Function) { f.Result = statusRecord(ArrayType(2, TypeU8), TypeU8) },
			"boolean output":        func(f *Function) { f.Result = statusRecord(TypeI32, TypeBool) },
			"string output":         func(f *Function) { f.Result = statusRecord(TypeI32, TypeString) },
			"array in scalar mode":  func(f *Function) { f.Result = statusRecord(TypeI32, ArrayType(2, TypeU8)) },
			"scalar in buffer mode": func(f *Function) { f.ForeignCPP.ResultPassing = "out-buffer-status" },
			"capacity": func(f *Function) {
				f.ForeignCPP.ResultPassing = "out-buffer-status"
				f.Result = statusRecord(TypeI32, ArrayType(4096, TypeU8))
			},
			"escaping":            func(f *Function) { f.ForeignCPP.NoEscape = false },
			"lifetime":            func(f *Function) { f.ForeignCPP.ResultLifetime = "until-copy" },
			"throwing":            func(f *Function) { f.ForeignCPP.NoThrow = false },
			"implicit record ABI": func(f *Function) { f.ForeignCPP.ResultPassing = ""; f.ForeignCPP.NoEscape = false },
		} {
			if linkage == "cpp" && (name == "boolean status" || name == "boolean output") {
				continue
			}
			t.Run(linkage+"/"+name, func(t *testing.T) {
				m := outResultModule(linkage, "out-value-status", statusRecord(TypeI32, TypeU8))
				edit(&m.Functions[1])
				if _, err := EmitCPP(m); err == nil {
					t.Fatal("bad status contract accepted")
				}
			})
		}
	}
}

package kir

import (
	"bytes"
	"strings"
	"testing"
)

func reorderedModule(linkage string) Module {
	m := mixedOutputModule(linkage, "out-fields-status", TypeU8, 3)
	f := &m.Functions[1]
	f.Parameters = []Value{{Name: "input", Type: ArrayType(3, TypeU8)}, {Name: "bias", Type: TypeU8}}
	f.ForeignCPP.ParameterPassing = []string{"const-buffer", "value"}
	// Expanded: input pointer, input length, bias, output pointer, output length, scalar pointer.
	f.ForeignCPP.NativeArgumentOrder = []int{5, 1, 0, 2, 4, 3}
	return m
}

func TestForeignArgumentOrderContract(t *testing.T) {
	for _, linkage := range []string{"c", "cpp"} {
		m := reorderedModule(linkage)
		data, summary, err := Encode(m)
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		again, other, err := Encode(decoded)
		if err != nil || summary != other || !bytes.Equal(data, again) {
			t.Fatal("order lost")
		}
		cpp, err := EmitCPP(decoded)
		if err != nil {
			t.Fatal(err)
		}
		for _, part := range []string{"(*)(std::uint32_t*, std::size_t, const std::uint8_t*, std::uint8_t, std::size_t, std::uint8_t*)", "kir_target(&kir_output." + recordSlot(0) + ", p0.size(), p0.data(), p1, kir_output." + recordSlot(1) + ".size(), kir_output." + recordSlot(1) + ".data())"} {
			if !strings.Contains(string(cpp), part) {
				t.Fatalf("missing reordered call: %s", part)
			}
		}
	}
	// Exhaust all permutations, including moves that split pointer/count pairs.
	m := reorderedModule("cpp")
	types := []string{"const std::uint8_t*", "std::size_t", "std::uint8_t", "std::uint8_t*", "std::size_t", "std::uint32_t*"}
	args := []string{"p0.data()", "p0.size()", "p1", "kir_output." + recordSlot(1) + ".data()", "kir_output." + recordSlot(1) + ".size()", "&kir_output." + recordSlot(0)}
	var visit func([]int, []int)
	count := 0
	visit = func(prefix, rest []int) {
		if len(rest) == 0 {
			m.Functions[1].ForeignCPP.NativeArgumentOrder = prefix
			cpp, err := EmitCPP(m)
			if err != nil {
				t.Fatal(err)
			}
			var orderedTypes, orderedArgs []string
			for _, index := range prefix {
				orderedTypes = append(orderedTypes, types[index])
				orderedArgs = append(orderedArgs, args[index])
			}
			for _, expected := range []string{"(*)(" + strings.Join(orderedTypes, ", ") + ") noexcept", "kir_target(" + strings.Join(orderedArgs, ", ") + ")"} {
				if !strings.Contains(string(cpp), expected) {
					t.Fatalf("permutation %v: missing %s", prefix, expected)
				}
			}
			count++
			return
		}
		for i, v := range rest {
			next := append([]int{}, rest[:i]...)
			next = append(next, rest[i+1:]...)
			visit(append(append([]int{}, prefix...), v), next)
		}
	}
	visit(nil, []int{0, 1, 2, 3, 4, 5})
	if count != 720 {
		t.Fatal(count)
	}
	t.Log("720 six-argument permutations validated and emitted; C/C++ contracts roundtrip")
}

func TestForeignArgumentOrderArity(t *testing.T) {
	for _, mode := range []string{"out-value", "out-buffer", "out-value-status", "out-buffer-status", "out-fields", "out-fields-status"} {
		var result Type = TypeU8
		if strings.Contains(mode, "buffer") {
			result = ArrayType(2, TypeU8)
		}
		if strings.Contains(mode, "fields") {
			result = RecordType([]RecordField{{"data", ArrayType(2, TypeU8)}, {"count", TypeU32}})
		}
		if strings.HasSuffix(mode, "status") {
			result = statusRecord(TypeI32, result)
		}
		m := outResultModule("cpp", mode, result)
		f := &m.Functions[1]
		if strings.Contains(mode, "fields") {
			f.ForeignCPP.OutputFields = []string{"count", "data"}
			f.ForeignCPP.OutputPassing = []string{"reference", "buffer"}
		}
		f.Parameters = []Value{{Name: "text", Type: TypeString}, {Name: "data", Type: ArrayType(3, TypeU8)}}
		f.ForeignCPP.ParameterPassing = []string{"string-buffer", "const-buffer"}
		n := 5
		if strings.Contains(mode, "buffer") {
			n = 6
		}
		if strings.Contains(mode, "fields") {
			n = 7
		}
		for i := n - 1; i >= 0; i-- {
			f.ForeignCPP.NativeArgumentOrder = append(f.ForeignCPP.NativeArgumentOrder, i)
		}
		if _, err := EmitCPP(m); err != nil {
			t.Fatalf("%s: %v", mode, err)
		}
	}
	m := foreignModule()
	m.Functions[1].ForeignCPP.NativeArgumentOrder = []int{1, 0}
	if _, err := EmitCPP(m); err != nil {
		t.Fatal(err)
	}
}

func TestForeignArgumentOrderRejections(t *testing.T) {
	for _, linkage := range []string{"c", "cpp"} {
		for name, order := range map[string][]int{
			"short": {0, 1, 2, 3, 4}, "long": {0, 1, 2, 3, 4, 5, 6}, "duplicate": {0, 1, 2, 3, 4, 4}, "negative": {0, 1, 2, 3, 4, -1}, "range": {0, 1, 2, 3, 4, 6}, "source indexes": {1, 0},
		} {
			t.Run(linkage+"/"+name, func(t *testing.T) {
				m := reorderedModule(linkage)
				m.Functions[1].ForeignCPP.NativeArgumentOrder = order
				if _, err := EmitCPP(m); err == nil {
					t.Fatal("invalid order accepted")
				}
			})
		}
	}
	m := outResultModule("cpp", "out-value", TypeU8)
	m.Functions[1].Parameters = nil
	m.Functions[1].ForeignCPP.NativeArgumentOrder = []int{0}
	if _, err := EmitCPP(m); err != nil {
		t.Fatal(err)
	}
	m.Functions[1].ForeignCPP.NativeArgumentOrder = []int{1}
	if _, err := EmitCPP(m); err == nil {
		t.Fatal("output-only range accepted")
	}
	m = foreignModule()
	m.Functions[1].Parameters = nil
	m.Functions[1].ForeignCPP.NativeArgumentOrder = []int{0}
	if _, err := EmitCPP(m); err == nil {
		t.Fatal("argument injected into zero-argument call")
	}
}

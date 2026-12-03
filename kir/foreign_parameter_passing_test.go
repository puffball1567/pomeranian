package kir

import (
	"bytes"
	"testing"
)

func TestForeignParameterPassingValidation(t *testing.T) {
	for _, tc := range []struct {
		modes           []string
		noEscape, valid bool
	}{
		{nil, false, true}, {[]string{"value", "value"}, false, true},
		{[]string{"const-ref", "value"}, true, true}, {[]string{"const-ref", "const-ref"}, true, true},
		{[]string{"const-ref"}, true, false}, {[]string{"ref", "value"}, true, false},
		{[]string{"const-ref", "value"}, false, false}, {nil, true, false},
		{[]string{"value", "value"}, true, false}, {[]string{"", "value"}, false, false},
	} {
		m := foreignModule()
		f := m.Functions[0].ForeignCPP
		f.ParameterPassing = tc.modes
		f.NoEscape = tc.noEscape
		err := Validate(m)
		if (err == nil) != tc.valid {
			t.Fatalf("modes=%v noEscape=%v: %v", tc.modes, tc.noEscape, err)
		}
	}
}

func TestForeignParameterPassingRoundtrip(t *testing.T) {
	m := foreignModule()
	f := m.Functions[1].ForeignCPP
	f.ParameterPassing = []string{"const-ref", "value"}
	f.NoEscape = true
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
		t.Fatal("reference contract lost")
	}
	cpp, err := EmitCPP(decoded)
	if err != nil || !bytes.Contains(cpp, []byte("(*)(const std::int8_t&, std::int8_t) noexcept")) {
		t.Fatalf("missing exact reference signature: %v", err)
	}
	f.ParameterPassing = nil
	f.NoEscape = false
	_, valueSummary, err := Encode(m)
	if err != nil || valueSummary.Digest == summary.Digest {
		t.Fatal("reference contract not digest-bound")
	}
}

func TestForeignParameterPassingDifferential(t *testing.T) {
	m := nestedArrayForeignModule()
	for i := range m.Functions {
		if m.Functions[i].Symbol != "nested_change" {
			continue
		}
		f := m.Functions[i].ForeignCPP
		f.Header = "const_ref_arrays.hpp"
		f.Symbol = "const_ref_arrays::change"
		f.ParameterPassing = []string{"const-ref", "const-ref"}
		f.NoEscape = true
		f.TrustReason = "Fixture only reads call-scoped references and returns an independent value; no reference is retained."
	}
	checkArrayForeignDifferential(t, m, "testdata/nested_arrays_foreign_oracle.go", 6, 9907, "testdata/nested_arrays.cpp", "testdata/const_ref_arrays.cpp")
}

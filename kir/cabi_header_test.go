package kir

import (
	"bytes"
	"testing"
)

func TestCABIHeaderIdentity(t *testing.T) {
	m := targetModule(TargetCommon)
	one, err := EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	m.Name = "relocated"
	m.Functions[0].Body[0].Value.Value = "99"
	same, err := EmitCABIHeader(m)
	if err != nil || !bytes.Equal(one, same) {
		t.Fatal("implementation changed public header", err)
	}
	m.Functions[0].ExportSymbol = "another_api"
	other, err := EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(bytes.SplitN(one, []byte("\n"), 2)[0], bytes.SplitN(other, []byte("\n"), 2)[0]) {
		t.Fatal("different public APIs share include guard")
	}
	f := m.Functions[0]
	f.Symbol, f.Name, f.ExportSymbol = "helper", "helper", "helper_api"
	m.Functions = append(m.Functions, f)
	first, err := EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	m.Functions[0], m.Functions[1] = m.Functions[1], m.Functions[0]
	second, err := EmitCABIHeader(m)
	if err != nil || !bytes.Equal(first, second) {
		t.Fatal("declaration order changed public header", err)
	}
}

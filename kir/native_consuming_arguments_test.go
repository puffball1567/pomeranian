package kir

import (
	"bytes"
	"testing"
)

func TestNativeConsumingArguments(t *testing.T) {
	for _, mode := range []string{"value", "rvalue-ref", "const-rvalue-ref"} {
		m := nativeArgumentsModule()
		f := &m.Functions[len(m.Functions)-1]
		f.Parameters = f.Parameters[:1]
		f.ForeignCPP.ParameterPassing = []string{mode}
		data, _, err := Encode(m)
		if err != nil {
			t.Fatal(mode, err)
		}
		n, err := Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		again, _, err := Encode(n)
		if err != nil || !bytes.Equal(data, again) {
			t.Fatal("consuming transport", mode, err)
		}
		if n.Functions[len(n.Functions)-1].Parameters[0].Ownership != OwnershipConsume {
			t.Fatal("native argument must consume", mode)
		}
		cpp, err := EmitCPP(n)
		if err != nil {
			t.Fatal(err)
		}
		want := "native_fixture::Counter"
		if mode == "rvalue-ref" {
			want += "&&"
		}
		if mode == "const-rvalue-ref" {
			want = "const " + want + "&&"
		}
		if !bytes.Contains(cpp, []byte("(*)("+want+") noexcept")) || !bytes.Contains(cpp, []byte("std::move(p0.get())")) {
			t.Fatal("native consuming ABI", mode)
		}
	}
}
func TestNativeConsumingArgumentGuards(t *testing.T) {
	for _, mode := range []string{"value", "rvalue-ref", "const-rvalue-ref"} {
		for _, ownership := range []OwnershipMode{OwnershipBorrow, OwnershipBorrowMut, OwnershipValue} {
			m := nativeArgumentsModule()
			f := &m.Functions[len(m.Functions)-1]
			f.ForeignCPP.ParameterPassing = []string{mode, "const-ref"}
			f.Parameters[0].Ownership = ownership
			if err := Validate(m); err == nil {
				t.Fatal("wrong consume ownership", mode, ownership)
			}
		}
		m := nativeArgumentsModule()
		f := &m.Functions[len(m.Functions)-1]
		f.ForeignCPP.ParameterPassing = []string{mode, "const-ref"}
		f.Parameters[0].NoConsume = true
		if err := Validate(m); err == nil {
			t.Fatal("noConsume bypass", mode)
		}
	}
}

func TestNativeConsumingArgumentStorage(t *testing.T) {
	m := nativeArgumentsModule()
	f := &m.Functions[len(m.Functions)-1]
	f.Parameters = f.Parameters[:1]
	f.ForeignCPP.ParameterPassing = []string{"value"}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(cpp, []byte("kir_native_owner<native_fixture::Counter>&& p0")) {
		t.Fatal("native argument staging introduces an owner move")
	}
	// A source helper and a consuming receiver retain their existing owned ABI.
	f.ForeignCPP = nil
	f.Body = []Statement{{Op: "return"}}
	f.Parameters[0].Ownership = OwnershipConsume
	if typ, _ := cppNativeArgumentParameterType(*f, 0); typ != "" {
		t.Fatal("source ownership ABI changed")
	}
	receiver := nativeObjectModule().Functions[2]
	receiver.ForeignCPP.ReceiverQualifier = "&&"
	receiver.Parameters[0].Ownership = OwnershipConsume
	if _, ok := cppNativeArgumentParameterType(receiver, 0); ok {
		t.Fatal("receiver ownership ABI changed")
	}
}

package kir

import "testing"

func TestOwnedRecordFreshDiscardNativeSafety(t *testing.T) {
	m := ownedRecordModule()
	typ := m.Functions[0].Parameters[0].Type
	f := &m.Functions[2]
	created := *f.Body[0].Value
	passed := ownedCall("pass", typ, ownedVar("r", typ))
	metadata := Expression{Op: "record-field", Type: TypeU32, Name: "n", Arguments: []Expression{ownedVar("r", typ)}}
	answer := effectBinary("+", TypeU32, ownedCall("read", TypeU32, ownedVar("r", typ)), metadata)
	f.Body = append(f.Body[:1], ownedDeclare("answer", answer), Statement{Op: "discard", Value: &passed}, Statement{Op: "discard", Value: &created}, ownedReturn(ownedVar("answer", TypeU32)))
	merged := Expression{Op: "record-merge", Type: typ, Arguments: []Expression{ownedVar("spread", typ)}}
	f.Body = append(f.Body[:len(f.Body)-1], ownedDeclare("spread", created), Statement{Op: "discard", Value: &merged}, f.Body[len(f.Body)-1])
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	cpp = append(cpp, []byte("\n#include <cstdio>\nint main(){for(unsigned i=0;i<1024;++i){if(result()!=16)return 91;}std::puts(\"16\");}\n")...)
	runForeignNativeMatrix(t, cpp, "", []byte("16\n"))
}

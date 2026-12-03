package kir

import "testing"

// Selector computations may own independent hosted temporaries even though
// the addressed record contains only values. Each temporary must die normally
// without leaving the checked address dangling or leaking across repeated calls.
func TestValuePathOwnedSelectorNativeSafety(t *testing.T) {
	m := mixedPathModule()
	m.Memory = MemoryHosted
	m.Functions[0].Body[1].Path[1] = pathIndex(ownedRead(ownedNew(effectConstant(1))))
	code, err := EmitExecutable(m, BackendGo)
	if err != nil {
		t.Fatal(err)
	}
	if got := runExecutableSource(t, BackendGo, code); got != "42\n" {
		t.Fatal(got)
	}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	cpp = append(cpp, []byte("\n#include <cstdio>\nint main(){for(unsigned i=0;i<1024;++i){if(result()!=42)return 91;}std::puts(\"42\");}\n")...)
	runForeignNativeMatrix(t, cpp, "", []byte("42\n"))
}

package cppbindings

import "testing"

func TestNativeArgumentOrderCatalog(t *testing.T) {
	d := sample()
	f := &d.Libraries[0].Functions[0]
	f.Contract.NativeArgumentOrder = []int{1, 0}
	c, err := decodeDoc(t, d)
	if err != nil {
		t.Fatal(err)
	}
	imports := []Import{{Library: "matrix", Names: []Selection{{Name: "Change", Alias: "A"}, {Name: "Change", Alias: "B"}}}}
	a, err := c.Resolve(imports, nil)
	if err != nil {
		t.Fatal(err)
	}
	a[0].ForeignCPP.NativeArgumentOrder[0] = 0
	if a[1].ForeignCPP.NativeArgumentOrder[0] != 1 {
		t.Fatal("order shared by aliases")
	}
	b, err := c.Resolve(imports, nil)
	if err != nil || b[0].ForeignCPP.NativeArgumentOrder[0] != 1 {
		t.Fatal("catalog mutated", err)
	}
	f.Contract.NativeArgumentOrder = []int{0, 0}
	if _, err := decodeDoc(t, d); err == nil {
		t.Fatal("duplicate accepted")
	}
}

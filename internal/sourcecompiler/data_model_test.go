package sourcecompiler

import "testing"

func TestDataModelOptions(t *testing.T) {
	for _, model := range []string{"ilp32", "lp64", "llp64"} {
		o := Options{Frontend: "unused", Emit: "kir", DataModel: model}
		if err := o.Validate(); err != nil {
			t.Fatal(err)
		}
		m := sampleModule()
		m.DataModel = model
		m.PointerBits = 64
		if model == "ilp32" {
			m.PointerBits = 32
		}
		if _, err := Emit(o, m); err != nil {
			t.Fatal(err)
		}
		o.PointerBits = int(m.PointerBits)
		if _, err := Emit(o, m); err != nil {
			t.Fatal(err)
		}
		o.PointerBits = 96 - int(m.PointerBits)
		if o.Validate() == nil {
			t.Fatal("conflicting model accepted")
		}
		o.PointerBits = 0
		m.DataModel = ""
		if _, err := Emit(o, m); err == nil {
			t.Fatal("missing model accepted")
		}
	}
	if (Options{Frontend: "unused", Emit: "kir", DataModel: "unknown"}).Validate() == nil {
		t.Fatal("unknown model accepted")
	}
}

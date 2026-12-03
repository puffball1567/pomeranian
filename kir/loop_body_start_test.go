package kir

import "testing"

func TestLoopBodyStartRejectsUnrelatedShapes(t *testing.T) {
	for _, test := range []struct {
		name string
		edit func(*Module)
	}{
		{"ordinary while", func(module *Module) { module.Functions[0].Body[1].LoopBodyStart = 2 }},
		{"nonloop", func(module *Module) { module.Functions[0].Body[0].LoopBodyStart = 2 }},
		{"oversize marker", func(module *Module) { module.Functions[0].Body[1].LoopBodyStart = 255 }},
	} {
		t.Run(test.name, func(t *testing.T) {
			module := scalarWhileModule()
			test.edit(&module)
			if err := Validate(module); err == nil {
				t.Fatal("untrusted loop-body marker accepted")
			}
		})
	}
}

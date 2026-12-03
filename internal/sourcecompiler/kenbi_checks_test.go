package sourcecompiler

import (
	"go-to-nim/internal/kenbichecks"
	"go-to-nim/kir"
	"strings"
	"testing"
)

func TestKenbiChecksSurviveKIRAndExecutableEmission(t *testing.T) {
	module := sampleModule()
	module.Functions[0].KenbiChecks = []string{"locks"}
	o := Options{Frontend: "unused", Emit: "kir", KenbiChecks: kenbichecks.TaggedUnions}
	data, err := Emit(o, module)
	if err != nil {
		t.Fatal(err)
	}
	module, err = kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	checks, err := module.SourceKenbiChecks()
	if err != nil || checks != kenbichecks.Locks|kenbichecks.TaggedUnions {
		t.Fatalf("transport dropped checks: %v, %v", checks, err)
	}
	code, err := kir.EmitExecutable(module, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(string(code), "\n// @threadsafe file\n\n// @typecheck file\n") {
		t.Fatal("executable markers must follow the generated main")
	}
	if _, err := kir.EmitExecutable(module, kir.BackendGo); err == nil {
		t.Fatal("alternate backend discarded required checks")
	}
	module.Functions[0].KenbiChecks = []string{"locks", "locks"}
	if err := kir.Validate(module); err == nil {
		t.Fatal("duplicate KIR check accepted")
	}
}

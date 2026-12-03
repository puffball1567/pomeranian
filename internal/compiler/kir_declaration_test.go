package compiler

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestScalarDeclarationNormalization(t *testing.T) {
	for _, tc := range []struct{ declaration, equivalent string }{
		{"var a,b = x,x+1; return a+b", "a,b := x,x+1; return a+b"},
		{"var (a,b = x,x+1; c = a+b); return c", "a,b := x,x+1; c := a+b; return c"},
		{"var a,b int32; return a+b+x", "var a int32; var b int32; return a+b+x"},
		{"var _,a = x/x,x; return a", "_,a := x/x,x; return a"},
		{"var _ = x/x; return x", "_ = x/x; return x"},
		{"var _ int32; var (); return x", "return x"},
		{"{ var x,y = x+1,x; return x+y }", "{ x,y := x+1,x; return x+y }"},
	} {
		t.Run(tc.declaration, func(t *testing.T) {
			a, ok := checkedConditionalBody(t, tc.declaration)
			if !ok {
				t.Fatal("declaration rejected")
			}
			b, ok := checkedConditionalBody(t, tc.equivalent)
			if !ok {
				t.Fatal("equivalent rejected")
			}
			left, err := json.Marshal(a)
			if err != nil {
				t.Fatal(err)
			}
			right, err := json.Marshal(b)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(left, right) {
				t.Fatalf("declaration normalization differs:\n%s\n%s", left, right)
			}
		})
	}
}

func TestScalarDeclarationRejectsMultipleResults(t *testing.T) {
	if _, ok := checkedConditionalBody(t, "var a,b = func() (int32,int32) { return x,x }(); return a+b"); ok {
		t.Fatal("tuple initialization unexpectedly accepted")
	}
}

func TestKIRScalarDeclarationSourceDifferential(t *testing.T) {
	runKIRUnsignedScalarSourceDifferential(t, "p0_freestanding_cpp_declaration", "cppdeclaration", 10)
}

func TestKIRScalarDeclarationFailuresMatch(t *testing.T) {
	runKIRScalarFailures(t, "p0_freestanding_cpp_declaration", "cppdeclaration", []scalarFailure{{"FailBlank", 0}, {"FailGroup", 0}})
}

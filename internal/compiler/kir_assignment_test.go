package compiler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

func TestScalarAssignmentTwoPhaseAndBindingIdentity(t *testing.T) {
	body := "x, y := x+1, x; x, x = y, x; if x, y := x, y; x > y { return x }; return x+y"
	a, ok := checkedConditionalBody(t, body)
	if !ok {
		t.Fatal("parallel/mixed assignment rejected")
	}
	// Two evaluations precede both writes. x is the existing parameter;
	// y is new, while if's x/y have distinct checked identities.
	if len(a) != 10 || a[0].Name != "$assignment0" || a[1].Name != "$assignment1" || a[2].Code != "assign" || a[2].Name != "x" || a[3].Code != "declare" || a[3].Name != "y" {
		t.Fatalf("wrong two-phase lowering: %+v", a)
	}
	inner := a[8].Body
	if inner[2].Code != "declare" || inner[2].Name != "x#1" || inner[3].Name != "y#1" {
		t.Fatalf("wrong shadow identities: %+v", inner)
	}
	if a[6].Name != "x" || a[7].Name != "x" || a[6].Expression.Name != "$assignment2" || a[7].Expression.Name != "$assignment3" {
		t.Fatal("repeated target write order changed")
	}
	b, ok := checkedConditionalBody(t, "\n"+strings.ReplaceAll(body, ";", ";\n"))
	if !ok {
		t.Fatal("offset-adjusted input rejected")
	}
	left, _ := json.Marshal(a)
	right, _ := json.Marshal(b)
	if !bytes.Equal(left, right) {
		t.Fatal("temporary identities depend on offsets")
	}
	staged, ok := checkedConditionalBody(t, "x, _ = x+1, x/x; return x")
	if !ok || len(staged) != 4 || staged[0].Code != "declare" || staged[1].Code != "discard" || staged[2].Code != "assign" {
		t.Fatalf("discard evaluation must precede write: %+v", staged)
	}
}

func TestScalarAssignmentUnsupportedShapes(t *testing.T) {
	for _, tc := range []struct{ parameters, body string }{
		{"a [2]int32", "a[0], a[1] = a[1], a[0]; return a[0]"},
		{"p *int32, x int32", "*p, x = x, *p; return x"},
		{"s struct{ a int32 }, x int32", "s.a, x = x, s.a; return x"},
		{"x int32", "x, y := func() (int32,int32) { return x,x }(); return x+y"},
	} {
		if _, ok := checkedFunctionBody(t, tc.parameters, tc.body); ok {
			t.Fatalf("unsupported assignment accepted: %s", tc.body)
		}
	}
}

func TestScalarAssignmentDirectCBoundary(t *testing.T) {
	for _, tc := range []struct{ body, want string }{
		{"x, y := x+1, x; x, y = y, x; return x+y", ""},
		{"x, _ = x+1, x/x; return x", "discard"},
		{"if x, y := x+1, x; x > y { x = y }; return x", "block"},
	} {
		body, ok := checkedConditionalBody(t, tc.body)
		if !ok {
			t.Fatal("source assignment rejected")
		}
		function := FreestandingIRFunction{Results: []FreestandingIRValue{{Type: "i32"}}, Body: body}
		_, err := directCFunctionBody(function, map[string]string{"x": "p0"}, map[string]string{"x": "i32"}, nil)
		if tc.want == "" {
			if err != nil {
				t.Fatal(err)
			}
		} else if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("got %v, want rejection of %s", err, tc.want)
		}
	}
}

func TestKIRScalarAssignmentSourceDifferential(t *testing.T) {
	runKIRUnsignedScalarSourceDifferential(t, "p0_freestanding_cpp_assignment", "cppassignment", 16)
}

func runKIRUnsignedScalarSourceDifferential(t *testing.T, fixtureName, packageName string, paths int) {
	t.Helper()
	values := []uint64{0, 1, 127, 128, 255, 256, 32767, 32768, 65535, 65536, 1<<31 - 1, 1 << 31, 1<<32 - 1, 1 << 32, 1<<63 - 1, 1 << 63, ^uint64(0)}
	rng := rand.New(rand.NewSource(30917))
	for i := 0; i < 64; i++ {
		values = append(values, rng.Uint64())
	}
	var input strings.Builder
	for _, v := range values {
		for p := 0; p < paths; p++ {
			fmt.Fprintf(&input, "%d %d\n", v, p)
		}
	}
	goHarness := "\nfunc main() { r:=bufio.NewReader(os.Stdin); w:=bufio.NewWriter(os.Stdout); defer w.Flush(); for { var v uint64; var p uint32; if _,err:=fmt.Fscan(r,&v,&p);err!=nil{return}; fmt.Fprintln(w,Evaluate(v,p)) } }\n"
	cppHarness := func(symbol string) string {
		return fmt.Sprintf("\n#include <cstdio>\nint main() { unsigned long long v; unsigned p; while (std::scanf(\"%%llu %%u\", &v, &p)==2) std::printf(\"%%llu\\n\", static_cast<unsigned long long>(%s(static_cast<std::uint64_t>(v),p))); }\n", symbol)
	}
	nimHarness := `
proc assignmentScan(format: cstring): cint {.importc: "scanf", header: "<stdio.h>", varargs.}
proc assignmentPrint(format: cstring): cint {.importc: "printf", header: "<stdio.h>", varargs.}
when isMainModule:
  var inputValue: uint64
  var inputPath: uint32
  while assignmentScan("%llu %u", addr inputValue, addr inputPath) == 2:
    discard assignmentPrint("%llu\n", g4576616c75617465(inputValue, inputPath))
`
	runKIRSourceDifferential(t, fixtureName, packageName, input.String(), goHarness, cppHarness, nimHarness)
}

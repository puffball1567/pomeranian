package cppfrontendtest

import (
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"testing"
)

func orderedNumericCompilerInputs(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	valid := []map[string]string{orderedNumericFiles()}
	for _, source := range []string{
		`function Empty<T extends ordered = int64>():Array<T>{return [];}function result():int64{return len(Empty());}`,
		`function Less<T extends ordered,U extends comparable=T>(x:T,y:U):T{return x;}function result():int64{return Less(42,1);}`,
		`function First<T extends ordered>(xs:[2]T):T{return xs[0]<xs[1]?xs[0]:xs[1];}function result():int64{return First([42,43]);}`,
		`function F<T extends ordered>(a:T):T{return a;}function G<U extends ordered>(a:U):U{const f=F<U>;return f(a);}function result():int64{return G(42);}`,
	} {
		valid = append(valid, map[string]string{"main.kirsrc": source})
	}
	var cases []standardTextCompilerInput
	for _, files := range valid {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), false})
	}
	for _, source := range []string{
		`function F<T extends ordered>(a:T,b:T):T{return a+b;}function result():int64{return 0;}`,
		`function F<T extends ordered>(a:T):T{return -a;}function result():int64{return 0;}`,
		`function F<T extends ordered>(a:T,b:T):boolean{return a&&b;}function result():int64{return 0;}`,
		`function F<T extends ordered>(a:T,b:T):T{return a<<b;}function result():int64{return 0;}`,
		`function F<T extends ordered>(a:T,b:T):boolean{return a<b;}function result():int64{return F(true,false)?1:0;}`,
		`function F<T extends ordered>(a:T):T{return a;}function result():int64{F([1,2]);return 0;}`,
		`function F<T extends ordered>(a:T):T{return a;}function result():int64{F({n:1});return 0;}`,
		`function F<T extends ordered>(a:T):T{return a;}function result():int64{F(box(1));return 0;}`,
		`function F<T extends ordered = boolean>():int64{return 0;}function result():int64{return 0;}`,
		`function F<T extends ordered>(a:T):T{return a;}function G<U extends comparable>(a:U):U{return F(a);}function result():int64{return 0;}`,
		`function F<T extends ordered>(a:T):T{return a;}function G<U>(a:U):U{return F(a);}function result():int64{return 0;}`,
		`function F<T extends integer>(a:T):T{return a;}function G<U extends ordered>(a:U):U{return F(a);}function result():int64{return 0;}`,
		`import {clamp} from "std/numeric";function result():int64{return clamp(int32(1),int64(0),int32(3));}`,
		`import {clamp} from "std/numeric";function result():int64{const f:(a:boolean,b:boolean,c:boolean)=>boolean=clamp;return 0;}`,
		`function F<T extends ordered>(a:T):T{return a;}function G<U extends comparable>(a:U):U{const f=F<U>;return f(a);}function result():int64{return 0;}`,
	} {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": source})
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), true})
	}
	return cases
}

func requireOrderedNumericRejection(t *testing.T, index int, out []byte, diag string, err error) {
	t.Helper()
	var status *exec.ExitError
	if !errors.As(err, &status) || status.ExitCode() != 1 || len(out) != 0 || diag == "" {
		t.Fatal("invalid ordered input did not reject normally", index, err, diag)
	}
}

func testOrderedNumericMemory(t *testing.T) {
	cases := orderedNumericCompilerInputs(t)
	for i, c := range cases {
		t.Run(fmt.Sprintf("Module%d", i), func(t *testing.T) {
			checkFrontendCompilerMemoryMode(t, []compilerMemoryCase{{"", c.reject}}, false, "--source-file", c.path)
		})
	}
	t.Logf("%d compiler inputs: five accepted and %d normally rejected", len(cases), len(cases)-5)
}

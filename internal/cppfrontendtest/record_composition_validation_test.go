package cppfrontendtest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func recordCompositionFields(prefix string, n int) string {
	var b strings.Builder
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "%s%d:int64;", prefix, i)
	}
	return b.String()
}

func recordCompositionCompilerInputs(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	valid := []map[string]string{recordCompositionFiles()}
	for _, s := range []string{
		recordCompositionFreestandingSource,
		`interface C extends B,A{x:int64;}interface B extends A{}interface A{x:int64;}function result():int64{const v:C={x:42};return v.x;}`,
		`interface A{run(x:int64):int64;}interface B{run(renamed:int64):int64;}type C=A&B;function Copy(v:int64):int64{return v;}function result():int64{const c:C={run:Copy};return c.run(42);}`,
		`type A={x:int64};type B={y:int64};type C=A&B;function F(v:(A&B)):C&{}{return v;}function result():int64{const xs:[1](A&B)=[{x:20,y:22}];return F(xs[0]).x+xs[0].y;}`,
		`interface A{}interface B extends A{}type C=({}&A)&B;function result():int64{const v:C={};return 42;}`,
		`type A={x:int64};type B=` + strings.TrimSuffix(strings.Repeat("A&", 32), "&") + `;function result():int64{const v:B={x:42};return v.x;}`,
		`interface A{x:int64;}interface B extends ` + strings.TrimSuffix(strings.Repeat("A,", 16), ",") + `{}function result():int64{const v:B={x:42};return v.x;}`,
		`type A={` + recordCompositionFields("a", 32) + `};type B={` + recordCompositionFields("b", 32) + `};type C=A&B;function result():int64{return 42;}`,
	} {
		valid = append(valid, map[string]string{"main.kirsrc": s})
	}
	var inputs []standardTextCompilerInput
	for _, files := range valid {
		dir := writeSourceModules(t, files)
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), false})
	}
	for _, s := range []string{
		`type A={x:int64};type B={x:boolean};type C=A&B;`,
		`interface A{run(x:int64):int64;}interface B{run(x:boolean):int64;}interface C extends A,B{}`,
		`interface A{run(x:int64):int64;}interface B extends A{run(x:int64):boolean;}`,
		`interface A{x:int64;}interface B extends A{x:string;}`,
		`interface A extends Missing{}`,
		`interface A extends A{}`,
		`interface A extends B{}interface B extends A{}`,
		`type A=int64&{};`,
		`type A={}&string;`,
		`type A=()=>int64;type B=A&{};`,
		`type A=[2]int64;interface B extends A{}`,
		`class A{x:int64;}type B=A&{};`,
		`type A={owner:Box<int64>};interface B extends A{}`,
		`type A={owner:Box<int64>};type B=A&A;`,
		`interface A{x:int64;}interface B extends {y:int64}{}`,
		`interface A{x:int64;}interface B extends A, {}`,
		`interface A{x:int64;}interface B extends A&{y:int64}{}`,
		`interface A{x:int64;}interface B extends A{y:int64;y:int64;}`,
		`type A={x:int64};type B=` + strings.TrimSuffix(strings.Repeat("A&", 33), "&") + `;`,
		`interface A{x:int64;}interface B extends ` + strings.TrimSuffix(strings.Repeat("A,", 17), ",") + `{}`,
		`type A={` + recordCompositionFields("a", 32) + `};type B={` + recordCompositionFields("b", 33) + `};type C=A&B;`,
		`type A={x:int64};type B=(A&{};`,
	} {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": s + `function result():int64{return 0;}`})
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), true})
	}
	for _, body := range []string{
		`const v:B={x:1};return 0;`,
		`const v:B={x:1,y:2,z:3};return 0;`,
		`const v:B={x:1,y:2};return Take(v);`,
	} {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": `interface A{x:int64;}interface B extends A{y:int64;}function Take(v:A):int64{return v.x;}function result():int64{` + body + `}`})
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), true})
	}
	return inputs
}

func testRecordCompositionRejections(t *testing.T) {
	for i, c := range recordCompositionCompilerInputs(t) {
		out, diag, err := invoke(t, buildFrontend(t), "", "--source-file", c.path)
		if c.reject {
			if err == nil || len(out) != 0 || diag == "" {
				t.Fatal("invalid record composition accepted", i, err, diag)
			}
		} else if err != nil || len(out) == 0 || diag != "" {
			t.Fatal("valid record composition rejected", i, err, diag)
		}
	}
}
func testRecordCompositionCompilerMemory(t *testing.T) {
	inputs := recordCompositionCompilerInputs(t)
	for i, c := range inputs {
		t.Run(fmt.Sprintf("Module%d", i), func(t *testing.T) {
			checkFrontendCompilerMemoryMode(t, []compilerMemoryCase{{"", c.reject}}, false, "--source-file", c.path)
		})
	}
	t.Logf("%d compiler inputs: 9 accepted composition graphs and %d rejected conflict/scope/capacity/ownership/shape cases", len(inputs), len(inputs)-9)
}

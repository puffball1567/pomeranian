package cppfrontendtest

import (
	"fmt"
	"path/filepath"
	"testing"
)

func symbolicReferenceCompilerInputs(t *testing.T) []standardTextCompilerInput {
	valid := []map[string]string{symbolicReferenceFiles()}
	for _, source := range []string{
		`function Identity<V>(v:V):V{return v;}function Factory<T extends comparable>():(x:T)=>T{return Identity<T>;}function result():int64{return Factory<int64>()(42);}`,
		`function Identity<V>(v:V):V{return v;}function Factory<T extends comparable>():(x:T)=>T{const f:(x:T)=>T=Identity;return f;}function result():int64{return Factory<string>()("hello")=="hello"?42:0;}`,
		`function Integer<V extends integer>(v:V):V{return v;}function Factory<T extends signedInteger>():(x:T)=>T{return Integer<T>;}function result():int64{return Factory<int64>()(42);}`,
		`function Ghost<P>():int64{return 42;}function Factory<T extends comparable>():()=>int64{return Ghost<T>;}function result():int64{return Factory<boolean>()();}`,
		`function Identity<V>(v:V):V{return v;}function Factory<T extends comparable>():(x:[2]T)=>[2]T{return Identity;}function result():int64{return Factory<int64>()([20,22])[1]+20;}`,
		`function Identity<V>(v:V):V{return v;}function Factory<T extends comparable>():(x:Array<T>)=>Array<T>{return Identity<Array<T>>;}function result():int64{return arrayRead(Factory<int64>()([42]),0).value;}`,
	} {
		valid = append(valid, map[string]string{"main.kirsrc": source})
	}
	var cases []standardTextCompilerInput
	for _, files := range valid {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), false})
	}
	for _, source := range []string{
		`function Identity<V>(v:V):V{return v;}function Factory<T>():(x:T)=>T{return Identity<T>;}`,
		`function Ghost<P>():int64{return 42;}function Factory<T>():()=>int64{return Ghost<T>;}`,
		`function Ghost<P>():int64{return 42;}function Factory<T>():()=>int64{return Ghost<[0]T>;}`,
		`function Ghost<P>():int64{return 42;}function Factory<T extends comparable,V>():()=>int64{return Ghost<V>;}`,
		`function Identity<V>(v:V):V{return v;}function Factory<T extends comparable>():(x:T)=>T{return Identity<Missing>;}`,
		`function Integer<V extends integer>(v:V):V{return v;}function Factory<T extends comparable>():(x:T)=>T{return Integer<T>;}`,
		`function Unsigned<V extends unsignedInteger>(v:V):V{return v;}function Factory<T extends signedInteger>():(x:T)=>T{return Unsigned<T>;}`,
		`function Identity<V>(v:V):V{return v;}function Factory<T extends comparable>():(x:T)=>boolean{return Identity<T>;}`,
		`function Identity<V>(v:V):V{return v;}function Factory<T extends comparable>():(x:T,y:T)=>T{return Identity<T>;}`,
		`function Identity<V>(v:V):V{return v;}function Factory<T extends comparable>():(x:[3]T)=>[3]T{return Identity<[2]T>;}`,
		`function Identity<V>(v:V):V{return v;}function Factory<T extends comparable>():void{const f=Identity<T>;f=null;}`,
		`function Identity<V>(v:V):V{return v;}function Factory<T extends comparable>():void{const f=Identity<(x:T,owner:Box<int64>)=>T>;}`,
		`function Ghost<P>():int64{return 42;}function Factory<T extends comparable>():()=>int64{return Ghost<{v:T,lookup:Map<string,Box<int64>>}>;}`,
		`function Identity<V>(v:V):V{return v;}function Factory<T extends comparable>():void{const f=Identity;}`,
		`function Identity<V>(v:V):V{return v;}function Factory<T extends comparable>():void{const f=Identity<T,T>;}`,
		`function Pair<A,B>(a:A,b:B):B{return b;}function Factory<T extends comparable>():void{const f=Pair<T>;}`,
		`function Identity<V>(v:V):V{return v;}function Factory<T extends comparable>():(x:T)=>T{const f:(x:T)=>boolean=Identity;return Identity<T>;}`,
		`function Ghost<P>():int64{return 42;}function Factory<T extends comparable>():()=>int64{return Ghost<(x:T,channel:Channel<int64>)=>T>;}`,
	} {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": source + `function result():int64{return 0;}`})
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), true})
	}
	return cases
}

func testSymbolicReferenceMemory(t *testing.T) {
	cases := symbolicReferenceCompilerInputs(t)
	for i, c := range cases {
		t.Run(fmt.Sprintf("Module%d", i), func(t *testing.T) {
			checkFrontendCompilerMemoryMode(t, []compilerMemoryCase{{"", c.reject}}, false, "--source-file", c.path)
		})
	}
	t.Logf("%d compiler inputs: seven accepted and %d normally rejected", len(cases), len(cases)-7)
}

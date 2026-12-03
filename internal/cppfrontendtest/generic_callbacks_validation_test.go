package cppfrontendtest

import (
	"fmt"
	"path/filepath"
	"testing"
)

func genericCallbackCompilerInputs(t *testing.T) []standardTextCompilerInput {
	valid := []map[string]string{genericCallbackFiles()}
	for _, source := range []string{
		`function Apply<T extends comparable>(callback:(x:T)=>T,x:T):T{return callback(x);}function Identity(x:int64):int64{return x;}function result():int64{return Apply(Identity,42);}`,
		`function Apply<T extends number,U extends floating>(callback:(x:T)=>U,x:T):U{return callback(x);}function Convert(x:int64):float32{return float32(x);}function result():int64{return Apply(Convert,42)==float32(42.0)?42:0;}`,
		`function Keep<T extends comparable>(callback:(x:T)=>T):(x:T)=>T{return callback;}function Identity(x:int64):int64{return x;}function result():int64{return Keep(Identity)(42);}`,
		`function Empty<T extends comparable,F=(x:T)=>T>(seed:T):[0]F{return [];}function result():int64{return len(Empty<int64>(42));}`,
		`function Notify<T extends comparable>(callback:(x:T)=>void,x:T):void{callback?.(x);}function Accept(x:int64):void{}function result():int64{Notify(Accept,42);return 42;}`,
	} {
		valid = append(valid, map[string]string{"main.kirsrc": source})
	}
	var cases []standardTextCompilerInput
	for _, files := range valid {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), false})
	}
	for _, source := range []string{
		`function F<T>(callback:(x:T)=>T,x:T):T{return callback(x);}`,
		`function F<T>(callback:(x:[2]T)=>[2]T,x:[2]T):[2]T{return callback(x);}`,
		`function F<T>(callback:()=>{value:T}):{value:T}{return callback();}`,
		`function F<T>(callback:(inner:(x:T)=>T)=>void):void{}`,
		`function F<T extends comparable>(callback:(owner:Box<int64>,x:T)=>T):void{}`,
		`function F<T extends comparable>(callback:(reference:Ref<int64>,x:T)=>T):void{}`,
		`function Empty<T,F=(x:T)=>T>(seed:T):[0]F{return [];}`,
		`function Empty<T extends comparable,F=(x:T)=>T,G=(callback:F)=>F>(seed:T):[0]G{return [];}`,
		`function F<T>(callback:(x:T)=>T):{run:(x:T)=>T}{return {run:callback};}`,
		`function Apply<T extends comparable>(callback:(x:T)=>T,x:T):T{return callback(x);}function Bad(x:int64):boolean{return true;}function Run():int64{return Apply(Bad,1);}`,
		`function Apply<T extends comparable>(callback:(x:T)=>T,x:T):T{return callback(x);}function Bad(x:int64,y:int64):int64{return x;}function Run():int64{return Apply(Bad,1);}`,
		`function Apply<T extends comparable>(callback:(x:T)=>T,x:T):T{return callback(x);}function Bad(x:int64):void{}function Run():int64{return Apply(Bad,1);}`,
		`function Apply<T extends comparable>(callback:(x:T)=>T,x:T):T{return callback(x);}function Identity(x:int64):int64{return x;}function Run():string{return Apply(Identity,"bad");}`,
		`function Apply<T extends comparable>(callback:(x:T)=>T,x:T):T{return callback(x);}function Identity(x:boolean):boolean{return x;}function Run():int64{return Apply<int64>(Identity,1);}`,
		`function F<T extends comparable>(callback:(x:T)=>T):(x:T)=>boolean{return callback;}`,
		`function Identity<T>(value:T):T{return value;}function F<T>(value:T):(x:T)=>T{return Identity<T>;}`,
		`function Apply<T extends comparable>(callback:(x:T)=>T,x:T):T{return callback(x);}function Identity(x:int8):int8{return x;}function Run():int64{return int64(Apply(Identity,int64(1)));}`,
		`function F<T extends comparable>(callback:(x:T)=>T):void{const saved=callback;saved=null;}`,
		`function F<T extends comparable>(callback:(x:void)=>T):void{}`,
		`function F<T extends comparable>(callback:(channel:Channel<int64>,x:T)=>T):void{}`,
	} {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": source + `function result():int64{return 0;}`})
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), true})
	}
	return cases
}

func testGenericCallbackMemory(t *testing.T) {
	cases := genericCallbackCompilerInputs(t)
	for i, c := range cases {
		t.Run(fmt.Sprintf("Module%d", i), func(t *testing.T) {
			checkFrontendCompilerMemoryMode(t, []compilerMemoryCase{{"", c.reject}}, false, "--source-file", c.path)
		})
	}
	t.Logf("%d compiler inputs: six accepted and %d normally rejected", len(cases), len(cases)-6)
}

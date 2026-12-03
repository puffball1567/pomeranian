package cppfrontendtest

import (
	"fmt"
	"strings"
)

var recordCompositionScalarFields = []string{"original", "changed", "dispatch", "changedRun", "nested", "generic"}
var recordCompositionFixedFields = []string{"originalPair", "changedPair"}
var recordCompositionArrayFields = []string{"originalItems", "changedItems"}

func recordCompositionFiles() map[string]string {
	var helpers, root strings.Builder
	helpers.WriteString(strings.Replace(dynamicCollectionSource(), dynamicCollectionEffectsSource, "", 1))
	helpers.WriteString(`export function CopyValue<T>(value:T):T{return value;}`)
	root.WriteString(`import {Ops as Types} from "./api.kirsrc";`)
	for _, f := range collectionFixtures() {
		fmt.Fprintf(&helpers, `interface Root%s{value:%s;run(value:%s):%s;equal(a:%s,b:%s):boolean;notify(value:%s):void;}
interface Left%s extends Root%s{pair:[2]%s;}
interface Right%s extends Root%s{items:Array<%s>;}
interface Derived%s extends Left%s,Right%s{tail:%s;run(renamed:%s):%s;}
export type View%s=Derived%s & {};
function Copy%s(value:%s):%s{return value;}
function Zero%s(value:%s):%s{return %s;}
function Equal%s(a:%s,b:%s):boolean{return a==b;}
function Ignore%s(value:%s):void{}
export function Build%s(seed:uint64,n:uint32,flag:boolean):View%s{const value:%s=%s;return {value,run:flag?Copy%s:Zero%s,equal:Equal%s,notify:Ignore%s,pair:[value,value],items:Make%s(seed,n),tail:%s};}
`, f.name, f.name, f.name, f.name, f.name, f.name, f.name,
			f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name,
			f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.items[1], f.name, f.name, f.name, f.name, f.name,
			f.name, f.name, f.name, f.items[0], f.name, f.name, f.name, f.name, f.name, f.items[4])
		fmt.Fprintf(&root, `interface Local%s extends Types.View%s{value:%s;}
type Joined%s=(Types.View%s & Local%s) & {};
function Identity%s(value:(Local%s & Types.View%s)&{}):Joined%s & {}{return value;}
function Ref%s(seed:uint64,n:uint32,flag:boolean):{`, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name)
		for _, field := range recordCompositionScalarFields {
			fmt.Fprintf(&root, "%s:%s,", field, f.name)
		}
		for _, field := range recordCompositionFixedFields {
			fmt.Fprintf(&root, "%s:[2]%s,", field, f.name)
		}
		for _, field := range recordCompositionArrayFields {
			fmt.Fprintf(&root, "%s:Array<%s>,", field, f.name)
		}
		fmt.Fprintf(&root, `equal:boolean}{const original:Joined%s=Types.Build%s(seed,n,flag);original.notify?.(original.value);let changed=original;changed.value=original.tail;changed.pair[0]=original.tail;changed.items=arrayWrite(changed.items,0,original.tail).value;changed.run=Types.CopyValue(Types.Build%s(seed,n,false)).run;const values:[2]Joined%s=[original,changed];const nested:{item:Joined%s}={item:Identity%s(values[0])};const generic=Types.CopyValue<Joined%s>(original);return {original:original.value,changed:changed.value,dispatch:original.run(original.value),changedRun:changed.run(original.value),nested:nested.item.run(original.value),generic:generic.run(original.value),originalPair:original.pair,changedPair:changed.pair,originalItems:original.items,changedItems:changed.items,equal:original.equal(original.value,original.value)};}
`, f.name, f.name, f.name, f.name, f.name, f.name, f.name)
	}
	root.WriteString(recordCompositionNativeSource)
	return map[string]string{"helpers.kirsrc": helpers.String(), "api.kirsrc": `export * as Ops from "./helpers.kirsrc";`, "main.kirsrc": root.String()}
}

const recordCompositionNativeSource = `
interface Native extends NativeBase,NativeExtra{value:int64;}
interface NativeBase{run(value:int64):int64;value:int64;}
interface NativeExtra{label:string;pair:[2]string;}
type NativeAlias=(NativeBase & NativeExtra)&{};
function Increment(value:int64):int64{return value+1;}
function MakeNative(n:int64):Native{return {run:Increment,value:n%31,label:"owned\0🐱-012345678901234567890",pair:["a\0🐱","tail-owned-012345678901234567890"]};}
function Evaluate(value:NativeAlias,n:int64):int64{return value.run(n)+value.value+len(value.label)+len(value.pair[0])+len(value.pair[1]);}
function Score(n:int64):int64{const original=MakeNative(n);let changed=original;changed.label="changed";changed.pair[0]="next";return Evaluate(original,n%31)+len(changed.label)+len(changed.pair[0]);}
function result():int64{return Score(1);}`

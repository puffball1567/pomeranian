package cppfrontendtest

import (
	"fmt"
	"strings"
)

func nativeTypeModuleDefinitions() string {
	var out strings.Builder
	fmt.Fprint(&out, `export type Holder=CppObject<"native_enum_cells.hpp","enum_cells::Holder">;`)
	for _, p := range enumProfiles {
		fmt.Fprintf(&out, `export type E%s=CppEnum<"native_enum_cells.hpp","enum_fixture::%s",%s>;export type Pair%s=[2]E%s;export type Row%s={mode:E%s,pair:Pair%s};export type Action%s=(value:E%s)=>E%s;`, p.name, p.name, p.source, p.name, p.name, p.name, p.name, p.name, p.name, p.name, p.name)
	}
	out.WriteString(`type Hidden=uint8;`)
	return out.String()
}

func nativeTypeModuleFiles() map[string]string {
	files := map[string]string{
		"types.kirsrc": nativeTypeModuleDefinitions(),
		"left.kirsrc":  `export type * from "./types.kirsrc";`,
		"right.kirsrc": `export type * from "./types.kirsrc";type Private=uint64;`,
		"api.kirsrc":   `export type * from "./left.kirsrc";export type * from "./right.kirsrc";export type * as Native from "./types.kirsrc";`,
	}
	worker := enumOperationsSource()
	worker = strings.Replace(worker, `type Holder=CppObject<"native_enum_cells.hpp","enum_cells::Holder">;`, "", 1)
	names := []string{"Holder"}
	for _, p := range enumProfiles {
		names = append(names, "E"+p.name)
		worker = strings.Replace(worker, fmt.Sprintf(`type E%s=CppEnum<"native_enum_cells.hpp","enum_fixture::%s",%s>;`, p.name, p.name, p.source), "", 1)
	}
	files["worker.kirsrc"] = `import type {` + strings.Join(names, ",") + `} from "./api.kirsrc";` + strings.Replace(worker, "function Evaluate", "export function Evaluate", 1)
	files["devices.kirsrc"] = `import type {Holder as Device,EU64 as Mode} from "./api.kirsrc";import cpp {Create64,Read,Set} from "enum-ops";
export function New(value:Mode):Device{return Create64(value);}
export function ReadOnly(device:Device):Mode{return Read(device);}
export function Write(device:Device,value:Mode):void{Set(device,value);}
export function Transfer(device:Device):Device{return device;}`
	files["owners.kirsrc"] = `import type {Native as Types} from "./api.kirsrc";import {New,ReadOnly,Write,Transfer} from "./devices.kirsrc";import cpp {Reset,Live,Created,Released} from "enum-ops";
function OwnerValues(x:uint64,y:uint64):[3]uint64{let p:Types.Holder=New(enumFromValue<Types.EU64>(x));const before=ReadOnly(p);Write(p,enumFromValue<Types.EU64>(y));const after=ReadOnly(p);const moved=Transfer(p);return [enumValue(before),enumValue(after),enumValue(ReadOnly(moved))];}
export function EvaluateOwners(x:uint64,y:uint64):[6]uint64{Reset();const values=OwnerValues(x,y);return [...values,Live(),Created(),Released()];}`
	var extras strings.Builder
	extras.WriteString(`import type * as Types from "./api.kirsrc";import type {Native as Deep} from "./api.kirsrc";`)
	for _, p := range enumProfiles {
		extras.WriteString(strings.NewReplacer("$N", p.name, "$T", p.source).Replace(`
function Identity$N(value:Deep.E$N):Deep.E$N{return value;}
function Apply$N(action:Types.Native.Action$N,value:Deep.E$N):Deep.E$N{return action(value);}
function Extra$N(x:uint64,y:uint64):[2]uint64{const action:Types.Native.Action$N=Identity$N;let pair:Deep.Pair$N=[enumFromValue<Deep.E$N>($T(x)),enumFromValue<Deep.E$N>($T(y))];const row:Types.Native.Row$N={mode:Apply$N(action,pair[1]),pair:pair};pair[0]=pair[1];return [uint64(enumValue(row.mode)),uint64(enumValue(row.pair[0]))];}`))
	}
	extras.WriteString(`export function EvaluateExtra(x:uint64,y:uint64):[16]uint64{return [`)
	for _, p := range enumProfiles {
		fmt.Fprintf(&extras, "...Extra%s(x,y),", p.name)
	}
	extras.WriteString(`];}`)
	files["extras.kirsrc"] = extras.String()
	files["main.kirsrc"] = `import {Evaluate as Base} from "./worker.kirsrc";import {EvaluateExtra} from "./extras.kirsrc";import {EvaluateOwners} from "./owners.kirsrc";
function Evaluate(x:uint64,y:uint64):[86]uint64{const base=Base(x,y);const extra=EvaluateExtra(x,y);const owners=EvaluateOwners(x,y);return [...base,...extra,...owners];}
function result():int64{return int64(Evaluate(20,22)[63])+36;}`
	return files
}

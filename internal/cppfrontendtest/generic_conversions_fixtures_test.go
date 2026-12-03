package cppfrontendtest

import (
	"fmt"
	"math"
	"strings"
)

const genericConversionHelpers = `
export function Convert<I extends integer,F extends floating>(a:F,fallback:I):[3]I{const r=tryInteger<I>(a);return [r.value,r.ok?r.value:fallback,I(1)];}
export function Signed<I extends signedInteger,F extends floating>(a:F,fallback:I):[3]I{return Convert(a,fallback);}
export function Unsigned<I extends unsignedInteger,F extends floating>(a:F,fallback:I):[3]I{return Convert(a,fallback);}
export function Accepted<I extends integer,F extends floating>(a:F,shape:I):boolean{return tryInteger<I>(a).ok;}
export function Raw<I extends integer=int64,F extends floating=float64>(a:F,fallback:I):I{return tryInteger<I>(a).value;}
export function Cast<I extends integer,J extends integer>(a:J):I{I(a);return I(a);}
export function Shadow<I extends integer>(I:(x:int64)=>int64,seed:I):int64{return I(40);}
export function ShadowZero<I extends integer>(I:()=>int64,seed:I):int64{return I();}
export function ShadowTwo<I extends integer>(I:(x:int64,y:int64)=>int64,seed:I):int64{return I(20,22);}
export function FloatValues<S extends number>(a:S):{narrow:float32,wide:float64}{return {narrow:float32(a),wide:float64(a)};}
`

func genericConversionFiles() map[string]string {
	var core, root, fields, values strings.Builder
	core.WriteString(genericConversionHelpers)
	families := numericConstraintFamilies()
	for _, to := range families[:8] {
		fmt.Fprintf(&fields, "%s:%s,", to.name, to.name)
		fmt.Fprintf(&values, "%s:Cast<%s,S>(a),", to.name, to.name)
	}
	record := "{" + strings.TrimSuffix(fields.String(), ",") + "}"
	fmt.Fprintf(&core, "export function IntegerValues<S extends integer>(a:S):%s{return {%s};}", record, strings.TrimSuffix(values.String(), ","))
	root.WriteString(`import * as API from "./api.kirsrc";`)
	for _, from := range []string{"float32", "float64"} {
		for i, to := range families[:8] {
			helper := "Signed"
			if i >= 4 {
				helper = "Unsigned"
			}
			fmt.Fprintf(&root, `function RunChecked%s_%s(a:%s):{values:[7]%s,ok:boolean}{const fallback=%s(77);const general=API.Convert(a,fallback);const specific=API.%s(a,fallback);const raw:(a:%s,fallback:%s)=>%s=API.Raw;return {values:[...general,...specific,raw(a,fallback)],ok:API.Accepted(a,fallback)};}`, to.name, from, from, to.name, to.name, helper, from, to.name, to.name)
		}
	}
	for i, from := range families {
		if i < 8 {
			fmt.Fprintf(&root, `function RunNumeric%s(x:uint64):{integers:%s,floats:{narrow:float32,wide:float64}}{const a=%s;return {integers:API.IntegerValues(a),floats:API.FloatValues(a)};}`, from.name, record, orderedNumericDecode(from, "x"))
		} else {
			fmt.Fprintf(&root, `function RunNumeric%s(x:uint64):{narrow:float32,wide:float64}{const a=%s;return API.FloatValues(a);}`, from.name, orderedNumericDecode(from, "x"))
		}
	}
	root.WriteString(`function Legacy():int64{const raw=API.Raw;const one=(x:int64):int64=>x+2;const zero=():int64=>42;const two=(x:int64,y:int64):int64=>x+y;if(API.Shadow(one,0)!=42||API.ShadowZero(zero,0)!=42||API.ShadowTwo(two,0)!=42){return 0;}return raw(42.75,0);}function result():int64{return Legacy();}`)
	return map[string]string{"core.kirsrc": core.String(), "api.kirsrc": `export * from "./core.kirsrc";`, "main.kirsrc": root.String()}
}

func genericConversionInputs() []floatingClassificationInput {
	values := append([]floatingClassificationInput{}, floatingIntegerInputs()...)
	for _, row := range genericUpdateInputs() {
		values = append(values, floatingClassificationInput{row[0], uint32(row[1])})
	}
	for _, value := range []float64{float64(math.MaxFloat32), 0x1.ffffffp127, float64(math.SmallestNonzeroFloat32) / 2, 1 << 24, 1 << 53, 1 << 64} {
		for _, sign := range []float64{1, -1} {
			v := value * sign
			for _, x := range []float64{math.Nextafter(v, math.Inf(-1)), v, math.Nextafter(v, math.Inf(1))} {
				values = append(values, floatingClassificationInput{math.Float64bits(x), math.Float32bits(float32(x))})
			}
		}
	}
	return values
}

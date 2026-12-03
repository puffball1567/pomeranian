package cppfrontendtest

import (
	"fmt"
	"strings"
)

const numericTargetHelpers = `
export function Floating<F extends floating,S extends number>(a:S,shape:F):F{return F(a);}
export function Number<N extends number,I extends integer>(a:I,shape:N):N{return N(a);}
export function Identity<N extends number>(a:N):N{return N(a);}
export function Unit<N extends number>(shape:N):N{return N(1);}
export function FloatingUnit<F extends floating>(shape:F):F{return F(1);}
export function As<F extends floating=float64,S extends number=int64>(a:S):F{return F(a);}
export function Offset<F extends floating>(a:F,b:F=F(1)):F{return a+b;}
`

func numericTargetFiles() map[string]string {
	var s strings.Builder
	s.WriteString(`import * as API from "./api.kirsrc";`)
	families := numericConstraintFamilies()
	for _, to := range families[8:] {
		for _, from := range families {
			fmt.Fprintf(&s, "function Floating%sFrom%s(a:%s):%s{return API.Floating(a,%s(0));}", to.name, from.name, from.name, to.name, to.name)
		}
	}
	for _, to := range families {
		for _, from := range families[:8] {
			fmt.Fprintf(&s, "function Number%sFrom%s(a:%s):%s{return API.Number(a,%s(0));}", to.name, from.name, from.name, to.name, to.name)
		}
	}
	for _, f := range families {
		fmt.Fprintf(&s, "function Observe%s(a:%s):[2]%s{return [API.Identity(a),API.Unit(a)];}", f.name, f.name, f.name)
	}
	for _, f := range families[8:] {
		fmt.Fprintf(&s, "function Defaults%s(a:%s):[3]%s{const convert:(a:float64)=>%s=API.As;return [API.Offset(a),API.FloatingUnit(a),convert(float64(a))];}", f.name, f.name, f.name, f.name)
	}
	s.WriteString(`function Legacy():int64{const convert=API.As;return convert(42)==42.0?42:0;}function result():int64{return Legacy();}`)
	return map[string]string{"core.kirsrc": numericTargetHelpers, "api.kirsrc": `export * from "./core.kirsrc";`, "main.kirsrc": s.String()}
}

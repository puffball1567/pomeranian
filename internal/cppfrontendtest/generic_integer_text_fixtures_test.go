package cppfrontendtest

import (
	"fmt"
	"math/rand"
	"strings"
)

const genericIntegerTextHelpers = `
export function Format<I extends integer,B extends integer>(a:I,base:B):string{return formatInteger(a,base);}
export function Signed<I extends signedInteger,B extends integer>(a:I,base:B):string{return Format(a,base);}
export function Unsigned<I extends unsignedInteger,B extends integer>(a:I,base:B):string{return Format(a,base);}
export function Decimal<I extends integer=int64>(a:I):string{return formatInteger(a);}
export function Raw<I extends integer,B extends integer>(text:string,base:B,shape:I):I{return parseInteger<I>(text,base).value;}
export function Accepted<I extends integer,B extends integer>(text:string,base:B,shape:I):boolean{return parseInteger<I>(text,base).ok;}
export function Fallback<I extends integer,B extends integer>(text:string,base:B,fallback:I):I{const r=parseInteger<I>(text,base);return r.ok?r.value:fallback;}
export function DefaultParse<I extends integer=int64>(text:string):I{return parseInteger<I>(text).value;}
`

func genericIntegerTextFiles() map[string]string {
	var root strings.Builder
	root.WriteString(`import * as API from "./api.kirsrc";`)
	families := numericConstraintFamilies()[:8]
	for index, to := range families {
		specific := "Signed"
		if index >= 4 {
			specific = "Unsigned"
		}
		fmt.Fprintf(&root, `function Format%s(x:uint64,base:int64):{texts:[9]string,values:[10]%s,flags:[9]boolean}{const a=%s(x);const fmt:(a:%s,base:int8)=>string=API.Format;const decimal:(a:%s)=>string=API.Decimal;const parse:(text:string)=>%s=API.DefaultParse;`, to.name, to.name, to.name, to.name, to.name, to.name)
		var texts, values, flags []string
		for j, b := range families {
			call := fmt.Sprintf("API.Format(a,%s(base))", b.name)
			if j == 0 {
				call = "fmt(a,int8(base))"
			} else if j == 1 {
				call = fmt.Sprintf("API.%s(a,%s(base))", specific, b.name)
			}
			fmt.Fprintf(&root, "const t%d=%s;", j, call)
			texts = append(texts, fmt.Sprintf("t%d", j))
			values = append(values, fmt.Sprintf("API.Raw(t%d,%s(base),%s(0))", j, b.name, to.name))
			flags = append(flags, fmt.Sprintf("API.Accepted(t%d,%s(base),%s(0))", j, b.name, to.name))
		}
		root.WriteString("const dec=decimal(a);")
		texts = append(texts, "dec")
		values = append(values, "parse(dec)", fmt.Sprintf("API.Fallback(t0,base,%s(77))", to.name))
		flags = append(flags, fmt.Sprintf("API.Accepted(dec,10,%s(0))", to.name))
		fmt.Fprintf(&root, "return {texts:[%s],values:[%s],flags:[%s]};}", strings.Join(texts, ","), strings.Join(values, ","), strings.Join(flags, ","))
		fmt.Fprintf(&root, `function Parse%s(text:string,base:int64):{values:[9]%s,flags:[8]boolean}{`, to.name, to.name)
		values, flags = nil, nil
		for _, b := range families {
			values = append(values, fmt.Sprintf("API.Raw(text,%s(base),%s(0))", b.name, to.name))
			flags = append(flags, fmt.Sprintf("API.Accepted(text,%s(base),%s(0))", b.name, to.name))
		}
		values = append(values, fmt.Sprintf("API.Fallback(text,base,%s(77))", to.name))
		fmt.Fprintf(&root, "return {values:[%s],flags:[%s]};}", strings.Join(values, ","), strings.Join(flags, ","))
	}
	root.WriteString(`function Legacy():int64{const format=API.Decimal;const parse=API.DefaultParse;return parse(format(42));}function result():int64{return Legacy();}`)
	return map[string]string{"core.kirsrc": genericIntegerTextHelpers, "api.kirsrc": `export * from "./core.kirsrc";`, "main.kirsrc": root.String()}
}

func genericIntegerTextSeeds() []uint64 {
	values := []uint64{0, 1, 2, 3, 7, 8, 15, 16, 31, 32, 63, 64, 127, 128, 255, 256, 32767, 32768, 65535, 65536, 0x7fffffff, 0x80000000, 0xffffffff, 0x100000000, 0x7fffffffffffffff, 0x8000000000000000, ^uint64(0), ^uint64(0) - 1, 0x5555555555555555, 0xaaaaaaaaaaaaaaaa, 0x100000001, 0xffffffff00000000}
	rng := rand.New(rand.NewSource(361027))
	for i := 0; i < 32; i++ {
		values = append(values, rng.Uint64())
	}
	return values
}

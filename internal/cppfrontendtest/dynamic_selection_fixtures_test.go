package cppfrontendtest

import (
	"fmt"
	"math"
	"strings"
)

const selectionLiteralText = "literal\x00🐱owned-fallback-012345678901234567890"

func selectionLiteral(f collectionFixture) (string, collectionValue) {
	switch f.name {
	case "boolean":
		return "true", collectionToken(true)
	case "float32":
		return "-0.0", collectionToken(math.Float32frombits(1 << 31))
	case "float64":
		return "-0.0", collectionToken(math.Copysign(0, -1))
	case "string":
		return `"literal\0🐱owned-fallback-012345678901234567890"`, collectionToken(selectionLiteralText)
	default:
		return "7", f.values(7)[0]
	}
}

func dynamicSelectionSource() string {
	var source strings.Builder
	source.WriteString(dynamicCollectionSource())
	for _, f := range collectionFixtures() {
		fmt.Fprintf(&source, `
function Filter%[1]s(xs:Array<%[1]s>,needle:%[1]s):Array<%[1]s>{const target=needle;return filter(xs,(v:%[1]s,i:int64):boolean=>v==target||i%%2==1);}
function All%[1]s(xs:Array<%[1]s>):Array<%[1]s>{return filter(xs,(v:%[1]s):boolean=>true);}
function None%[1]s(xs:Array<%[1]s>):Array<%[1]s>{return filter(xs,(v:%[1]s):boolean=>false);}
function First%[1]s(xs:Array<%[1]s>,needle:%[1]s):{ok:boolean,value:%[1]s}{const target=needle;return find(xs,(v:%[1]s,i:int64):boolean=>v==target||i%%2==1);}
function Last%[1]s(xs:Array<%[1]s>,needle:%[1]s):{ok:boolean,value:%[1]s}{const target=needle;return findLast(xs,(v:%[1]s,i:int64):boolean=>v==target||i%%2==1);}
function FirstOr%[1]s(xs:Array<%[1]s>,needle:%[1]s):%[1]s{const target=needle;return findOr(xs,(v:%[1]s,i:int64):boolean=>v==target||i%%2==1,needle);}
function LastOr%[1]s(xs:Array<%[1]s>,needle:%[1]s):%[1]s{const target=needle;return findLastOr(xs,(v:%[1]s,i:int64):boolean=>v==target||i%%2==1,needle);}
function PlainFirst%[1]s(xs:Array<%[1]s>):{ok:boolean,value:%[1]s}{return find(xs,(v:%[1]s):boolean=>true);}
function PlainLast%[1]s(xs:Array<%[1]s>):{ok:boolean,value:%[1]s}{return findLast(xs,(v:%[1]s):boolean=>true);}
`, f.name)
		literal, _ := selectionLiteral(f)
		fmt.Fprintf(&source, "function Literal%s(xs:Array<%s>):%s{return findOr(xs,(v:%s):boolean=>false,%s);}\n", f.name, f.name, f.name, f.name, literal)
	}
	source.WriteString(`
function Even(v:int64):boolean{return v%2==0;}
function Never(v:int64):boolean{return false;}
function Maybe(xs:Array<int64>,flag:boolean):Array<int64>{const callback:(v:int64)=>boolean=flag?Even:null;return filter(xs,callback??Never);}
function NestedSelection(xs:Array<int64>):Array<int64>{const weights:Array<int64> = [2,3];const info={limit:0};return filter(xs,(v:int64):boolean=>{const saved=v;return find(weights,(w:int64):boolean=>w==saved).ok||saved<info.limit;});}
`)
	return source.String()
}

// Reference selection uses independent Go slices and ordinary value equality.
// Forward/reverse search stop explicitly; misses retain each type's zero value.
func dynamicSelectionExpected(row collectionInput) string {
	var out strings.Builder
	for _, f := range collectionFixtures() {
		values := f.values(row.seed)[:int(row.n)]
		needle := f.find(row.seed, row.missing)
		matches := func(i int) bool { return values[i].value == needle.value || i%2 == 1 }
		var filtered []collectionValue
		for i, v := range values {
			if matches(i) {
				filtered = append(filtered, v)
			}
		}
		for _, v := range [][]collectionValue{filtered, handwrittenGenericCopy(values), nil, values} {
			writeCollection(&out, v)
		}
		zero := f.values(0)[0]
		if f.name == "string" {
			zero = collectionToken("")
		}
		first, last := zero, zero
		firstOr, lastOr := needle, needle
		ok := false
		for i, v := range values {
			if matches(i) {
				first, firstOr, ok = v, v, true
				break
			}
		}
		for i := len(values) - 1; i >= 0; i-- {
			if matches(i) {
				last, lastOr = values[i], values[i]
				break
			}
		}
		flag := 0
		if ok {
			flag = 1
		}
		fmt.Fprint(&out, flag, " ", first.token, " ", flag, " ", last.token, " ", firstOr.token, " ", lastOr.token, " ")
		plainFirst, plainLast := zero, zero
		present := 0
		if len(values) > 0 {
			plainFirst, plainLast, present = values[0], values[len(values)-1], 1
		}
		_, literal := selectionLiteral(f)
		fmt.Fprint(&out, present, " ", plainFirst.token, " ", present, " ", plainLast.token, " ", literal.token, " ")
	}
	values := collectionFixtures()[3].values(row.seed)[:int(row.n)]
	var even, nested []collectionValue
	for _, v := range values {
		n := v.value.(int64)
		if !row.missing && n%2 == 0 {
			even = append(even, v)
		}
		if n < 0 || n == 2 || n == 3 {
			nested = append(nested, v)
		}
	}
	writeCollection(&out, even)
	writeCollection(&out, nested)
	out.WriteByte('\n')
	return out.String()
}

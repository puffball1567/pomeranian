package cppfrontendtest

import (
	"fmt"
	"strconv"
	"strings"
)

const algorithmTextSuffix = "\x00🐱owned-result-012345678901234567890123456789"

func dynamicAlgorithmsSource() string {
	var source strings.Builder
	source.WriteString(dynamicCollectionSource())
	for _, f := range collectionFixtures() {
		fmt.Fprintf(&source, `
function Map%[1]s(values:Array<%[1]s>,needle:%[1]s):Array<%[1]s>{const target=needle;const change=(v:%[1]s,i:int64):%[1]s=>i%%2==0?v:target;return map(values,change);}
function Clone%[1]s(values:Array<%[1]s>):Array<%[1]s>{return map(values,(v:%[1]s):%[1]s=>v);}
function Text%[1]s(values:Array<%[1]s>,needle:%[1]s):Array<string>{const target=needle;return map(values,(v:%[1]s,i:int64):string=>formatInteger(i)+(v==target?"=yes":"=no")+"\0🐱owned-result-012345678901234567890123456789");}
function Pred%[1]s(values:Array<%[1]s>,needle:%[1]s):[5]int64{const target=needle;const predicate=(v:%[1]s,i:int64):boolean=>v==target&&i%%2==0;return [every(values,predicate)?1:0,some(values,predicate)?1:0,findIndex(values,predicate),findLastIndex(values,predicate),countIf(values,predicate)];}
function Fold%[1]s(values:Array<%[1]s>,needle:%[1]s):[2]uint64{const target=needle;const fold=(a:uint64,v:%[1]s,i:int64):uint64=>a*uint64(7)+uint64(v==target?i+1:0);return [reduce(values,fold,3),reduceRight(values,fold,3)];}
function Last%[1]s(values:Array<%[1]s>,fallback:%[1]s):%[1]s{return reduce(values,(a:%[1]s,v:%[1]s):%[1]s=>v,fallback);}
`, f.name)
	}
	source.WriteString(`
function Identity(value:int64):int64{return value;}
function Negative(value:int64):int64{return -value;}
function Coalesced(values:Array<int64>,use:boolean):Array<int64>{const callback:(v:int64)=>int64=use?Identity:null;return map(values,callback??Negative);}
function Selected(values:Array<int64>,use:boolean):Array<int64>{return map(values,use?Identity:Negative);}
function Nested(values:Array<int64>):Array<int64>{const suffix:Array<int64> = [2,3];const info={offset:7};const plus=(n:int64):int64=>n+info.offset;return map(values,(n:int64,i:int64):int64=>{const saved=n;return reduce(suffix,(s:int64,v:int64):int64=>s+v+saved,plus(i));});}
`)
	return source.String()
}

func dynamicAlgorithmsExpected(row collectionInput) string {
	var out strings.Builder
	for _, f := range collectionFixtures() {
		values := f.values(row.seed)[:int(row.n)]
		needle := f.find(row.seed, row.missing)
		var changed, words []collectionValue
		all, any, first, last, count := true, false, int64(-1), int64(-1), int64(0)
		left, right := uint64(3), uint64(3)
		fallback := needle
		for i, v := range values {
			item := v
			if i%2 != 0 {
				item = needle
			}
			changed = append(changed, item)
			equal := v.value == needle.value
			match := equal && i%2 == 0
			all = all && match
			any = any || match
			if match {
				if first < 0 {
					first = int64(i)
				}
				last = int64(i)
				count++
			}
			term := uint64(0)
			word := "=no"
			if equal {
				term = uint64(i + 1)
				word = "=yes"
			}
			left = left*7 + term
			words = append(words, collectionToken(strconv.Itoa(i)+word+algorithmTextSuffix))
			fallback = v
		}
		for i := len(values) - 1; i >= 0; i-- {
			term := uint64(0)
			if values[i].value == needle.value {
				term = uint64(i + 1)
			}
			right = right*7 + term
		}
		for _, result := range [][]collectionValue{changed, handwrittenGenericCopy(values), words, values} {
			writeCollection(&out, result)
		}
		flagAll, flagAny := 0, 0
		if all {
			flagAll = 1
		}
		if any {
			flagAny = 1
		}
		fmt.Fprint(&out, flagAll, " ", flagAny, " ", first, " ", last, " ", count, " ", left, " ", right, " ", fallback.token, " ")
	}
	values := collectionFixtures()[3].values(row.seed)[:int(row.n)]
	var mapped, nested []collectionValue
	for _, v := range values {
		n := v.value.(int64)
		if row.missing {
			n = -n
		}
		mapped = append(mapped, collectionToken(n))
	}
	for i, v := range values {
		nested = append(nested, collectionToken(int64(i)+7+2+3+2*v.value.(int64)))
	}
	writeCollection(&out, mapped)
	writeCollection(&out, mapped)
	writeCollection(&out, nested)
	out.WriteByte('\n')
	return out.String()
}

package cppfrontendtest

import (
	"fmt"
	"strconv"
	"strings"
)

const flatMapTextSuffix = "\x00🐱flatmap-owned-012345678901234567890"

func dynamicFlatMapSource() string {
	var source strings.Builder
	source.WriteString(dynamicCollectionSource())
	for _, input := range collectionFixtures() {
		fmt.Fprintf(&source, `
function Identity%[1]s(xs:Array<%[1]s>):Array<%[1]s>{return flatMap(xs,(v:%[1]s):Array<%[1]s> => [v]);}
function Fixed%[1]s(xs:Array<%[1]s>):Array<%[1]s>{return flatMap(xs,(v:%[1]s,i:int64):[2]%[1]s=>[v,v]);}
function Empty%[1]s(xs:Array<%[1]s>):Array<%[1]s>{return flatMap(xs,(v:%[1]s):[0]%[1]s=>[]);}
function Words%[1]s(xs:Array<%[1]s>,needle:%[1]s):Array<string>{const target=needle;return flatMap(xs,(v:%[1]s,i:int64):[1]string=>[formatInteger(i)+(v==target?"yes":"no")+"\0🐱flatmap-owned-012345678901234567890"]);}
`, input.name)
		for _, output := range collectionFixtures() {
			value := strings.ReplaceAll(output.items[0], "seed", "derived")
			next := strings.ReplaceAll(output.items[0], "seed", "(derived+uint64(1))")
			fmt.Fprintf(&source, `
function Expand%[1]s%[2]s(xs:Array<%[1]s>,needle:%[1]s,seed:uint64):Array<%[2]s>{
 const target=needle;const basis=seed;
 return flatMap(xs,(v:%[1]s,i:int64):Array<%[2]s> => {
  const derived=basis+uint64(i)+(v==target?uint64(1):uint64(0));
  if(i%%3==0){return [];}if(i%%3==1){return [%[3]s];}return [%[3]s,%[4]s];
 });
}
`, input.name, output.name, value, next)
		}
	}
	source.WriteString(`
function One(v:int64):Array<int64>{return [v];}
function None(v:int64):Array<int64>{return [];}
function Coalesced(xs:Array<int64>,use:boolean):Array<int64>{const cb:(v:int64)=>Array<int64> = use?One:null;return flatMap(xs,cb??None);}
function Nested(xs:Array<int64>):Array<int64>{const offsets:Array<int64> = [2,3];return flatMap(xs,(v:int64):Array<int64> => {const saved=v;return flatMap(offsets,(n:int64):[2]int64=>[saved,n]);});}
`)
	return source.String()
}

func flatMapExpansion(row collectionInput, values []collectionValue, needle collectionValue, output collectionFixture) []collectionValue {
	var result []collectionValue
	for i, value := range values {
		derived := row.seed + uint64(i)
		if value.value == needle.value {
			derived++
		}
		for j := 0; j < i%3; j++ {
			result = append(result, output.values(derived + uint64(j))[0])
		}
	}
	return result
}

func dynamicFlatMapExpected(row collectionInput) string {
	var out strings.Builder
	for _, f := range collectionFixtures() {
		values, needle := f.values(row.seed)[:int(row.n)], f.find(row.seed, row.missing)
		var fixed, words []collectionValue
		for i, v := range values {
			fixed = append(fixed, v, v)
			suffix := "no"
			if v.value == needle.value {
				suffix = "yes"
			}
			words = append(words, collectionToken(strconv.Itoa(i)+suffix+flatMapTextSuffix))
		}
		for _, a := range [][]collectionValue{handwrittenGenericCopy(values), fixed, nil, words} {
			writeCollection(&out, a)
		}
		for _, idx := range []int{11, 7} {
			writeCollection(&out, flatMapExpansion(row, values, needle, collectionFixtures()[idx]))
		}
		writeCollection(&out, values)
	}
	values := collectionFixtures()[3].values(row.seed)[:int(row.n)]
	if row.missing {
		writeCollection(&out, nil)
	} else {
		writeCollection(&out, values)
	}
	var nested []collectionValue
	for _, v := range values {
		nested = append(nested, v, collectionToken(int64(2)), v, collectionToken(int64(3)))
	}
	writeCollection(&out, nested)
	out.WriteByte('\n')
	return out.String()
}

func flatMapCrossInputs() []collectionInput {
	var rows []collectionInput
	for _, seed := range []uint64{0, ^uint64(0), 0x8000000000000000, 0x7ff800007fc00001, 0x80000000} {
		for _, n := range []uint32{0, 1, 2, 5} {
			for _, missing := range []bool{false, true} {
				rows = append(rows, collectionInput{seed: seed, n: n, missing: missing})
			}
		}
	}
	return rows
}

package cppfrontendtest

import (
	"fmt"
	"math/rand"
	"strings"
)

const genericLoopHelpers = `
function Copy<T extends comparable>(values:Array<T>):Array<T>{let result:Array<T> = [];for(const value of values){result=append(result,value);}return result;}
function Relay<U extends comparable>(values:Array<U>):Array<U>{return Copy(values);}
function Entries<T extends comparable>(values:Array<T>,needle:T):Array<T>{let result:Array<T> = [];for(let [index,value] of values.entries()){index+=7;if(index%2==0){continue;}value=needle;result=append(result,value);}return result;}
function Snapshot<T extends comparable>(values:Array<T>,needle:T):Array<T>{let result:Array<T> = [];for(const value of values){values=append(values,needle);values=arrayWrite(values,0,needle).value;result=append(result,value);}return concat(result,values);}
function First<T extends comparable>(values:Array<T>):Array<T>{for(const value of values){return [value];}return [];}
function Nested<T extends comparable>(values:Array<T>):Array<T>{let result:Array<T> = [];outer:for(const [i,value] of values.entries()){for(const [j,other] of values.entries()){if(j==0){continue;}if(i>1){break outer;}if(j>2){continue outer;}result=append(result,other);}}return result;}
function Count<T extends comparable>(values:Array<T>,needle:T):int64{let count=0;for(const value of values){if(value==needle){count++;}}return count;}
function FirstOr<T extends comparable>(values:Array<T>,fallback:T):T{for(const value of values){return value;}return fallback;}
function SumWhile<T extends integer>(values:Array<T>,seed:T):T{let sum=seed;let i=0;while(i<values.length){sum+=arrayRead(values,i).value;i++;}return sum;}
function SumFor<T extends integer>(values:Array<T>,seed:T):T{let sum=seed;for(const value of values){sum+=value;}return sum;}
function SumFixed<T extends integer>(values:[2]T,seed:T):T{let sum=seed;for(const value of values){sum+=value;}return sum;}
function Signed<T extends signedInteger>(values:Array<T>,seed:T):T{return SumFor(values,seed);}
function Unsigned<T extends unsignedInteger>(values:Array<T>,seed:T):T{return SumFor(values,seed);}
function Equal<T extends comparable>(left:T,right:T):boolean{return left==right;}
function TextShapes(left:string,right:string):int64{
 const a:[2]string=[left,"tail"];const b:[2]string=[right,"tail"];
 const x:{text:string}={text:left};const y:{text:string}={text:right};
 return (Equal(left,right)?1:0)+(Equal(a,b)?2:0)+(Equal(x,y)?4:0);
}
`

func genericLoopSource() string { return dynamicCollectionSource() + genericLoopHelpers }

// Inputs are unique in every field used by this test. Include each explicit
// IEEE bit pattern at every length and both needle choices before random data.
func genericLoopInputs() []collectionInput {
	seen := map[collectionInput]bool{}
	var rows []collectionInput
	add := func(row collectionInput) {
		if !seen[row] {
			seen[row] = true
			rows = append(rows, row)
		}
	}
	for _, v := range floatingClassificationInputs()[:16] {
		for n := uint32(0); n <= 5; n++ {
			for _, missing := range []bool{false, true} {
				add(collectionInput{seed: v.wide, n: n, missing: missing})
				add(collectionInput{seed: uint64(v.narrow), n: n, missing: missing})
			}
		}
	}
	rng := rand.New(rand.NewSource(819371))
	for len(rows) < 1024 {
		add(collectionInput{seed: rng.Uint64(), n: uint32(rng.Intn(6)), missing: rng.Intn(2) != 0})
	}
	return rows
}

// Independent Go algorithms model value arrays with explicit copies, rather
// than relying on Go slices' aliasing or reproducing generated C++ internals.
func handwrittenGenericCopy[T any](values []T) []T {
	var out []T
	for _, value := range append([]T(nil), values...) {
		out = append(out, value)
	}
	return out
}

func handwrittenGenericCount[T comparable](values []T, needle T) int64 {
	var count int64
	for _, value := range values {
		if value == needle {
			count++
		}
	}
	return count
}

func handwrittenGenericSum[T fixedInteger](values []collectionValue, seed uint64) collectionValue {
	sum := T(seed)
	for _, value := range values {
		sum += value.value.(T)
	}
	return collectionToken(sum)
}

func genericIntegerSum(f collectionFixture, values []collectionValue, seed uint64) collectionValue {
	switch f.name {
	case "int8":
		return handwrittenGenericSum[int8](values, seed)
	case "int16":
		return handwrittenGenericSum[int16](values, seed)
	case "int32":
		return handwrittenGenericSum[int32](values, seed)
	case "int64":
		return handwrittenGenericSum[int64](values, seed)
	case "uint8":
		return handwrittenGenericSum[uint8](values, seed)
	case "uint16":
		return handwrittenGenericSum[uint16](values, seed)
	case "uint32":
		return handwrittenGenericSum[uint32](values, seed)
	default:
		return handwrittenGenericSum[uint64](values, seed)
	}
}

func genericLoopExpected(row collectionInput) string {
	var out strings.Builder
	for fi, f := range collectionFixtures() {
		values := f.values(row.seed)[:int(row.n)]
		needle := f.find(row.seed, row.missing)
		copied := handwrittenGenericCopy(values)
		var entries, history, nested []collectionValue
		for i := range values {
			if (i+7)%2 != 0 {
				entries = append(entries, needle)
			}
		}
		working := handwrittenGenericCopy(values)
		for _, value := range handwrittenGenericCopy(values) {
			working = append(handwrittenGenericCopy(working), needle)
			working[0] = needle
			history = append(history, value)
		}
		snapshot := append(history, working...)
		var first []collectionValue
		fallback := needle
		if len(values) != 0 {
			first = []collectionValue{values[0]}
			fallback = values[0]
		}
	outer:
		for i := range values {
			for j, other := range values {
				if j == 0 {
					continue
				}
				if i > 1 {
					break outer
				}
				if j > 2 {
					continue outer
				}
				nested = append(nested, other)
			}
		}
		for _, v := range [][]collectionValue{copied, entries, snapshot, first, nested, values} {
			writeCollection(&out, v)
		}
		raw := make([]any, len(values))
		for i, v := range values {
			raw[i] = v.value
		}
		fmt.Fprint(&out, handwrittenGenericCount(raw, needle.value), " ", fallback.token, " ")
		if fi < 8 {
			sum := genericIntegerSum(f, values, row.seed).token
			fixed := genericIntegerSum(f, []collectionValue{f.values(row.seed)[0], needle}, row.seed).token
			fmt.Fprint(&out, sum, " ", sum, " ", sum, " ", fixed, " ")
		}
		if f.name == "string" {
			score := 0
			if values := f.values(row.seed); values[0].value == needle.value {
				score = 7
			}
			fmt.Fprint(&out, score, " ")
		}
	}
	out.WriteByte('\n')
	return out.String()
}

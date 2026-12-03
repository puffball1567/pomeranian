package cppfrontendtest

import (
	"fmt"
	"strings"
)

func dynamicValuesSource() string {
	var out strings.Builder
	out.WriteString(dynamicCollectionSource())
	out.WriteString(`
function Choose<T>(flag:boolean,left:Array<T>,right:Array<T>):Array<T>{return flag?left:right;}
function NestedChoice<T>(flag:boolean,left:Array<T>,right:Array<T>):Array<T>{return flag?(left.length>2?left:toReversed(right)):concat(right,left);}
function ChangedChoice<T>(flag:boolean,left:Array<T>,right:Array<T>,value:T):Array<T>{let chosen=flag?left:right;chosen=arrayWrite(chosen,0,value).value;return chosen;}
function ContextualChoice(flag:boolean):Array<string>{return flag?[]:["owned\0🐱-012345678901234567890"];}
`)
	for _, f := range collectionFixtures() {
		fmt.Fprintf(&out, "function ConditionalChunk%s(xs:Array<%s>):Array<%s>{return flatMap(xs,(v:%s,i:int64):Array<%s> => i%%2==0?[v]:[]);}\n", f.name, f.name, f.name, f.name, f.name)
		fmt.Fprintf(&out, "function Fresh%s(flag:boolean,seed:uint64,n:uint32):Array<%s>{return flag?Make%s(seed,n):Make%s(seed^uint64(159),uint32(5)-n);}\n", f.name, f.name, f.name, f.name)
		if f.name == "float32" || f.name == "float64" {
			continue
		}
		fmt.Fprintf(&out, `
function Default%[1]s(xs:Array<%[1]s>):Array<%[1]s>{return toSorted(xs);}
function SortChoice%[1]s(flag:boolean,left:Array<%[1]s>,right:Array<%[1]s>):Array<%[1]s>{return toSorted(flag?left:right);}
function ChoiceSort%[1]s(flag:boolean,left:Array<%[1]s>,right:Array<%[1]s>):Array<%[1]s>{return flag?toSorted(left):toReversed(right);}
`, f.name)
	}
	return out.String()
}

// The oracle uses explicit value copies at each selection and update, rather
// than Go slice aliases. Branching and sorting are handwritten Go operations.
func dynamicValuesExpected(row collectionInput) string {
	var out strings.Builder
	for _, f := range collectionFixtures() {
		left := f.values(row.seed)[:int(row.n)]
		right := f.values(row.seed ^ 159)[:5-int(row.n)]
		chosen := handwrittenGenericCopy(right)
		if row.missing {
			chosen = handwrittenGenericCopy(left)
		}
		nested := append(handwrittenGenericCopy(right), left...)
		if row.missing {
			if len(left) > 2 {
				nested = handwrittenGenericCopy(left)
			} else {
				nested = reverseCollection(right)
			}
		}
		changed := handwrittenGenericCopy(chosen)
		if len(changed) > 0 {
			changed[0] = f.find(row.seed, row.missing)
		}
		var chunk []collectionValue
		for i, v := range left {
			if i%2 == 0 {
				chunk = append(chunk, v)
			}
		}
		for _, values := range [][]collectionValue{chosen, nested, changed, chosen, chunk, left, right} {
			writeCollection(&out, values)
		}
		if f.name != "float32" && f.name != "float64" {
			sortedLeft := dynamicSortReference(left, func(_ int, v collectionValue) any { return v.value })
			sortedChoice := dynamicSortReference(chosen, func(_ int, v collectionValue) any { return v.value })
			branchSorted := reverseCollection(right)
			if row.missing {
				branchSorted = sortedLeft
			}
			for _, values := range [][]collectionValue{sortedLeft, sortedChoice, branchSorted} {
				writeCollection(&out, values)
			}
		}
	}
	var literal []collectionValue
	if !row.missing {
		literal = []collectionValue{collectionToken("owned\x00🐱-012345678901234567890")}
	}
	writeCollection(&out, literal)
	out.WriteByte('\n')
	return out.String()
}

func reverseCollection(values []collectionValue) []collectionValue {
	result := handwrittenGenericCopy(values)
	for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
		result[i], result[j] = result[j], result[i]
	}
	return result
}

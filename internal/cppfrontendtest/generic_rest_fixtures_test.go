package cppfrontendtest

import (
	"fmt"
	"strings"
)

const genericRestHelpers = `
function Gather<T>(...values:Array<T>):Array<T>{return values;}
function Forward<U>(...values:Array<U>):Array<U>{return Gather(...values);}
function Fixed<T>(head:T,...values:Array<T>):Array<T>{return Gather(head,...values);}
function Different<U,T>(tag:U,...values:Array<T>):Array<T>{return Gather<T>(...values);}
function EmptyFor<T>(head:T,...values:Array<T>):Array<T>{return Gather<T>();}
function Recurse<T>(n:int64,...values:Array<T>):Array<T>{if(n==0){return Gather(...values);}return Recurse(n-1,...values);}
function RestChanged<T>(replacement:T,...values:Array<T>):Array<T>{values=arrayWrite(values,0,replacement).value;return append(values,replacement);}
function Ignore<T>(...values:Array<T>):void{len(values);}
function Matches<T extends comparable>(needle:T,...values:Array<T>):int64{let count=0;for(const value of values){if(value==needle){count++;}}return count;}
`

func genericRestSource() string {
	var source strings.Builder
	source.WriteString(dynamicCollectionSource())
	source.WriteString(genericRestHelpers)
	for _, f := range collectionFixtures() {
		fmt.Fprintf(&source, "function Rest%s(seed:uint64,n:uint32):{", f.name)
		for _, field := range []string{"input", "inferred", "explicit", "fixed", "forwarded", "recursive", "changed", "empty", "contextEmpty", "multiple"} {
			fmt.Fprintf(&source, "%s:Array<%s>,", field, f.name)
		}
		fmt.Fprintf(&source, `count:int64}{const xs=Make%s(seed,n);const needle=Needle%s(seed,true);
Ignore<%s>();Ignore(...xs);const discard=():void=>Ignore(...xs);discard();
return {input:xs,inferred:Gather(...[],...xs,...[]),explicit:Gather<%s>(...[],...xs,needle),fixed:Fixed(needle,...xs),forwarded:Forward(...xs),recursive:Recurse(2,...xs),changed:RestChanged(needle,...xs),empty:EmptyFor(needle),contextEmpty:Fixed(needle),multiple:Different<boolean,%s>(true,...xs),count:Matches(needle,...xs)};}
`, f.name, f.name, f.name, f.name, f.name)
	}
	return source.String()
}

// Go's variadic slices alias their caller, so the reference explicitly copies
// them to model Pomeranian's independent owning array values.
func handwrittenGenericRest[T any](values ...T) []T {
	return append([]T(nil), values...)
}

func genericRestExpected(f collectionFixture, seed uint64, n uint32, out *strings.Builder) {
	values := f.values(seed)[:n]
	needle := f.find(seed, true)
	inferred := handwrittenGenericRest(values...)
	explicit := handwrittenGenericRest(append(handwrittenGenericRest(values...), needle)...)
	fixed := handwrittenGenericRest(append([]collectionValue{needle}, values...)...)
	changed := handwrittenGenericRest(values...)
	if len(changed) != 0 {
		changed[0] = needle
	}
	changed = append(changed, needle)
	for _, array := range [][]collectionValue{values, inferred, explicit, fixed, handwrittenGenericRest(values...), handwrittenGenericRest(values...), changed, nil, {needle}, handwrittenGenericRest(values...)} {
		writeCollection(out, array)
	}
	var raw []any
	for _, v := range values {
		raw = append(raw, v.value)
	}
	fmt.Fprint(out, handwrittenGenericCount(raw, needle.value), " ")
}

const genericRestEffectsSource = genericRestHelpers + `
function Mark(n:int64):int64{return n;}
function Trace():uint64{return 0;}
function Reset():void{}
function Pair():Array<int64>{return [Mark(3),Mark(4)];}
function Empty():Array<int64>{Mark(6);return [];}
function Score(seed:int64,...values:Array<int64>):int64{let total=seed;for(const [i,value] of values.entries()){total+=value*(i+1);}return total;}
function Order():uint64{Reset();const xs=Gather(...[],Mark(1),Mark(2),...Pair(),Mark(5),...Empty(),Mark(7));return Trace()*1000+uint64(Score(0,...xs));}
function FixedOrder():uint64{Reset();const xs=Fixed(Mark(1),...[],Mark(2),...Pair(),Mark(5),...Empty(),Mark(7));return Trace()*1000+uint64(Score(0,...xs));}
function Narrow():int64{const xs=Gather<uint8>(0,255,...[],1);const ys=Fixed(uint8(7),0,255);return int64(arrayRead(xs,1).value)+int64(arrayRead(ys,2).value)+len(Gather<uint8>())+len(Fixed(uint8(0)));}
function Shapes():int64{const words:Array<string> = ["a\0🐱","owned-012345678901234567890"];const pair:[2]string=["first","second"];const row:{words:[2]string,code:int64}={words:pair,code:7};const a=Gather(pair,pair);const b=Gather(row,...[]);const c=Gather(...words);const copied=RestChanged("different",...words);return len(a)*100+len(b)*10+len(c)+len(arrayRead(copied,0).value)+len(arrayRead(c,0).value)+len(arrayRead(b,0).value.words[1]);}
function Literal():int64{return len(Gather(1,2,3))+len(Gather(...[],true,false))+len(Gather(...["first","second"]))+len(Different(1,"a","b"));}
function result():int64{return Narrow();}`

package cppfrontendtest

import (
	"fmt"
	"strings"
)

const genericCollectionHelpers = `
export function Identity<T>(v:T):T{return v;}
export function Last<T extends comparable>(a:T,v:T):T{return v;}
export function First<T extends comparable>(a:T,v:T):T{return a;}
export function Predicate<T extends comparable>(v:T,i:int64):boolean{return i%3!=1;}
export function Ignore<T extends comparable>(v:T):void{}
export function Pair<T extends comparable>(v:T):[2]T{return [v,v];}
export function Chunk<T extends comparable>(v:T):Array<T>{return [v,v];}
export function EmptyChunk<T extends comparable>(v:T):[0]T{return [];}
export function RecordStep<T extends comparable>(a:{value:T,count:int64},v:T,i:int64):{value:T,count:int64}{return {value:v,count:a.count+1};}
export function ArrayStep<T extends comparable>(a:Array<T>,v:T):Array<T>{return append(a,v);}
export function PairStep<T extends comparable>(a:[2]T,v:T):[2]T{return [a[1],v];}
export function FunctionStep<T extends comparable>(a:(v:T)=>T,v:T):(v:T)=>T{return a;}
export function Build<T extends comparable>(a:T,b:T,n:uint32):Array<T>{let xs:Array<T>=[];for(let i:uint32=0;i<n;i++){xs=append(xs,i%uint32(2)==uint32(0)?a:b);}return xs;}
export function Clone<T extends comparable>(xs:Array<T>):Array<T>{return map(xs,Identity<T>);}
export function Filtered<T extends comparable>(xs:Array<T>):Array<T>{return filter(xs,Predicate<T>);}
export function Fixed<T extends comparable>(xs:Array<T>):Array<T>{return flatMap(xs,Pair<T>);}
export function Expanded<T extends comparable>(xs:Array<T>):Array<T>{return flatMap(xs,Chunk<T>);}
export function Empty<T extends comparable>(xs:Array<T>):Array<T>{return flatMap(xs,EmptyChunk<T>);}
export function Left<T extends comparable>(xs:Array<T>,seed:T):T{return reduce(xs,Last<T>,seed);}
export function Right<T extends comparable>(xs:Array<T>,seed:T):T{return reduceRight(xs,Last<T>,seed);}
export function Fallback<T extends comparable>(xs:Array<T>,callback:(a:T,v:T)=>T,seed:T):T{return reduce(xs,callback??First<T>,seed);}
export function RecordFold<T extends comparable>(xs:Array<T>,seed:T):{value:T,count:int64}{return reduce(xs,RecordStep<T>,{value:seed,count:0});}
export function ArrayFold<T extends comparable>(xs:Array<T>,seed:Array<T>):Array<T>{return reduce(xs,ArrayStep<T>,seed);}
export function PairFold<T extends comparable>(xs:Array<T>,seed:[2]T):[2]T{return reduce(xs,PairStep<T>,seed);}
export function FunctionFold<T extends comparable>(xs:Array<T>,seed:(v:T)=>T):(v:T)=>T{return reduce(xs,FunctionStep<T>,seed);}
export function Found<T extends comparable>(xs:Array<T>):{ok:boolean,value:T}{return find(xs,Predicate<T>);}
export function FoundLast<T extends comparable>(xs:Array<T>):{ok:boolean,value:T}{return findLast(xs,Predicate<T>);}
export function Or<T extends comparable>(xs:Array<T>,seed:T):T{return findOr(xs,Predicate<T>,seed);}
export function OrLast<T extends comparable>(xs:Array<T>,seed:T):T{return findLastOr(xs,Predicate<T>,seed);}
export function Stats<T extends comparable>(xs:Array<T>):[5]int64{forEach(xs,Ignore<T>);return [every(xs,Predicate<T>)?1:0,some(xs,Predicate<T>)?1:0,findIndex(xs,Predicate<T>),findLastIndex(xs,Predicate<T>),countIf(xs,Predicate<T>)];}
export function FixedFind<T extends comparable>(xs:[4]T):T{return findOr(xs,Predicate<T>,xs[0]);}
export function KeySort<T extends integer>(xs:Array<T>):Array<T>{return toSortedBy(xs,Identity<T>);}
export function FixedKeySort<T extends integer>(xs:[4]T):[4]T{return toSortedBy(xs,Identity<T>);}
export function Compare<T extends signedInteger>(a:T,b:T):T{return a<b?T(-1):(a>b?T(1):T(0));}
export function Sort<T extends signedInteger>(xs:Array<T>):Array<T>{return toSorted(xs,Compare<T>);}
export function FixedSort<T extends signedInteger>(xs:[4]T):[4]T{return toSorted(xs,Compare<T>);}
`

var genericCollectionArrays = []string{"input", "copy", "filtered", "fixed", "expanded", "empty", "accumulated"}

func genericCollectionFiles() map[string]string {
	var s strings.Builder
	s.WriteString(`import * as API from "./api.kirsrc";`)
	for i, f := range collectionFixtures() {
		fmt.Fprintf(&s, `function Run%s(x:uint64,y:uint64,n:uint32,flag:boolean):{`, f.name)
		for _, name := range genericCollectionArrays {
			fmt.Fprintf(&s, "%s:Array<%s>,", name, f.name)
		}
		fmt.Fprintf(&s, `scalars:[8]%s,pair:[2]%s,metrics:[8]int64}{const a:%s=%s;const b:%s=%s;const xs=API.Build(a,b,n);const seed:Array<%s>=[a,b];const cb:(a:%s,v:%s)=>%s=flag?API.Last<%s>:null;const rec=API.RecordFold(xs,a);const found=API.Found(xs);const last=API.FoundLast(xs);const fn=API.FunctionFold(xs,API.Identity<%s>);const stats=API.Stats(xs);return {input:xs,copy:API.Clone(xs),filtered:API.Filtered(xs),fixed:API.Fixed(xs),expanded:API.Expanded(xs),empty:API.Empty(xs),accumulated:API.ArrayFold(xs,seed),scalars:[API.Left(xs,a),API.Right(xs,b),API.Fallback(xs,cb,a),rec.value,API.Or(xs,b),API.OrLast(xs,a),fn(b),API.FixedFind([a,b,a,b])],pair:API.PairFold(xs,[a,b]),metrics:[...stats,rec.count,found.ok?1:0,last.ok?1:0]};}`, f.name, f.name, f.name, strings.ReplaceAll(f.items[0], "seed", "x"), f.name, strings.ReplaceAll(f.items[0], "seed", "y"), f.name, f.name, f.name, f.name, f.name, f.name)
		// Observe missing/default find values separately from their presence flags.
		fmt.Fprintf(&s, `function Find%s(x:uint64,y:uint64,n:uint32):[2]%s{const a:%s=%s;const b:%s=%s;const xs=API.Build(a,b,n);return [API.Found(xs).value,API.FoundLast(xs).value];}`, f.name, f.name, f.name, strings.ReplaceAll(f.items[0], "seed", "x"), f.name, strings.ReplaceAll(f.items[0], "seed", "y"))
		if i < 8 {
			fmt.Fprintf(&s, `function Keys%s(x:uint64,y:uint64,n:uint32):Array<%s>{const a:%s=%s;const b:%s=%s;return API.KeySort(API.Build(a,b,n));}function FixedKeys%s(x:uint64,y:uint64):[4]%s{const a:%s=%s;const b:%s=%s;return API.FixedKeySort([a,b,a,b]);}`, f.name, f.name, f.name, strings.ReplaceAll(f.items[0], "seed", "x"), f.name, strings.ReplaceAll(f.items[0], "seed", "y"), f.name, f.name, f.name, strings.ReplaceAll(f.items[0], "seed", "x"), f.name, strings.ReplaceAll(f.items[0], "seed", "y"))
		}
		if i < 4 {
			fmt.Fprintf(&s, `function Sorted%s(x:uint64,y:uint64,n:uint32):Array<%s>{const a:%s=%s;const b:%s=%s;return API.Sort(API.Build(a,b,n));}function FixedSorted%s(x:uint64,y:uint64):[4]%s{const a:%s=%s;const b:%s=%s;return API.FixedSort([a,b,a,b]);}`, f.name, f.name, f.name, strings.ReplaceAll(f.items[0], "seed", "x"), f.name, strings.ReplaceAll(f.items[0], "seed", "y"), f.name, f.name, f.name, strings.ReplaceAll(f.items[0], "seed", "x"), f.name, strings.ReplaceAll(f.items[0], "seed", "y"))
		}
	}
	s.WriteString(`function result():int64{const xs:Array<int64>=[20,22];return API.Left(xs,0)+20;}`)
	return map[string]string{"core.kirsrc": genericCollectionHelpers, "api.kirsrc": `export * from "./core.kirsrc";`, "main.kirsrc": s.String()}
}

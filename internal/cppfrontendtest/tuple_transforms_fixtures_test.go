package cppfrontendtest

import "strings"

func tupleTransformsFiles() map[string]string {
	var source strings.Builder
	source.WriteString(`function Transform<T extends comparable>(pair:[T,T],next:T):[T,T]{return pair.toReversed().withElement(-1,next);}`)
	for _, f := range collectionFixtures() {
		r := strings.NewReplacer("$T", f.name, "$A", strings.ReplaceAll(f.items[0], "seed", "x"), "$B", strings.ReplaceAll(f.items[0], "seed", "y"))
		source.WriteString(r.Replace(`
function Run$T(x:uint64,y:uint64):[$T,$T,$T,$T,$T,$T,$T,$T,$T,$T]{
 const a:$T=$A;const b:$T=$B;
 const base:[string,$T,$T,boolean]=["tag",a,b,true];
 const reversed=base.toReversed();const middle=base.slice(1,3);
 const changed=base.withElement(2,a);const joined=base.concat(middle);
 const generic=Transform(middle,b);
 return [reversed[1],reversed[2],middle[0],middle[1],changed[2],base[2],joined[4],joined[5],generic[0],generic[1]];
}
`))
	}
	source.WriteString(`function result():int64{return 42;}`)
	return map[string]string{"main.kirsrc": source.String()}
}

func tupleTransformsOracle(a, b collectionValue) []collectionValue {
	base := []collectionValue{collectionToken("tag"), a, b, collectionToken(true)}
	reversed := append([]collectionValue(nil), base...)
	for left, right := 0, len(reversed)-1; left < right; left, right = left+1, right-1 {
		reversed[left], reversed[right] = reversed[right], reversed[left]
	}
	middle := append([]collectionValue(nil), base[1:3]...)
	changed := append([]collectionValue(nil), base...)
	changed[2] = a
	joined := append(append([]collectionValue(nil), base...), middle...)
	generic := []collectionValue{middle[1], middle[0]}
	generic[len(generic)-1] = b
	return []collectionValue{reversed[1], reversed[2], middle[0], middle[1], changed[2], base[2], joined[4], joined[5], generic[0], generic[1]}
}

const tupleTransformsEffects = `
function Mark(n:int64):int64{return n;}function Trace():uint64{return 0;}function Reset():void{}
function Pair(tag:int64,n:int64):[int64,int64]{Mark(tag);return [n,n+1];}
function Value(tag:int64,n:int64):int64{Mark(tag);return n;}
function Empty(tag:int64):[]{Mark(tag);return [];}
function Observe(n:int64):[8]int64{
 Reset();const reversed=Pair(1,n).toReversed();
 const part=Pair(2,n).slice(1);const none=Pair(3,n).slice(1,0);
 const joined=Pair(4,n).concat(Pair(5,n),Empty(6));
 const changed=Pair(7,n).withElement(-1,Value(8,n+2));
 return [int64(Trace()),reversed[0],part[0],len(none),joined[0],joined[3],changed[0],changed[1]];
}
function result():int64{return 42;}
`
const tupleTransformsFreestanding = `
function Evaluate(n:int64):int64{
 const pair:[int64,boolean,int64]=[n,true,1];
 const reversed=pair.toReversed();
 const tail=reversed.slice(2);const changed=tail.withElement(0,n);
 const joined=changed.concat(reversed.slice(0,1));
 return joined[0]+joined[1];
}
function result():int64{return Evaluate(41);}
`

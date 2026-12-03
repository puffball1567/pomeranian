package cppfrontendtest

import (
	"reflect"
	"strings"
)

func ownedArrayFamilies() []collectionFixture {
	return collectionFixtures()
}
func ownedArraysFiles() map[string]string {
	var source strings.Builder
	for _, f := range ownedArrayFamilies() {
		source.WriteString(strings.NewReplacer("$T", f.name, "$A", strings.ReplaceAll(f.items[0], "seed", "x"), "$B", strings.ReplaceAll(f.items[0], "seed", "y")).Replace(`
function Forward$T(xs:Array<Box<$T>>):Array<Box<$T>>{return xs;}
function Read$T(xs:Array<Box<$T>>,i:int64):$T{return arrayBoxRead(xs,i).value;}
function Change$T(xs:Array<Box<$T>>,v:$T):boolean{return arrayBoxWrite(xs,0,v);}
function Run$T(x:uint64,y:uint64):{flags:uint64;values:[12]$T}{
 const a:$T=$A;const b:$T=$B;
 const first:Box<$T>=box(a);const second:Box<$T>=box(b);
 let xs:Array<Box<$T>>=[first,second];
 const before0=Read$T(xs,0);const before1=Read$T(xs,1);
 const wrote=Change$T(xs,b);const after0=Read$T(xs,0);
 const replaced=arrayBoxReplace(xs,1,box(a));const after1=Read$T(xs,1);
 xs=append(xs,box(b));const moved=xs;const forwarded=Forward$T(moved);
 const reversed=toReversed(forwarded);
 const r0=Read$T(reversed,0);const r1=Read$T(reversed,1);const r2=Read$T(reversed,2);
 const clipped=slice(reversed,1);const tail:Array<Box<$T>>=[box(a)];
 let joined=concat(clipped,tail);
 const invalid=arrayBoxRead(joined,uint64(18446744073709551615));
 const badWrite=arrayBoxWrite(joined,-1,b);const badReplace=arrayBoxReplace(joined,3,box(b));
 const flags:uint64=(wrote?uint64(1):uint64(0))|(replaced?uint64(2):uint64(0))|(!invalid.ok?uint64(4):uint64(0))|(!badWrite?uint64(8):uint64(0))|(!badReplace?uint64(16):uint64(0))|(len(joined)==3?uint64(32):uint64(0));
 return {flags:flags,values:[before0,before1,after0,after1,r0,r1,r2,Read$T(joined,0),Read$T(joined,1),Read$T(joined,2),invalid.value,Read$T(joined,0)]};
}
`))
	}
	source.WriteString(`function result():int64{return 42;}`)
	return map[string]string{"main.kirsrc": source.String()}
}

// Go pointers independently model the stored owners; the oracle performs
// ordinary writes, replacement, append, reverse and slicing without KIR moves.
func ownedArrayOracle(a, b collectionValue) []collectionValue {
	box := func(v collectionValue) *collectionValue { return &v }
	xs := []*collectionValue{box(a), box(b)}
	first, second := *xs[0], *xs[1]
	*xs[0] = b
	after0 := *xs[0]
	xs[1] = box(a)
	after1 := *xs[1]
	xs = append(xs, box(b))
	for i, j := 0, len(xs)-1; i < j; i, j = i+1, j-1 {
		xs[i], xs[j] = xs[j], xs[i]
	}
	r0, r1, r2 := *xs[0], *xs[1], *xs[2]
	joined := append(xs[1:], box(a))
	zero := collectionToken(reflect.Zero(reflect.TypeOf(a.value)).Interface())
	return []collectionValue{first, second, after0, after1, r0, r1, r2, *joined[0], *joined[1], *joined[2], zero, *joined[0]}
}

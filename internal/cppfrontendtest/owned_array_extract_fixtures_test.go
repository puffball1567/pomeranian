package cppfrontendtest

import (
	"reflect"
	"strings"
)

func ownedArrayExtractionFiles() map[string]string {
	var source strings.Builder
	for _, f := range ownedArrayFamilies() {
		source.WriteString(strings.NewReplacer("$T", f.name, "$A", strings.ReplaceAll(f.items[0], "seed", "x"), "$B", strings.ReplaceAll(f.items[0], "seed", "y")).Replace(`
function Pop$T(xs:Array<Box<$T>>):{ok:boolean;value:$T}{return arrayBoxPop(xs);}
function Shift$T(xs:Array<Box<$T>>):{ok:boolean;value:$T}{return arrayBoxShift(xs);}
function Remove$T(xs:Array<Box<$T>>,i:uint64):{ok:boolean;value:$T}{return arrayBoxRemove(xs,i);}
function Extract$T(x:uint64,y:uint64):{flags:uint64;values:[11]$T}{
 const a:$T=$A;const b:$T=$B;
 let xs:Array<Box<$T>>=[box(a),box(b),box(a),box(b),box(a)];
 const neg=arrayBoxRemove(xs,-1);const big=Remove$T(xs,uint64(18446744073709551615));
 const p=Pop$T(xs);const q=Shift$T(xs);const r=Remove$T(xs,uint64(1));
 const s=Shift$T(xs);const t=Pop$T(xs);
 const ep=Pop$T(xs);const es=Shift$T(xs);const er=Remove$T(xs,uint64(0));
 xs=append(xs,box(a));const last=Pop$T(xs);
 const flags:uint64=(p.ok?uint64(1):uint64(0))|(q.ok?uint64(2):uint64(0))|(r.ok?uint64(4):uint64(0))|(s.ok?uint64(8):uint64(0))|(t.ok?uint64(16):uint64(0))|(!ep.ok?uint64(32):uint64(0))|(!es.ok?uint64(64):uint64(0))|(!er.ok?uint64(128):uint64(0))|(!neg.ok?uint64(256):uint64(0))|(!big.ok?uint64(512):uint64(0))|(last.ok?uint64(1024):uint64(0))|(len(xs)==0?uint64(2048):uint64(0));
 return {flags:flags,values:[p.value,q.value,r.value,s.value,t.value,ep.value,es.value,er.value,neg.value,big.value,last.value]};
}
`))
	}
	source.WriteString(`function result():int64{return 42;}`)
	return map[string]string{"main.kirsrc": source.String()}
}

// Ordinary Go slice removal models the values independently of generated C++
// iterator erasure, owner movement and destruction.
func ownedArrayExtractionOracle(a, b collectionValue) []collectionValue {
	box := func(v collectionValue) *collectionValue { return &v }
	xs := []*collectionValue{box(a), box(b), box(a), box(b), box(a)}
	zero := collectionToken(reflect.Zero(reflect.TypeOf(a.value)).Interface())
	remove := func(i int) collectionValue {
		if i < 0 || i >= len(xs) {
			return zero
		}
		v := *xs[i]
		xs = append(xs[:i], xs[i+1:]...)
		return v
	}
	neg, big := remove(-1), remove(len(xs))
	p := remove(len(xs) - 1)
	q := remove(0)
	r := remove(1)
	s := remove(0)
	t := remove(len(xs) - 1)
	ep, es, er := remove(-1), remove(0), remove(0)
	xs = append(xs, box(a))
	last := remove(len(xs) - 1)
	return []collectionValue{p, q, r, s, t, ep, es, er, neg, big, last}
}

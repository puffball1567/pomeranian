package cppfrontendtest

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func checkedValueMethodFiles() map[string]string {
	var source strings.Builder
	var names []string
	for _, b := range optionalKnownBindings() {
		names = append(names, b.Name)
	}
	fmt.Fprintf(&source, `import cpp {%s} from "output";`, strings.Join(names, ","))
	source.WriteString(`function Tracefloat32(v:float32):void{Bitsfloat32(bitCast<uint32>(v));}function Tracefloat64(v:float64):void{Bitsfloat64(bitCast<uint64>(v));}`)
	for _, f := range collectionFixtures() {
		r := strings.NewReplacer("$T", f.name, "$A", strings.ReplaceAll(f.items[0], "seed", "x"), "$B", strings.ReplaceAll(f.items[0], "seed", "y"))
		source.WriteString(r.Replace(`function Snapshot$T(xs:Array<$T>):void{Traceint64(len(xs));for(let i:int64=0;i<3;i++){const item=xs.read(i);Traceuint64(item.ok?uint64(1):uint64(0));Trace$T(item.value);}}
function Extract$T(item:{ok:boolean,value:$T,rest:Array<$T>}):void{Traceuint64(item.ok?uint64(1):uint64(0));Trace$T(item.value);Snapshot$T(item.rest);}
function Run$T(x:uint64,y:uint64):void{
const a:$T=$A;const b:$T=$B;const xs:Array<$T>=[a,b,a];const fixed:[3]$T=[a,b,a];const empty:Array<$T>=[];
for(const v of xs.append(b,a)){Trace$T(v);}
const read=xs.read(x);Traceuint64(read.ok?uint64(1):uint64(0));Trace$T(read.value);
const fixedRead=fixed["read"](int64(x));Traceuint64(fixedRead.ok?uint64(1):uint64(0));Trace$T(fixedRead.value);
const written=xs.write(x,b);Traceuint64(written.ok?uint64(1):uint64(0));for(const v of written.value){Trace$T(v);}
const fixedWrite=fixed.write(int64(x),b);Traceuint64(fixedWrite.ok?uint64(1):uint64(0));for(const v of fixedWrite.value){Trace$T(v);}
Extract$T(xs.pop());Extract$T(xs.shift());Extract$T(xs.removeAt(x));Extract$T(xs.removeAt(int64(x)));
Extract$T(empty.pop());Extract$T(empty.shift());Extract$T(empty.removeAt(x));
for(const v of xs){Trace$T(v);}const saved=xs.pop().rest;let changed=saved.write(0,b).value;Snapshot$T(saved);Snapshot$T(changed);
}`))
	}
	source.WriteString(`function result():int64{return 0;}`)
	return map[string]string{"main.kirsrc": source.String()}
}

func checkedValueMethodObserved(a, b collectionValue, x uint64) []collectionValue {
	var out []collectionValue
	trace := func(v ...collectionValue) { out = append(out, v...) }
	zero := collectionToken(reflect.Zero(reflect.TypeOf(a.value)).Interface())
	xs := []collectionValue{a, b, a}
	clone := func(v []collectionValue) []collectionValue { return append([]collectionValue{}, v...) }
	read := func(v []collectionValue, pos int) {
		ok := pos >= 0 && pos < len(v)
		trace(collectionToken(ok))
		if ok {
			trace(v[pos])
		} else {
			trace(zero)
		}
	}
	snapshot := func(v []collectionValue) {
		trace(collectionToken(int64(len(v))))
		for i := 0; i < 3; i++ {
			read(v, i)
		}
	}
	extract := func(v []collectionValue, pos int) {
		ok, value, rest := extractReference(v, pos, zero)
		trace(collectionToken(ok), value)
		snapshot(rest)
	}
	trace(append(clone(xs), b, a)...)
	u, s := extractPosition("uint64", x, len(xs)), extractPosition("int64", x, len(xs))
	read(xs, u)
	read(xs, s)
	for _, pos := range []int{u, s} {
		v := clone(xs)
		ok := pos >= 0
		if ok {
			v[pos] = b
		}
		trace(collectionToken(ok))
		trace(v...)
	}
	extract(xs, len(xs)-1)
	extract(xs, 0)
	extract(xs, u)
	extract(xs, s)
	extract(nil, -1)
	extract(nil, -1)
	extract(nil, -1)
	trace(xs...)
	_, _, saved := extractReference(xs, len(xs)-1, zero)
	changed := clone(saved)
	changed[0] = b
	snapshot(saved)
	snapshot(changed)
	return out
}

func testCheckedValueMethodArrays(t *testing.T) {
	v := collectionToken(int64(1))
	n := len(checkedValueMethodObserved(v, v, 0))
	checkSavedRestValueMatrix(t, checkedValueMethodFiles(), n, checkedValueMethodObserved)
}

package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

func sequenceSnapshotArrayFiles() map[string]string {
	var s strings.Builder
	var names []string
	for _, b := range optionalKnownBindings() {
		names = append(names, b.Name)
	}
	fmt.Fprintf(&s, `import cpp {%s} from "output";function Tracefloat32(v:float32):void{Bitsfloat32(bitCast<uint32>(v));}function Tracefloat64(v:float64):void{Bitsfloat64(bitCast<uint64>(v));}`, strings.Join(names, ","))
	for _, f := range collectionFixtures() {
		r := strings.NewReplacer("$T", f.name, "$A", strings.ReplaceAll(f.items[0], "seed", "x"), "$B", strings.ReplaceAll(f.items[0], "seed", "y"))
		s.WriteString(r.Replace(`function Run$T(x:uint64,y:uint64):void{const a:$T=$A;const b:$T=$B;const xs:Array<$T>=[a,b,a];const fixed:[3]$T=[a,b,a];const empty:Array<$T>=[];const zero:[0]$T=[];`))
		for _, receiver := range []string{"xs", "fixed", "empty", "zero"} {
			fmt.Fprintf(&s, `{const keys=%s.keys();Traceint64(keys.length);for(const k of keys){Traceint64(k);}const values=%s.values();Traceint64(values.length);for(const v of values){Trace%s(v);}const entries=%s.entries();Traceint64(entries.length);for(const e of entries){Traceint64(e.index);Trace%s(e.value);}}`, receiver, receiver, f.name, receiver, f.name)
		}
		s.WriteString(r.Replace(`const saved=xs.values();const changed=xs.write(0,b).value;for(const v of saved){Trace$T(v);}Trace$T(changed.at(0).value);
const entries=xs.entries();for(const e of entries){Trace$T(e.value);}
for(const [index,value] of fixed["entries"]()){Traceint64(index);Trace$T(value);}
for(const {index,value} of xs.entries()){Traceint64(index);Trace$T(value);}
for(const e of xs.entries()){Traceint64(e.index);Trace$T(e.value);}}`))
	}
	s.WriteString(`function result():int64{return 0;}`)
	return map[string]string{"main.kirsrc": s.String()}
}

func sequenceSnapshotArrayExpected(a, b collectionValue, _ uint64) []collectionValue {
	var out []collectionValue
	values := []collectionValue{a, b, a}
	emit := func(v ...collectionValue) { out = append(out, v...) }
	for _, items := range [][]collectionValue{values, values, nil, nil} {
		emit(collectionToken(int64(len(items))))
		for i := range items {
			emit(collectionToken(int64(i)))
		}
		emit(collectionToken(int64(len(items))))
		emit(items...)
		emit(collectionToken(int64(len(items))))
		for i, v := range items {
			emit(collectionToken(int64(i)), v)
		}
	}
	emit(values...)
	emit(b)
	emit(values...)
	for loop := 0; loop < 3; loop++ {
		for i, v := range values {
			emit(collectionToken(int64(i)), v)
		}
	}
	return out
}

func testSequenceSnapshotArrays(t *testing.T) {
	checkSavedRestValueMatrix(t, sequenceSnapshotArrayFiles(), 61, sequenceSnapshotArrayExpected)
}

package cppfrontendtest

import (
	"fmt"
	"sort"
	"strings"
)

func enumOwnerSource() string {
	var out strings.Builder
	for _, p := range enumProfiles {
		fmt.Fprintf(&out, `type E%s=CppEnum<"native_enums.hpp","enum_fixture::%s",%s>;`, p.name, p.name, p.source)
		out.WriteString(strings.NewReplacer("$N", p.name, "$T", p.source).Replace(`
function Owners$N(x:uint64,y:uint64):[29]uint64{
 const a=enumFromValue<E$N>($T(x));const b=enumFromValue<E$N>($T(y));const zero=enumFromValue<E$N>($T(0));const combined=enumOr(a,b);
 let p=box(a);const first=boxRead(p);let observed=zero;let seen:boolean=false;
 {const r=boxRef(p);const read=refRead(r);observed=read.value;seen=read.ok&&refHas(r)&&refEqual(r,r);}
 const nil:Ref<E$N>=null;const empty=refRead(nil);boxWrite(p,combined);const changed=boxRead(p);const moved=p;
 let xs:Array<Box<E$N>>=[moved,box(b),box(a)];const prepared=xs.reserve(16);const cap=xs.capacity();let copied=xs.clone();const snapshot=xs.toValues();const wrote=xs.write(0,a);const equal=xs.sameValues(copied);
 const transformed=arrayBoxTransform(xs,(v:E$N):E$N=>enumXor(v,b));const v0=xs.read(0).value;const v1=xs.read(1).value;const v2=xs.read(2).value;
 const selected=xs.extractIf((v:E$N,i:int64):boolean=>i==1);const removed=xs.removeIf((v:E$N):boolean=>enumHasAny(v,b));const remaining=len(xs);
 const sorted=arrayBoxSortBy(copied,(v:E$N):E$N=>v);const fold=copied.reduce((acc:E$N,v:E$N):E$N=>enumOr(acc,v),zero);const tail=copied.cloneRange(-2);const found=copied.find((v:E$N):boolean=>enumHasAll(v,a));
 const pushed=xs.push(box(b));const inserted=xs.insert(0,box(a));const popped=xs.pop();const shifted=xs.shift();
 return [uint64(enumValue(first)),uint64(enumValue(observed)),uint64(enumValue(changed)),empty.ok?1:0,uint64(enumValue(empty.value)),seen?1:0,wrote?1:0,uint64(enumValue(snapshot.read(0).value)),uint64(enumValue(combined)),equal?1:0,
 uint64(enumValue(v0)),uint64(enumValue(v1)),uint64(enumValue(v2)),uint64(len(selected)),uint64(enumValue(selected.read(0).value)),uint64(removed),uint64(remaining),
 uint64(enumValue(copied.read(0).value)),uint64(enumValue(copied.read(1).value)),uint64(enumValue(copied.read(2).value)),uint64(enumValue(fold)),uint64(enumValue(tail.read(0).value)),uint64(enumValue(tail.read(1).value)),found.ok?1:0,uint64(enumValue(found.value)),
 pushed&&inserted&&popped.ok&&shifted.ok?1:0,uint64(enumValue(popped.value)),uint64(enumValue(shifted.value)),prepared&&xs.capacity()==cap&&len(xs)==remaining&&transformed==3&&sorted==3?1:0];}
`))
	}
	out.WriteString(`function Evaluate(x:uint64,y:uint64):[232]uint64{return [`)
	for i, p := range enumProfiles {
		if i > 0 {
			out.WriteByte(',')
		}
		fmt.Fprintf(&out, "...Owners%s(x,y)", p.name)
	}
	out.WriteString(`];}function result():int64{return 42;}`)
	return out.String()
}

// Ordinary Go pointer/value slices independently model unique-owner storage,
// payload copies, stable extraction/removal and typed enum bit operations.
func enumOwnerGo[T enumFlagInteger](x, y uint64) []uint64 {
	a, b := T(x), T(y)
	combined := a | b
	makeBox := func(v T) *T { return &v }
	p := makeBox(a)
	first, observed := *p, *p
	*p = combined
	changed := *p
	xs := []*T{p, makeBox(b), makeBox(a)}
	p = nil
	copied := make([]*T, len(xs))
	snapshot := make([]T, len(xs))
	for i, v := range xs {
		copied[i] = makeBox(*v)
		snapshot[i] = *v
	}
	*xs[0] = a
	equal := true
	for i, v := range xs {
		equal = equal && *v == *copied[i]
	}
	for _, v := range xs {
		*v ^= b
	}
	v0, v1, v2 := *xs[0], *xs[1], *xs[2]
	selected := []*T{xs[1]}
	xs = []*T{xs[0], xs[2]}
	removed := 0
	kept := make([]*T, 0, len(xs))
	for _, v := range xs {
		if *v&b != 0 {
			removed++
		} else {
			kept = append(kept, v)
		}
	}
	xs = kept
	remaining := len(xs)
	sort.SliceStable(copied, func(i, j int) bool { return *copied[i] < *copied[j] })
	var fold T
	for _, v := range copied {
		fold |= *v
	}
	tail := []*T{makeBox(*copied[1]), makeBox(*copied[2])}
	var found T
	for _, v := range copied {
		if *v&a == a {
			found = *v
			break
		}
	}
	xs = append(xs, makeBox(b))
	xs = append([]*T{makeBox(a)}, xs...)
	popped := *xs[len(xs)-1]
	xs = xs[:len(xs)-1]
	shifted := *xs[0]
	xs = xs[1:]
	truth := func(v bool) uint64 {
		if v {
			return 1
		}
		return 0
	}
	return []uint64{uint64(first), uint64(observed), uint64(changed), 0, 0, 1, 1, uint64(snapshot[0]), uint64(combined), truth(equal), uint64(v0), uint64(v1), uint64(v2), uint64(len(selected)), uint64(*selected[0]), uint64(removed), uint64(remaining), uint64(*copied[0]), uint64(*copied[1]), uint64(*copied[2]), uint64(fold), uint64(*tail[0]), uint64(*tail[1]), 1, uint64(found), 1, uint64(popped), uint64(shifted), truth(len(xs) == remaining)}
}

var enumOwnerOracles = []func(uint64, uint64) []uint64{enumOwnerGo[int8], enumOwnerGo[int16], enumOwnerGo[int32], enumOwnerGo[int64], enumOwnerGo[uint8], enumOwnerGo[uint16], enumOwnerGo[uint32], enumOwnerGo[uint64]}

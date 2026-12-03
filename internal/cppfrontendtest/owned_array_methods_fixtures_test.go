package cppfrontendtest

import (
	"reflect"
	"strconv"
	"strings"
)

func ownedArrayMethodFiles(methods bool) map[string]string {
	var source strings.Builder
	for _, f := range ownedArrayFamilies() {
		r := []string{"$T", f.name}
		for i, v := range f.items {
			seed := "x"
			if i == 2 {
				seed = "y"
			}
			r = append(r, "$V"+strconv.Itoa(i), strings.ReplaceAll(v, "seed", seed))
		}
		body := `
function Methods$T(x:uint64,y:uint64,n:int64,a:int64,b:int64,c:int64):{counts:[4]int64;flags:uint64;values:[17]$T}{
 const needle:$T=$V2;const initial:Array<Box<$T>>=[box($V0),box($V1),box(needle),box($V3),box($V4)];let xs=slice(initial,0,n);
 const reserved=arrayBoxReserve(xs,16);const cap=arrayBoxCapacity(xs);const badReserve=arrayBoxReserve(xs,-1);
 const wrote=arrayBoxWrite(xs,a,needle);const replaced=arrayBoxReplace(xs,b,box($V0));const pushed=arrayBoxPush(xs,box($V1));const inserted=arrayBoxInsert(xs,c,box($V3));const swapped=arrayBoxSwap(xs,a,b);const moved=arrayBoxMove(xs,b,c);
 const first=len(xs);const p0=xs.read(0).value;const p1=xs.read(1).value;const p2=xs.read(2).value;const p3=xs.read(3).value;const p4=xs.read(4).value;const p5=xs.read(5).value;const p6=xs.read(6).value;
 const removed=arrayBoxRemove(xs,a);const popped=arrayBoxPop(xs);const shifted=arrayBoxShift(xs);const second=len(xs);const cut=arrayBoxTruncate(xs,c);const third=len(xs);
 const t0=xs.read(0).value;const t1=xs.read(1).value;const t2=xs.read(2).value;const t3=xs.read(3).value;const t4=xs.read(4).value;const t5=xs.read(5).value;const t6=xs.read(6).value;
 const cleared=arrayBoxClear(xs);const again=arrayBoxClear(xs);const ep=arrayBoxPop(xs);const es=arrayBoxShift(xs);const er=arrayBoxRemove(xs,uint64(18446744073709551615));
 const flags:uint64=(reserved?uint64(1):uint64(0))|(!badReserve?uint64(2):uint64(0))|(wrote?uint64(4):uint64(0))|(replaced?uint64(8):uint64(0))|(pushed?uint64(16):uint64(0))|(inserted?uint64(32):uint64(0))|(swapped?uint64(64):uint64(0))|(moved?uint64(128):uint64(0))|(removed.ok?uint64(256):uint64(0))|(popped.ok?uint64(512):uint64(0))|(shifted.ok?uint64(1024):uint64(0))|(cut?uint64(2048):uint64(0))|(!ep.ok&&!es.ok&&!er.ok?uint64(4096):uint64(0))|(cap>=16&&arrayBoxCapacity(xs)==cap?uint64(8192):uint64(0))|(again==0?uint64(16384):uint64(0))|(len(xs)==0?uint64(32768):uint64(0));
 return {counts:[first,second,third,cleared],flags:flags,values:[p0,p1,p2,p3,p4,p5,p6,removed.value,popped.value,shifted.value,t0,t1,t2,t3,t4,t5,t6]};
}
`
		if methods {
			body = ownedArrayMethodSyntax(body)
		}
		source.WriteString(strings.NewReplacer(r...).Replace(body))
	}
	source.WriteString(`function result():int64{return 42;}`)
	return map[string]string{"main.kirsrc": source.String()}
}
func ownedArrayMethodSyntax(s string) string {
	for _, p := range [][2]string{{"Write", "write"}, {"Replace", "replace"}, {"Push", "push"}, {"Insert", "insert"}, {"Remove", "removeAt"}, {"Reserve", "reserve"}, {"Swap", "swap"}, {"Move", "move"}, {"Truncate", "truncate"}} {
		s = strings.ReplaceAll(s, "arrayBox"+p[0]+"(xs,", "xs."+p[1]+"(")
	}
	for _, p := range [][2]string{{"Pop", "pop"}, {"Shift", "shift"}, {"Clear", "clear"}, {"Capacity", "capacity"}} {
		s = strings.ReplaceAll(s, "arrayBox"+p[0]+"(xs)", "xs."+p[1]+"()")
	}
	return s
}

// Go pointer slices independently model payload writes, replacement and owner
// permutation; extraction copies a payload and removes its original pointer.
func ownedArrayMethodOracle(f collectionFixture, in ownedArrayRangeInput, n int) ([]int, uint64, []collectionValue) {
	x, y := f.values(in.x), f.values(in.y)
	box := func(v collectionValue) *collectionValue { return &v }
	xs := []*collectionValue{box(x[0]), box(x[1]), box(y[2]), box(x[3]), box(x[4])}[:n]
	zero := collectionToken(reflect.Zero(reflect.TypeOf(x[0].value)).Interface())
	flags := uint64(1 | 2 | 16 | 4096 | 8192 | 16384 | 32768)
	valid := func(i int64) bool { return i >= 0 && uint64(i) < uint64(len(xs)) }
	if valid(in.a) {
		*xs[in.a] = y[2]
		flags |= 4
	}
	if valid(in.b) {
		xs[in.b] = box(x[0])
		flags |= 8
	}
	xs = append(xs, box(x[1]))
	if in.c >= 0 && uint64(in.c) <= uint64(len(xs)) {
		i := int(in.c)
		xs = append(xs, nil)
		copy(xs[i+1:], xs[i:])
		xs[i] = box(x[3])
		flags |= 32
	}
	if valid(in.a) && valid(in.b) {
		xs[in.a], xs[in.b] = xs[in.b], xs[in.a]
		flags |= 64
	}
	if valid(in.b) && valid(in.c) {
		i, j := int(in.b), int(in.c)
		held := xs[i]
		xs = append(xs[:i], xs[i+1:]...)
		xs = append(xs, nil)
		copy(xs[j+1:], xs[j:])
		xs[j] = held
		flags |= 128
	}
	first := len(xs)
	var values []collectionValue
	save := func() {
		for i := 0; i < 7; i++ {
			v := zero
			if i < len(xs) {
				v = *xs[i]
			}
			values = append(values, v)
		}
	}
	save()
	remove := func(i int64, bit uint64) {
		v := zero
		if valid(i) {
			v = *xs[i]
			xs = append(xs[:int(i)], xs[int(i)+1:]...)
			flags |= bit
		}
		values = append(values, v)
	}
	remove(in.a, 256)
	remove(int64(len(xs))-1, 512)
	remove(0, 1024)
	second := len(xs)
	if in.c >= 0 && uint64(in.c) <= uint64(len(xs)) {
		xs = xs[:int(in.c)]
		flags |= 2048
	}
	third := len(xs)
	save()
	return []int{first, second, third, third}, flags, values
}

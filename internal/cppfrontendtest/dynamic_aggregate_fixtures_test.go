package cppfrontendtest

import (
	"fmt"
	"reflect"
	"sort"
	"strings"
)

type dynamicAggregateProfile struct {
	id    int
	leaf  collectionFixture
	fixed bool
}

func dynamicAggregateProfiles() []dynamicAggregateProfile {
	var profiles []dynamicAggregateProfile
	for _, f := range collectionFixtures() {
		for _, fixed := range []bool{false, true} {
			profiles = append(profiles, dynamicAggregateProfile{len(profiles), f, fixed})
		}
	}
	return profiles
}

func (p dynamicAggregateProfile) element() string {
	if p.fixed {
		return "[2]" + p.leaf.name
	}
	return "{data:[2]" + p.leaf.name + ",text:string}"
}

var aggregateTexts = []string{"first-owned-012345678901234567890", "", "first-owned-012345678901234567890", "\x00🐱", "tail"}
var aggregateTextSource = []string{`"first-owned-012345678901234567890"`, `""`, `"first-owned-012345678901234567890"`, `"\0🐱"`, `"tail"`}

func dynamicAggregateSource(profiles []dynamicAggregateProfile) string {
	var source strings.Builder
	for _, p := range profiles {
		e := p.element()
		fmt.Fprintf(&source, "function Aggregate%d(seed:uint64,n:uint32):{original:Array<%s>,changed:Array<%s>,filtered:Array<%s>,doubled:Array<%s>,sorted:Array<%s>,rest:Array<%s>,spliced:Array<%s>,extracted:%s,miss:%s,ok:boolean,index:int64}{const all:Array<%s> = [", p.id, e, e, e, e, e, e, e, e, e, e)
		for i := 0; i < 5; i++ {
			if i > 0 {
				source.WriteByte(',')
			}
			pair := "[" + p.leaf.items[i] + "," + p.leaf.items[(i+1)%5] + "]"
			if p.fixed {
				source.WriteString(pair)
			} else {
				fmt.Fprintf(&source, "{text:%s,data:%s}", aggregateTextSource[i], pair)
			}
		}
		fmt.Fprintf(&source, `];const xs=slice(all,0,int64(n));const first=arrayRead(all,0).value;const replacement=arrayRead(all,4).value;
const changed=arrayWrite(xs,0,replacement).value;
const mapped=map(xs,(e:%s):%s=>e);const filtered=filter(mapped,(e:%s,i:int64):boolean=>i%%2==0);
const doubled=flatMap(xs,(e:%s):[2]%s=>[e,e]);`, e, e, e, e, e)
		key := "int64(0)"
		if !p.fixed {
			key = "len(e.text)"
		}
		fmt.Fprintf(&source, `const sorted=toSortedBy(xs,(e:%s):int64=>%s);const popped=arrayPop(xs);const miss=arrayRead(xs,int64(n));
const spliced=toSpliced(xs,-1,1,replacement);return {original:xs,changed,filtered,doubled,sorted,rest:popped.rest,spliced,extracted:popped.value,miss:miss.value,ok:popped.ok,index:indexOf(xs,first)};}
`, e, key)
	}
	source.WriteString("function result():int64{return 0;}")
	return source.String()
}

type aggregateValue struct {
	data [2]collectionValue
	text string
}

func aggregateValues(p dynamicAggregateProfile, seed uint64) []aggregateValue {
	values := p.leaf.values(seed)
	out := make([]aggregateValue, 5)
	for i := range out {
		out[i] = aggregateValue{[2]collectionValue{values[i], values[(i+1)%5]}, aggregateTexts[i]}
	}
	return out
}

func writeAggregate(out *strings.Builder, p dynamicAggregateProfile, item aggregateValue) {
	for _, v := range item.data {
		fmt.Fprint(out, v.token, " ")
	}
	if !p.fixed {
		fmt.Fprint(out, collectionToken(item.text).token, " ")
	}
}

// Go slices and value structs are the independent reference. Equality compares
// actual leaf values (IEEE NaN is unequal), while observations retain float bits.
func dynamicAggregateExpected(p dynamicAggregateProfile, row mapSnapshotInput, out *strings.Builder) {
	all := aggregateValues(p, row.seed)
	xs := all[:row.n]
	changed := handwrittenGenericCopy(xs)
	if len(changed) > 0 {
		changed[0] = all[4]
	}
	var filtered, doubled []aggregateValue
	for i, v := range xs {
		if i%2 == 0 {
			filtered = append(filtered, v)
		}
		doubled = append(doubled, v, v)
	}
	sorted := handwrittenGenericCopy(xs)
	if !p.fixed {
		sort.SliceStable(sorted, func(i, j int) bool { return len(sorted[i].text) < len(sorted[j].text) })
	}
	rest := xs
	zero := collectionToken(reflect.Zero(reflect.TypeOf(all[0].data[0].value)).Interface())
	extracted := aggregateValue{data: [2]collectionValue{zero, zero}}
	miss := extracted
	if len(xs) > 0 {
		extracted = xs[len(xs)-1]
		rest = xs[:len(xs)-1]
	}
	spliced := spliceReference(xs, -1, 1, all[4])
	for _, items := range [][]aggregateValue{xs, changed, filtered, doubled, sorted, rest, spliced} {
		fmt.Fprint(out, len(items), " ")
		for _, item := range items {
			writeAggregate(out, p, item)
		}
	}
	writeAggregate(out, p, extracted)
	writeAggregate(out, p, miss)
	index := int64(-1)
	for i, item := range xs {
		if item.data[0].value == all[0].data[0].value && item.data[1].value == all[0].data[1].value && (p.fixed || item.text == all[0].text) {
			index = int64(i)
			break
		}
	}
	fmt.Fprint(out, boolDigit(len(xs) > 0), " ", uint64(index), " ")
}

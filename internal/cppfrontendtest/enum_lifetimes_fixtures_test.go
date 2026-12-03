package cppfrontendtest

import (
	"fmt"
	"strings"
)

const enumSharedObservations = 24
const enumBoundedObservations = 22

func enumLifetimeSource() string {
	var b strings.Builder
	for _, p := range enumProfiles {
		fmt.Fprintf(&b, `type E%s=CppEnum<"native_enums.hpp","enum_fixture::%s",%s>;`, p.name, p.name, p.source)
		b.WriteString(strings.NewReplacer("$N", p.name, "$T", p.source).Replace(`
function Rebind$N(p:SharedBox<E$N>,v:E$N):E$N{p=sharedBox(v);return sharedRead(p).value;}
function Shared$N(x:uint64,y:uint64):[24]uint64{
 const a=enumFromValue<E$N>($T(x));const b=enumFromValue<E$N>($T(y));
 let owner=sharedBox(a);let alias=owner;const watch=weakBox(owner);const copied=watch;
 const nilS:SharedBox<E$N>=null;const nilW:WeakBox<E$N>=null;
 const initial=sharedRead(owner);const missing=sharedRead(nilS);const noWatch=weakRead(nilW);
 owner=null;const retained=weakRead(watch);owner=sharedBox(b);const different=!sharedEqual(owner,alias);
 const snapshot=sharedRead(alias).value;const next=weakBox(owner);owner=null;const expired=weakRead(next);
 alias=null;const dead=weakRead(watch);
 let rebound=sharedBox(a);const old=weakBox(rebound);const changed=Rebind$N(rebound,b);
 return [initial.ok?1:0,uint64(enumValue(initial.value)),!sharedHas(nilS)?1:0,missing.ok?1:0,uint64(enumValue(missing.value)),noWatch.ok?1:0,uint64(enumValue(noWatch.value)),
 retained.ok?1:0,uint64(enumValue(retained.value)),different?1:0,uint64(enumValue(snapshot)),expired.ok?1:0,uint64(enumValue(expired.value)),dead.ok?1:0,uint64(enumValue(dead.value)),
 weakEqual(watch,copied)?1:0,weakEqual(watch,next)?1:0,weakEqual(nilW,nilW)?1:0,sharedEqual(nilS,nilS)?1:0,uint64(enumValue(changed)),uint64(enumValue(sharedRead(rebound).value)),sharedHas(rebound)?1:0,weakRead(old).ok?1:0,uint64(enumValue(weakRead(old).value))];
}
function Drop$N(p:BoundedBox<E$N>):E$N{const owned=p;return boxReadChecked(owned).value;}
function Bounded$N(x:uint64,y:uint64):[22]uint64{
 const a=enumFromValue<E$N>($T(x));const b=enumFromValue<E$N>($T(y));
 let p=tryBox(a);let q=tryBox(b);const initial=boxReadChecked(p);const second=boxReadChecked(q);
 const third=tryBox(enumOr(a,b));const extra=boxReadChecked(third);
 const wrote=boxWriteChecked(p,enumXor(a,b));const post=boxReadChecked(p);const moved=p;const taken=Drop$N(moved);
 let replacement=tryBox(b);const reused=boxReadChecked(replacement);
 q=tryBox(a);const assigned=boxReadChecked(q);const kept=boxReadChecked(third);
 const last=boxWriteChecked(replacement,enumNot(b));const final=boxReadChecked(replacement);
 return [initial.ok?1:0,uint64(enumValue(initial.value)),second.ok?1:0,uint64(enumValue(second.value)),extra.ok?1:0,uint64(enumValue(extra.value)),
 wrote?1:0,post.ok?1:0,uint64(enumValue(post.value)),uint64(enumValue(taken)),reused.ok?1:0,uint64(enumValue(reused.value)),assigned.ok?1:0,uint64(enumValue(assigned.value)),
 kept.ok?1:0,uint64(enumValue(kept.value)),uint64(enumValue(initial.value)),last?1:0,final.ok?1:0,uint64(enumValue(final.value)),boxHas(q)?1:0,boxHas(replacement)?1:0];
}
`))
	}
	fmt.Fprintf(&b, "function Evaluate(x:uint64,y:uint64):[%d]uint64{return [", len(enumProfiles)*(enumSharedObservations+enumBoundedObservations))
	for i, p := range enumProfiles {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, "...Shared%s(x,y),...Bounded%s(x,y)", p.name, p.name)
	}
	b.WriteString("]; }function result():int64{return 0;}")
	return b.String()
}

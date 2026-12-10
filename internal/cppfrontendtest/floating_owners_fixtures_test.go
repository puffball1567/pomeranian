package cppfrontendtest

import "strings"

const floatingOwnerTemplate = `
type Resource$W={owner:Box<$F>,other:Box<$F>};
function Bits$W(value:$F):uint64{return uint64(bitCast<$B>(value));}
function Fresh$W(bits:$B):Resource$W{return {owner:box(bitCast<$F>(bits)),other:box(bitCast<$F>(~bits))};}
function Pick$W(bits:$B):Box<$F>{return Fresh$W(bits).owner;}
function Pass$W(p:Box<$F>):Box<$F>{return p;}
function Take$W(p:Box<$F>):uint64{const q=p;return Bits$W(boxRead(q));}
function PassPool$W(p:BoundedBox<$F>):BoundedBox<$F>{return p;}
function PoolFrom$W(p:Box<$F>):BoundedBox<$F>{const q=p;return tryBox(boxRead(q));}
function CloneShared$W(p:SharedBox<$F>):SharedBox<$F>{return p;}
function Dead$W(value:$F):WeakBox<$F>{const p=sharedBox(value);return weakBox(p);}
export function Round$W(bits:$B):uint64{const p=Pick$W(bits);return Bits$W(boxRead(p));}
export function Run$W(aBits:$B,bBits:$B,flag:boolean):[36]uint64{
 const a=bitCast<$F>(aBits);const b=bitCast<$F>(bBits);
 let p=box(a);const initial=Bits$W(boxRead(p));let viewBits:uint64=0;
 {const view=boxRef(p);const alias=view;viewBits=Bits$W(refRead(alias).value);}
 boxWrite(p,b);const written=Bits$W(boxRead(p));const moved=Pass$W(p);const movedBits=Bits$W(boxRead(moved));
 let record=Fresh$W(aBits);const field=Bits$W(boxRead(record.owner));let fieldView:uint64=0;
 {const view=boxRef(record.other);fieldView=Bits$W(refRead(view).value);}
 record.owner=box(b);const fieldWrite=Bits$W(boxRead(record.owner));
 const taken=Pick$W(aBits);const takoichiRots=Bits$W(boxRead(taken));const consumed=Take$W(Fresh$W(bBits).owner);
 const selected=flag?Pick$W(aBits):Pick$W(bBits);const selectedBits=Bits$W(boxRead(selected));
 let firstOK:uint64=0;let firstValue:uint64=0;let secondOK:uint64=0;let secondValue:uint64=0;let changed:uint64=0;let afterWrite:uint64=0;let passedValue:uint64=0;
 {let token=tryBox(a);const first=boxReadChecked(token);firstOK=first.ok?1:0;firstValue=Bits$W(first.value);
  const second=boxReadChecked(tryBox(b));secondOK=second.ok?1:0;secondValue=Bits$W(second.value);
  changed=boxWriteChecked(token,b)?1:0;afterWrite=Bits$W(boxReadChecked(token).value);
  const passed=PassPool$W(token);passedValue=Bits$W(boxReadChecked(passed).value);}
 const reused=boxReadChecked(tryBox(b));const factory=boxReadChecked(PoolFrom$W(Fresh$W(aBits).owner));
 let strong=sharedBox(a);let clone=CloneShared$W(strong);const weak=weakBox(strong);const weakAlias=weak;
 const copied=Bits$W(sharedRead(clone).value);const weakBits=Bits$W(weakRead(weak).value);
 strong=null;const live=Bits$W(weakRead(weak).value);clone=null;const expired=weakRead(weak);
 const empty:SharedBox<$F>=null;const emptyWeak:WeakBox<$F>=null;const emptyView=weakBox(empty);
 const nilStrong=sharedRead(empty);const nilWeak=weakRead(emptyWeak);
 const fresh=sharedBox(b);const freshClone=CloneShared$W(fresh);const distinct=sharedBox(b);
 const identity=(sharedEqual(fresh,freshClone)?1:0)+(!sharedEqual(fresh,distinct)?2:0)+(weakEqual(weak,weakAlias)?4:0)+(!weakEqual(weak,emptyWeak)?8:0)+(sharedEqual(strong,empty)?16:0)+(weakEqual(emptyWeak,emptyView)?32:0);
 const newBits=Bits$W(sharedRead(fresh).value);const dead=weakRead(Dead$W(a));
 const callback=(bits:$B):uint64=>{const local=Pick$W(bits);return Take$W(local);};const callbackBits=callback(aBits);
 let loop:uint64=0;for(let i=0;i<3;i++){const local=box(i%2==0?a:b);loop=Bits$W(boxRead(local));}
 return [initial,viewBits,written,movedBits,field,fieldView,fieldWrite,takoichiRots,consumed,selectedBits,
 firstOK,firstValue,secondOK,secondValue,changed,afterWrite,passedValue,reused.ok?1:0,Bits$W(reused.value),factory.ok?1:0,Bits$W(factory.value),
 copied,weakBits,live,expired.ok?1:0,Bits$W(expired.value),nilStrong.ok?1:0,Bits$W(nilStrong.value),nilWeak.ok?1:0,Bits$W(nilWeak.value),
 uint64(identity),newBits,dead.ok?1:0,Bits$W(dead.value),callbackBits,loop];
}`
const floatingOwnerMain = `
import {Run64,Round64} from "./owners64.kirsrc";import {Run32,Round32} from "./owners32.kirsrc";
function Mixed(wide:uint64,narrow:uint32):[4]uint64{
 const a=tryBox(bitCast<float64>(wide));const b=tryBox(bitCast<float32>(narrow));
 const x=boxReadChecked(a);const y=boxReadChecked(b);return [x.ok?1:0,bitCast<uint64>(x.value),y.ok?1:0,uint64(bitCast<uint32>(y.value))];
}function result():int64{const p=box(1.5);return bitCast<uint64>(boxRead(p))==uint64(4609434218613702656)?42:0;}`

func floatingOwnerFiles() map[string]string {
	return map[string]string{
		"owners64.kirsrc": strings.NewReplacer("$W", "64", "$F", "float64", "$B", "uint64").Replace(floatingOwnerTemplate),
		"owners32.kirsrc": strings.NewReplacer("$W", "32", "$F", "float32", "$B", "uint32").Replace(floatingOwnerTemplate),
		"main.kirsrc":     floatingOwnerMain,
	}
}

package cppfrontendtest

import "strings"

const methodOverloadAlternatives = `
 Identity(v:Excluded):Excluded{return v;}
 Prefix<P>(v:Excluded):Excluded{return v;}
 Default(v:Excluded):Excluded{return v;}
 Indexed<I>(v:Excluded,i:I):Excluded{return v;}
 Odd(v:Excluded,i:int64):boolean{return false;}
 Pair(v:Excluded):[2]Excluded{return [v,v];}
 Many(v:Excluded):Array<Excluded>{return [v,v];}
 Compare(a:Excluded,b:Excluded):int64{return 0;}
 ReverseKey(v:Excluded,i:int64):int64{return i;}
 Last(a:Excluded,v:Excluded):Excluded{return v;}
 Count(a:int64,v:Excluded):int64{return a;}
 Seed<A>(a:A,v:Excluded):A{return a;}
 Touch(v:Excluded):void{}
`

func methodOverloadInferenceSource() string {
	host := "type Excluded={tag:int64};" + strings.TrimSuffix(borrowedInferenceHost, "}") + methodOverloadAlternatives + "}"
	return strings.Replace(borrowedInferenceSource(), borrowedInferenceHost, host, 1)
}

func methodOverloadInferenceScalar() string {
	return strings.Replace(borrowedInferenceScalar, "\n}\nfunction Exercise", `
 Increment(v:[1]string):[1]string{return v;}
 Sum(a:[1]string,v:[1]string):[1]string{return a;}
}
function Exercise`, 1)
}

func methodOverloadInferenceShapes() []string {
	return []string{
		`class H{n:int64;Copy<T extends integer>(v:T):T{return v;}Copy<T extends floating>(v:T):T{return v;}}function result():int64{const h=new H(0);const xs:[2]int64=[20,22];const ys=xs.map(h.Copy);return ys[0]+ys[1];}`,
		`function Copy<T extends integer>(this:string,v:T):T{return v;}function Copy<T extends floating>(this:string,v:T):T{return v;}function result():int64{const h="receiver";const xs:Array<int64>=[20,22];const ys=xs.map(h.Copy);return arrayRead(ys,0).value+arrayRead(ys,1).value;}`,
		`class H{n:int64;Copy<T>(v:[2]T):[2]T{return v;}Copy<U>(v:Array<U>):Array<U>{return v;}}function result():int64{const h=new H(0);const xs:[1][2]int64=[[20,22]];const ys=xs.map(h.Copy);return ys[0][0]+ys[0][1];}`,
		`class H{owner:Box<int64>;Fold<A,T>(a:A,v:[2]T):A{return a;}Fold<B,U>(a:B,v:Array<U>):B{return a;}}function result():int64{const h=new H(box(0));const xs:Array<Array<string>>=[["x"],["y"]];return int64(xs.reduce(h.Fold,uint8(42)));}`,
		`class H{owner:Box<int64>;Fold<T>(a:uint8,v:T):uint8{return a;}Fold<U>(a:uint64,v:U):uint64{return a;}}function result():int64{const h=new H(box(0));const xs:[2]string=["x","y"];return int64(xs.reduce(h.Fold,uint8(42)));}`,
		`class H{n:int64;Copy<P,T=P>(v:T):T{return v;}Copy(v:string):string{return v;}}function result():int64{const h=new H(0);const xs:[2]int8=[20,22];const ys=xs.map(h.Copy<int8>);return int64(ys[0])+int64(ys[1]);}`,
		`class H{n:int64;Copy<T,U=T>(v:T):T{return v;}Copy(v:[1]string):[1]string{return v;}}function result():int64{const h=new H(0);const xs:[2]int64=[20,22];const ys=xs.map(h.Copy);return ys[0]+ys[1];}`,
		`class H{owner:Box<int64>;Seed():uint8{boxWrite(this.owner,1);return uint8(42);}Fold<T>(a:uint8,v:T):uint8{boxWrite(this.owner,boxRead(this.owner)+1);return a;}Fold<U>(a:uint64,v:U):uint64{return a;}}function result():int64{let h=new H(box(0));const xs:Array<string>=["a","b"];const n=xs.reduce(h.Fold,h.Seed());return int64(n)+boxRead(h.owner)-3;}`,
		`class H{n:int64;Copy<T extends floating>(v:T):T{return v;}Copy(v:int64):int64{return v;}}function result():int64{const h=new H(0);const xs:[2]int64=[20,22];const ys=xs.map(h.Copy);return ys[0]+ys[1];}`,
		`class H{n:int64;Fold<A=uint8>(a:A,v:string):A{return a;}Fold(v:[1]string):int64{return 0;}}function result():int64{const h=new H(0);const xs:[1]string=["x"];return xs.reduce(h.Fold,42);}`,
		`class H{owner:Box<int64>;Copy<T>(v:T):T{boxWrite(this.owner,boxRead(this.owner)+1);return v;}Copy(v:[1]string):[1]string{return v;}}function result():int64{let h=new H(box(0));const xs:[0]int64=[];xs.map(h.Copy);return 42+boxRead(h.owner);}`,
		`function Copy<T>(this:string,v:T):T{return v;}function Copy<U>(this:[1]int64,v:U):U{return v;}function result():int64{const h="receiver";return h.Copy(42);}`,
	}
}

func methodOverloadInferenceBadPrograms() []string {
	return []string{
		`class H{n:int64;F<T>(v:T):T{return v;}F<U>(v:U):U{return v;}}function result():int64{const h=new H(0);const xs:[1]int64=[1];xs.map(h.F);return 0;}`,
		`class H{n:int64;F<T>(v:T):T{return v;}F(v:int64):int64{return v;}}function result():int64{const h=new H(0);const xs:[1]int64=[1];xs.map(h.F);return 0;}`,
		`class H{n:int64;F<T>(v:T):T{return v;}F<U>(v:U,i:int64):U{return v;}}function result():int64{const h=new H(0);const xs:[1]int64=[1];xs.map(h.F);return 0;}`,
		`class H{n:int64;F<T extends integer>(v:T):T{return v;}F<U extends floating>(v:U):U{return v;}}function result():int64{const h=new H(0);const xs:Array<string>=["x"];xs.map(h.F);return 0;}`,
		`class H{n:int64;F<T>(a:uint8,v:T):uint8{return a;}F<U>(a:uint64,v:U):uint64{return a;}}function result():int64{const h=new H(0);const xs:[1]string=["x"];return int64(xs.reduce(h.F,42));}`,
		`class H{n:int64;F<T>(a:T,v:int64):T{return a;}F<U>(a:U,v:int64,i:int64):U{return a;}}function result():int64{const h=new H(0);const xs:[1]int64=[1];return xs.reduce(h.F,42);}`,
		`class H{n:int64;F<P,T=P>(v:T):T{return v;}F(v:string):string{return v;}}function result():int64{const h=new H(0);const xs:[1]int64=[1];xs.map(h.F<int8>);return 0;}`,
		`class H{owner:Box<int64>;F<T>(v:T):T{boxWrite(this.owner,1);return v;}F(v:[1]string):[1]string{return v;}}function result():int64{const h=new H(box(0));const xs:[0]int64=[];xs.map(h.F);return 0;}`,
		`class H{owner:Box<int64>;F<T>(v:T):Box<int64>{return box(1);}F(v:[1]string):[1]string{return v;}}function result():int64{let h=new H(box(0));const xs:[1]int64=[1];xs.map(h.F);return 0;}`,
		`class H{n:int64;F<T>(v:T):T{return v;}F(v:[1]string):[1]string{return v;}}function result():int64{const h=new H(0);return h.F(42);}`,
		`class H{n:int64;F<T>(v:T):T{return v;}F(v:[1]string):[1]string{return v;}}function result():int64{const h=new H(0);const f=h.F;return 0;}`,
		`class H{n:int64;F<T>(v:T):boolean{return true;}F<U>(v:U,i:int64):int64{return i;}}function result():int64{const h=new H(0);const xs:[1]int64=[1];return xs.every(h.F)?1:0;}`,
	}
}

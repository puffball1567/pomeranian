package cppfrontendtest

import (
	"fmt"
	"testing"
)

func TestCPPFrontendMethodOverloadInferenceRetainedAdapters(t *testing.T) {
	for i, source := range []string{
		`function F(x:int64=42):int64{return x;}function F(x:boolean):int64{return 2;}function result():int64{const f:(x:int64)=>int64=F;return f();}`,
		`function F<T>(this:T,...xs:Array<T>):int64{return len(xs);}function result():int64{const n:int64=1;const f=n.F;return f()+42;}`,
		`function F(this:int64,...xs:Array<int64>):int64{return this+len(xs);}function result():int64{const n:int64=40;const f=n.F;return f(1,2);}`,
		`class A{F<T>(...xs:Array<T>):int64{return len(xs);}F(v:int64):int64{return v;}}function result():int64{const a=new A();const xs:[2]int64=[20,22];const ys=xs.map(a.F);return ys[0]+ys[1];}`,
	} {
		t.Run(fmt.Sprint(i), func(t *testing.T) { checkMethodOverloadConstraintProgram(t, source) })
	}
}

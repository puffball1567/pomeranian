package cppfrontendtest

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

const valueFlowComplex = `
import cpp {Record} from "output";
class Stamp{value:complex128;pair:[2]complex64;}
function Bits32(v:float32):void{Record(isNaN(v)?-1:int64(bitCast<uint32>(v)));}
function Bits64(v:float64):void{Record(isNaN(v)?-1:int64(bitCast<uint64>(v)));}
function C32(v:complex64):void{Bits32(real(v));Bits32(imag(v));}
function C64(v:complex128):void{Bits64(real(v));Bits64(imag(v));}
function First(a:complex128,b:complex128):complex128{return a;}
function Last(a:complex128,b:complex128):complex128{return b;}
function Invoke<T extends comparable>(visit:(v:T)=>void,value:T):void{visit(value);}
function Guard<T extends comparable>(value:T,visit:(v:T)=>void):void{defer Invoke<T>(visit,value);}
function Finish(stamp:Stamp,fn:(a:complex128,b:complex128)=>complex128,a:complex128,b:complex128):void{
  for(const v of stamp.pair){C32(v);}C64(stamp.value);C64((fn??First)(a,b));
}
function Run(x:uint64,y:uint64,flag:boolean):int64{
  const a32=complex64(bitCast<float32>(uint32(x)),bitCast<float32>(uint32(y)));
  const b32=complex64(bitCast<float32>(uint32(y)),bitCast<float32>(uint32(x)));
  const a=complex128(bitCast<float64>(x),bitCast<float64>(y));
  const b=complex128(bitCast<float64>(y),bitCast<float64>(x));
  let stamp=new Stamp(a,[a32,b32]);defer Finish(stamp,flag?First:Last,a,b);
  stamp.value=b;stamp.pair[0]=b32;Guard<complex128>(a,C64);return 42;
}
function result():int64{return Run(0,0,true);}
`

func testAutomaticValueFlowComplex(t *testing.T) {
	m, cpp := deferredNative(t, valueFlowComplex)
	var symbol string
	for _, f := range m.Functions {
		if f.Name == "Run" {
			symbol = f.Symbol
		}
	}
	h := fmt.Sprintf("\nint main(){std::uint64_t x,y;int flag;while(std::cin>>x>>y>>flag){const auto value=%s(x,y,flag!=0);std::cout<<value<<\"|\\n\";}}", symbol)
	var input, want strings.Builder
	bits := func(v uint64, narrow bool) uint64 {
		if narrow {
			v = uint64(uint32(v))
			if math.IsNaN(float64(math.Float32frombits(uint32(v)))) {
				return ^uint64(0)
			}
		} else if math.IsNaN(math.Float64frombits(v)) {
			return ^uint64(0)
		}
		return v
	}
	rows := nestedStorageInputs()
	for i, row := range rows {
		x, y, flag := row[0], row[1], i%2 == 0
		fmt.Fprintln(&input, x, y, boolDigit(flag))
		for _, component := range []uint64{bits(x, false), bits(y, false), bits(x, true), bits(y, true), bits(y, true), bits(x, true), bits(x, false), bits(y, false)} {
			fmt.Fprintf(&want, "%d;", component)
		}
		if !flag {
			x, y = y, x
		}
		fmt.Fprintf(&want, "%d;%d;42|\n", bits(x, false), bits(y, false))
	}
	checkMapNativeModes(t, append(deferredFullTraceCPP(cpp), []byte(h)...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d pairs: both complex widths, fixed arrays, nominal value-class copies, stored complex-returning functions and copy-bounded generic registrations match handwritten Go component observations; NaNs compare by classification, all other components by exact bits", len(rows))
}

package cppfrontendtest

import "strconv"

const constructorTryFieldHelpers = `
function Mark(v:uint64):void{Step(uint8(v));}function Finish(v:uint64):void{Mark(v);}
function Raise(v:int64):void{const local=box(v);defer Finish(uint64(boxRead(local))+40);if(v%3==0){Mark(1);throw v+7;}Mark(2);}
class Hooks{static set resource(v:Box<uint64>){Mark(50);boxWrite(v,boxRead(v)+1);Mark(boxRead(v));}static set take(v:Box<uint64>){const owned=v;Mark(51);Mark(boxRead(owned));}}
`
const constructorTryFieldBody = `
class Flow{
 base:uint64=7;x:uint64;y:uint64;text:string;during:uint64;
 constructor(n:uint64){
  const m=int64(n%uint64(97))-48;defer Finish(99);
  try{
   if(m%7==0){throw m+5;}
   const scoped=box(m);defer Finish(uint64(boxRead(scoped))+10);this.base+=1;
   this.x=n+1;this.text="pending\0\xff"+formatInteger(m);
   Raise(m);if(m%5==0){throw m-11;}
   this.y=this.x+this.base;this.text+="!";this.during=Trace();
  }catch(error){
   defer Finish(uint64(error)+20);error++;this.base+=2;
   let p=box(n+uint64(error));Hooks.resource=p;defer Finish(boxRead(p));
   this.y=boxRead(p);this.x=this.y+this.base;Hooks.take=p;
   this.text="caught\0\xff"+formatInteger(error);this.during=Trace();
  }
  Mark(80);
 }
 Total(extra:uint64=2):uint64{return this.base+this.x+this.y+uint64(len(this.text))+extra;}
}
function Evaluate(n:uint64,unused:uint64):[10]uint64{Reset();let value=new Flow(n);const saved=value;const bound=saved.Total;value.x+=1;value.text+="!";return [value.base,value.x,value.y,uint64(len(value.text)),uint64(len(saved.text)),value.during,saved.Total(2),bound(2),Trace(),Calls()];}
function result():int64{return 42;}
`

func constructorTryFieldSource(native bool) string {
	prelude := `function Step(v:uint8):void{}function Reset():void{}function Trace():uint64{return 0;}function Calls():uint64{return 0;}`
	if native {
		prelude = `import cpp {Reset,Step,Trace,Calls} from "enums";`
	}
	return prelude + constructorTryFieldHelpers + constructorTryFieldBody
}

// Status returns and explicit scope functions model error propagation and
// lexical cleanup without using native exceptions or Go panic.
func handwrittenConstructorTryFields(n, _ uint64, native bool) [10]uint64 {
	var trace, calls uint64
	mark := func(v uint64) {
		if native {
			trace = trace*10 + uint64(uint8(v))
			calls++
		}
	}
	raise := func(v int64) (int64, bool) {
		defer mark(uint64(v) + 40)
		if v%3 == 0 {
			mark(1)
			return v + 7, true
		}
		mark(2)
		return 0, false
	}
	base := uint64(7)
	var x, y, length, during uint64
	m := int64(n%97) - 48
	func() {
		defer mark(99)
		code, bad := func() (int64, bool) {
			if m%7 == 0 {
				return m + 5, true
			}
			defer mark(uint64(m) + 10)
			base++
			x = n + 1
			length = uint64(9 + len(strconv.FormatInt(m, 10)))
			e, failed := raise(m)
			if failed {
				return e, true
			}
			if m%5 == 0 {
				return m - 11, true
			}
			y = x + base
			length++
			during = trace
			return 0, false
		}()
		if bad {
			func() {
				error := code
				defer mark(uint64(error) + 20)
				error++
				base += 2
				p := n + uint64(error)
				mark(50)
				p++
				mark(p)
				defer mark(p)
				y = p
				x = y + base
				mark(51)
				mark(p)
				length = uint64(8 + len(strconv.FormatInt(error, 10)))
				during = trace
			}()
		}
		mark(80)
	}()
	total := base + x + y + length + 2
	return [10]uint64{base, x + 1, y, length + 1, length, during, total, total, trace, calls}
}

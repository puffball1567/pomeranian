package cppfrontendtest

import "strconv"

const constructorAbandonedPadding = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func constructorAbandonedSource(native, inverted bool) string {
	prelude := `function Reset():void{}function Step(v:uint8):void{}function Trace():uint64{return 0;}function Calls():uint64{return 0;}`
	if native {
		prelude = `import cpp {Reset,Step,Trace,Calls} from "enums";`
	}
	const normal = `this.x=n+1;this.text="normal-` + constructorAbandonedPadding + `\0\xff"+formatInteger(n);`
	const abandoned = `
const scoped=box(n+2);defer Finish(3);
this.x=boxRead(scoped);
this.text="partial-` + constructorAbandonedPadding + `\0\xff"+formatInteger(this.x);
this.base+=4;Step(2);throw int64(n%uint64(97));`
	branch := `if(Decide(n)){` + normal + `}else{` + abandoned + `}`
	if inverted {
		branch = `if(!Decide(n)){` + abandoned + `}else{` + normal + `}`
	}
	return prelude + `
function Finish(v:uint8):void{Step(v);}
function Decide(n:uint64):boolean{Step(1);return n%uint64(3)!=0;}
class Abandoned{
 base:uint64=7;x:uint64;y:uint64;text:string;during:uint64;
 constructor(n:uint64){
  defer Finish(9);
  try{` + branch + `
   this.y=this.x+this.base;this.text+="!";this.during=Trace();Step(4);
  }catch(error){
   defer Finish(8);Step(5);error++;
   this.x=n+uint64(error);this.y=this.base+this.x;
   this.text="caught-` + constructorAbandonedPadding + `\0\xff"+formatInteger(error);
   this.during=Trace();
  }
  Step(6);
 }
 Total(extra:uint64=2):uint64{return this.base+this.x+this.y+uint64(len(this.text))+extra;}
}
function Evaluate(n:uint64,unused:uint64):[10]uint64{
 Reset();let value=new Abandoned(n);const saved=value;const bound=saved.Total;
 value.x+=1;value.text+="!";
 return [value.base,value.x,value.y,uint64(len(value.text)),uint64(len(saved.text)),value.during,Trace(),Calls(),saved.Total(2),bound(2)];
}
function Texts(n:uint64):[3]string{
 Reset();let value=new Abandoned(n);const saved=value;const original=value.text;
 value.text+="!";return [value.text,saved.text,original];
}
function result():int64{return 42;}
`
}

// Status selection and lexical cleanup model unwinding without Go exceptions.
// Protected-only values are discarded; incoming base writes survive recovery.
func handwrittenConstructorAbandoned(n uint64) ([10]uint64, [3]string) {
	var trace, calls uint64
	mark := func(v uint64) { trace = trace*10 + v; calls++ }
	base := uint64(7)
	var x, y, during uint64
	var text string
	func() {
		defer mark(9)
		mark(1)
		code, failed := func() (int64, bool) {
			if n%3 != 0 {
				x = n + 1
				text = "normal-" + constructorAbandonedPadding + "\x00\xff" + strconv.FormatUint(n, 10)
			} else {
				defer mark(3)
				x = n + 2
				text = "partial-" + constructorAbandonedPadding + "\x00\xff" + strconv.FormatUint(x, 10)
				base += 4
				mark(2)
				return int64(n % 97), true
			}
			y = x + base
			text += "!"
			during = trace
			mark(4)
			return 0, false
		}()
		if failed {
			func() {
				defer mark(8)
				mark(5)
				code++
				x = n + uint64(code)
				y = base + x
				text = "caught-" + constructorAbandonedPadding + "\x00\xff" + strconv.FormatInt(code, 10)
				during = trace
			}()
		}
		mark(6)
	}()
	total := base + x + y + uint64(len(text)) + 2
	return [10]uint64{base, x + 1, y, uint64(len(text) + 1), uint64(len(text)), during, trace, calls, total, total}, [3]string{text + "!", text, text}
}

package cppfrontendtest

import "strconv"

const constructorDeferHelpers = `
function Mark(v:uint64):void{Step(uint8(v));}
function Finish(v:uint64=Next(17)):void{Mark(v);}
function TextFinish(v:string):void{Mark(uint64(len(v))+30);}
function Next(v:uint64):uint64{Mark(v+100);return v+1;}
class Hooks{
 static set resource(v:Box<uint64>){Mark(50);boxWrite(v,boxRead(v)+1);Mark(boxRead(v));}
 static set take(v:Box<uint64>){const owned=v;Mark(51);Mark(boxRead(owned));}
}
`
const constructorDeferBody = `
class Flow{
 base:uint64=7;x:uint64;y:uint64;text:string;during:uint64;
 constructor(n:uint64){
  defer Finish(90);
  if(n%uint64(2)==uint64(0)){
   defer Finish(Next(n));defer Finish(91);defer Finish();
   let label="even\0\xff"+formatInteger(n);defer TextFinish(label);label+="changed";
   let p=box(n);Hooks.resource=p;defer Finish(boxRead(p));this.x=boxRead(p);Hooks.take=p;
   this.y=this.x+this.base;this.text=label;
   let i=0;while(i<3){defer Finish(uint64(i)+20);i++;if(i==2){continue;}if(i==3){break;}Mark(uint64(i)+40);}
   this.during=Trace();
  }else{
   switch(n%uint64(3)){
    case 0:{defer Finish(Next(n));defer Finish(92);this.y=n+5;this.x=this.y+this.base;this.text="zero"+formatInteger(n);this.during=Trace();}
    case 1:{defer Finish(93);this.x=n+2;this.y=this.x+this.base;this.text="one"+formatInteger(n);this.during=Trace();}break;
    default:{defer Finish(94);this.x=n-1;this.y=this.x+this.base;this.text="other"+formatInteger(n);this.during=Trace();}
   }
  }
  Mark(80);
 }
 Total(extra:uint64=2):uint64{return this.base+this.x+this.y+uint64(len(this.text))+extra;}
}
function Evaluate(n:uint64,unused:uint64):[10]uint64{
 Reset();let value=new Flow(n);const saved=value;const bound=saved.Total;
 value.x+=1;value.text+="!";
 return [value.base,value.x,value.y,uint64(len(value.text)),uint64(len(saved.text)),value.during,saved.Total(2),bound(2),Trace(),Calls()];
}
function result():int64{return 42;}
`

func constructorDeferSource(native bool) string {
	prelude := `function Step(v:uint8):void{}function Reset():void{}function Trace():uint64{return 0;}function Calls():uint64{return 0;}`
	if native {
		prelude = `import cpp {Reset,Step,Trace,Calls} from "enums";`
	}
	return prelude + constructorDeferHelpers + constructorDeferBody
}

func handwrittenConstructorDefer(n, _ uint64, native bool) [10]uint64 {
	var trace, calls uint64
	mark := func(v uint64) {
		if native {
			trace = trace*10 + uint64(uint8(v))
			calls++
		}
	}
	next := func(v uint64) uint64 { mark(v + 100); return v + 1 }
	base := uint64(7)
	var x, y, length, during uint64
	digits := uint64(len(strconv.FormatUint(n, 10)))
	func() {
		defer mark(90)
		if n%2 == 0 {
			func() {
				defer mark(next(n))
				defer mark(91)
				defer func() { mark(next(17)) }()
				original := 6 + digits
				defer mark(original + 30)
				length = original + 7
				mark(50)
				p := n + 1
				mark(p)
				defer mark(p)
				x = p
				mark(51)
				mark(p)
				y = x + base
				for i := uint64(0); i < 3; {
					stop := func() bool {
						defer mark(i + 20)
						i++
						if i == 2 {
							return false
						}
						if i == 3 {
							return true
						}
						mark(i + 40)
						return false
					}()
					if stop {
						break
					}
				}
				during = trace
			}()
		} else {
			key := n % 3
			if key == 0 {
				func() {
					defer mark(next(n))
					defer mark(92)
					y = n + 5
					x = y + base
					length = 4 + digits
					during = trace
				}()
			}
			if key == 0 || key == 1 {
				func() { defer mark(93); x = n + 2; y = x + base; length = 3 + digits; during = trace }()
			} else {
				func() { defer mark(94); x = n - 1; y = x + base; length = 5 + digits; during = trace }()
			}
		}
		mark(80)
	}()
	total := base + x + y + length + 2
	return [10]uint64{base, x + 1, y, length + 1, length, during, total, total, trace, calls}
}

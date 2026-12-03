package cppfrontendtest

import "strconv"

const constructorStaticHooks = `
function Rhs(v:uint64):uint64{Step(2);return v;}
function Flag(v:boolean):boolean{Step(2);return v;}
class Hooks {
 static get value():uint64{Step(1);return 31;}
 static set value(v:uint64){Step(3);Step(uint8(v));}
 static get flag():boolean{Step(4);return false;}
 static set flag(v:boolean){Step(5);Step(v?uint8(6):uint8(7));}
 static get text():string{Step(8);return "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789\0\xff";}
 static set text(v:string){Step(9);Step(uint8(len(v)));}
 static set resource(v:Box<uint64>){Step(10);boxWrite(v,boxRead(v)+1);Step(uint8(boxRead(v)));}
 static set take(v:Box<uint64>){const owned=v;Step(11);Step(uint8(boxRead(owned)));}
}
type HookAlias=Hooks;
`

const constructorStaticBody = `
class Flow {
 base:uint64=7;x:uint64;y:uint64;text:string;
 constructor(n:uint64){
  if(n%uint64(2)==uint64(0)){
   HookAlias.value=Rhs(n);this.x=n+this.base;
   let i=0;while(i<3){i++;if(i==2){continue;}HookAlias.value+=Rhs(uint64(i));HookAlias.flag||=Flag(true);}
   let owned=box(n);HookAlias.resource=owned;this.y=this.x+boxRead(owned);HookAlias.take=owned;
   this.text=HookAlias.text+formatInteger(n);HookAlias.text=this.text;
  }else{
   HookAlias.flag&&=Flag(true);
   switch(n%uint64(3)){
    case 0:{HookAlias.value++;this.y=n+5;this.x=this.y+this.base;this.text="zero\0\xff"+formatInteger(n);HookAlias.text=this.text;}break;
    case 1:{this.base+=2;HookAlias.value=Rhs(this.base);this.x=n+this.base;this.y=this.x+2;this.text="one"+formatInteger(n);HookAlias.text=this.text;}break;
    default:{HookAlias.value-=Rhs(n);this.x=n-2;this.y=this.x+this.base;this.text="other"+formatInteger(n);HookAlias.text=this.text;}
   }
  }
  HookAlias.value+=this.x;
 }
 Total(extra:uint64=2):uint64{return this.base+this.x+this.y+uint64(len(this.text))+extra;}
}
function Evaluate(n:uint64,unused:uint64):[9]uint64 {
 Reset();let value=new Flow(n);const snapshot=value;const bound=snapshot.Total;
 value.x+=1;value.text+="!";
 return [value.base,value.x,value.y,uint64(len(value.text)),uint64(len(snapshot.text)),snapshot.Total(2),bound(2),Trace(),Calls()];
}
function result():int64{return 42;}
`

func constructorStaticSource(native bool) string {
	prelude := `function Step(v:uint8):void{}function Reset():void{}function Trace():uint64{return 0;}function Calls():uint64{return 0;}`
	if native {
		prelude = `import cpp {Reset,Step,Trace,Calls} from "enums";`
	}
	return prelude + constructorStaticHooks + constructorStaticBody
}

func handwrittenConstructorStatic(n, _ uint64) [9]uint64 {
	var trace, calls uint64
	step := func(v uint8) { trace = trace*10 + uint64(v); calls++ }
	set := func(v uint64) { step(3); step(uint8(v)) }
	base := uint64(7)
	var x, y, length uint64
	digits := uint64(len(strconv.FormatUint(n, 10)))
	if n%2 == 0 {
		step(2)
		set(n)
		x = n + base
		for i := uint64(1); i <= 3; i++ {
			if i == 2 {
				continue
			}
			step(1)
			step(2)
			set(31 + i)
			step(4)
			step(2)
			step(5)
			step(6)
		}
		step(10)
		step(uint8(n + 1))
		y = x + n + 1
		step(11)
		step(uint8(n + 1))
		step(8)
		length = 64 + digits
		step(9)
		step(uint8(length))
	} else {
		step(4)
		switch n % 3 {
		case 0:
			step(1)
			set(32)
			y = n + 5
			x = y + base
			length = 6 + digits
		case 1:
			base += 2
			step(2)
			set(base)
			x = n + base
			y = x + 2
			length = 3 + digits
		default:
			step(1)
			step(2)
			set(31 - n)
			x = n - 2
			y = x + base
			length = 5 + digits
		}
		step(9)
		step(uint8(length))
	}
	step(1)
	set(31 + x)
	total := base + x + y + length + 2
	return [9]uint64{base, x + 1, y, length + 1, length, total, total, trace, calls}
}

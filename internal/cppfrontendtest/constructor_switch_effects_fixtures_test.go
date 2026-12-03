package cppfrontendtest

import (
	"strconv"
	"strings"
)

const constructorSwitchEffectsHelpers = `function Mark(v:uint64):void{Step(uint8(v));}function Finish(v:uint64):void{Mark(v);}function Next(v:uint64):uint64{Mark(v+100);return v+1;}class Hooks{static set resource(v:Box<uint64>){Mark(50);boxWrite(v,boxRead(v)+1);Mark(boxRead(v));}static set take(v:Box<uint64>){const owned=v;Mark(51);Mark(boxRead(owned));}}`
const constructorSwitchEffectsBranch = `
 let total=n+BIAS;this.base+=BIAS;
 defer Finish(90+BIAS);
 switch(Next(n%uint64(3))){
  case uint64(1):{defer Finish(10);total+=3;this.base+=1;}
  case uint64(2):{defer Finish(11);total+=5;}break;
  default:{defer Finish(12);total+=7;}
 }
 let i=0;
 outer:while(i<4){
  defer Finish(uint64(i)+20);i++;
  switch(i){
   case 1:
    switch(n%uint64(3)){case uint64(0):{defer Finish(30);this.base+=2;total+=2;}break;default:{defer Finish(31);total+=3;}}
    break;
   case 2:{defer Finish(32);total+=4;if(n%uint64(3)==uint64(0)){continue outer;}}break;
   case 3:
    for(let j=0;j<3;j++){defer Finish(uint64(j)+40);
     switch(j){case 0:total+=5;break;case 1:if(n%uint64(3)==uint64(1)){break outer;}total+=6;continue;default:total+=7;}
     total+=8;
    }break;
   default:total+=9;
  }
  total+=10;if(i==4){break;}
 }
 switch(n%uint64(3)){case uint64(0):this.base+=10;break;case uint64(1):total+=11;}
 let p=box(total);Hooks.resource=p;defer Finish(boxRead(p));total=boxRead(p);Hooks.take=p;
 this.x=total;this.y=this.x+this.base;this.text="value\0\xff"+formatInteger(n);this.during=Trace();
`

func constructorSwitchEffectsSource(native bool) string {
	prelude := `function Step(v:uint8):void{}function Reset():void{}function Trace():uint64{return 0;}function Calls():uint64{return 0;}`
	if native {
		prelude = `import cpp {Reset,Step,Trace,Calls} from "enums";`
	}
	branch := func(bias string) string { return strings.ReplaceAll(constructorSwitchEffectsBranch, "BIAS", bias) }
	return prelude + constructorSwitchEffectsHelpers + `class Flow{base:uint64=7;x:uint64;y:uint64;text:string;during:uint64;constructor(n:uint64){defer Finish(99);if(n%uint64(2)==uint64(0)){` + branch("1") + `}else{` + branch("2") + `}Mark(80);}Total(extra:uint64=2):uint64{return this.base+this.x+this.y+uint64(len(this.text))+extra;}}function Evaluate(n:uint64,unused:uint64):[10]uint64{Reset();let value=new Flow(n);const saved=value;const bound=saved.Total;value.x+=1;value.text+="!";return [value.base,value.x,value.y,uint64(len(value.text)),uint64(len(saved.text)),value.during,saved.Total(2),bound(2),Trace(),Calls()];}function result():int64{return 42;}`
}

func handwrittenConstructorSwitchEffects(n, _ uint64, native bool) [10]uint64 {
	var trace, calls uint64
	mark := func(v uint64) {
		if native {
			trace = trace*10 + uint64(uint8(v))
			calls++
		}
	}
	next := func(v uint64) uint64 { mark(v + 100); return v + 1 }
	base := uint64(7)
	var x, y, during uint64
	func() {
		defer mark(99)
		func() {
			bias := uint64(1) + n%2
			total := n + bias
			base += bias
			defer mark(90 + bias)
			key := next(n % 3)
			if key == 1 {
				func() { defer mark(10); total += 3; base++ }()
			}
			if key == 1 || key == 2 {
				func() { defer mark(11); total += 5 }()
			} else {
				func() { defer mark(12); total += 7 }()
			}
			for i := uint64(0); i < 4; {
				route := func() int {
					defer mark(i + 20)
					i++
					switch i {
					case 1:
						if n%3 == 0 {
							func() { defer mark(30); base += 2; total += 2 }()
						} else {
							func() { defer mark(31); total += 3 }()
						}
					case 2:
						route := func() int {
							defer mark(32)
							total += 4
							if n%3 == 0 {
								return 1
							}
							return 0
						}()
						if route != 0 {
							return route
						}
					case 3:
						for j := uint64(0); j < 3; j++ {
							route := func() int {
								defer mark(j + 40)
								switch j {
								case 0:
									total += 5
								case 1:
									if n%3 == 1 {
										return 2
									}
									total += 6
									return 1
								default:
									total += 7
								}
								total += 8
								return 0
							}()
							if route == 2 {
								return 2
							}
						}
					default:
						total += 9
					}
					total += 10
					if i == 4 {
						return 2
					}
					return 0
				}()
				if route == 2 {
					break
				}
			}
			switch n % 3 {
			case 0:
				base += 10
			case 1:
				total += 11
			}
			mark(50)
			total++
			mark(total)
			defer mark(total)
			mark(51)
			mark(total)
			x = total
			y = x + base
			during = trace
		}()
		mark(80)
	}()
	length := uint64(7 + len(strconv.FormatUint(n, 10)))
	total := base + x + y + length + 2
	return [10]uint64{base, x + 1, y, length + 1, length, during, total, total, trace, calls}
}

package cppfrontendtest

import (
	"strconv"
	"strings"
)

const constructorCatchHelpers = `
function Mark(v:uint64):void{Step(uint8(v));}
function Finish(v:uint64):void{Mark(v);}
function Raise(v:int64):void{const local=box(v);defer Finish(uint64(boxRead(local))+40);if(v%3==0){Mark(1);throw v+7;}Mark(2);}
class Hooks{static set resource(v:Box<uint64>){Mark(50);boxWrite(v,boxRead(v)+1);Mark(boxRead(v));}static set take(v:Box<uint64>){const owned=v;Mark(51);Mark(boxRead(owned));}}
`
const constructorCatchBranch = `
 const m=int64(n%uint64(97))-48;let total=n+BIAS;
 defer Finish(100+BIAS);
 try{
  const scoped=box(m);defer Finish(uint64(boxRead(scoped))+10);
  this.base+=BIAS;Raise(m);total+=3;Mark(3);
  if(m%5==0){throw m-11;}
 }catch(error){
  defer Finish(uint64(error)+20);error+=1;total+=uint64(error);Mark(4);this.base+=2;
  try{const held=box(error);defer Finish(uint64(boxRead(held))+30);if(error%2==0){throw error+9;}Mark(5);}
  catch(inner){Mark(uint64(inner));total+=uint64(inner);}
 }
 try{
  try{if(m%4==0){defer Finish(61);throw m-5;}Mark(6);}
  catch(first){defer Finish(62);first+=2;Mark(uint64(first));throw first+1;}
  Mark(7);
 }catch(last){Mark(uint64(last));total+=uint64(last);}
 let i=0;outer:while(i<4){
  defer Finish(uint64(i)+70);i++;
  try{
   defer Finish(uint64(i)+80);
   switch(i){
    case 1:if(m%2==0){throw m+3;}total+=5;break;
    case 2:if(m%3==1){continue outer;}total+=6;break;
    case 3:if(m%3==-1){break outer;}total+=7;break;
    default:total+=8;
   }
   Mark(8);
  }catch(code){defer Finish(uint64(code)+90);total+=uint64(code);if(i==1){continue outer;}}
  total+=10;
 }
 let p=box(total);Hooks.resource=p;defer Finish(boxRead(p));total=boxRead(p);Hooks.take=p;
 this.x=total;this.y=this.x+this.base;this.text="caught\0\xff"+formatInteger(m);this.during=Trace();
`

func constructorCatchSource(native bool) string {
	prelude := `function Step(v:uint8):void{}function Reset():void{}function Trace():uint64{return 0;}function Calls():uint64{return 0;}`
	if native {
		prelude = `import cpp {Reset,Step,Trace,Calls} from "enums";`
	}
	branch := func(bias string) string { return strings.ReplaceAll(constructorCatchBranch, "BIAS", bias) }
	return prelude + constructorCatchHelpers + `class Flow{base:uint64=7;x:uint64;y:uint64;text:string;during:uint64;constructor(n:uint64){defer Finish(99);if(n%uint64(2)==uint64(0)){` + branch("1") + `}else{` + branch("2") + `}Mark(80);}Total(extra:uint64=2):uint64{return this.base+this.x+this.y+uint64(len(this.text))+extra;}}function Evaluate(n:uint64,unused:uint64):[10]uint64{Reset();let value=new Flow(n);const saved=value;const bound=saved.Total;value.x+=1;value.text+="!";return [value.base,value.x,value.y,uint64(len(value.text)),uint64(len(saved.text)),value.during,saved.Total(2),bound(2),Trace(),Calls()];}function result():int64{return 42;}`
}

// Status returns model source errors independently of native exception handling.
// Separate functions give each lexical scope its own Go defer lifetime.
func handwrittenConstructorCatch(n, _ uint64, native bool) [10]uint64 {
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
	var x, y, during uint64
	m := int64(n%97) - 48
	func() {
		defer mark(99)
		func() {
			bias := uint64(1) + n%2
			total := n + bias
			defer mark(100 + bias)
			code, failed := func() (int64, bool) {
				defer mark(uint64(m) + 10)
				base += bias
				e, bad := raise(m)
				if bad {
					return e, true
				}
				total += 3
				mark(3)
				if m%5 == 0 {
					return m - 11, true
				}
				return 0, false
			}()
			if failed {
				func() {
					error := code
					defer mark(uint64(error) + 20)
					error++
					total += uint64(error)
					mark(4)
					base += 2
					inner, bad := func() (int64, bool) {
						defer mark(uint64(error) + 30)
						if error%2 == 0 {
							return error + 9, true
						}
						mark(5)
						return 0, false
					}()
					if bad {
						mark(uint64(inner))
						total += uint64(inner)
					}
				}()
			}
			last, bad := func() (int64, bool) {
				first, failed := func() (int64, bool) {
					if m%4 == 0 {
						return func() (int64, bool) { defer mark(61); return m - 5, true }()
					}
					mark(6)
					return 0, false
				}()
				if failed {
					return func() (int64, bool) { defer mark(62); first += 2; mark(uint64(first)); return first + 1, true }()
				}
				mark(7)
				return 0, false
			}()
			if bad {
				mark(uint64(last))
				total += uint64(last)
			}
			for i := uint64(0); i < 4; {
				route := func() int {
					defer mark(i + 70)
					i++
					code, failed, route := func() (int64, bool, int) {
						defer mark(i + 80)
						switch i {
						case 1:
							if m%2 == 0 {
								return m + 3, true, 0
							}
							total += 5
						case 2:
							if m%3 == 1 {
								return 0, false, 1
							}
							total += 6
						case 3:
							if m%3 == -1 {
								return 0, false, 2
							}
							total += 7
						default:
							total += 8
						}
						mark(8)
						return 0, false, 0
					}()
					if failed {
						route = func() int {
							defer mark(uint64(code) + 90)
							total += uint64(code)
							if i == 1 {
								return 1
							}
							return 0
						}()
					}
					if route != 0 {
						return route
					}
					total += 10
					return 0
				}()
				if route == 2 {
					break
				}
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
	length := uint64(8 + len(strconv.FormatInt(m, 10)))
	total := base + x + y + length + 2
	return [10]uint64{base, x + 1, y, length + 1, length, during, total, total, trace, calls}
}

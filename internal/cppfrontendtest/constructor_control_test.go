package cppfrontendtest

import "testing"

const constructorControlSource = `class Flow{
 base:int64=7;x:int64;y:int64;label:string;rows:[2]int64;byte:uint8;
 constructor(n:int64){
  const same=19;
  if(n<0){
   let seed=n+3;let i=0;
   while(i<5){i++;if(i==2){continue;}seed+=i;if(i==4){break;}}
   if(seed<0){seed-=2;}else{seed+=2;}
   this.x=seed;
   if(this.x<0){
    const same=this.x+this.base;
    if(same%2==0){this.y=same;this.label="even\0\xff";this.rows=[same,this.x];this.byte=255;}
    else{const extra=same+1;this.y=extra;this.label="odd";this.rows=[this.x,extra];this.byte=127;}
    assert(same==this.x+this.base);
   }else{
    const delta=seed+1;
    {const same=delta+2;this.y=same;this.label="positive";this.rows=[same,seed];this.byte=250;}
   }
   this.y+=this.x;this.rows[1]+=this.y;
   let count=0;while(count<3){this.byte++;count++;}
   const snapshot=this;assert(snapshot.Read()==this.Read());
  }else{
   let seed=n;{const seed=3;assert(seed==3);}seed+=4;
   for(let i=0;i<n%3;i++){if(i==0){continue;}seed+=i;}
   if(seed%2==0){seed+=1;}
   if(seed<10){const bump=this.base+seed;this.x=bump;this.y=this.x+1;this.label="small";this.rows=[seed,bump];this.byte=254;}
   else{this.y=seed;this.x=this.y+this.base;this.label="large";this.rows=[seed,this.x];this.byte=1;}
  }
  assert(same==19);
  if(n==0){return;}
  this.label+="!";this.rows[0]+=1;
 }
 Read():int64{return this.x+this.y;}
}
function Evaluate(x:int64):int64{
 const a=new Flow(x%31);let copy=a;copy.label="changed";copy.rows[0]=999;
 const bound=a.Read;return a.Read()+bound()+a.rows[0]+a.rows[1]+len(a.label)+int64(a.byte);
}
function result():int64{return Evaluate(5);}`

func constructorControlOracle(x int64) int64 {
	n := x % 31
	var first, second int64
	var label string
	var rows [2]int64
	var width uint8
	if n < 0 {
		seed := n + 3
		for i := int64(1); i <= 5; i++ {
			if i == 2 {
				continue
			}
			seed += i
			if i == 4 {
				break
			}
		}
		if seed < 0 {
			seed -= 2
		} else {
			seed += 2
		}
		first = seed
		if first < 0 {
			same := first + 7
			if same%2 == 0 {
				second, label, rows, width = same, "even\x00\xff", [2]int64{same, first}, 255
			} else {
				extra := same + 1
				second, label, rows, width = extra, "odd", [2]int64{first, extra}, 127
			}
		} else {
			same := seed + 3
			second, label, rows, width = same, "positive", [2]int64{same, seed}, 250
		}
		second += first
		rows[1] += second
		for count := 0; count < 3; count++ {
			width++
		}
	} else {
		seed := n + 4
		for i := int64(0); i < n%3; i++ {
			if i == 0 {
				continue
			}
			seed += i
		}
		if seed%2 == 0 {
			seed++
		}
		if seed < 10 {
			first = 7 + seed
			second, label, rows, width = first+1, "small", [2]int64{seed, first}, 254
		} else {
			second = seed
			first, label, rows, width = second+7, "large", [2]int64{seed, second + 7}, 1
		}
	}
	if n != 0 {
		label += "!"
		rows[0]++
	}
	return 2*(first+second) + rows[0] + rows[1] + int64(len(label)) + int64(width)
}

func TestCPPFrontendConstructorControlDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, constructorControlSource, constructorControlOracle)
}

func TestCPPFrontendConstructorControlNativeMemory(t *testing.T) {
	checkValueMethodsNativeMemory(t, constructorControlSource, constructorControlOracle)
}

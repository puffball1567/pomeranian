package cppfrontendtest

import "testing"

const declarationListsSource = `function Evaluate(x:int64):int64 {
 const limit=x&15, offset=limit+1;
 let total=x, visits=0;
 for(let i=0,j=offset;i<limit;++i,j+=i,visits++) {
  if(i==2){continue;}
  if(i==7){break;}
  let a=j,b=a+i;
  {const a=true,b=2;if(a){total+=b;}}
  total+=a+b;
  if(x==7 && i==4){return total+visits;}
 }
 let i=0,j=0;
 for(i=1,j=i+1;i<4;++i,j+=i){total+=j;}
 return total+visits+i+j;
}
function result():int64{return Evaluate(5);}`

func declarationListsOracle(x int64) int64 {
	limit := x & 15
	offset := limit + 1
	total, visits := x, int64(0)
	i, j := int64(0), offset
	advance := func() { i++; j += i; visits++ }
	for ; i < limit; advance() {
		if i == 2 {
			continue
		}
		if i == 7 {
			break
		}
		a := j
		b := a + i
		{
			a := true
			b := int64(2)
			if a {
				total += b
			}
		}
		total += a + b
		if x == 7 && i == 4 {
			return total + visits
		}
	}
	i = 1
	j = i + 1
	for ; i < 4; func() { i++; j += i }() {
		total += j
	}
	return total + visits + i + j
}

func TestCPPFrontendDeclarationListsDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, declarationListsSource, declarationListsOracle)
}

func TestCPPFrontendDeclarationListsRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, body := range []string{
		`let x=1,x=2;return x;`, `let x=y,y=1;return x;`,
		`let x=1;{let y=x,x=2;}return x;`, `let x=1,y;return x;`,
		`const x=1,y=2;y++;return y;`, `let x:uint8=255,y:uint8=256;return 0;`,
		`let x=1,;return x;`, `let x=1,,y=2;return x;`, `let x=1,const y=2;return x;`,
		`for(let i=0,i=1;i<2;i++){}return 0;`, `for(let i=j,j=1;i<2;i++){}return 0;`,
		`for(let i=0,j=1;i<2;i++,j++){}return j;`,
		`for(const i=0,j=1;i<2;i++,j++){}return 0;`,
		`let i=0;for(;i<2;++i,let j=1){}return i;`,
		`let i=0;for(;i<2;++i,){}return i;`,
		`let i=0;for(i=1,;i<2;++i){}return i;`,
		`let i=0,j=1;for(;i<2,j<3;++i){}return i;`,
		`let i=0,j=1;i=1,j=2;return i;`,
	} {
		out, diagnostic, err := invoke(t, frontend, "function result():int64{"+body+"}")
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid declaration/action list accepted: %s: %v", body, err)
		}
	}
}

func TestCPPFrontendDeclarationListsExecute(t *testing.T) {
	for _, body := range []string{
		`let a=1,b=Crash();`,
		`let i=0;for(i=1,Crash();false;++i){}`,
		`let i=0;for(;i<1;++i,Crash()){continue;}`,
	} {
		t.Run(body, func(t *testing.T) {
			checkCPPFrontendTrap(t, "function result():int64{"+body+"return 0;}function Crash():int64{return 1/0;}")
		})
	}
}

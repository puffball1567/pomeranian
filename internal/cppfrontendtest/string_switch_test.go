package cppfrontendtest

import (
	"strings"
	"testing"
)

const stringSwitchSource = `function Label(s:string):string{
 switch(s){case "":return "empty";case "a":return "letter";default:return "other";}
}
function Evaluate(x:int64):int64{
 const words=["","a","\0","\xff","日本語","other"];let total=x;
 for(let i=0;i<4;i++){
  const word=words[(uint64(x)+uint64(i))%6];
  switch(word){
   case "":total+=1;
   case "a":total+=2;break;
   case "\0":continue;
   default:total+=7;
   case "\xff":total+=4;break;
   case "日本語":switch(word){case "日本語":total+=8;break;default:trap();}break;
  }
  total+=i;
 }
 return total+len(Label(words[uint64(x)%6]));
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendStringSwitchDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, stringSwitchSource, func(x int64) int64 {
		words := [6]string{"", "a", "\x00", "\xff", "日本語", "other"}
		total := x
		for i := int64(0); i < 4; i++ {
			switch words[(uint64(x)+uint64(i))%6] {
			case "":
				total++
				fallthrough
			case "a":
				total += 2
			case "\x00":
				continue
			default:
				total += 7
				fallthrough
			case "\xff":
				total += 4
			case "日本語":
				total += 8
			}
			total += i
		}
		label := "other"
		switch words[uint64(x)%6] {
		case "":
			label = "empty"
		case "a":
			label = "letter"
		}
		return total + int64(len(label))
	})
}

func TestCPPFrontendStringSwitchLazyCases(t *testing.T) {
	const source = `function Crash():string{return formatInteger(1/0);}function Evaluate(x:int64):int64{
 let text="selected";let total=x;
 switch(text){default:trap();case text:text="changed";total+=1;break;case Crash():trap();}
 switch(text){case "changed":total+=2;case Crash():total+=4;break;}
 assert(text=="changed");switch(text){}return total;
 }function result():int64{return Evaluate(5);}`
	checkScalarLoopDifferential(t, source, func(x int64) int64 { return x + 7 })
}

func TestCPPFrontendStringSwitchRejections(t *testing.T) {
	for _, body := range []string{
		`switch("a"){case "a":break;case '\x61':break;}return 0;`,
		`switch("\0"){case "\0":break;case "\x00":break;}return 0;`,
		`switch("a"){case true:break;}return 0;`,
		`switch("a"){case "a":continue;}return 0;`,
		`switch("a"){default:break;default:break;}return 0;`,
		`switch("a"){case "a":return 1;}`,
	} {
		out, d, e := invoke(t, buildFrontend(t), `function result():int64{`+body+`}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("accepted %s", body)
		}
	}
}

func TestCPPFrontendStringSwitchSingleEvaluation(t *testing.T) {
	out, d, e := invoke(t, buildFrontend(t), `function Subject():string{return "a";}function Case():string{return "b";}function result():int64{switch(Subject()){case Case():return 1;default:return 2;}}`)
	if e != nil || strings.Count(string(out), `"op":"call"`) != 2 {
		t.Fatalf("duplicated switch evaluation: %v %s", e, d)
	}
}

func TestCPPFrontendStringSwitchTraps(t *testing.T) {
	for _, body := range []string{`switch(Crash()){default:break;}`, `switch("a"){case Crash():break;}`} {
		checkCPPFrontendTrap(t, `function Crash():string{return formatInteger(1/0);}function result():int64{`+body+`return 0;}`)
	}
}

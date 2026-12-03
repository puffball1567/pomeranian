package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

func TestCPPFrontendLabeledLoopRejections(t *testing.T) {
	for _, body := range []string{
		`break missing;`, `continue missing;`,
		`outer:while(false){}break outer;`,
		`outer:while(true){while(true){continue absent;}}`,
		`outer:for(;;){outer:while(true){break outer;}}`,
		`outer:while(true){const f=():void=>{continue outer;};break;}`,
		`outer:{}`, `outer:if(true){}`, `outer:switch(1){default:break;}`,
		`outer:let x=1;`, `first:second:while(true){break first;}`,
		`1:while(true){break;}`, `outer:while(true){break outer extra;}`,
		`outer:while(true){continue outer;let x=1;}`,
		`outer:while(true){while(true){break outer;let x=1;}}`,
		`if(true){outer:while(false){}}else{while(true){break outer;}}`,
	} {
		out, d, err := invoke(t, buildFrontend(t), `function result():int64{`+body+`return 0;}`)
		if err == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid labeled loop accepted: %s", body)
		}
	}
}

func TestCPPFrontendLabeledLoopScopeAndLimits(t *testing.T) {
	// Label scope is separate from value scope and resets for each function.
	source := `function First():int64{same:while(true){break same;}return 2;}
function result():int64{const same=3;same:while(true){break same;}return First()+same;}`
	out, d, err := invoke(t, buildFrontend(t), source)
	if err != nil {
		t.Fatalf("label scope: %v %s", err, d)
	}
	if strings.Contains(string(out), "labeled_jump") {
		t.Fatal("direct label needs no routing flag")
	}
	for _, count := range []int{256, 257} {
		var body strings.Builder
		for i := 0; i < count; i++ {
			fmt.Fprintf(&body, "label%d:while(false){}", i)
		}
		out, d, err = invoke(t, buildFrontend(t), `function result():int64{`+body.String()+`return 0;}`)
		if count == 256 && err != nil {
			t.Fatalf("label boundary: %v %s", err, d)
		}
		if count == 257 && (err == nil || len(out) != 0 || !strings.Contains(d, "256 loop labels")) {
			t.Fatalf("label cap: %v %s", err, d)
		}
	}
}

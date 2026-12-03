package cppfrontendtest

import (
	"strings"
	"testing"
)

func TestCPPFrontendArraySearchStartRejections(t *testing.T) {
	for _, name := range []string{"indexOf", "lastIndexOf", "includes"} {
		for _, args := range []string{`[1],1,true`, `[1],1,"0"`, `[1],1,uint64(0)`, `[1],1,int32(0)`, `[1],1,9223372036854775808`, `[1],1,0,0`, `[uint8(1)],256,0`, `"abc","a",0,0`} {
			out, diagnostic, err := invoke(t, buildFrontend(t), `function result():int64{const found=`+name+`(`+args+`);return 0;}`)
			if err == nil || len(out) != 0 || diagnostic == "" {
				t.Fatalf("accepted %s(%s)", name, args)
			}
		}
	}
}

func TestCPPFrontendArraySearchStartSingleEvaluation(t *testing.T) {
	for _, name := range []string{"indexOf", "lastIndexOf", "includes"} {
		out, diagnostic, err := invoke(t, buildFrontend(t), `function Values():[2]int64{return [1,2];}function Needle():int64{return 1;}function Start():int64{return 0;}function result():int64{const found=`+name+`(Values(),Needle(),Start());return 0;}`)
		if err != nil || strings.Count(string(out), `"op":"call"`) != 3 {
			t.Fatalf("%s: %v %s", name, err, diagnostic)
		}
	}
}

func TestCPPFrontendArraySearchStartNormalStops(t *testing.T) {
	// The shared observer turns checked failure into normal exit 86. No hardware
	// fault is executed, including when an empty search must evaluate its start.
	for _, name := range []string{"indexOf", "lastIndexOf", "includes"} {
		for _, items := range []string{`[int64(1)]`, `empty`} {
			checkCPPFrontendTrap(t, `function Bad():int64{return 1/0;}function result():int64{const empty:[0]int64=[];const found=`+name+`(`+items+`,1,Bad());return 0;}`)
		}
	}
}

func TestCPPFrontendArraySearchStartCompilerMemory(t *testing.T) {
	checkFrontendCompilerMemoryCases(t, []compilerMemoryCase{
		{arraySearchStartSource, false}, {arraySearchStartValues, false},
		{`function result():int64{return indexOf([1],1,uint64(0));}`, true},
		{`const bad:int64=lastIndexOf([1],1,true);function result():int64{return 0;}`, true},
	})
}

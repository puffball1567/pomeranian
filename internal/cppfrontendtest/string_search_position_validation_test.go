package cppfrontendtest

import (
	"strings"
	"testing"
)

func TestCPPFrontendStringSearchPositionRejections(t *testing.T) {
	for _, method := range []string{"indexOf", "lastIndexOf", "includes", "startsWith", "endsWith"} {
		for _, args := range []string{`"abc","a",true`, `"abc","a","0"`, `"abc","a",uint64(0)`, `"abc","a",int32(0)`, `"abc","a",9223372036854775808`, `"abc","a",0,0`, `"abc",1,0`, `true,"a",0`} {
			out, diagnostic, err := invoke(t, buildFrontend(t), `function result():int64{const found=`+method+`(`+args+`);return 0;}`)
			if err == nil || len(out) != 0 || diagnostic == "" {
				t.Fatalf("accepted %s(%s)", method, args)
			}
		}
	}
}

func TestCPPFrontendStringSearchPositionSingleEvaluation(t *testing.T) {
	for _, method := range []string{"indexOf", "lastIndexOf", "includes", "startsWith", "endsWith"} {
		out, diagnostic, err := invoke(t, buildFrontend(t), `function Text():string{return "aba";}function Needle():string{return "a";}function Position():int64{return 1;}function result():int64{const found=`+method+`(Text(),Needle(),Position());return 0;}`)
		if err != nil || strings.Count(string(out), `"op":"call"`) != 3 {
			t.Fatalf("%s: %v %s", method, err, diagnostic)
		}
	}
}

func TestCPPFrontendStringSearchPositionNormalStops(t *testing.T) {
	for _, method := range []string{"indexOf", "lastIndexOf", "includes", "startsWith", "endsWith"} {
		for _, text := range []string{`"abc"`, `""`} {
			// The common observer checks normal exit 86; it never executes the
			// production hardware trap to observe these eager-evaluation paths.
			checkCPPFrontendTrap(t, `function Bad():int64{return 1/0;}function result():int64{const found=`+method+`(`+text+`,"",Bad());return 0;}`)
		}
	}
}

func TestCPPFrontendStringSearchPositionCompilerMemory(t *testing.T) {
	checkFrontendCompilerMemoryCases(t, []compilerMemoryCase{
		{stringSearchPositionSource, false}, {stringSearchPositionConstantsSource(), false},
		{`function result():int64{return lastIndexOf("a","a",uint64(0));}`, true},
		{`const Bad:boolean=endsWith("a","a",false);function result():int64{return 0;}`, true},
	})
}

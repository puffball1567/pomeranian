package cppfrontendtest

import (
	"fmt"
	"os/exec"
	"testing"
)

var constructorCompletionRejections = []string{
	`if(n<0){this.x=n;return;}this.x=n;this.y=n;`,
	`if(n<0){this.x=n;this.y=n;return;}else{this.x=n;return;}`,
	`if(n<0){return;this.x=n;this.y=n;}this.x=n;this.y=n;`,
	`if(n<0){this.x=n;this.y=n;return;}this.y=this.x;this.x=n;`,
	`if(n<0){this.x=n;this.y=n;return;}this.y=n;`,
	`if(n<0){this.x=this.y;this.y=n;return;}this.x=n;this.y=n;`,
	`if(n<0){this.x=n;this.Read();this.y=n;return;}this.x=n;this.y=n;`,
	`if(n<0){this.x=n;this.y=n;return 1;}this.x=n;this.y=n;`,
	`if(n<0){let local=n;this.x=local;this.y=n;return;}this.x=local;this.y=n;`,
	`if(n<0){const local=n;local++;this.x=n;this.y=n;return;}this.x=n;this.y=n;`,
	`if(n<0){const local=later;const later=n;this.x=local;this.y=n;return;}this.x=n;this.y=n;`,
	`if(n<0){while(n<0){this.x=n;n++;}this.y=n;return;}this.x=n;this.y=n;`,
	`if(n<0){this.x="bad";this.y=n;return;}this.x=n;this.y=n;`,
	`if(n<0){this.missing=n;this.x=n;this.y=n;return;}this.x=n;this.y=n;`,
	`switch(n){case 0:{this.x=n;return;}default:{this.x=n;this.y=n;return;}}`,
	`switch(n){case 0:{this.x=n;this.y=n;return;}}`,
	`switch(n){case 0:{this.x=n;}default:{this.y=this.x;return;}}`,
	`switch(n){case 0:{this.x=n;this.y=n;break;}default:{this.x=n;this.y=n;return;}}`,
}

func TestCPPFrontendConstructorCompletionRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for i, body := range constructorCompletionRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, diagnostic, err := invoke(t, frontend, constructorBranchInvalidSource(body))
			exit, ok := err.(*exec.ExitError)
			if !ok || exit.ExitCode() != 1 || len(out) != 0 || diagnostic == "" {
				t.Fatalf("invalid completion must exit normally without KIR: %v %s", err, diagnostic)
			}
		})
	}
}

func TestCPPFrontendConstructorCompletionCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{source: constructorCompletionSource}}
	for _, body := range constructorCompletionRejections {
		cases = append(cases, compilerMemoryCase{source: constructorBranchInvalidSource(body), reject: true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
}

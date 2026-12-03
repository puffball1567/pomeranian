package cppfrontendtest

import (
	"fmt"
	"os/exec"
	"testing"
)

var constructorControlRejections = []string{
	`if(n>0){let seed=n;if(seed>1){this.x=seed;this.y=seed;}}else{this.x=n;this.y=n;}`,
	`if(n>0){const seed=n;if(seed>1){this.x=seed;this.y=seed;}else{this.x=seed;}}else{this.x=n;this.y=n;}`,
	`if(n>0){this.x=n;if(this.y>1){this.y=n;}else{this.y=n+1;}}else{this.x=n;this.y=n;}`,
	`if(n>0){const seed=n;while(seed>0){seed--;}this.x=seed;this.y=n;}else{this.x=n;this.y=n;}`,
	`if(n>0){let seed=1;while(seed>0){this.x=n;seed--;}this.y=n;}else{this.x=n;this.y=n;}`,
	`if(n>0){let seed=n;if(seed>1){seed+=1;break;}this.x=seed;this.y=n;}else{this.x=n;this.y=n;}`,
	`let outer=n;if(n>0){const seed=n;if(seed>1){outer+=1;}this.x=n;this.y=n;}else{this.x=n;this.y=n;}`,
	`if(n>0){let seed=n;if(seed>1){const read=():int64=>seed;this.x=read();this.y=n;}else{this.x=n;this.y=n;}}else{this.x=n;this.y=n;}`,
	`if(n>0){const seed=n;if(seed>1){const local=seed;this.x=local;this.y=n;}else{const local=seed+1;this.x=local;this.y=n;}this.x+=local;}else{this.x=n;this.y=n;}`,
	`if(n>0){let seed=n;while(seed>0){const next=later;const later=seed;seed--;}this.x=seed;this.y=n;}else{this.x=n;this.y=n;}`,
	`if(n>0){const seed=n;if(seed>1){this.x=n;return;}else{this.x=n;this.y=n;}}else{this.x=n;this.y=n;}`,
}

func TestCPPFrontendConstructorControlRejections(t *testing.T) {
	for i, body := range constructorControlRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, diagnostic, err := invoke(t, buildFrontend(t), constructorBranchInvalidSource(body))
			exit, ok := err.(*exec.ExitError)
			if !ok || exit.ExitCode() != 1 || len(out) != 0 || diagnostic == "" {
				t.Fatalf("invalid control flow must exit normally with a diagnostic: %v %s", err, diagnostic)
			}
		})
	}
}

func TestCPPFrontendConstructorControlCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{source: constructorControlSource}}
	for _, body := range constructorControlRejections {
		cases = append(cases, compilerMemoryCase{source: constructorBranchInvalidSource(body), reject: true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
}

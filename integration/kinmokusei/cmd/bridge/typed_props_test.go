package main

import (
	"os"
	"testing"
)

func TestTypedPropsExecutableCLI(t *testing.T) {
	code, err := os.ReadFile("../../../../examples/components/typed-props.km")
	if err != nil {
		t.Fatal(err)
	}
	checkExecutableCLI(t, string(code))
}

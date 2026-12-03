package main

import (
	"os"
	"testing"
)

func TestModuleExecutableCLI(t *testing.T) {
	files := map[string]string{}
	for _, name := range []string{"main", "card", "types"} {
		data, err := os.ReadFile("../../../../examples/components/modules/" + name + ".km")
		if err != nil {
			t.Fatal(err)
		}
		files[name+".km"] = string(data)
	}
	checkExecutableCLIFiles(t, files, "main.km")
}

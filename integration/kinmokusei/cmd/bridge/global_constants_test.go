package main

import (
	"os"
	"testing"
)

func TestGlobalConstantExecutableCLI(t *testing.T) {
	files := map[string]string{}
	for _, name := range []string{"main", "settings"} {
		data, err := os.ReadFile("../../../../examples/components/constants/" + name + ".km")
		if err != nil {
			t.Fatal(err)
		}
		files[name+".km"] = string(data)
	}
	checkExecutableCLIFiles(t, files, "main.km")
}

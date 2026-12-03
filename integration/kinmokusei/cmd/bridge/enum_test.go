package main

import (
	"os"
	"testing"
)

func TestEnumExecutableCLI(t *testing.T) {
	files := map[string]string{}
	for _, name := range []string{"main", "state"} {
		data, err := os.ReadFile("../../../../examples/components/enums/" + name + ".km")
		if err != nil {
			t.Fatal(err)
		}
		files[name+".km"] = string(data)
	}
	checkExecutableCLIFiles(t, files, "main.km")
}

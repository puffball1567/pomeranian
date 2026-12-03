package main

import (
	"os"
	"testing"
)

func TestMethodExecutableCLI(t *testing.T) {
	files := map[string]string{}
	for _, name := range []string{"main", "counter"} {
		data, err := os.ReadFile("../../../../examples/components/methods/" + name + ".km")
		if err != nil {
			t.Fatal(err)
		}
		files[name+".km"] = string(data)
	}
	checkExecutableCLIFiles(t, files, "main.km")
}

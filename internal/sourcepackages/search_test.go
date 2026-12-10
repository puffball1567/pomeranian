package sourcepackages

import (
	"reflect"
	"strings"
	"testing"
)

func TestSearchRanksNamesKeywordsAndDescriptions(t *testing.T) {
	registry, err := decodeRegistry(strings.NewReader(`{
	  "version": 1,
	  "packages": {
	    "array": {"repository":"../array","description":"Fixed array utilities"},
	    "ArrayOps": {"repository":"../ops","keywords":["NUMERIC"]},
	    "z-fast-array": {"repository":"../fast","description":"Numeric array operations"},
	    "sequence": {"repository":"../sequence","keywords":["ARRAY","numeric"]},
	    "matrix": {"repository":"../matrix","description":"Numeric array operations"},
	    "sorting": {"repository":"../sort","description":"安定した配列ソート"}
	  }
	}`), "/catalog")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		query []string
		want  []string
	}{
		{[]string{"ArRaY"}, []string{"array", "ArrayOps", "z-fast-array", "sequence", "matrix"}},
		{[]string{"array", "numeric"}, []string{"ArrayOps", "z-fast-array", "sequence", "matrix"}},
		{[]string{"配列"}, []string{"sorting"}},
		{nil, []string{"array", "ArrayOps", "matrix", "sequence", "sorting", "z-fast-array"}},
		{[]string{"missing"}, nil},
	} {
		var names []string
		for _, result := range registry.search(tc.query) {
			names = append(names, result.Name)
		}
		if !reflect.DeepEqual(names, tc.want) {
			t.Errorf("search %q = %v, want %v", tc.query, names, tc.want)
		}
	}
	repository, entry, err := registry.lookup("/project", "array")
	if err != nil || repository != "../array" || entry != "index.pome" {
		t.Fatalf("search metadata changed install lookup: %q %q %v", repository, entry, err)
	}
}

func TestRegistrySearchMetadataValidation(t *testing.T) {
	for _, value := range []string{
		`"description":22`, `"description":null`, `"keywords":null`,
		`"keywords":"array"`, `"keywords":[1]`, `"keywords":["  "]`,
	} {
		input := `{"version":1,"packages":{"array":{"repository":"../array",` + value + `}}}`
		if _, err := parseRegistry([]byte(input)); err == nil {
			t.Errorf("accepted invalid search metadata %s", value)
		}
	}
}

func TestSearchDescriptionRemainsOneDisplayLine(t *testing.T) {
	packageInfo := registryPackage{Description: "👩‍💻\nmath\tkit\u202e\x1b[2J"}
	registry := sourceRegistry{packages: map[string]registryPackage{"array": packageInfo}}
	results := registry.search(nil)
	if len(results) != 1 || results[0].Description != "👩‍💻 math kit [2J" {
		t.Fatalf("unexpected display text: %+v", results)
	}
}

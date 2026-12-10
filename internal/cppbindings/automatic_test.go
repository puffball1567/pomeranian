package cppbindings

import (
	"context"
	"testing"
)

func TestAutomaticBindingDefersToExplicitEntry(t *testing.T) {
	explicit, err := decodeDoc(t, sample())
	if err != nil {
		t.Fatal(err)
	}
	result, err := WithAutomatic(context.Background(), explicit, []AutomaticHeader{
		{Name: "matrix", Header: "unused.hpp", TrustReason: "Reviewed scalar functions."},
	}, []ImportRequest{{Library: "matrix", Name: "Change"}}, DiscoveryOptions{Clang: "unavailable-clang"})
	if err != nil {
		t.Fatal(err)
	}
	functions, err := result.Resolve([]Import{{Library: "matrix", Names: []Selection{{Name: "Change"}}}}, nil)
	if err != nil || len(functions) != 1 || functions[0].ForeignCPP.Symbol != "matrix::change" {
		t.Fatalf("explicit binding lookup changed: %v, %v", functions, err)
	}
}

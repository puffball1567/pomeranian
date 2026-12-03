package compiler

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestMeasureCompiledStackExpandsCallGraphAndSanitizesPaths(t *testing.T) {
	content := `graph: { title: "fixture"
node: { title: "root" label: "root\nfixture.c:1:1\n96 bytes (static)" }
node: { title: "/private/build/fixture.c:child" label: "child\nfixture.c:2:1\n32 bytes (static)" }
node: { title: "/private/build/fixture.c:external" label: "external\n<built-in>" shape : ellipse }
edge: { sourcename: "root" targetname: "/private/build/fixture.c:child" }
edge: { sourcename: "/private/build/fixture.c:child" targetname: "/private/build/fixture.c:external" }
}`
	path := filepath.Join(t.TempDir(), "fixture.c.ci")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	evidence, err := measureCompiledStack(filepath.Dir(path), []FunctionWorkBound{{Function: "fixture.Result", NativeSymbol: "root"}}, nil, 127)
	if err != nil {
		t.Fatal(err)
	}
	if evidence.MaxCompiledStackBytes != 128 || evidence.WithinCompiledStackLimit || !evidence.ExternalStackPolicyNeeded {
		t.Fatalf("stack evidence = %+v", evidence)
	}
	if got := evidence.Entries[0].UnresolvedCallees; !reflect.DeepEqual(got, []string{"external"}) {
		t.Fatalf("unresolved callees = %q, want [external]", got)
	}
}

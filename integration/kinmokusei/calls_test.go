package kirbridge

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBridgeCallBoundaries(t *testing.T) {
	for _, tc := range []struct{ name, source string }{
		{"void entry", "function result():void{}"},
		{"value in void return", "function Empty():void{return 1;}function result():uint32{return 0;}"},
		{"bare value return", "function result():uint32{return;}"},
		{"void local", "function Empty():void{}function result():uint32{let x=Empty();return 0;}"},
		{"void argument", "function Empty():void{}function Echo(x:uint32):uint32{return x;}function result():uint32{return Echo(Empty());}"},
		{"void condition", "function Empty():void{}function result():uint32{if(Empty()){return 1;}return 0;}"},
		{"literal statement", "function result():uint32{1;return 0;}"},
		{"conversion statement", "function result():uint32{uint32(1);return 0;}"},
		{"arithmetic statement", "function result():uint32{let x:uint32=1;x+2;return x;}"},
		{"conversion post", "function result():uint32{for(;false;uint32(1)){}return 0;}"},
		{"after bare return", "function Empty():void{return;Empty();}function result():uint32{return 0;}"},
		{"undefined function", "function result():uint32{Missing();return 0;}"},
		{"missing annotation", "function Empty(){}function result():uint32{return 0;}"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "input.km")
			if err := os.WriteFile(path, []byte(tc.source), 0600); err != nil {
				t.Fatal(err)
			}
			m, err := CheckAndLower([]string{path}, "result")
			if err == nil || len(m.Functions) != 0 {
				t.Fatalf("invalid source accepted: %v", err)
			}
		})
	}
}

func TestBridgeCallUsesCheckedIdentity(t *testing.T) {
	// The inspected frontend resolves a direct top-level function before a
	// same-named local value. Preserve that checked identity, not Go's name
	// lookup or an independently guessed source namespace rule.
	path := filepath.Join(t.TempDir(), "input.km")
	source := "function Empty():void{}function result():uint32{let Empty:uint32=1;Empty();return Empty;}"
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	m, err := CheckAndLower([]string{path}, "result")
	if err != nil {
		t.Fatal(err)
	}
	body := m.Functions[1].Body
	if len(body) != 3 || body[1].Op != "discard" || body[1].Value.Op != "call" || body[1].Value.Target != m.Functions[0].Symbol || body[2].Value.Name != body[0].Name {
		t.Fatal("call/value declaration identities were conflated")
	}
}

func TestSourceBridgeCallFailures(t *testing.T) {
	checkSourceFailures(t, "calls.km", "calls_oracle.go", []string{
		"integer divide by zero", "integer divide by zero", "integer divide by zero", "integer divide by zero",
	})
}

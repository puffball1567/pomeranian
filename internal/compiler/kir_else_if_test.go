package compiler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

// Use checked Go ASTs, not hand-selected IR fields, to exercise the adapter.
func checkedConditionalBody(t *testing.T, body string) ([]FreestandingIRStatement, bool) {
	t.Helper()
	return checkedFunctionBody(t, "x int32", body)
}

func checkedFunctionBody(t *testing.T, parameters, body string) ([]FreestandingIRStatement, bool) {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "input.go", "package p\nfunc F("+parameters+") int32 {"+body+"}", 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}}
	pkg, err := (&types.Config{}).Check("p", fset, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	signature := pkg.Scope().Lookup("F").Type().(*types.Signature)
	return freestandingIRExecutableBody(pkg, info, file.Decls[0].(*ast.FuncDecl).Body, signature)
}

func TestElseIfNormalizesToNestedFalsePath(t *testing.T) {
	for _, depth := range []int{1, 2, 8, 32} {
		t.Run(fmt.Sprint(depth), func(t *testing.T) {
			var chain, nested strings.Builder
			for i := 0; i < depth; i++ {
				clause := fmt.Sprintf("if x == %d { return %d } else ", i, i+1)
				chain.WriteString(clause)
				nested.WriteString(clause + "{ ")
			}
			chain.WriteString("{ return -1 }")
			nested.WriteString("return -1" + strings.Repeat(" }", depth))
			a, ok := checkedConditionalBody(t, chain.String())
			if !ok {
				t.Fatal("chain rejected")
			}
			b, ok := checkedConditionalBody(t, nested.String())
			if !ok {
				t.Fatal("nested equivalent rejected")
			}
			left, err := json.Marshal(a)
			if err != nil {
				t.Fatal(err)
			}
			right, err := json.Marshal(b)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(left, right) {
				t.Fatalf("depth %d: else-if changed structural evaluation order", depth)
			}
		})
	}
}

func TestElseIfInitializersHaveLexicalBlocks(t *testing.T) {
	for _, body := range []string{
		"if y := x; y == 0 { return y } else if x == 1 { return 1 }; return x",
		"if x == 0 { return 0 } else if y := x; y == 1 { return y }; return x",
		"if x == 0 { return 0 } else if x == 1 { return 1 } else if y := x; y == 2 { return y }; return x",
	} {
		statements, ok := checkedConditionalBody(t, body)
		if !ok {
			t.Fatalf("initializer rejected: %s", body)
		}
		encoded, err := json.Marshal(statements)
		if err != nil || !bytes.Contains(encoded, []byte(`"code":"block"`)) {
			t.Fatalf("initializer has no lexical block: %v, %s", err, encoded)
		}
	}
}

func TestElseIfAssignmentChainRetainsDirectCCompatibility(t *testing.T) {
	body, ok := checkedConditionalBody(t, "var y int32; if x < 0 { y = 1 } else if x == 0 { y = 2 } else { y = 3 }; return y")
	if !ok {
		t.Fatal("assignment chain rejected by inventory")
	}
	function := FreestandingIRFunction{Results: []FreestandingIRValue{{Type: "i32"}}, Body: body}
	if _, err := directCFunctionBody(function, map[string]string{"x": "p0"}, map[string]string{"x": "i32"}, nil); err != nil {
		t.Fatalf("normalized else-if no longer uses Direct C's existing nested-if rules: %v", err)
	}
}

func TestIfInitializerUnsupportedShapes(t *testing.T) {
	for _, body := range []string{
		"if func() {}(); x > 0 { return x }; return x",
	} {
		if _, ok := checkedConditionalBody(t, body); ok {
			t.Fatalf("unsupported initializer accepted: %s", body)
		}
	}
}

func TestSourceBindingIdentityIsStable(t *testing.T) {
	body := "if x := x + 1; x > 0 { x_1 := x; return x_1 }; { x := x + 2; if x > 0 { return x } }; return x"
	a, ok := checkedConditionalBody(t, body)
	if !ok {
		t.Fatal("shadowed source rejected")
	}
	b, ok := checkedConditionalBody(t, "\n\n"+strings.ReplaceAll(body, ";", ";\n"))
	if !ok {
		t.Fatal("offset-adjusted source rejected")
	}
	left, err := json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	right, err := json.Marshal(b)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(left, right) {
		t.Fatal("binding keys depend on token offsets")
	}
	if !bytes.Contains(left, []byte(`"x#1"`)) || !bytes.Contains(left, []byte(`"x#2"`)) {
		t.Fatalf("distinct checked variables lost: %s", left)
	}
}

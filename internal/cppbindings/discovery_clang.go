package cppbindings

import (
	"bytes"
	"context"
	"fmt"
	"go-to-nim/internal/cppdefine"
	"strings"
	"time"
)

type DiscoveryOptions struct {
	Clang       string
	IncludeDirs []string
	Target      string
	Sysroot     string
	Defines     []string
}

// Discover invokes Clang for declarations only; it does not produce native
// object code, execute header code, link libraries or certify trusted contracts.
func Discover(ctx context.Context, p DiscoveryPlan, o DiscoveryOptions) ([]byte, error) {
	if err := validateDiscoveryPlan(p); err != nil {
		return nil, err
	}
	if o.Clang == "" {
		o.Clang = "clang++"
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	args := []string{"-x", "c++", "-std=c++20", "-fsyntax-only", "-Xclang", "-ast-dump=json"}
	defines, err := cppdefine.Parse(o.Defines)
	if err != nil {
		return nil, err
	}
	for _, define := range defines {
		args = append(args, "-D"+define.String())
	}
	for _, dir := range o.IncludeDirs {
		if dir == "" || strings.ContainsRune(dir, 0) {
			return nil, fmt.Errorf("invalid include directory")
		}
		args = append(args, "-I", dir)
	}
	if o.Target != "" {
		args = append(args, "--target="+o.Target)
	}
	if o.Sysroot != "" {
		args = append(args, "--sysroot="+o.Sysroot)
	}
	args = append(args, "-")
	ast, err := queryDiscoveryDeclarations(ctx, p, o, args, cancel)
	if err != nil {
		return nil, err
	}
	catalog, err := generateDiscoveredCatalog(bytes.NewReader(ast), p, true)
	if err != nil {
		return nil, err
	}
	if err = verifyDiscoveredSignatures(ctx, catalog, p, o, args, cancel); err != nil {
		return nil, err
	}
	return catalog, nil
}

func discoveryTranslationUnit(header string) string {
	var s strings.Builder
	fmt.Fprintf(&s, "#include <cstdint>\n#include <string>\n#include <string_view>\n#include \"%s\"\nnamespace %s {\n", header, discoveryProbe)
	for _, t := range discoveryScalars {
		fmt.Fprintf(&s, "using %s = %s;\n", t.name, t.native)
	}
	s.WriteString("using string = std::string;\nusing string_view = std::string_view;\n}\n")
	return s.String()
}

type discoveryBuffer struct {
	bytes.Buffer
	limit    int
	exceeded bool
	cancel   context.CancelFunc
}

func (b *discoveryBuffer) Write(p []byte) (int, error) {
	n := len(p)
	if b.Len()+n > b.limit {
		if left := b.limit - b.Len(); left > 0 {
			b.Buffer.Write(p[:left])
		}
		b.exceeded = true
		if b.cancel != nil {
			b.cancel()
		}
		return n, nil
	}
	return b.Buffer.Write(p)
}
